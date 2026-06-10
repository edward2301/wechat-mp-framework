package consumer

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/mq/connection"
	"wechat-beego-framework/services/mq/publisher"
	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// 消费者管理器
// ============================================================

// Manager 管理消费者的完整生命周期（Handler 注册、Queue 拓扑、消息分发、重连）。
type Manager struct {
	// 依赖
	pub               *publisher.Publisher
	exchangeName      string
	retryExchangeName string
	dlqExchangeName   string

	// 连接获取器（由上层在重连后更新，消费者通过它获取最新连接）
	connMu sync.RWMutex
	conn   *amqp.Connection

	// Handler 注册
	handlers map[string]types.MQMessageHandler
	mu       sync.RWMutex

	// Channel 健康监控
	channelHealth map[string]*types.ChannelHealth
	healthMu      sync.RWMutex

	// 生命周期
	ctx        interface{ Done() <-chan struct{} }
	doneCh     chan struct{}
	stopped    bool
	stoppedMu  sync.Mutex
	started    atomic.Bool
	consumerWg sync.WaitGroup
}

// NewManager 创建消费者管理器
func NewManager(ctx interface{ Done() <-chan struct{} },
	pub *publisher.Publisher,
	exchangeName, retryExchangeName, dlqExchangeName string) *Manager {

	return &Manager{
		pub:               pub,
		exchangeName:      exchangeName,
		retryExchangeName: retryExchangeName,
		dlqExchangeName:   dlqExchangeName,
		handlers:          make(map[string]types.MQMessageHandler),
		channelHealth:     make(map[string]*types.ChannelHealth),
		ctx:               ctx,
		doneCh:            make(chan struct{}),
	}
}

// SetConnection 更新消费者使用的最新连接（由上层在初始连接/重连后调用）
func (m *Manager) SetConnection(conn *amqp.Connection) {
	m.connMu.Lock()
	defer m.connMu.Unlock()
	m.conn = conn
}

// getConnection 获取当前连接（线程安全）
func (m *Manager) getConnection() *amqp.Connection {
	m.connMu.RLock()
	defer m.connMu.RUnlock()
	return m.conn
}

// RegisterHandler 注册消息处理器
func (m *Manager) RegisterHandler(channel string, handler types.MQMessageHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[channel] = handler
	log.Debug("MQ Consumer: registered handler for %s", channel)
}

// RegisterDefaultHandlers 注册所有默认消息处理器
func (m *Manager) RegisterDefaultHandlers() {
	m.RegisterHandler(publisher.ChannelText, m.handleTextMessage)
	m.RegisterHandler(publisher.ChannelImage, m.handleMediaMessage)
	m.RegisterHandler(publisher.ChannelVoice, m.handleMediaMessage)
	m.RegisterHandler(publisher.ChannelVideo, m.handleMediaMessage)
	m.RegisterHandler(publisher.ChannelEventSub, m.handleSubscribeEvent)
	m.RegisterHandler(publisher.ChannelEventUnsub, m.handleUnsubscribeEvent)
	m.RegisterHandler(publisher.ChannelEventClick, m.handleClickEvent)
	m.RegisterHandler(publisher.ChannelPayNotify, m.handlePayNotify)
	m.RegisterHandler(publisher.ChannelTemplateMsg, m.handleTemplateMsg)
	m.RegisterHandler(publisher.ChannelCSMsg, m.handleCSMsg)
}

// ============================================================
// 消费者启动
// ============================================================

// allRoutingKeys 所有需要消费的 routing key
var allRoutingKeys = []string{
	publisher.ChannelText, publisher.ChannelImage, publisher.ChannelVoice, publisher.ChannelVideo,
	publisher.ChannelEventSub, publisher.ChannelEventUnsub, publisher.ChannelEventClick,
	publisher.ChannelPayNotify, publisher.ChannelTemplateMsg, publisher.ChannelCSMsg,
}

