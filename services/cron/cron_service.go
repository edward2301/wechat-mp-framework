package cron

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"
	"github.com/robfig/cron/v3"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/media"
	"wechat-beego-framework/internal/wechat/qrcode"
	"wechat-beego-framework/internal/wechat/user"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
	"wechat-beego-framework/services/storage"
)

// 区分性错误，供 Handler 层用 errors.Is 判断返回正确的 HTTP 状态码
var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrTaskPaused        = errors.New("task is paused")
	ErrTaskNotPaused     = errors.New("task is not paused")
	ErrTaskAlreadyPaused = errors.New("task is already paused")
)

// ============================================================
// Redis Key 常量
// ============================================================

const (
	keyTaskPrefix   = "cron:task:"             // 任务定义 (Hash) — 别名：任务定义
	keyLockPrefix   = "cron:lock:execute:"     // 执行锁 (String NX) — 别名：执行锁
	keyHBPrefix     = "cron:heartbeat:"        // 节点心跳 (String EX) — 别名：节点心跳
	keyHealthState  = "cron:health:last_state" // 上次各服务连通状态 (Hash)
	keyHealthAlerts = "cron:health:alerts"     // 报警历史记录 (List, LPUSH)

	lockTTL           = 300              // 执行锁 TTL（秒）
	lockRenewInterval = 2 * time.Minute  // 锁续期间隔（小于 lockTTL，确保安全）
	hbInterval        = 10 * time.Second // 心跳刷新间隔
	hbTTL             = 30               // 心跳 TTL（秒）
	inspectInterval   = 30 * time.Second // 巡检间隔
)

// Hash 字段名
const (
	hSchedule   = "schedule"
	hDesc       = "desc"
	hPaused     = "paused"
	hLastRun    = "last_run"
	hLastResult = "last_result"
)

// ============================================================
// 定时任务服务 - robfig/cron/v3
// ============================================================

// UserData 用户数据
type UserData struct {
	OpenID []string `json:"openid"`
}

// TaskFunc 任务函数类型
type TaskFunc func(ctx context.Context) error

// Task 任务定义
type Task struct {
	Name     string
	Schedule string
	Func     TaskFunc
	Desc     string
}

// CronService 定时任务服务
type CronService struct {
	cron          *cron.Cron
	tasks         map[string]cron.EntryID // name -> cron entry ID（仅非暂停任务）
	taskSchedules map[string]string       // name -> 原始 cron 表达式
	taskFuncs     map[string]TaskFunc     // name -> 原始任务函数（暂停恢复时需要）
	pausedTasks   map[string]bool         // name -> 是否已暂停
	instanceID    string                  // 当前实例唯一标识
	mu            sync.RWMutex
	stopHeartbeat chan struct{}
	stopInspect   chan struct{}
}

var (
	cronService     *CronService
	cronServiceOnce sync.Once
)

// buildInstanceID 构造当前实例的唯一标识
func buildInstanceID() string {
	host, _ := os.Hostname()
	return fmt.Sprintf("%s:%d", host, os.Getpid())
}

// GetCronService 获取定时任务服务实例
func GetCronService() *CronService {
	cronServiceOnce.Do(func() {
		cronService = &CronService{
			cron:          cron.New(cron.WithSeconds()),
			tasks:         make(map[string]cron.EntryID),
			taskSchedules: make(map[string]string),
			taskFuncs:     make(map[string]TaskFunc),
			pausedTasks:   make(map[string]bool),
			instanceID:    buildInstanceID(),
			stopHeartbeat: make(chan struct{}),
			stopInspect:   make(chan struct{}),
		}

		// 1. 注册所有任务函数（代码级，纯内存）
		cronService.registerTaskFuncs()

		// 2. 从 Redis 加载任务定义；若首次启动则先写入默认值
		cronService.loadFromRedis()

		log.Info("CronService: initialized, instance=%s", cronService.instanceID)
	})

	return cronService
}

// ============================================================
// 初始化：任务函数注册 + Redis 加载
// ============================================================

// registerTaskFuncs 注册所有已知任务函数（纯内存，代码级）
func (s *CronService) registerTaskFuncs() {
	s.taskFuncs["sync-user-info"] = s.syncUserInfo
	s.taskFuncs["full-sync-user-info"] = s.fullSyncUserInfo
	s.taskFuncs["cleanup-expired-media"] = s.cleanupExpiredMedia
	s.taskFuncs["cleanup-expired-qrcodes"] = s.cleanupQRCodes
	s.taskFuncs["health-check"] = s.healthCheck
}

