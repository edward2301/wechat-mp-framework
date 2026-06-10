package cache

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
)

var (
	redisPool           *redis.Pool
	ErrRedisUnavailable = errors.New("redis connection pool is not initialized")
)

// InitRedis 初始化Redis连接池
// Redis 是必需服务，初始化失败将导致程序无法启动
func InitRedis() {
	maxIdle := utils.GetIntConfig("redis_maxidle", 30)
	maxActive := utils.GetIntConfig("redis_maxactive", 30)
	idleTimeout := utils.GetIntConfig("redis_idletimeout", 240)

	redisPool = &redis.Pool{
		MaxIdle:         maxIdle,
		MaxActive:       maxActive,
		IdleTimeout:     time.Duration(idleTimeout) * time.Second,
		MaxConnLifetime: 30 * time.Minute,
		Wait:            true,
		Dial: func() (redis.Conn, error) {
			addr := utils.GetRedisHost() + ":" + strconv.Itoa(utils.GetRedisPort())
			// 改进: 添加连接超时，避免 Redis 挂掉时 Dial 长时间阻塞
			c, err := redis.Dial("tcp", addr,
				redis.DialConnectTimeout(5*time.Second),
				redis.DialReadTimeout(10*time.Second),
				redis.DialWriteTimeout(5*time.Second),
			)
			if err != nil {
				return nil, err
			}
			if password := utils.GetConfig("redis_password"); password != "" {
				if _, err := c.Do("AUTH", password); err != nil {
					c.Close()
					return nil, err
				}
			}
			if db := utils.GetRedisDB(); db != 0 {
				if _, err := c.Do("SELECT", db); err != nil {
					c.Close()
					return nil, err
				}
			}
			return c, nil
		},
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			return err
		},
	}

	conn := redisPool.Get()
	if err := conn.Err(); err != nil {
		conn.Close()
		redisPool.Close()
		redisPool = nil
		log.Error("Redis 初始连接失败: %v", err)
		panic(fmt.Sprintf("Redis is required but failed to connect: %v. Program cannot start.", err))
	}
	conn.Close()

	log.Info("Redis 初始化成功")
}

// CloseRedis 关闭Redis连接池
func CloseRedis() {
	if redisPool != nil {
		if err := redisPool.Close(); err != nil {
			log.Error("Failed to close Redis pool: %v", err)
		}
	}
}

// GetRedisConn 获取Redis连接
func GetRedisConn() redis.Conn {
	if redisPool == nil {
		return nil
	}
	return redisPool.Get()
}

// GetCache 获取缓存
func GetCache(key string) (string, error) {
	conn := GetRedisConn()
	if conn == nil {
		return "", ErrRedisUnavailable
	}
	defer conn.Close()

	result, err := redis.String(conn.Do("GET", key))
	// GET 无论命中与否都是一次真实的 Redis 读操作，必须计入 sparkline。
	RecordSparkline("spark:redis")
	return result, err
}

// SetCache 设置缓存
func SetCache(key, value string, expire time.Duration) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()

	var err error
	if expire > 0 {
		_, err = conn.Do("SETEX", key, int64(expire.Seconds()), value)
	} else {
		_, err = conn.Do("SET", key, value)
	}
	if err == nil {
		RecordSparkline("spark:redis")
	}
	return err
}

// DeleteCache 删除缓存
func DeleteCache(key string) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()

	_, err := conn.Do("DEL", key)
	// DEL 操作计入 sparkline
	// DEL 是一次真实的 Redis 写操作，与 SET/GET 同等对待。
	if err == nil {
		RecordSparkline("spark:redis")
	}
	return err
}

// IsRedisEnabled 检查 Redis 是否启用
func IsRedisEnabled() bool {
	return redisPool != nil
}

// GetRedisPool 获取 Redis 连接池
func GetRedisPool() *redis.Pool {
	return redisPool
}

// ============================================================
// 分布式锁（基于 Redis SET NX EX + Lua 脚本安全释放）
// ============================================================

// TryAcquireLock 尝试获取分布式锁
// lockKey: 锁键名（会自动加前缀 "lock:"）
// ttlSeconds: 锁超时时间（秒），防止死锁
// 返回锁持有者标识（释放时需要传入），空字符串表示获取失败
func TryAcquireLock(lockKey string, ttlSeconds int) (string, error) {
	conn := GetRedisConn()
	if conn == nil {
		return "", ErrRedisUnavailable
	}
	defer conn.Close()

	holder := fmt.Sprintf("%d-%s", time.Now().UnixNano(), lockKey)
	result, err := redis.String(conn.Do("SET", "lock:"+lockKey, holder, "NX", "EX", ttlSeconds))
	if err != nil {
		if err == redis.ErrNil {
			return "", nil // 锁被其他持有者占用
		}
		return "", err
	}
	if result != "OK" {
		return "", nil
	}
	return holder, nil
}

// ReleaseLock 安全释放分布式锁（Lua 脚本保证原子性）
// 仅当锁值等于当前持有者标识时才删除，防止误删其他持有者的锁
func ReleaseLock(lockKey, holder string) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()

	// Lua 脚本：仅当锁值匹配时才释放
	luaScript := `
		if redis.call("GET", KEYS[1]) == ARGV[1] then
			return redis.call("DEL", KEYS[1])
		else
			return 0
		end
	`
	_, err := conn.Do("EVAL", luaScript, 1, "lock:"+lockKey, holder)
	return err
}

// WithLock 在持有分布式锁的情况下执行函数
// 获取锁失败时返回 ErrLockNotAcquired
func WithLock(lockKey string, ttlSeconds int, fn func() error) error {
	holder, err := TryAcquireLock(lockKey, ttlSeconds)
	if err != nil {
		return fmt.Errorf("acquire lock failed: %w", err)
	}
	if holder == "" {
		return fmt.Errorf("lock %s is held by another process", lockKey)
	}
	defer func() {
		if relErr := ReleaseLock(lockKey, holder); relErr != nil {
			log.Error("ReleaseLock failed for %s: %v", lockKey, relErr)
		}
	}()

	return fn()
}