// Start 启动所有消费者 goroutine（幂等，仅首次有效）
func (m *Manager) Start(conn *amqp.Connection) {
	// 幂等保护：避免重复调用创建重复消费者
	if !m.started.CompareAndSwap(false, true) {
		log.Warn("MQ Consumer: Start() already called, skipping")
		return
	}
	// 设置初始连接引用
	m.SetConnection(conn)

	// 初始化各 routing key 的健康监控
	m.healthMu.Lock()
	for _, rk := range allRoutingKeys {
		m.channelHealth[rk] = &types.ChannelHealth{
			Channel: rk,
			State:   types.StateDisconnected,
		}
	}
	m.healthMu.Unlock()

	for _, routingKey := range allRoutingKeys {
		m.consumerWg.Add(1)
		go m.consumeRoutingKey(routingKey)
	}

	log.Info("MQ Consumer: started %d consumers (RabbitMQ topic exchange=%s)", len(allRoutingKeys), m.exchangeName)
}

// Wait 等待所有消费者退出（关闭时调用）
func (m *Manager) Wait() {
	done := make(chan struct{})
	go func() { m.consumerWg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(CloseConsumerTimeout):
	}
}

// Stop 停止所有消费者（幂等，可安全重复调用）
func (m *Manager) Stop() {
	m.stoppedMu.Lock()
	if m.stopped {
		m.stoppedMu.Unlock()
		return
	}
	m.stopped = true
	m.stoppedMu.Unlock()
	close(m.doneCh)
}

// ============================================================
// 单个 Routing Key 消费循环
// ============================================================