// seedDefaultTasks 将代码中定义的默认任务写入 Redis（仅补充缺失的任务，已有任务不会被覆盖）
// 这样新增默认任务时无需手动清理 Redis，重启后自动补种。
func (s *CronService) seedDefaultTasks() {
	defaults := []struct{ name, schedule, desc string }{
		{"sync-user-info", "0 0 * * * *", "同步用户信息（每小时整点）"},

		{"cleanup-expired-media", "0 1 1 * * *", "清理过期临时素材 DB+Redis+MinIO（每日凌晨1点1分）"},
		{"cleanup-expired-qrcodes", "0 2 1 * * *", "清理过期二维码与扫码日志（每日凌晨1点2分）"},
		{"full-sync-user-info", "0 3 1 * * 0", "全量同步用户信息（每周日凌晨1点3分）"},

		{"health-check", "0 * * * * *", "系统健康检查（每分钟）"},
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		log.Error("CronService: cannot seed defaults, Redis unavailable")
		return
	}
	defer conn.Close()

	added := 0
	for _, d := range defaults {
		key := keyTaskPrefix + d.name
		// 仅补充缺失的任务，已有任务不覆盖其 schedule/desc/paused 状态
		exists, err := redis.Bool(conn.Do("EXISTS", key))
		if err != nil {
			log.Error("CronService: failed to check task %s: %v", d.name, err)
			continue
		}
		if exists {
			continue
		}

		_, err = conn.Do("HSET", key,
			hSchedule, d.schedule,
			hDesc, d.desc,
			hPaused, "false",
			hLastRun, "",
			hLastResult, "",
		)
		if err != nil {
			log.Error("CronService: failed to seed task %s: %v", d.name, err)
			continue
		}
		added++
	}

	if added > 0 {
		log.Info("CronService: seeded %d new default tasks to Redis", added)
	}
}

// loadFromRedis 从 Redis 加载所有任务定义，注册非暂停任务到调度器
func (s *CronService) loadFromRedis() {
	keys := scanTaskKeys()
	if len(keys) == 0 {
		log.Info("CronService: no existing tasks in Redis, seeding defaults...")
	}

	// 每次启动时补种代码中新增的默认任务（已有任务不受影响）
	s.seedDefaultTasks()
	keys = scanTaskKeys()

	if len(keys) == 0 {
		log.Warn("CronService: still no tasks after seeding, cron will be empty")
		return
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		log.Error("CronService: cannot load tasks, Redis unavailable")
		return
	}
	defer conn.Close()

	loaded := 0
	for _, key := range keys {
		name := extractTaskName(key)
		if name == "" {
			continue
		}

		fn, fnExists := s.taskFuncs[name]
		if !fnExists {
			log.Warn("CronService: unknown task %s in Redis, skipping", name)
			continue
		}

		data, err := redis.StringMap(conn.Do("HGETALL", key))
		if err != nil {
			log.Error("CronService: failed to HGETALL %s: %v", key, err)
			continue
		}

		schedule := data[hSchedule]
		paused := data[hPaused] == "true"

		s.mu.Lock()
		s.taskSchedules[name] = schedule
		if !paused {
			id, err := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
			if err != nil {
				log.Error("CronService: failed to register task %s: %v", name, err)
			} else {
				s.tasks[name] = id
			}
		} else {
			s.pausedTasks[name] = true
		}
		s.mu.Unlock()

		loaded++
	}

	log.Info("CronService: loaded %d tasks from Redis", loaded)
}

// ============================================================
// Redis 工具函数
// ============================================================

// scanTaskKeys 扫描所有 cron:task:* 的 key
func scanTaskKeys() []string {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil
	}
	defer conn.Close()

	var keys []string
	cursor := 0
	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", keyTaskPrefix+"*", "COUNT", 100))
		if err != nil {
			log.Error("CronService: SCAN failed: %v", err)
			break
		}
		cursor, _ = redis.Int(values[0], nil)
		batchKeys, _ := redis.Strings(values[1], nil)
		keys = append(keys, batchKeys...)
		if cursor == 0 {
			break
		}
	}
	return keys
}

// scanLockKeys 扫描所有 cron:lock:execute:* 的 key
func scanLockKeys() []string {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil
	}
	defer conn.Close()

	var keys []string
	cursor := 0
	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", keyLockPrefix+"*", "COUNT", 100))
		if err != nil {
			log.Error("CronService: SCAN locks failed: %v", err)
			break
		}
		cursor, _ = redis.Int(values[0], nil)
		batchKeys, _ := redis.Strings(values[1], nil)
		keys = append(keys, batchKeys...)
		if cursor == 0 {
			break
		}
	}
	return keys
}

// scanHeartbeatKeys 扫描所有 cron:heartbeat:* 的 key
func scanHeartbeatKeys() []string {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil
	}
	defer conn.Close()

	var keys []string
	cursor := 0
	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", keyHBPrefix+"*", "COUNT", 100))
		if err != nil {
			log.Error("CronService: SCAN heartbeats failed: %v", err)
			break
		}
		cursor, _ = redis.Int(values[0], nil)
		batchKeys, _ := redis.Strings(values[1], nil)
		keys = append(keys, batchKeys...)
		if cursor == 0 {
			break
		}
	}
	return keys
}

// extractTaskName 从 "cron:task:xxx" 中提取任务名
func extractTaskName(key string) string {
	return strings.TrimPrefix(key, keyTaskPrefix)
}

// extractLockTaskName 从 "cron:lock:execute:xxx" 中提取任务名
func extractLockTaskName(key string) string {
	return strings.TrimPrefix(key, keyLockPrefix)
}

// tryAcquireLock 尝试获取任务执行锁
// 返回 true 表示获取成功，false 表示已被其他实例持有
func tryAcquireLock(taskName, instanceID string) bool {
	conn := cache.GetRedisConn()
	if conn == nil {
		log.Error("CronService: cannot acquire lock, Redis unavailable")
		return false
	}
	defer conn.Close()

	key := keyLockPrefix + taskName
	result, err := redis.String(conn.Do("SET", key, instanceID, "NX", "EX", lockTTL))
	if err != nil {
		if !errors.Is(err, redis.ErrNil) {
			log.Error("CronService: failed to acquire lock for %s: %v", taskName, err)
		}
		return false
	}
	return result == "OK"
}

