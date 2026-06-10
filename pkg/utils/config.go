// Package utils 提供配置和通用工具函数
package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/beego/beego/v2/server/web"
)

// 配置缓存
var (
	configCache map[string]string
	configOnce  sync.Once
)

// init 加载配置
func init() {
	LoadConfig()
}

// LoadConfig 加载配置到缓存
func LoadConfig() {
	configOnce.Do(func() {
		configCache = make(map[string]string)

		// 从 Beego 配置获取
		keys := []string{
			// 日志配置
			"log_enabled",
			"log_path",
			"log_filename",
			"log_level",
			"log_maxsize",
			"log_maxbackups",
			"log_maxage",
			"log_console",
			"log_json",
			"log_separate_error",
			"log_daily_rotation",
			// 微信配置
			"wechat_appid",
			"wechat_secret",
			"wechat_token",
			"wechat_encodingaeskey",
			"wechat_account_type",
			// Redis 配置（Cache 缓存模块）
			"redis_host",
			"redis_port",
			"redis_password",
			"redis_db",
			"redis_enabled",
			"redis_maxidle",
			"redis_maxactive",
			"redis_idletimeout",
			"redis_alert_conn_usage",
			// RabbitMQ 消息队列配置
			"rabbitmq_host",
			"rabbitmq_port",
			"rabbitmq_user",
			"rabbitmq_password",
			"rabbitmq_vhost",
			"rabbitmq_exchange",
			"rabbitmq_pool_max_channels",
			"rabbitmq_pool_max_idle",
			"rabbitmq_pool_idle_timeout",
			"rabbitmq_alert_conn_usage",
			"rabbitmq_consumer_prefetch",
			"rabbitmq_consumer_reconnect_delay",
			"rabbitmq_consumer_reconnect_max_delay",
			// PostgreSQL 配置
			"postgres_host",
			"postgres_port",
			"postgres_user",
			"postgres_password",
			"postgres_dbname",
			"postgres_sslmode",
			"postgres_enabled",
			"postgres_maxidleconns",
			"postgres_maxopenconns",
			// MinIO 配置
			"minio_enabled",
			"minio_endpoint",
			"minio_access_key",
			"minio_secret_key",
			"minio_bucket_media",
			"minio_bucket_attachments",
			"minio_bucket_images",
			"minio_use_ssl",
			// 定时任务配置
			"cron_enabled",
			// 健康检查与报警配置
			"health_alert_ttl_hours",
			"health_poll_interval_sec",
		}

		for _, key := range keys {
			if val := web.AppConfig.DefaultString(key, ""); val != "" {
				configCache[key] = val
			} else if val := os.Getenv(strings.ToUpper(key)); val != "" {
				configCache[key] = val
			}
		}
	})
}

// GetConfig 获取配置值
func GetConfig(key string) string {
	if val, ok := configCache[key]; ok {
		return val
	}
	return ""
}

// GetConfigInt 获取整数配置
func GetConfigInt(key string) int {
	val := GetConfig(key)
	if val == "" {
		return 0
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return 0
	}
	return i
}

// GetIntConfig 获取整型配置（带默认值）
func GetIntConfig(key string, defaultVal int) int {
	val := GetConfig(key)
	if val == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return i
}

// GetConfigBool 获取布尔配置
func GetConfigBool(key string) bool {
	val := GetConfig(key)
	if val == "" {
		return false
	}
	return strings.ToLower(val) == "true" || val == "1"
}

// GetConfigOrDefault 获取配置值，如果不存在则返回默认值
func GetConfigOrDefault(key, defaultVal string) string {
	val := GetConfig(key)
	if val == "" {
		return defaultVal
	}
	return val
}

// ============================================================
// 日志配置获取
// ============================================================

// IsLogEnabled 检查日志文件输出是否启用
func IsLogEnabled() bool {
	return GetConfigBool("log_enabled")
}

// GetLogPath 获取日志文件路径
func GetLogPath() string {
	return GetConfigOrDefault("log_path", "./logs")
}

// GetLogFilename 获取日志文件名
func GetLogFilename() string {
	return GetConfigOrDefault("log_filename", "app")
}

// GetLogLevel 获取日志级别字符串
func GetLogLevel() string {
	return GetConfigOrDefault("log_level", "info")
}

// GetLogMaxSize 获取单文件最大大小(MB)
func GetLogMaxSize() int {
	return GetIntConfig("log_maxsize", 100)
}

// GetLogMaxBackups 获取保留的日志文件数量
func GetLogMaxBackups() int {
	return GetIntConfig("log_maxbackups", 30)
}

// GetLogMaxAge 获取日志文件保留天数
func GetLogMaxAge() int {
	return GetIntConfig("log_maxage", 7)
}

