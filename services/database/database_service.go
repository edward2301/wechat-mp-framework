package database

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/lib/pq"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
)

// DatabaseService 数据库服务
type DatabaseService struct {
	ormer orm.Ormer
}

var (
	dbService     *DatabaseService
	dbServiceOnce sync.Once
	dbEnabled     bool
)

// InitDatabase 初始化数据库
// PostgreSQL 是必需服务，初始化失败将导致程序无法启动
func InitDatabase() error {
	dbServiceOnce.Do(func() {
		host := utils.GetPostgresHost()
		port := utils.GetPostgresPort()
		user := utils.GetPostgresUser()
		password := utils.GetConfig("postgres_password")
		dbname := utils.GetPostgresDBName()

		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable timezone=UTC",
			host, port, user, password, dbname)

		// 注册驱动
		orm.RegisterDriver("postgres", orm.DRPostgres)

		// 注册数据源
		if err := orm.RegisterDataBase("default", "postgres", dsn); err != nil {
			log.Error("Failed to register database: %v", err)
			panic(fmt.Sprintf("PostgreSQL is required but failed to connect: %v. Program cannot start.", err))
		}

		// 设置最大连接数
		maxIdle := utils.GetIntConfig("postgres_maxidle", 10)
		maxOpen := utils.GetIntConfig("postgres_maxopen", 100)
		orm.SetMaxIdleConns("default", maxIdle)
		orm.SetMaxOpenConns("default", maxOpen)

		// 注册模型
		RegisterModels()

		dbEnabled = true
		log.Info("Database initialized successfully")
	})

	return nil
}

// RegisterModels 注册所有模型
func RegisterModels() {
	orm.RegisterModel(
		// 用户模型
		new(models.User),
		// 权限模型
		new(models.Role),
		new(models.Permission),
		new(models.RolePermission),
		new(models.UserRole),
		new(models.RoutePermission),
		// 微信用户模型（PostgreSQL + ORM 存储，替代原 Redis 实现）
		new(models.WechatUserInfo),
		new(models.WechatUserTag),
		new(models.WechatUserTagRelation),
		new(models.WechatUserStatDaily),
		// 微信消息模型
		new(models.WechatMessage),
		new(models.WechatReplyMessage),
		// 微信模板消息模型
		new(models.WechatTemplateMessage),
		// 对话会话模型（双写策略：Redis 热数据 + PostgreSQL 持久化）
		new(models.ConversationSession),
		new(models.ConversationMessage),
		new(models.ConversationException),
		// 用户位置模型（双写策略：Redis 最新位置 + PostgreSQL 持久化历史）
		new(models.UserLocation),
		// 群发消息模型
		new(models.MassSendRecord),
		// 卡券模型
		new(models.WechatCard),
		// 支付订单模型
		new(models.WechatPayOrder),
		// 企业付款记录模型
		new(models.WechatPayTransfer),
		// 分账记录模型
		new(models.WechatPayProfitSharing),
		// 带参数二维码模型（永久二维码存 PostgreSQL，临时二维码仅 Redis）
		new(models.QRCode),
		// 二维码扫码日志（永久二维码扫码日志存 PostgreSQL）
		new(models.QRCodeScanLog),
		// 微信自定义菜单模型（双写策略：Redis 热数据 + PostgreSQL 持久化）
		new(models.WechatMenu),
		// 微信关键词回复模型（DB 持久化 + Redis 缓存）
		new(models.KeywordReply),
		// 微信素材模型（双写策略：DB 持久化 + Redis 缓存）
		new(models.Material),
	)
}

// GetORM 获取 ORM 实例
// 注意：spark:db 在此处计数，统计的是 GetORM() 调用次数（ORM 会话/入口），而非实际 SQL 查询数。
// 由于 beego ORM 不支持查询级钩子，这是一个近似指标，但每个 GetORM() 调用通常对应 ≥1 次 SQL 操作。
func GetORM() orm.Ormer {
	if !dbEnabled {
		return nil
	}
	cache.RecordSparkline("spark:db")
	return orm.NewOrm()
}

// IsDatabaseEnabled 检查数据库是否启用
func IsDatabaseEnabled() bool {
	return dbEnabled
}

// WithTransaction 在事务中执行 fn，自动处理 Begin/Commit/Rollback
// 若 fn 返回 error，事务自动回滚；否则提交。
// txOrm 在事务内共享，所有 DB 操作应使用此 txOrm 而非 GetORM()。
// 注意：TxOrmer 不可调用 Begin()（已处于事务中），但支持所有其他 Ormer 方法。
func WithTransaction(fn func(txOrm orm.TxOrmer) error) error {
	if !dbEnabled {
		return fmt.Errorf("database not available")
	}

	o := orm.NewOrm()
	txOrm, err := o.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}

	if err := fn(txOrm); err != nil {
		if rbErr := txOrm.Rollback(); rbErr != nil {
			log.Error("[DB] Transaction rollback failed: %v (original error: %v)", rbErr, err)
		}
		return err
	}

	if err := txOrm.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}
	return nil
}

// GetDatabaseConfig 获取数据库配置
func GetDatabaseConfig() map[string]string {
	return map[string]string{
		"host":     utils.GetConfig("postgres_host"),
		"port":     strconv.Itoa(utils.GetIntConfig("postgres_port", 5432)),
		"user":     utils.GetConfig("postgres_user"),
		"database": utils.GetConfig("postgres_dbname"),
	}
}
