package connection

import (
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
)

// ============================================================
// RabbitMQ 连接配置
// ============================================================

// RMQConfig 存放 RabbitMQ 连接与池参数
type RMQConfig struct {
	Host           string
	Port           string
	User           string
	Password       string
	VHost          string
	Exchange       string
	MaxPubChannels int
	MaxIdle        int
	IdleTimeout    int
	AlertUsage     int

	// 消费者参数（由 app.conf rabbitmq_consumer_* 覆盖，常量值为默认值）
	ConsumerPrefetch          int // rabbitmq_consumer_prefetch
	ConsumerReconnectDelay    int // rabbitmq_consumer_reconnect_delay
	ConsumerReconnectMaxDelay int // rabbitmq_consumer_reconnect_max_delay
}

// RabbitMQ 可配置参数（惰性加载：首次连接时从 app.conf 读取）
var (
	rmqConfig     RMQConfig
	rmqConfigOnce sync.Once
)

// LoadConfig 从 app.conf 读取 RabbitMQ 配置（惰性、仅一次）。
func LoadConfig() {
	rmqConfigOnce.Do(func() {
		rmqConfig.Host = utils.GetConfig("rabbitmq_host")
		rmqConfig.Port = utils.GetConfig("rabbitmq_port")
		rmqConfig.User = utils.GetConfig("rabbitmq_user")
		rmqConfig.Password = utils.GetConfig("rabbitmq_password")
		rmqConfig.VHost = utils.GetConfig("rabbitmq_vhost")
		rmqConfig.Exchange = utils.GetConfig("rabbitmq_exchange")
		rmqConfig.MaxPubChannels = utils.GetIntConfig("rabbitmq_pool_max_channels", 20)
		rmqConfig.MaxIdle = utils.GetIntConfig("rabbitmq_pool_max_idle", 5)
		rmqConfig.IdleTimeout = utils.GetIntConfig("rabbitmq_pool_idle_timeout", 300)
		rmqConfig.AlertUsage = utils.GetIntConfig("rabbitmq_alert_conn_usage", 80)

		// 消费者参数（默认值与 constants.go 中硬编码常量保持一致）
		rmqConfig.IdleTimeout = utils.GetIntConfig("rabbitmq_pool_idle_timeout", 300)
		rmqConfig.ConsumerPrefetch = utils.GetIntConfig("rabbitmq_consumer_prefetch", 10)
		rmqConfig.ConsumerReconnectDelay = utils.GetIntConfig("rabbitmq_consumer_reconnect_delay", 1000)
		rmqConfig.ConsumerReconnectMaxDelay = utils.GetIntConfig("rabbitmq_consumer_reconnect_max_delay", 30000)

		// Exchange 名兜底常量
		if rmqConfig.Exchange == "" {
			rmqConfig.Exchange = DefaultExchangeName
		}
	})
}

// GetConfig 返回当前配置（只读）
func GetConfig() RMQConfig {
	LoadConfig()
	return rmqConfig
}

// BuildAMQPURI 构建 RabbitMQ 连接 URI（对凭证做 URL 编码，防止特殊字符破坏 URI 结构）
func BuildAMQPURI() string {
	LoadConfig()
	return fmt.Sprintf("amqp://%s:%s@%s:%s/%s",
		url.QueryEscape(rmqConfig.User),
		url.QueryEscape(rmqConfig.Password),
		rmqConfig.Host,
		rmqConfig.Port,
		url.PathEscape(rmqConfig.VHost))
}

// ============================================================
// 配置验证
// ============================================================