// releaseLock 释放任务执行锁（仅当锁属于当前实例时释放）
func releaseLock(taskName, instanceID string) {
	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	key := keyLockPrefix + taskName
	// Lua 脚本：仅当锁值匹配时才删除
	script := `if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("DEL", KEYS[1]) else return 0 end`
	_, err := conn.Do("EVAL", script, 1, key, instanceID)
	if err != nil {
		log.Warn("CronService: failed to release lock for %s: %v", taskName, err)
	}
}

// renewLock 锁续期 goroutine：定期刷新锁的 TTL，防止长时间任务锁过期
// done 通道关闭时停止续期。若锁已被其他实例持有则自动退出。
func renewLock(taskName, instanceID string, done <-chan struct{}) {
	ticker := time.NewTicker(lockRenewInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			conn := cache.GetRedisConn()
			if conn == nil {
				continue
			}
			key := keyLockPrefix + taskName
			// Lua：仅当锁值匹配时才续期
			script := `if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("EXPIRE", KEYS[1], ARGV[2]) else return 0 end`
			conn.Do("EVAL", script, 1, key, instanceID, lockTTL)
			conn.Close()
		case <-done:
			return
		}
	}
}

// updateTaskRunResult 更新任务上次执行时间和结果到 Redis
func updateTaskRunResult(taskName, result string) {
	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	key := keyTaskPrefix + taskName
	now := time.Now().Format(time.RFC3339)
	_, err := conn.Do("HSET", key, hLastRun, now, hLastResult, result)
	if err != nil {
		log.Warn("CronService: failed to update run result for %s: %v", taskName, err)
	}
}

// ============================================================
// 后台协程：心跳 + 巡检
// ============================================================

// startHeartbeat 启动心跳协程（每 10 秒刷新节点心跳）
func (s *CronService) startHeartbeat() {
	go func() {
		ticker := time.NewTicker(hbInterval)
		defer ticker.Stop()

		// 立即发送一次心跳
		s.sendHeartbeat()

		for {
			select {
			case <-ticker.C:
				s.sendHeartbeat()
			case <-s.stopHeartbeat:
				log.Info("CronService: heartbeat stopped")
				return
			}
		}
	}()
}

// sendHeartbeat 发送一次心跳
func (s *CronService) sendHeartbeat() {
	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	key := keyHBPrefix + s.instanceID
	_, err := conn.Do("SETEX", key, hbTTL, time.Now().Format(time.RFC3339))
	if err != nil {
		log.Warn("CronService: failed to send heartbeat: %v", err)
	}
}

// startInspection 启动巡检协程（每 30 秒检查任务状态同步 + 清理死锁）
func (s *CronService) startInspection() {
	go func() {
		ticker := time.NewTicker(inspectInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.inspectTasks()
			case <-s.stopInspect:
				log.Info("CronService: inspection stopped")
				return
			}
		}
	}()
}

// inspectTasks 巡检：同步任务状态 + 清理死锁
func (s *CronService) inspectTasks() {
	s.syncTaskStates()
	s.cleanupDeadLocks()
}

