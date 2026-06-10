package publisher

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/mq/connection"
	"wechat-beego-framework/services/mq/metrics"
	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// 发布 Channel 包装
// ============================================================

// PubChannel 发布 Channel 包装（每个 Channel 独占一个确认通道）
type PubChannel struct {
	Ch       *amqp.Channel
	Confirms chan amqp.Confirmation
}

// ============================================================
// 发布者
// ============================================================

// Publisher 负责消息发布和 Channel 池管理。
// 通过 RebuildPool 方法支持连接重连后重建池。
type Publisher struct {
	// 当前连接引用（由上层更新）
	connMu sync.RWMutex
	conn   *amqp.Connection

	// 发布 Channel 池（AMQP Channel 非线程安全，需池化）
	pubChPool   chan *PubChannel
	pubChMu     sync.Mutex
	pubChClosed bool

	maxPubChannels int
	exchangeName   string

	ctx    interface{ Done() <-chan struct{} } // context.Context
	doneCh chan struct{}

	// 防重复关闭
	closed   bool
	closedMu sync.Mutex
}

// NewPublisher 创建发布者
func NewPublisher(ctx interface{ Done() <-chan struct{} }, exchangeName string, maxPubChannels, maxIdle int) *Publisher {
	// 防御性下限校验：池容量必须 >= 1，否则 Pool 初始化会死锁
	if maxPubChannels < 1 {
		maxPubChannels = 1
	}
	if maxIdle < 1 {
		maxIdle = 1
	}
	if maxIdle > maxPubChannels {
		maxIdle = maxPubChannels
	}

	p := &Publisher{
		pubChPool:      make(chan *PubChannel, maxPubChannels),
		maxPubChannels: maxPubChannels,
		exchangeName:   exchangeName,
		ctx:            ctx,
		doneCh:         make(chan struct{}),
	}

	return p
}

// SetConnection 设置/更新连接引用（初始化或重连时调用）
func (p *Publisher) SetConnection(conn *amqp.Connection) {
	p.connMu.Lock()
	defer p.connMu.Unlock()
	p.conn = conn
}

// getConn 获取当前连接
func (p *Publisher) getConn() *amqp.Connection {
	p.connMu.RLock()
	defer p.connMu.RUnlock()
	return p.conn
}

// InitPool 初始化发布 Channel 池（首次连接时调用）
func (p *Publisher) InitPool(maxIdle int) {
	conn := p.getConn()
	if conn == nil {
		log.Warn("MQ Publisher: InitPool called but no connection set")
		return
	}

	for i := 0; i < maxIdle; i++ {
		if pc, err := p.createPubChannel(); err == nil {
			p.pubChPool <- pc
			log.Debug("MQ Publisher: created pub channel %d/%d", i+1, maxIdle)
		} else {
			log.Warn("MQ Publisher: failed to create pub channel %d/%d: %v", i+1, maxIdle, err)
		}
	}
}

// RebuildPool 重连后重建发布 Channel 池
func (p *Publisher) RebuildPool(conn *amqp.Connection, maxIdle int) {
	p.SetConnection(conn)

	// 标记旧池为关闭
	p.pubChMu.Lock()
	p.pubChClosed = true
	close(p.pubChPool)
	for pc := range p.pubChPool {
		if pc != nil && pc.Ch != nil {
			pc.Ch.Close()
		}
	}
	p.pubChMu.Unlock()

	// 创建新池
	newPool := make(chan *PubChannel, p.maxPubChannels)
	for i := 0; i < maxIdle; i++ {
		if pc, err := p.createPubChannel(); err == nil {
			newPool <- pc
		}
	}

	p.pubChMu.Lock()
	p.pubChPool = newPool
	p.pubChClosed = false
	p.pubChMu.Unlock()

	log.Info("MQ Publisher: channel pool rebuilt (capacity=%d, idle=%d)", p.maxPubChannels, maxIdle)
}

// ============================================================
// Channel 池操作
// ============================================================

func (p *Publisher) createPubChannel() (*PubChannel, error) {
	conn := p.getConn()
	if conn == nil {
		return nil, fmt.Errorf("no RabbitMQ connection available")
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("create channel failed: %w", err)
	}

	if err := ch.Confirm(false); err != nil {
		ch.Close()
		return nil, fmt.Errorf("enable confirm mode failed: %w", err)
	}

	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	return &PubChannel{Ch: ch, Confirms: confirms}, nil
}

// getPubChannel 从池中获取发布 Channel（阻塞等待）
func (p *Publisher) getPubChannel() (*PubChannel, error) {
	p.pubChMu.Lock()
	if p.pubChClosed {
		p.pubChMu.Unlock()
		return nil, fmt.Errorf("pub channel pool is closed")
	}
	p.pubChMu.Unlock()

	select {
	case ch, ok := <-p.pubChPool:
		if !ok || ch == nil {
			return nil, fmt.Errorf("pub channel pool restarted, retry")
		}
		return ch, nil
	case <-p.doneCh:
		return nil, fmt.Errorf("publisher shutting down")
	}
}

// returnPubChannel 归还发布 Channel 到池中
func (p *Publisher) returnPubChannel(pc *PubChannel) {
	if pc == nil || pc.Ch == nil {
		return
	}

	p.pubChMu.Lock()
	closed := p.pubChClosed
	p.pubChMu.Unlock()

	if closed {
		pc.Ch.Close()
		return
	}

	select {
	case p.pubChPool <- pc:
	default:
		pc.Ch.Close()
	}
}

