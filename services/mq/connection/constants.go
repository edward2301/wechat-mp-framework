package connection

// ============================================================
// RabbitMQ Exchange 常量
// ============================================================

const (
	// DefaultExchangeName Exchange 默认名称
	DefaultExchangeName = "wechat.mp"
	// ExchangeTypeTopic Exchange 类型: topic
	ExchangeTypeTopic = "topic"
)

// Exchange 后缀（拼接在主 Exchange 名后）
const (
	RetryExchangeSuffix = ".retry" // 重试 Exchange
	DLQExchangeSuffix   = ".dlq"   // 死信 Exchange
)

// ============================================================
// 消费者/重连策略常量
// ============================================================

const (
	// ConsumerReconnectDelay 消费者重连基础延迟（毫秒）
	ConsumerReconnectDelay = 1000
	// ConsumerReconnectMaxDelay 消费者重连最大延迟（毫秒）
	ConsumerReconnectMaxDelay = 30000
	// ReconnectJitterMs 退避抖动范围（毫秒）
	ReconnectJitterMs = 500
)