// syncTaskStates 以 Redis 为准，同步本地调度器状态
func (s *CronService) syncTaskStates() {
	keys := scanTaskKeys()
	if len(keys) == 0 {
		return
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	redisPaused := make(map[string]bool)
	schedules := make(map[string]string)

	for _, key := range keys {
		name := extractTaskName(key)
		data, err := redis.StringMap(conn.Do("HGETALL", key))
		if err != nil {
			continue
		}
		redisPaused[name] = data[hPaused] == "true"
		schedules[name] = data[hSchedule]
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for name, redisP := range redisPaused {
		fn, fnExists := s.taskFuncs[name]
		if !fnExists {
			continue
		}

		_, localActive := s.tasks[name]
		localPaused := s.pausedTasks[name]

		if redisP && localActive {
			// Redis 说暂停，但本地还在运行 → 移除
			if id, ok := s.tasks[name]; ok {
				s.cron.Remove(id)
				delete(s.tasks, name)
			}
			s.pausedTasks[name] = true
			log.Info("CronService: inspect synced pause for %s", name)
		} else if !redisP && localPaused {
			// Redis 说运行，但本地已暂停 → 恢复
			schedule := schedules[name]
			id, err := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
			if err != nil {
				log.Error("CronService: inspect failed to resume %s: %v", name, err)
				continue
			}
			s.tasks[name] = id
			delete(s.pausedTasks, name)
			s.taskSchedules[name] = schedule
			log.Info("CronService: inspect synced resume for %s", name)
		} else if !redisP && !localActive && !localPaused {
			// Redis 说运行，但本地既不在 tasks 也不在 pausedTasks（新任务）→ 注册
			schedule := schedules[name]
			id, err := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
			if err != nil {
				log.Error("CronService: inspect failed to register new task %s: %v", name, err)
				continue
			}
			s.tasks[name] = id
			s.taskSchedules[name] = schedule
			log.Info("CronService: inspect synced new task %s", name)
		}

		// 同步 schedule（可能被其他实例修改）
		if schedule, ok := schedules[name]; ok && schedule != s.taskSchedules[name] {
			// schedule 变更需要重新注册
			if !redisP {
				if id, ok := s.tasks[name]; ok {
					s.cron.Remove(id)
					delete(s.tasks, name)
				}
				id, err := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
				if err != nil {
					log.Error("CronService: inspect failed to update schedule for %s: %v", name, err)
					continue
				}
				s.tasks[name] = id
			}
			s.taskSchedules[name] = schedule
			log.Info("CronService: inspect synced schedule for %s to %s", name, schedule)
		}
	}
}

// cleanupDeadLocks 清理死锁（持有者心跳已消失的锁）
func (s *CronService) cleanupDeadLocks() {
	lockKeys := scanLockKeys()
	if len(lockKeys) == 0 {
		return
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	// 收集所有锁的持有者
	holders := make(map[string]string) // lockKey -> instanceID
	for _, lockKey := range lockKeys {
		holder, err := redis.String(conn.Do("GET", lockKey))
		if err != nil || holder == "" {
			continue
		}
		holders[lockKey] = holder
	}

	// 批量检查心跳是否存在
	for lockKey, holder := range holders {
		hbKey := keyHBPrefix + holder
		exists, _ := redis.Bool(conn.Do("EXISTS", hbKey))
		if !exists {
			_, err := conn.Do("DEL", lockKey)
			if err != nil {
				log.Warn("CronService: failed to cleanup dead lock %s: %v", lockKey, err)
			} else {
				taskName := extractLockTaskName(lockKey)
				log.Info("CronService: cleaned up dead lock for task %s (holder %s is gone)", taskName, holder)
			}
		}
	}
}

// ============================================================
// 任务执行包装（含分布式锁）
// ============================================================

// wrapTaskFunc 包装任务函数，提供统一的日志、超时控制、分布式锁（含锁续期）
func (s *CronService) wrapTaskFunc(name string, fn TaskFunc) func() {
	return func() {
		// 尝试获取分布式锁
		if !tryAcquireLock(name, s.instanceID) {
			log.Debug("CronService: task %s skipped, lock held by another instance", name)
			return
		}

		// 启动锁续期 goroutine
		done := make(chan struct{})
		go renewLock(name, s.instanceID, done)
		defer func() {
			close(done)
			releaseLock(name, s.instanceID)
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		start := time.Now()
		log.Info("CronService: starting task %s", name)

		err := fn(ctx)
		result := "success"
		if err != nil {
			result = err.Error()
			log.Error("CronService: task %s failed: %v", name, err)
		} else {
			log.Info("CronService: task %s completed in %v", name, time.Since(start))
		}

		// 更新 Redis 中的执行记录
		updateTaskRunResult(name, result)
	}
}

// ============================================================
// 任务管理 API
// ============================================================

// AddTask 添加定时任务（同时写入 Redis）
func (s *CronService) AddTask(name, schedule string, fn TaskFunc, desc string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[name]; exists {
		return fmt.Errorf("CronService: task %s already exists", name)
	}
	if s.pausedTasks[name] {
		return fmt.Errorf("CronService: task %s already exists (paused)", name)
	}

	// 写入 Redis
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	_, err := conn.Do("HSET", key,
		hSchedule, schedule,
		hDesc, desc,
		hPaused, "false",
		hLastRun, "",
		hLastResult, "",
	)
	if err != nil {
		return fmt.Errorf("CronService: failed to write task %s to Redis: %w", name, err)
	}

	// 注册到本地调度器
	id, err := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
	if err != nil {
		// 回滚 Redis
		conn2 := cache.GetRedisConn()
		if conn2 != nil {
			conn2.Do("DEL", key)
			conn2.Close()
		}
		return fmt.Errorf("CronService: failed to add task %s: %w", name, err)
	}

	s.tasks[name] = id
	s.taskSchedules[name] = schedule
	s.taskFuncs[name] = fn

	log.Info("CronService: added task %s [%s] - %s", name, schedule, desc)
	return nil
}

// UpdateSchedule 修改定时任务的调度表达式
func (s *CronService) UpdateSchedule(name, schedule string) error {
	// 校验 cron 表达式
	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	if _, err := parser.Parse(schedule); err != nil {
		return fmt.Errorf("CronService: invalid schedule %q: %w", schedule, err)
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return fmt.Errorf("CronService: task %s not found: %w", name, ErrTaskNotFound)
	}

	oldSchedule := data[hSchedule]
	if oldSchedule == schedule {
		return nil // 幂等
	}

	// 更新 Redis
	_, err = conn.Do("HSET", key, hSchedule, schedule)
	if err != nil {
		return fmt.Errorf("CronService: failed to update schedule in Redis: %w", err)
	}

	// 如果任务正在运行，重新注册调度器
	s.mu.Lock()
	defer s.mu.Unlock()

	if id, ok := s.tasks[name]; ok {
		s.cron.Remove(id)
		delete(s.tasks, name)

		if fn, fnOk := s.taskFuncs[name]; fnOk {
			newID, addErr := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
			if addErr != nil {
				// 回滚：恢复旧表达式
				conn2 := cache.GetRedisConn()
				if conn2 != nil {
					conn2.Do("HSET", key, hSchedule, oldSchedule)
					conn2.Close()
				}
				// 重新注册旧表达式
				s.cron.AddFunc(oldSchedule, s.wrapTaskFunc(name, fn))
				return fmt.Errorf("CronService: failed to apply new schedule: %w", addErr)
			}
			s.tasks[name] = newID
		}
	}

	s.taskSchedules[name] = schedule
	log.Info("CronService: updated task %s schedule from %q to %q", name, oldSchedule, schedule)
	return nil
}

// UpdateDescription 修改定时任务的描述
func (s *CronService) UpdateDescription(name, desc string) error {
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return fmt.Errorf("CronService: task %s not found: %w", name, ErrTaskNotFound)
	}

	oldDesc := data[hDesc]
	if oldDesc == desc {
		return nil // 幂等
	}

	_, err = conn.Do("HSET", key, hDesc, desc)
	if err != nil {
		return fmt.Errorf("CronService: failed to update description in Redis: %w", err)
	}

	log.Info("CronService: updated task %s description from %q to %q", name, oldDesc, desc)
	return nil
}

// RemoveTask 移除定时任务（同时从 Redis 删除）
func (s *CronService) RemoveTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, exists := s.tasks[name]
	if !exists && !s.pausedTasks[name] {
		return fmt.Errorf("CronService: task %s not found", name)
	}

	if exists {
		s.cron.Remove(id)
	}

	delete(s.tasks, name)
	delete(s.taskSchedules, name)
	delete(s.taskFuncs, name)
	delete(s.pausedTasks, name)

	// 从 Redis 删除
	conn := cache.GetRedisConn()
	if conn != nil {
		defer conn.Close()
		conn.Do("DEL", keyTaskPrefix+name)
	}

	log.Info("CronService: removed task %s", name)
	return nil
}

// PauseTask 暂停定时任务（以 Redis 为准，幂等操作）
func (s *CronService) PauseTask(name string) error {
	// 先查 Redis：如果已是暂停状态，幂等返回成功
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return fmt.Errorf("CronService: task %s not found: %w", name, ErrTaskNotFound)
	}

	if data[hPaused] == "true" {
		log.Info("CronService: task %s already paused in Redis, idempotent no-op", name)
		return nil
	}

	// 更新 Redis 为暂停
	_, err = conn.Do("HSET", key, hPaused, "true")
	if err != nil {
		return fmt.Errorf("CronService: failed to update Redis for %s: %w", name, err)
	}

	// 同步本地状态
	s.mu.Lock()
	if id, ok := s.tasks[name]; ok {
		s.cron.Remove(id)
		delete(s.tasks, name)
	}
	s.pausedTasks[name] = true
	s.mu.Unlock()

	log.Info("CronService: paused task %s (removed from scheduler)", name)
	return nil
}

// ResumeTask 恢复定时任务（以 Redis 为准，幂等操作）
func (s *CronService) ResumeTask(name string) error {
	// 先查 Redis：如果已是运行状态，幂等返回成功
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return fmt.Errorf("CronService: task %s not found: %w", name, ErrTaskNotFound)
	}

	if data[hPaused] != "true" {
		log.Info("CronService: task %s is already running in Redis, idempotent no-op", name)
		return nil
	}

	// 获取函数和调度信息
	schedule := data[hSchedule]
	s.mu.RLock()
	fn, fnExists := s.taskFuncs[name]
	s.mu.RUnlock()

	if !fnExists {
		return fmt.Errorf("CronService: task %s has no saved function", name)
	}

	// 更新 Redis 为运行中
	_, err = conn.Do("HSET", key, hPaused, "false")
	if err != nil {
		return fmt.Errorf("CronService: failed to update Redis for %s: %w", name, err)
	}

	// 同步本地状态
	s.mu.Lock()
	// 如果之前已暂停，重新注册到调度器
	if s.pausedTasks[name] {
		id, addErr := s.cron.AddFunc(schedule, s.wrapTaskFunc(name, fn))
		if addErr != nil {
			s.mu.Unlock()
			// 回滚 Redis
			conn2 := cache.GetRedisConn()
			if conn2 != nil {
				conn2.Do("HSET", key, hPaused, "true")
				conn2.Close()
			}
			return fmt.Errorf("CronService: failed to resume task %s: %w", name, addErr)
		}
		s.tasks[name] = id
		delete(s.pausedTasks, name)
	}
	s.taskSchedules[name] = schedule
	s.mu.Unlock()

	log.Info("CronService: resumed task %s [%s]", name, schedule)
	return nil
}

