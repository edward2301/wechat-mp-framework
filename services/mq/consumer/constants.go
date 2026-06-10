package consumer

import "time"

// ============================================================
// 消费者常量
// ============================================================

const (
	// ConsumerPrefetchCount 消费者 Prefetch Count（并发处理消息数）
	ConsumerPrefetchCount = 10
	// MaxConsecutiveFailures 最大连续失败次数（消费者连接层面）
	MaxConsecutiveFailures = 10
	// MaxRetryCount 最大重试次数（超过后进入 DLQ）
	MaxRetryCount = 5
	// RetryBaseDelayMs 重试基础延迟（毫秒）
	RetryBaseDelayMs = 1000
	// RetryMaxDelayMs 重试最大延迟（毫秒）
	RetryMaxDelayMs = 60000
	// HandlerTimeoutSec 处理器超时（秒）
	HandlerTimeoutSec = 30
	// CloseConsumerTimeoutSec 关闭消费者超时（秒）
	CloseConsumerTimeoutSec = 10
)

// CloseConsumerTimeout 关闭消费者超时
var CloseConsumerTimeout = CloseConsumerTimeoutSec * time.Second