// ValidateConfig 验证 RabbitMQ 配置完整性。所有必填项缺失时报错。
func ValidateConfig() []string {
	var warnings []string

	if rmqConfig.Host == "" {
		warnings = append(warnings, "rabbitmq_host is required but empty (check app.conf)")
	}
	if rmqConfig.Port == "" {
		warnings = append(warnings, "rabbitmq_port is required but empty (check app.conf)")
	}
	if rmqConfig.User == "" {
		warnings = append(warnings, "rabbitmq_user is required but empty (check app.conf)")
	}
	if rmqConfig.Exchange == "" {
		warnings = append(warnings, "rabbitmq_exchange is required but empty (check app.conf)")
	}
	if rmqConfig.MaxPubChannels <= 0 {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_pool_max_channels (%d) must be > 0", rmqConfig.MaxPubChannels))
	}
	if rmqConfig.MaxIdle > rmqConfig.MaxPubChannels {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_pool_max_idle (%d) > rabbitmq_pool_max_channels (%d)",
			rmqConfig.MaxIdle, rmqConfig.MaxPubChannels))
	}
	if rmqConfig.AlertUsage < 50 || rmqConfig.AlertUsage > 100 {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_alert_conn_usage (%d%%), recommend 50-100", rmqConfig.AlertUsage))
	}
	if rmqConfig.ConsumerPrefetch <= 0 {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_consumer_prefetch (%d) must be > 0", rmqConfig.ConsumerPrefetch))
	}
	if rmqConfig.ConsumerReconnectDelay <= 0 {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_consumer_reconnect_delay (%d) must be > 0", rmqConfig.ConsumerReconnectDelay))
	}
	if rmqConfig.ConsumerReconnectMaxDelay < rmqConfig.ConsumerReconnectDelay {
		warnings = append(warnings, fmt.Sprintf("rabbitmq_consumer_reconnect_max_delay (%d) < consumer_reconnect_delay (%d)",
			rmqConfig.ConsumerReconnectMaxDelay, rmqConfig.ConsumerReconnectDelay))
	}

	return warnings
}

// configHealthSnapshot 缓存最后一次配置验证结果
var configHealthSnapshot struct {
	mu       sync.RWMutex
	Warnings []string
	Checked  bool
}

// UpdateConfigHealth 更新配置健康快照
func UpdateConfigHealth(warnings []string) {
	configHealthSnapshot.mu.Lock()
	defer configHealthSnapshot.mu.Unlock()
	configHealthSnapshot.Warnings = warnings
	configHealthSnapshot.Checked = true
}

// GetConfigHealth 获取配置健康快照
func GetConfigHealth() map[string]interface{} {
	configHealthSnapshot.mu.RLock()
	defer configHealthSnapshot.mu.RUnlock()

	result := map[string]interface{}{
		"warning_count": len(configHealthSnapshot.Warnings),
		"checked":       configHealthSnapshot.Checked,
		"healthy":       len(configHealthSnapshot.Warnings) == 0,
	}
	if len(configHealthSnapshot.Warnings) > 0 {
		result["warnings"] = configHealthSnapshot.Warnings
	}
	return result
}

// ============================================================
// 连接管理器
// ============================================================

// Manager 管理 RabbitMQ 连接的完整生命周期（含自动重连 + Exchange 声明）。
// 重连成功时触发 OnReconnect 回调，供上层（publisher/consumer）重建资源。
type Manager struct {
	conn         *amqp.Connection
	connNotifyCh chan *amqp.Error

	amqpURI           string
	exchangeName      string
	retryExchangeName string
	dlqExchangeName   string

	// 重连成功回调：参数为新的 *amqp.Connection
	OnReconnect func(newConn *amqp.Connection)

	// 生命周期
	ctx    interface{ Done() <-chan struct{} } // context.Context interface (avoid import cycle)
	doneCh chan struct{}
}

// NewManager 创建连接管理器
func NewManager(ctx interface{ Done() <-chan struct{} }) *Manager {
	LoadConfig()
	amqpURI := BuildAMQPURI()

	return &Manager{
		amqpURI:           amqpURI,
		exchangeName:      rmqConfig.Exchange,
		retryExchangeName: rmqConfig.Exchange + RetryExchangeSuffix,
		dlqExchangeName:   rmqConfig.Exchange + DLQExchangeSuffix,
		ctx:               ctx,
		doneCh:            make(chan struct{}),
	}
}

// Connect 连接 RabbitMQ 并声明所有 Exchange
func (m *Manager) Connect() error {
	conn, err := amqp.DialConfig(m.amqpURI, amqp.Config{
		Heartbeat: 30 * time.Second,
		Locale:    "en_US",
	})
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}

	// 先在一个临时 channel 上声明 exchange，成功后再更新管理器状态
	if err := m.declareAllExchangesOnConn(conn); err != nil {
		conn.Close()
		return fmt.Errorf("declare exchanges: %w", err)
	}

	m.conn = conn
	m.connNotifyCh = conn.NotifyClose(make(chan *amqp.Error, 1))

	log.Info("MQ Connection: connected to %s (exchange=%s)", m.amqpURI, m.exchangeName)
	return nil
}

// IsConnected 检查连接是否可用
func (m *Manager) IsConnected() bool {
	return m.conn != nil && !m.conn.IsClosed()
}