// TryLockTask 尝试获取任务分布式锁，返回 error 表示锁已被占用
func (s *CronService) TryLockTask(name string) error {
	if !tryAcquireLock(name, s.instanceID) {
		return fmt.Errorf("CronService: task %s is already running", name)
	}
	return nil
}

// UnlockTask 释放任务分布式锁
func (s *CronService) UnlockTask(name string) {
	releaseLock(name, s.instanceID)
}

// AcquireTaskLockWithRenewal 获取任务分布式锁并启动自动续期。
// 返回一个 release 函数（调用方必须 defer 调用），或 error 表示锁已被占用。
func (s *CronService) AcquireTaskLockWithRenewal(taskName string) (func(), error) {
	if !tryAcquireLock(taskName, s.instanceID) {
		return nil, fmt.Errorf("CronService: task %s is already running", taskName)
	}

	done := make(chan struct{})
	go renewLock(taskName, s.instanceID, done)

	return func() {
		close(done)
		releaseLock(taskName, s.instanceID)
	}, nil
}

// RunTask 手动执行任务（以 Redis 为准检查状态 + 获取分布式锁）
func (s *CronService) RunTask(name string) error {
	// 以 Redis 为准检查任务是否存在及暂停状态
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return fmt.Errorf("CronService: task %s not found: %w", name, ErrTaskNotFound)
	}

	if data[hPaused] == "true" {
		return fmt.Errorf("CronService: task %s is paused, cannot trigger manually: %w", name, ErrTaskPaused)
	}

	// 预检锁：若任务正在执行，立即返回错误，避免调用方误以为已提交成功
	if !tryAcquireLock(name, s.instanceID) {
		return fmt.Errorf("CronService: task %s is already running", name)
	}
	releaseLock(name, s.instanceID)

	// 异步尝试获取锁并执行
	go func() {
		if !tryAcquireLock(name, s.instanceID) {
			log.Info("CronService: manual trigger for %s skipped, lock held by another instance", name)
			updateTaskRunResult(name, "skipped: lock held by another instance")
			return
		}

		// 启动锁续期 goroutine
		done := make(chan struct{})
		go renewLock(name, s.instanceID, done)
		defer func() {
			close(done)
			releaseLock(name, s.instanceID)
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		log.Info("CronService: manually triggered task %s", name)

		s.mu.RLock()
		fn, ok := s.taskFuncs[name]
		s.mu.RUnlock()

		if !ok {
			log.Error("CronService: task %s has no function", name)
			updateTaskRunResult(name, "function not found")
			return
		}

		err := fn(ctx)
		result := "success"
		if err != nil {
			result = err.Error()
			log.Error("CronService: manual task %s failed: %v", name, err)
		}

		updateTaskRunResult(name, result)
	}()

	return nil
}