// closePubChannel 关闭发布 Channel 并释放资源（不归还到池）
func (p *Publisher) closePubChannel(pc *PubChannel) {
	if pc != nil && pc.Ch != nil {
		pc.Ch.Close()
	}
}

// ============================================================
// 消息发布
// ============================================================

// Publish 发布消息到 RabbitMQ（使用 topic exchange + routing key）
func (p *Publisher) Publish(channel string, payload *types.MessagePayload) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal failed: %w", err)
	}

	const maxRetries = 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		pubCh, err := p.getPubChannel()
		if err != nil {
			lastErr = fmt.Errorf("get publish channel failed: %w", err)
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*50) * time.Millisecond)
			}
			continue
		}

		err = pubCh.Ch.Publish(
			p.exchangeName,
			channel,
			false, false,
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Body:         data,
				Timestamp:    time.Now(),
			},
		)

		if err != nil {
			p.closePubChannel(pubCh)
			lastErr = fmt.Errorf("publish failed: %w", err)
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*50) * time.Millisecond)
			}
			continue
		}

		confirmed, ok := <-pubCh.Confirms
		if !ok || !confirmed.Ack {
			p.closePubChannel(pubCh)
			if !ok {
				lastErr = fmt.Errorf("publish confirm channel closed")
			} else {
				lastErr = fmt.Errorf("publish not acknowledged by broker")
			}
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*50) * time.Millisecond)
			}
			continue
		}

		p.returnPubChannel(pubCh)

		metrics.RecordPublish()
		cache.RecordSparkline("spark:mq")
		log.Debug("MQ Publisher: published to %s (routing_key=%s) from %s", p.exchangeName, channel, payload.FromUser)
		return data, nil
	}

	return nil, lastErr
}

// PublishWithRaw 使用已序列化的数据发布（供 consumer retry/DLQ 使用）
func (p *Publisher) PublishWithRaw(exchangeName string, routingKey string, msg amqp.Publishing) error {
	const maxRetries = 2
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		pubCh, err := p.getPubChannel()
		if err != nil {
			lastErr = err
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*30) * time.Millisecond)
			}
			continue
		}

		err = pubCh.Ch.Publish(exchangeName, routingKey, false, false, msg)
		if err != nil {
			p.closePubChannel(pubCh)
			lastErr = err
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*30) * time.Millisecond)
			}
			continue
		}

		confirmed, ok := <-pubCh.Confirms
		if !ok || !confirmed.Ack {
			p.closePubChannel(pubCh)
			if !ok {
				lastErr = fmt.Errorf("publish confirm channel closed for %s", routingKey)
			} else {
				lastErr = fmt.Errorf("publish NACKed for %s", routingKey)
			}
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*30) * time.Millisecond)
			}
			continue
		}

		p.returnPubChannel(pubCh)
		metrics.RecordPublish()
		return nil
	}

	return lastErr
}

// ============================================================
// 池监控
// ============================================================

// StartPoolMonitor 启动池监控 goroutine
func (p *Publisher) StartPoolMonitor(maxIdle, alertUsage int) {
	_ = connection.GetConfig() // ensure config is loaded

	ticker := time.NewTicker(PoolMonitorInterval)
	defer ticker.Stop()

	p.collectPoolStats(maxIdle, alertUsage)

	for {
		select {
		case <-p.doneCh:
			return
		case <-ticker.C:
			p.collectPoolStats(maxIdle, alertUsage)
		}
	}
}

func (p *Publisher) collectPoolStats(maxIdle, alertUsage int) {
	p.pubChMu.Lock()
	poolLen := len(p.pubChPool)
	poolCap := cap(p.pubChPool)
	p.pubChMu.Unlock()

	idleCount := poolLen
	activeCount := poolCap
	inUse := activeCount - idleCount

	usagePercent := 0
	if activeCount > 0 {
		usagePercent = inUse * 100 / activeCount
	}

	metrics.RecordPoolStats("publish", activeCount, idleCount, p.maxPubChannels, maxIdle)

	if usagePercent >= alertUsage {
		now := time.Now().Unix()
		lastAlert := metrics.LastPoolAlertTime().Load()
		if now-lastAlert >= 300 {
			metrics.LastPoolAlertTime().Store(now)
			log.Warn("MQ Publisher: [POOL_ALERT] publish channel pool usage %d%% (%d/%d capacity, %d idle), threshold %d%%",
				usagePercent, inUse, activeCount, idleCount, alertUsage)
		}
	}

	log.Debug("MQ Publisher: publish pool stats: %d/%d capacity (%d%% used), %d idle",
		activeCount, poolCap, usagePercent, idleCount)
}

// Stop 停止发布者（幂等，可安全重复调用）
func (p *Publisher) Stop() {
	p.closedMu.Lock()
	if p.closed {
		p.closedMu.Unlock()
		return
	}
	p.closed = true
	p.closedMu.Unlock()

	close(p.doneCh)
	p.pubChMu.Lock()
	p.pubChClosed = true
	close(p.pubChPool)
	for pc := range p.pubChPool {
		if pc != nil && pc.Ch != nil {
			pc.Ch.Close()
		}
	}
	p.pubChMu.Unlock()
	log.Info("MQ Publisher: stopped")
}
