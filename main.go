package main

import (
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"wechat-beego-framework/api/system"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/internal/wechat/keyword"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	_ "wechat-beego-framework/routers"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/cron"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
	"wechat-beego-framework/services/storage"

	"github.com/beego/beego/v2/server/web"
)

func main() {
	// 全局时区设为 UTC，确保所有 time.Now() 与 PostgreSQL TIMESTAMP 列一致
	time.Local = time.UTC

	// 记录应用启动时间（供系统监控使用）
	system.SetAppStartTime(time.Now())

	// 初始化配置
	InitConfig()

	// 初始化账号类型
	initAccountType()

	// 初始化 Redis（必需服务）
	cache.InitRedis()
	log.Info("Redis initialized")

	// 初始化数据库（必需服务）
	database.InitDatabase()
	log.Info("Database initialized")

	// 初始化消息队列服务（RabbitMQ）
	mq.GetMQService()
	if mq.IsMQEnabled() {
		log.Info("MQ Service initialized (RabbitMQ)")
	}

	// 初始化对象存储服务（必需服务）
	storage.GetStorageService()
	log.Info("Storage Service initialized (MinIO)")

	// 初始化定时任务服务（Cron）—— 受 cron_enabled 配置控制
	if utils.IsCronEnabled() {
		cronSvc := cron.GetCronService()
		cronSvc.Start()
		log.Info("Cron Service started")
	} else {
		log.Info("Cron Service disabled by config (cron_enabled=false)")
	}

	// 初始化微信配置
	wechat.InitFromConfig()

	// 初始化默认关键词回复（写入 Redis）
	if err := keyword.GetKeywordService().InitDefaultKeywords(); err != nil {
		log.Warn("Failed to init default keywords: %v", err)
	}

	log.Info("Application starting...")

	// 优雅关闭
	go gracefulShutdown()

	// 启动服务器
	web.Run()
}

func InitConfig() {
	// 初始化日志（从配置文件加载）
	log.Init(log.LoadConfigFromUtils())
}

// initAccountType 初始化微信账号类型
func initAccountType() {
	accountTypeStr := utils.GetWechatAccountType()
	accountTypeStr = strings.ToLower(accountTypeStr)

	var accountType wechat.AccountType
	switch accountTypeStr {
	case "subscription":
		accountType = wechat.AccountTypeSubscription
		log.Info("WeChat account type: subscription (订阅号)")
	default:
		accountType = wechat.AccountTypeService
		log.Info("WeChat account type: service (服务号)")
	}

	wechat.GetAccountTypeManager().InitAccountType(accountType)
}

func gracefulShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down...")

	// 停止定时任务服务
	if utils.IsCronEnabled() && cron.IsCronEnabled() {
		cronSvc := cron.GetCronService()
		cronSvc.Stop()
	}

	// 关闭消息队列服务
	if mq.IsMQEnabled() {
		mqSvc := mq.GetMQService()
		mqSvc.Close()
	}

	// 停止存储服务健康检查
	if storage.IsStorageEnabled() {
		storage.GetStorageService().StopHealthCheck()
	}

	// 关闭 Redis 连接
	cache.CloseRedis()

	log.Info("Shutdown complete")
	os.Exit(0)
}