// IsLogConsoleEnabled 检查控制台输出是否启用
func IsLogConsoleEnabled() bool {
	return GetConfigBool("log_console")
}

// IsLogJSONEnabled 检查是否使用 JSON 格式输出
func IsLogJSONEnabled() bool {
	return GetConfigBool("log_json")
}

// IsLogSeparateErrorEnabled 检查是否分离错误日志到独立文件
func IsLogSeparateErrorEnabled() bool {
	return GetConfigBool("log_separate_error")
}

// IsLogDailyRotationEnabled 检查是否启用按日分割日志
func IsLogDailyRotationEnabled() bool {
	return GetConfigBool("log_daily_rotation")
}

// GetWechatAccountType 获取微信账号类型
func GetWechatAccountType() string {
	return GetConfigOrDefault("wechat_account_type", "service")
}

// GetRedisHost 获取 Redis 主机
func GetRedisHost() string {
	return GetConfigOrDefault("redis_host", "127.0.0.1")
}

// GetRedisPort 获取 Redis 端口
func GetRedisPort() int {
	return GetIntConfig("redis_port", 6379)
}

// GetRedisDB 获取 Redis 数据库编号
func GetRedisDB() int {
	return GetIntConfig("redis_db", 0)
}

// GetRedisMaxIdle 获取 Redis 最大空闲连接数
func GetRedisMaxIdle() int {
	return GetIntConfig("redis_maxidle", 20)
}

// GetRedisMaxActive 获取 Redis 最大活跃连接数
func GetRedisMaxActive() int {
	return GetIntConfig("redis_maxactive", 50)
}

// GetRedisIdleTimeout 获取 Redis 空闲超时（秒）
func GetRedisIdleTimeout() int {
	return GetIntConfig("redis_idletimeout", 240)
}

// GetRedisAlertConnUsage 获取 Redis 连接使用率告警阈值（百分比）
func GetRedisAlertConnUsage() int {
	return GetIntConfig("redis_alert_conn_usage", 80)
}

// GetPostgresHost 获取 PostgreSQL 主机
func GetPostgresHost() string {
	return GetConfigOrDefault("postgres_host", "127.0.0.1")
}

// GetPostgresPort 获取 PostgreSQL 端口
func GetPostgresPort() int {
	return GetIntConfig("postgres_port", 5432)
}

// GetPostgresUser 获取 PostgreSQL 用户
func GetPostgresUser() string {
	return GetConfigOrDefault("postgres_user", "postgres")
}

// GetPostgresDBName 获取 PostgreSQL 数据库名
func GetPostgresDBName() string {
	return GetConfigOrDefault("postgres_dbname", "wechat_db")
}

// GetPostgresSSLMode 获取 PostgreSQL SSL 模式
func GetPostgresSSLMode() string {
	return GetConfigOrDefault("postgres_sslmode", "disable")
}

// GetPostgresMaxIdleConns 获取 PostgreSQL 最大空闲连接数
func GetPostgresMaxIdleConns() int {
	return GetIntConfig("postgres_maxidleconns", 10)
}

// GetPostgresMaxOpenConns 获取 PostgreSQL 最大打开连接数
func GetPostgresMaxOpenConns() int {
	return GetIntConfig("postgres_maxopenconns", 50)
}

// GetMinIOBucketMedia 获取媒体存储桶名称
func GetMinIOBucketMedia() string {
	return GetConfigOrDefault("minio_bucket_media", "wechat-media")
}

// IsMinIOUseSSL 检查 MinIO 是否使用 SSL
func IsMinIOUseSSL() bool {
	return GetConfigBool("minio_use_ssl")
}

// SHA1Hash SHA1 哈希
func SHA1Hash(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateSignature 生成微信签名
func GenerateSignature(token, timestamp, nonce string, encrypt ...string) string {
	arr := []string{token, timestamp, nonce}
	arr = append(arr, encrypt...)
	sort.Strings(arr)
	h := sha1.New()
	h.Write([]byte(strings.Join(arr, "")))
	return hex.EncodeToString(h.Sum(nil))
}

// ============================================================
// 健康检查与报警配置获取
// ============================================================

// IsCronEnabled 检查定时任务是否启用（默认启用）
func IsCronEnabled() bool {
	val := GetConfig("cron_enabled")
	if val == "" {
		return true // 默认启用
	}
	return strings.ToLower(val) == "true" || val == "1"
}

// GetHealthAlertTTLHours 获取健康报警记录过期时间（小时），默认 72（3天）
func GetHealthAlertTTLHours() int {
	return GetIntConfig("health_alert_ttl_hours", 72)
}

// GetHealthPollIntervalSec 获取健康状态轮询间隔（秒），默认 10
func GetHealthPollIntervalSec() int {
	return GetIntConfig("health_poll_interval_sec", 10)
}