// ============================================================
// 查询
// ============================================================

// GetTaskInfo 获取单个任务信息（以 Redis 为权威数据源）
func (s *CronService) GetTaskInfo(name string) (map[string]interface{}, error) {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil, fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	data, err := redis.StringMap(conn.Do("HGETALL", key))
	if err != nil || len(data) == 0 {
		return nil, fmt.Errorf("CronService: task %s not found", name)
	}

	paused := data[hPaused] == "true"
	schedule := data[hSchedule]
	lastRun := data[hLastRun]
	lastResult := data[hLastResult]

	var nextRun, prevRun string
	if !paused {
		s.mu.RLock()
		if taskID, ok := s.tasks[name]; ok {
			entry := s.cron.Entry(taskID)
			nextRun = entry.Next.Format(time.RFC3339)
			prevRun = entry.Prev.Format(time.RFC3339)
		}
		s.mu.RUnlock()
	}

	return map[string]interface{}{
		"name":        name,
		"schedule":    schedule,
		"next_run":    nextRun,
		"prev_run":    prevRun,
		"paused":      paused,
		"last_run":    lastRun,
		"last_result": lastResult,
		"desc":        data[hDesc],
	}, nil
}

// ListTasks 列出所有任务（从 Redis 读取元数据，从本地读取调度信息）
func (s *CronService) ListTasks() []map[string]interface{} {
	s.mu.RLock()
	localTasks := make(map[string]cron.EntryID)
	localPaused := make(map[string]bool)
	for k, v := range s.tasks {
		localTasks[k] = v
	}
	for k, v := range s.pausedTasks {
		localPaused[k] = v
	}
	s.mu.RUnlock()

	// 从 Redis 读取
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil
	}
	defer conn.Close()

	keys := scanTaskKeys()
	tasks := make([]map[string]interface{}, 0, len(keys))

	for _, key := range keys {
		name := extractTaskName(key)
		data, err := redis.StringMap(conn.Do("HGETALL", key))
		if err != nil {
			continue
		}

		paused := data[hPaused] == "true"
		var nextRun, prevRun string

		if !paused {
			if taskID, ok := localTasks[name]; ok {
				entry := s.cron.Entry(taskID)
				nextRun = entry.Next.Format(time.RFC3339)
				prevRun = entry.Prev.Format(time.RFC3339)
			}
		}

		tasks = append(tasks, map[string]interface{}{
			"name":        name,
			"schedule":    data[hSchedule],
			"next_run":    nextRun,
			"prev_run":    prevRun,
			"paused":      paused,
			"last_run":    data[hLastRun],
			"last_result": data[hLastResult],
			"desc":        data[hDesc],
		})
	}

	return tasks
}

// UpdateTask 更新任务调度时间（更新 Redis，巡检协程会同步本地）
func (s *CronService) UpdateTask(name, newSchedule string) error {
	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("CronService: Redis unavailable")
	}
	defer conn.Close()

	key := keyTaskPrefix + name
	exists, _ := redis.Bool(conn.Do("EXISTS", key))
	if !exists {
		return fmt.Errorf("CronService: task %s not found", name)
	}

	_, err := conn.Do("HSET", key, hSchedule, newSchedule)
	if err != nil {
		return fmt.Errorf("CronService: failed to update schedule for %s: %w", name, err)
	}

	log.Info("CronService: task %s schedule updated to %s in Redis", name, newSchedule)
	return nil
}

// ============================================================
// 生命周期
// ============================================================

// Start 启动定时任务调度器 + 后台协程
func (s *CronService) Start() error {
	if s == nil || s.cron == nil {
		return fmt.Errorf("CronService: not initialized")
	}

	s.cron.Start()

	// 启动心跳和巡检协程
	s.startHeartbeat()
	s.startInspection()

	log.Info("CronService: started with %d tasks, heartbeat + inspection enabled", len(s.tasks))
	return nil
}