// GetConnection 获取当前连接（可能为 nil）
func (m *Manager) GetConnection() *amqp.Connection {
	return m.conn
}

// CloseNotify 获取连接关闭通知 channel
func (m *Manager) CloseNotify() chan *amqp.Error {
	return m.connNotifyCh
}

// ExchangeName 主 Exchange 名称
func (m *Manager) ExchangeName() string { return m.exchangeName }

// RetryExchangeName 重试 Exchange 名称
func (m *Manager) RetryExchangeName() string { return m.retryExchangeName }

// DLQExchangeName 死信 Exchange 名称
func (m *Manager) DLQExchangeName() string { return m.dlqExchangeName }

// AMQPURI 连接 URI
func (m *Manager) AMQPURI() string { return m.amqpURI }

// Close 关闭连接
func (m *Manager) Close() {
	close(m.doneCh)
	if m.conn != nil && !m.conn.IsClosed() {
		m.conn.Close()
	}
	log.Info("MQ Connection: closed")
}

// ============================================================
// Exchange 声明
// ============================================================

func (m *Manager) declareAllExchangesOnConn(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("create channel failed: %w", err)
	}
	defer ch.Close()

	// 主 Exchange
	if err := ch.ExchangeDeclare(m.exchangeName, ExchangeTypeTopic, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare main exchange %s: %w", m.exchangeName, err)
	}

	// 重试 Exchange（DLX 中间站）
	if err := ch.ExchangeDeclare(m.retryExchangeName, ExchangeTypeTopic, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare retry exchange %s: %w", m.retryExchangeName, err)
	}

	// 死信 Exchange
	if err := ch.ExchangeDeclare(m.dlqExchangeName, ExchangeTypeTopic, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare DLQ exchange %s: %w", m.dlqExchangeName, err)
	}

	log.Info("MQ Connection: declared exchanges: %s / %s / %s", m.exchangeName, m.retryExchangeName, m.dlqExchangeName)
	return nil
}

func (m *Manager) declareAllExchanges() error {
	return m.declareAllExchangesOnConn(m.conn)
}

// ============================================================
// 重连逻辑
// ============================================================

// MonitorConnection 启动连接监控（goroutine），断连后自动重连。
// 应在独立 goroutine 中调用。ctx.Done() 时退出。
func (m *Manager) MonitorConnection(ctx interface{ Done() <-chan struct{} }, reconnecting *atomic.Bool) {
	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-m.connNotifyCh:
			if !ok {
				return
			}
			if !reconnecting.CompareAndSwap(false, true) {
				log.Debug("MQ Connection: reconnect already in progress, skipping")
				continue
			}
			log.Warn("MQ Connection: connection closed: %v, attempting reconnect...", err)
			m.reconnect(ctx)
			reconnecting.Store(false)
		}
	}
}

func (m *Manager) reconnect(ctx interface{ Done() <-chan struct{} }) {
	cfg := GetConfig()
	backoff := time.Duration(cfg.ConsumerReconnectDelay) * time.Millisecond
	maxBackoff := time.Duration(cfg.ConsumerReconnectMaxDelay) * time.Millisecond

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		conn, err := amqp.DialConfig(m.amqpURI, amqp.Config{
			Heartbeat: 30 * time.Second,
			Locale:    "en_US",
		})
		if err != nil {
			log.Warn("MQ Connection: reconnect failed: %v, retrying in %v", err, backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// 先在临时 channel 上声明 Exchange，成功后再更新管理器状态
		// （与 Connect() 保持一致，避免 exchange 声明失败时 m.connNotifyCh 被污染
		//   导致 MonitorConnection goroutine 读到已关闭的 channel 而永久退出）
		if err := m.declareAllExchangesOnConn(conn); err != nil {
			log.Warn("MQ Connection: re-declare exchanges failed: %v", err)
			conn.Close()
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// Exchange 声明成功 → 更新连接引用（原子替换）
		oldConn := m.conn
		m.conn = conn
		m.connNotifyCh = conn.NotifyClose(make(chan *amqp.Error, 1))

		// 关闭旧连接
		if oldConn != nil && !oldConn.IsClosed() {
			oldConn.Close()
		}

		log.Info("MQ Connection: reconnected successfully")

		// 触发重连回调（上层重建资源）
		if m.OnReconnect != nil {
			m.OnReconnect(conn)
		}

		return
	}
}