func (m *Manager) consumeRoutingKey(routingKey string) {
	defer m.consumerWg.Done()
	defer func() {
		if r := recover(); r != nil {
			log.Error("MQ Consumer: fatal panic in consumer for %s: %v", routingKey, r)
		}
	}()

	cfg := connection.GetConfig()
	backoff := time.Duration(cfg.ConsumerReconnectDelay) * time.Millisecond
	maxBackoff := time.Duration(cfg.ConsumerReconnectMaxDelay) * time.Millisecond
	health := m.getChannelHealth(routingKey)

	for {
		select {
		case <-m.doneCh:
			health.UpdateState(types.StateDisconnected)
			log.Info("MQ Consumer: stopping consumer for %s", routingKey)
			return
		default:
		}

		health.UpdateState(types.StateConnecting)

		// 每次重连迭代获取最新的连接引用（支持连接重连后自动恢复）
		conn := m.getConnection()

		// 检查连接是否可用
		if conn == nil || conn.IsClosed() {
			health.RecordFailure()
			cf := health.GetConsecutiveFailures()
			if cf >= MaxConsecutiveFailures {
				log.Error("MQ Consumer: connection unavailable for %s (attempt %d)", routingKey, cf)
			}
			sleepWithJitter(backoff, connection.ReconnectJitterMs)
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		// 创建消费者 Channel
		ch, err := conn.Channel()
		if err != nil {
			health.RecordFailure()
			log.Warn("MQ Consumer: create consumer channel failed for %s: %v", routingKey, err)
			sleepWithJitter(backoff, connection.ReconnectJitterMs)
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		// 设置 QoS（Prefetch）
		if err := ch.Qos(cfg.ConsumerPrefetch, 0, false); err != nil {
			log.Warn("MQ Consumer: set QoS failed for %s: %v", routingKey, err)
			ch.Close()
			sleepWithJitter(backoff, connection.ReconnectJitterMs)
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		// 声明全套 Queue 拓扑
		mainQueueName, retryQueueName, dlqQueueName, err := m.declareConsumerTopology(ch, routingKey)
		if err != nil {
			log.Warn("MQ Consumer: declare topology failed for %s: %v", routingKey, err)
			ch.Close()
			sleepWithJitter(backoff, connection.ReconnectJitterMs)
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		// 开始消费
		deliveries, err := ch.Consume(
			mainQueueName,
			"",
			false, // manual ack
			false, // non-exclusive
			false, // no-local
			false, // no-wait
			nil,
		)
		if err != nil {
			log.Warn("MQ Consumer: start consume failed for %s: %v", routingKey, err)
			ch.Close()
			sleepWithJitter(backoff, connection.ReconnectJitterMs)
			backoff = minDuration(backoff*2, maxBackoff)
			continue
		}

		// 消费成功，重置退避
		backoff = time.Duration(cfg.ConsumerReconnectDelay) * time.Millisecond
		health.UpdateState(types.StateConnected)
		health.ResetFailures()

		totalReconnects := health.GetTotalReconnects()
		if totalReconnects <= 1 {
			log.Info("MQ Consumer: consuming %s (main=%s retry=%s dlq=%s)", routingKey, mainQueueName, retryQueueName, dlqQueueName)
		} else {
			log.Debug("MQ Consumer: re-consuming %s (reconnect #%d)", routingKey, totalReconnects-1)
		}

		// 接收消息循环
		reason := m.receiveMessages(conn, deliveries, routingKey, health, ch)

		health.RecordDisconnect(reason, nil)

		switch reason {
		case types.DisconnectContextCanceled:
			log.Info("MQ Consumer: context canceled for %s", routingKey)
			ch.Close()
			return
		case types.DisconnectNetworkError:
			log.Debug("MQ Consumer: consumer channel closed for %s, reconnecting...", routingKey)
		default:
			log.Debug("MQ Consumer: consumer disconnected for %s (%s), reconnecting...", routingKey, reason)
		}

		ch.Close()
	}
}

// ============================================================
// Queue 拓扑声明
// ============================================================

// declareConsumerTopology 声明单个 routing key 的完整 Queue 拓扑
func (m *Manager) declareConsumerTopology(ch *amqp.Channel, routingKey string) (string, string, string, error) {
	mainQueueName := "wechat.main." + routingKey
	if _, err := ch.QueueDeclare(mainQueueName, true, false, false, false, nil); err != nil {
		return "", "", "", fmt.Errorf("declare main queue %s: %w", mainQueueName, err)
	}
	if err := ch.QueueBind(mainQueueName, routingKey, m.exchangeName, false, nil); err != nil {
		return "", "", "", fmt.Errorf("bind main queue %s: %w", mainQueueName, err)
	}

	retryQueueName := "wechat.retry." + routingKey
	retryArgs := amqp.Table{
		"x-dead-letter-exchange":    m.exchangeName,
		"x-dead-letter-routing-key": routingKey,
	}
	if _, err := ch.QueueDeclare(retryQueueName, true, false, false, false, retryArgs); err != nil {
		return "", "", "", fmt.Errorf("declare retry queue %s: %w", retryQueueName, err)
	}
	if err := ch.QueueBind(retryQueueName, routingKey, m.retryExchangeName, false, nil); err != nil {
		return "", "", "", fmt.Errorf("bind retry queue %s: %w", retryQueueName, err)
	}

	dlqQueueName := "wechat.dlq." + routingKey
	if _, err := ch.QueueDeclare(dlqQueueName, true, false, false, false, nil); err != nil {
		return "", "", "", fmt.Errorf("declare dlq queue %s: %w", dlqQueueName, err)
	}
	if err := ch.QueueBind(dlqQueueName, routingKey, m.dlqExchangeName, false, nil); err != nil {
		return "", "", "", fmt.Errorf("bind dlq queue %s: %w", dlqQueueName, err)
	}

	return mainQueueName, retryQueueName, dlqQueueName, nil
}

// ============================================================
// 消息接收与分发
// ============================================================

func (m *Manager) receiveMessages(conn *amqp.Connection, deliveries <-chan amqp.Delivery, routingKey string, health *types.ChannelHealth, _ *amqp.Channel) types.DisconnectReason {
	pingDone := make(chan struct{})
	go m.keepAlivePing(conn, routingKey, pingDone)
	defer close(pingDone)

	for {
		select {
		case <-m.doneCh:
			return types.DisconnectContextCanceled

		case delivery, ok := <-deliveries:
			if !ok {
				return types.DisconnectNetworkError
			}

			msgSize := len(delivery.Body)
			health.RecordMessage(msgSize)

			if msgSize > types.LargeMessageThreshold {
				log.Warn("MQ Consumer: large message on %s (%d bytes, threshold %d)",
					routingKey, msgSize, types.LargeMessageThreshold)
			}

			handlerErr := m.dispatchMessage(routingKey, delivery.Body, health)

			if handlerErr == nil {
				delivery.Ack(false)
				continue
			}

			log.Error("MQ Consumer: handler error on %s: %v", routingKey, handlerErr)

			// 不可重试的错误直接 DLQ
			if isNonRetryable(handlerErr) {
				if err := m.deadLetterMessage(delivery, routingKey, 0, handlerErr); err != nil {
					log.Error("MQ Consumer: DLQ publish failed for non-retryable error on %s: %v, discarding message (msgid=%s)",
						routingKey, err, delivery.MessageId)
					// DLQ 发布失败时 NACK 且不重新入队，避免无限重连循环
					if nackErr := delivery.Nack(false, false); nackErr != nil {
						log.Error("MQ Consumer: NACK failed for discarded message on %s: %v", routingKey, nackErr)
					}
				}
				continue
			}

			if nackErr := m.handleMessageNack(delivery, routingKey, handlerErr); nackErr != nil {
				log.Error("MQ Consumer: handleMessageNack failed on %s: %v, discarding message (msgid=%s, body=%.256s)",
					routingKey, nackErr, delivery.MessageId, string(delivery.Body))
				// 重试/死信发布失败 → NACK 不 requeue，防止 redelivery 后 retryCount 复位导致的无限循环
				// 消息体已打入日志，可据此人工恢复
				if nackErr2 := delivery.Nack(false, false); nackErr2 != nil {
					log.Error("MQ Consumer: NACK failed for discarded message on %s: %v", routingKey, nackErr2)
				}
			}
		}
	}
}

func (m *Manager) keepAlivePing(conn *amqp.Connection, routingKey string, done chan struct{}) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	health := m.getChannelHealth(routingKey)

	for {
		select {
		case <-m.doneCh:
			return
		case <-done:
			return
		case <-ticker.C:
			if conn == nil || conn.IsClosed() {
				return
			}
			health.RecordPing()
		}
	}
}

func (m *Manager) dispatchMessage(routingKey string, data []byte, health *types.ChannelHealth) error {
	m.mu.RLock()
	handler, ok := m.handlers[routingKey]
	m.mu.RUnlock()

	if !ok {
		log.Warn("MQ Consumer: no handler for %s", routingKey)
		return nil
	}

	var payload types.MessagePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("unmarshal failed: %w", err)
	}

	handlerTimeout := time.Duration(HandlerTimeoutSec) * time.Second
	done := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("MQ Consumer: handler panic on %s: %v", routingKey, r)
				done <- fmt.Errorf("handler panic: %v", r)
			}
		}()
		done <- handler(&payload)
	}()

	select {
	case err := <-done:
		return err
	case <-time.After(handlerTimeout):
		if health != nil {
			health.RecordSlowHandler()
		}
		log.Warn("MQ Consumer: handler timeout on %s (exceeded %v), abandoning handler goroutine", routingKey, handlerTimeout)
		return fmt.Errorf("handler timeout")
	}
}

func (m *Manager) getChannelHealth(routingKey string) *types.ChannelHealth {
	m.healthMu.RLock()
	defer m.healthMu.RUnlock()
	return m.channelHealth[routingKey]
}

// GetConsumerHealthSnapshot 获取所有消费者健康快照
func (m *Manager) GetConsumerHealthSnapshot() map[string]interface{} {
	m.healthMu.RLock()
	defer m.healthMu.RUnlock()

	snapshots := make(map[string]interface{}, len(m.channelHealth))
	for rk, h := range m.channelHealth {
		snapshots[rk] = h.Snapshot()
	}
	return snapshots
}

// ============================================================
// 工具函数
// ============================================================

func sleepWithJitter(base time.Duration, jitterMs int) {
	jitter := time.Duration(rand.Intn(jitterMs)) * time.Millisecond
	time.Sleep(base + jitter)
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