// Stop 停止定时任务调度器 + 后台协程
func (s *CronService) Stop() context.Context {
	if s == nil || s.cron == nil {
		return context.Background()
	}

	// 停止后台协程
	close(s.stopHeartbeat)
	close(s.stopInspect)

	// 清理心跳
	conn := cache.GetRedisConn()
	if conn != nil {
		defer conn.Close()
		conn.Do("DEL", keyHBPrefix+s.instanceID)
	}

	ctx := s.cron.Stop()
	log.Info("CronService: stopped")
	return ctx
}

// ============================================================
// 预定义任务实现
// ============================================================

// syncUserInfo 增量同步用户信息（取代全量同步，大幅减少 API 调用）
func (s *CronService) syncUserInfo(ctx context.Context) error {
	log.Info("CronService: syncing user info (incremental)...")

	if !database.IsDatabaseEnabled() {
		log.Warn("CronService: Database not enabled, skipping user sync")
		return nil
	}

	svc := user.GetUserService()

	// 增量同步：仅获取 OpenID 列表对比本地，只拉取新增用户详情
	newCount, unsubCount, err := svc.SyncIncremental()
	if err != nil {
		log.Error("CronService: sync user info failed: %v", err)
		return err
	}

	// 同步黑名单状态（独立进行，1 次 API 调用）
	blacklistResult := svc.SyncBlacklistToLocal()

	log.Info("CronService: sync user info completed | new=%d unsubscribed=%d blacklist_updated=%d",
		newCount, unsubCount, blacklistResult.Updated)
	return nil
}

// fullSyncUserInfo 全量同步用户信息（兜底，每周执行一次）
// 全量拉取所有关注者详情，确保事件驱动 + 每日增量未覆盖的变更（标签、备注等）得到同步
func (s *CronService) fullSyncUserInfo(ctx context.Context) error {
	log.Info("CronService: full syncing user info (weekly safety net)...")

	if !database.IsDatabaseEnabled() {
		log.Warn("CronService: Database not enabled, skipping full user sync")
		return nil
	}

	count, err := user.GetUserService().SyncAllUsers()
	if err != nil {
		log.Error("CronService: full sync user info failed: %v", err)
		return err
	}
	log.Info("CronService: full sync user info completed, synced=%d", count)
	return nil
}

// cleanupExpiredMedia 清理过期临时素材（DB + Redis + MinIO 全链路）
// 微信临时素材 72h 自动过期，该任务每日凌晨清理数据库中过期记录及对应缓存和存储
func (s *CronService) cleanupExpiredMedia(ctx context.Context) error {
	log.Info("CronService: cleaning up expired temp media files...")

	mediaSvc := media.GetMediaService()
	cleaned, failed := mediaSvc.CleanExpiredTempMaterials()

	log.Info("CronService: Media cleanup completed, cleaned=%d failed=%d", cleaned, failed)
	return nil
}

// cleanupQRCodes 定时清理过期二维码 + 过期扫码日志
func (s *CronService) cleanupQRCodes(ctx context.Context) error {
	log.Info("CronService: cleaning up expired qrcodes and scan logs...")

	_, err := CleanupExpiredQRCodesJSON()
	if err != nil {
		log.Error("CronService: qrcode cleanup failed: %v", err)
		return err
	}
	return nil
}

// healthCheck 系统健康检查
func (s *CronService) healthCheck(ctx context.Context) error {
	log.Debug("CronService: running health check...")

	checks := make(map[string]bool)

	// 检查 Redis
	redisOK := cache.IsRedisEnabled()
	if redisOK {
		conn := cache.GetRedisConn()
		if conn != nil {
			defer conn.Close()
			if _, err := conn.Do("PING"); err != nil {
				redisOK = false
				log.Warn("CronService: Redis ping failed: %v", err)
			}
		}
	} else {
		log.Warn("CronService: Redis is not enabled")
	}
	checks["redis"] = redisOK

		// 检查数据库
	dbOK := database.IsDatabaseEnabled()
	if dbOK {
		// 使用原生 SELECT 1 做真正连通性检查
		o := database.GetORM()
		if o != nil {
			var result int
			if err := o.Raw("SELECT 1").QueryRow(&result); err != nil {
				dbOK = false
				log.Warn("CronService: Database ping failed: %v", err)
			}
		}
	} else {
		log.Warn("CronService: Database is not enabled")
	}
	checks["database"] = dbOK

	// 检查存储
	storageOK := storage.IsStorageEnabled()
	if storageOK {
		storageService := storage.GetStorageService()
		if err := storageService.HealthCheck(); err != nil {
			storageOK = false
			log.Warn("CronService: MinIO health check failed: %v", err)
		}
	} else {
		log.Warn("CronService: MinIO is not enabled")
	}
	checks["storage"] = storageOK

	// 检查 MQ 服务
	mqOK := mq.IsMQEnabled()
	checks["mq"] = mqOK

	// 检查 Cron 服务自身
	cronOK := IsCronEnabled()
	checks["cron"] = cronOK

	log.Debug("CronService: health check result - redis=%v, db=%v, storage=%v, mq=%v, cron=%v",
		checks["redis"], checks["database"], checks["storage"], checks["mq"], checks["cron"])

	// 对比上次状态，记录变更报警
	s.recordHealthChanges(checks)

	return nil
}

