package consumer

import (
	"math"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/mq/metrics"
	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// 消息重试与死信队列（DLQ）策略
// ============================================================

// handleMessageNack 处理消息消费失败后的 NACK 逻辑
// 返回值 nil 表示消息已被处理（ACK/NACK），无需重连。
// 返回值 error 表示需要重连等待消息再次投递（仅限 retry publish 失败）。
func (m *Manager) handleMessageNack(delivery amqp.Delivery, routingKey string, handlerErr error) error {
	retryCount := readRetryCount(delivery.Headers)

	if retryCount >= MaxRetryCount {
		// 达到最大重试次数，转入 DLQ
		if err := m.deadLetterMessage(delivery, routingKey, retryCount, handlerErr); err != nil {
			log.Error("MQ Consumer: DLQ publish failed after max retries on %s: %v, discarding message (msgid=%s)",
				routingKey, err, delivery.MessageId)
			// DLQ 也发布失败时 NACK 且不重新入队，避免无限重连循环
			if nackErr := delivery.Nack(false, false); nackErr != nil {
				log.Error("MQ Consumer: NACK failed for discarded message on %s: %v", routingKey, nackErr)
			}
		}
		return nil // 消息已处理，不触发重连
	}
	return m.retryMessage(delivery, routingKey, retryCount, handlerErr)
}

// retryMessage 将消息发往 Retry Exchange，带 per-message TTL
func (m *Manager) retryMessage(delivery amqp.Delivery, routingKey string, retryCount int, handlerErr error) error {
	delay := calcRetryDelay(retryCount)
	nextCount := retryCount + 1
	msgID := delivery.MessageId

	headers := cloneHeaders(delivery.Headers)
	headers[types.HeaderRetryCount] = int32(nextCount)
	headers[types.HeaderOriginalRouting] = routingKey

	err := m.pub.PublishWithRaw(
		m.retryExchangeName,
		routingKey,
		amqp.Publishing{
			MessageId:    msgID,
			Headers:      headers,
			Body:         delivery.Body,
			DeliveryMode: amqp.Persistent,
			Expiration:   strconv.FormatInt(delay.Milliseconds(), 10),
			ContentType:  delivery.ContentType,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		log.Error("MQ Consumer: retry publish failed (msgid=%s rk=%s attempt=%d): %v", msgID, routingKey, nextCount, err)
		return err
	}

	delivery.Ack(false)

	metrics.RecordRetry()
	log.Info("MQ Consumer: message retry #%d (msgid=%s rk=%s delay=%v err=%v)", nextCount, msgID, routingKey, delay, handlerErr)
	return nil
}

// deadLetterMessage 将消息发往 DLQ Exchange，然后 ACK 原始消息
func (m *Manager) deadLetterMessage(delivery amqp.Delivery, routingKey string, retryCount int, handlerErr error) error {
	msgID := delivery.MessageId
	headers := cloneHeaders(delivery.Headers)
	headers[types.HeaderRetryCount] = int32(retryCount)
	headers[types.HeaderOriginalRouting] = routingKey
	headers["x-last-error"] = handlerErr.Error()
	headers["x-dead-at"] = time.Now().UTC().Format(time.RFC3339)
	headers["x-body-preview"] = truncateForLog(string(delivery.Body), 256)

	err := m.pub.PublishWithRaw(
		m.dlqExchangeName,
		routingKey,
		amqp.Publishing{
			MessageId:    msgID,
			Headers:      headers,
			Body:         delivery.Body,
			DeliveryMode: amqp.Persistent,
			ContentType:  delivery.ContentType,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		log.Error("MQ Consumer: DLQ publish failed (msgid=%s rk=%s): %v", msgID, routingKey, err)
		return err
	}

	delivery.Ack(false)

	metrics.RecordDLQ()
	log.Warn("MQ Consumer: message dead-lettered (msgid=%s rk=%s retries=%d err=%v body_preview=%s)",
		msgID, routingKey, retryCount, handlerErr, truncateForLog(string(delivery.Body), 128))
	return nil
}

// ============================================================
// 不可重试错误判定
// ============================================================

func isNonRetryable(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return containsAny(msg, "unmarshal failed", "invalid character", "json:")
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(sub) > 0 && len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// ============================================================
// 辅助函数
// ============================================================

// readRetryCount 从消息 headers 读取 x-retry-count
func readRetryCount(headers amqp.Table) int {
	if headers == nil {
		return 0
	}
	v, ok := headers[types.HeaderRetryCount]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case int32:
		return int(val)
	case int64:
		return int(val)
	case int:
		return val
	case float64:
		return int(val)
	default:
		return 0
	}
}

// calcRetryDelay 计算指数退避延迟
func calcRetryDelay(retryCount int) time.Duration {
	delayMs := RetryBaseDelayMs * int(math.Pow(2, float64(retryCount)))
	if delayMs > RetryMaxDelayMs {
		delayMs = RetryMaxDelayMs
	}
	return time.Duration(delayMs) * time.Millisecond
}

// cloneHeaders 浅拷贝 headers
func cloneHeaders(src amqp.Table) amqp.Table {
	dst := make(amqp.Table, len(src)+4)
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