// HealthAlert 健康报警记录
type HealthAlert struct {
	Service   string `json:"service"`
	OldState  string `json:"old_state"`
	NewState  string `json:"new_state"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// recordHealthChanges 对比上次状态，检测变化并记录报警
func (s *CronService) recordHealthChanges(checks map[string]bool) {
	conn := cache.GetRedisConn()
	if conn == nil {
		log.Warn("CronService: cannot record health changes, Redis unavailable")
		return
	}
	defer conn.Close()

	serviceNames := map[string]string{
		"redis":    "Redis 缓存",
		"database": "PostgreSQL 数据库",
		"storage":  "MinIO 存储",
		"mq":       "消息队列 MQ",
		"cron":     "定时任务 Cron",
	}

	now := time.Now().Unix()
	var alerts []HealthAlert

	for key, ok := range checks {
		// 读取上次状态
		lastVal, err := redis.String(conn.Do("HGET", keyHealthState, key))
		if err != nil && err != redis.ErrNil {
			log.Warn("CronService: failed to read last health state for %s: %v", key, err)
			continue
		}

		currentState := boolToState(ok)
		lastState := lastVal
		if lastState == "" {
			lastState = "unknown"
		}

		// 状态未变化，跳过
		if currentState == lastState {
			continue
		}

		// 记录本次状态
		if _, err := conn.Do("HSET", keyHealthState, key, currentState); err != nil {
			log.Warn("CronService: failed to save health state for %s: %v", key, err)
		}

		// 构建报警消息
		displayName := serviceNames[key]
		if displayName == "" {
			displayName = key
		}

		var msg string
		if ok {
			msg = fmt.Sprintf("%s 已恢复", displayName)
		} else {
			msg = fmt.Sprintf("%s 连接异常", displayName)
		}

		alert := HealthAlert{
			Service:   key,
			OldState:  lastState,
			NewState:  currentState,
			Message:   msg,
			Timestamp: now,
		}
		alerts = append(alerts, alert)

		log.Info("CronService: health state changed | service=%s old=%s new=%s", key, lastState, currentState)
	}

	if len(alerts) == 0 {
		return
	}

	// 写入报警记录到 Redis List
	alertTTL := utils.GetHealthAlertTTLHours() * 3600
	maxAlerts := 100

	for _, alert := range alerts {
		alertJSON, err := json.Marshal(alert)
		if err != nil {
			log.Warn("CronService: failed to marshal alert: %v", err)
			continue
		}

		// LPUSH 最新报警到列表头部
		if _, err := conn.Do("LPUSH", keyHealthAlerts, string(alertJSON)); err != nil {
			log.Warn("CronService: failed to push alert: %v", err)
			continue
		}

		// 设置列表过期时间（每次覆盖）
		if _, err := conn.Do("EXPIRE", keyHealthAlerts, alertTTL); err != nil {
			log.Warn("CronService: failed to set alert TTL: %v", err)
		}

		// 裁剪列表，仅保留最新 maxAlerts 条
		if _, err := conn.Do("LTRIM", keyHealthAlerts, 0, maxAlerts-1); err != nil {
			log.Warn("CronService: failed to trim alert list: %v", err)
		}

		// 通过 WebSocket 广播报警
		common.BroadcastMessage("health_alert", map[string]interface{}{
			"service":   alert.Service,
			"message":   alert.Message,
			"old_state": alert.OldState,
			"new_state": alert.NewState,
			"timestamp": alert.Timestamp,
		})
	}
}

// boolToState 将布尔状态转为字符串
func boolToState(ok bool) string {
	if ok {
		return "up"
	}
	return "down"
}

// GetHealthAlerts 获取最近的健康报警记录
func GetHealthAlerts() ([]HealthAlert, error) {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil, errors.New("redis unavailable")
	}
	defer conn.Close()

	values, err := redis.Strings(conn.Do("LRANGE", keyHealthAlerts, 0, -1))
	if err != nil {
		if err == redis.ErrNil {
			return []HealthAlert{}, nil
		}
		return nil, err
	}

	alerts := make([]HealthAlert, 0, len(values))
	for _, v := range values {
		var alert HealthAlert
		if err := json.Unmarshal([]byte(v), &alert); err != nil {
			log.Warn("CronService: failed to unmarshal alert: %v", err)
			continue
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// IsEnabled 检查定时任务是否启用
func IsCronEnabled() bool {
	return cronService != nil && cronService.cron != nil
}

// ============================================================
// 兼容层：供外部包调用
// ============================================================

// UserDataJSON 用于兼容层
type UserDataJSON struct {
	OpenID []string `json:"openid"`
}

// syncSingleTagUsersJSON 兼容层函数
func SyncSingleTagUsersJSON(tagID int64) (int, string, error) {
	log.Warn("CronService: wechat module not fully integrated, skipping tag users sync")
	return 0, "", nil
}

// CleanupExpiredQRCodesJSON 兼容层函数（清理过期二维码 + 旧扫码日志）
func CleanupExpiredQRCodesJSON() (int64, error) {
	qrcodeSvc := qrcode.GetQRCodeService()

	// 清理过期的临时二维码
	deleted, err := qrcodeSvc.CleanupExpiredQRCodes()
	if err != nil {
		log.Error("Cron: failed to cleanup expired qrcodes: %v", err)
	}

	// 清理超过 90 天的永久二维码扫码日志
	cleaned, err2 := qrcodeSvc.CleanupExpiredScanLogs(90)
	if err2 != nil {
		log.Error("Cron: failed to cleanup expired scan logs: %v", err2)
	}

	total := deleted + cleaned
	if total > 0 {
		log.Info("Cron: qrcode cleanup completed | expired_qrcodes=%d scan_logs=%d", deleted, cleaned)
	}

	return total, errors.Join(err, err2)
}
