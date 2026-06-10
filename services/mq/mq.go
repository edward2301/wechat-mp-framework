package mq

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/mq/connection"
	"wechat-beego-framework/services/mq/consumer"
	"wechat-beego-framework/services/mq/metrics"
	"wechat-beego-framework/services/mq/publisher"
	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// 类型重导出（保持向后兼容）
// ============================================================

// MessagePayload 重导出消息负载类型
type MessagePayload = types.MessagePayload

// MQMessageHandler 重导出消息处理器类型
type MQMessageHandler = types.MQMessageHandler

// ChannelHealth 重导出健康监控类型
type ChannelHealth = types.ChannelHealth

// DisconnectReason 重导出断连原因类型
type DisconnectReason = types.DisconnectReason

// ConnectionState 重导出连接状态类型
type ConnectionState = types.ConnectionState

// Channel 常量重导出（Routing Key）
const (
	ChannelText        = publisher.ChannelText
	ChannelImage       = publisher.ChannelImage
	ChannelVoice       = publisher.ChannelVoice
	ChannelVideo       = publisher.ChannelVideo
	ChannelEventSub    = publisher.ChannelEventSub
	ChannelEventUnsub  = publisher.ChannelEventUnsub
	ChannelEventClick  = publisher.ChannelEventClick
	ChannelPayNotify   = publisher.ChannelPayNotify
	ChannelTemplateMsg = publisher.ChannelTemplateMsg
	ChannelCSMsg       = publisher.ChannelCSMsg
)

// ============================================================
// 服务状态常量
// ============================================================

const (
	serviceUninitialized int32 = 0
	serviceInitializing  int32 = 1
	serviceRunning       int32 = 2
	serviceStopped       int32 = 3
)

// ============================================================
// MQService（Facade，组合所有子模块）
// ============================================================

type MQService struct {
	// 子模块
	connMgr *connection.Manager
	pub     *publisher.Publisher
	consMgr *consumer.Manager

	// 生命周期
	ctx    context.Context
	cancel context.CancelFunc

	// 重连保护
	reconnecting atomic.Bool
}

// 单例
var (
	mqService      atomic.Pointer[MQService]
	mqServiceMu    sync.Mutex
	mqServiceState atomic.Int32
)

// ============================================================
// GetMQService 获取服务实例
// ============================================================

func GetMQService() *MQService {
	svc := mqService.Load()
	if mqServiceState.Load() == serviceRunning && svc != nil {
		return svc
	}

	mqServiceMu.Lock()
	locked := true
	defer func() {
		if locked {
			mqServiceMu.Unlock()
		}
	}()

	svc = mqService.Load()
	if mqServiceState.Load() == serviceRunning && svc != nil {
		return svc
	}

	state := mqServiceState.Load()
	if state == serviceInitializing {
		mqServiceMu.Unlock()
		locked = false
		for i := 0; i < 100; i++ {
			time.Sleep(100 * time.Millisecond)
			svc = mqService.Load()
			if mqServiceState.Load() == serviceRunning && svc != nil {
				return svc
			}
		}
		mqServiceMu.Lock()
		locked = true
		svc = mqService.Load()
		if mqServiceState.Load() == serviceRunning && svc != nil {
			return svc
		}
		return nil
	}

	if state == serviceStopped {
		return nil // 服务已显式停止，禁止自动重新初始化
	}

	svc = mqService.Load()
	if state != serviceUninitialized && state != serviceStopped {
		return svc
	}

	mqServiceState.Store(serviceInitializing)

	connection.LoadConfig()
	cfg := connection.GetConfig()
	amqpURI := connection.BuildAMQPURI()

	warnings := connection.ValidateConfig()
	connection.UpdateConfigHealth(warnings)
	for _, w := range warnings {
		log.Warn("MQ Config Warning: %s", w)
	}

	ctx, cancel := context.WithCancel(context.Background())

	svc = &MQService{
		ctx:    ctx,
		cancel: cancel,
	}

	connMgr := connection.NewManager(ctx)
	exchangeName := cfg.Exchange
	pub := publisher.NewPublisher(ctx, exchangeName, cfg.MaxPubChannels, cfg.MaxIdle)
	retryExchangeName := exchangeName + connection.RetryExchangeSuffix
	dlqExchangeName := exchangeName + connection.DLQExchangeSuffix
	consMgr := consumer.NewManager(ctx, pub, exchangeName, retryExchangeName, dlqExchangeName)

	svc.connMgr = connMgr
	svc.pub = pub
	svc.consMgr = consMgr

	if err := connMgr.Connect(); err != nil {
		log.Warn("MQService: RabbitMQ connection failed: %v, will retry later", err)
		cancel()
		mqServiceState.Store(state)
		return nil
	}

	pub.SetConnection(connMgr.GetConnection())
	pub.InitPool(cfg.MaxIdle)

	consMgr.RegisterDefaultHandlers()
	consMgr.Start(connMgr.GetConnection())

	connMgr.OnReconnect = func(newConn *amqp.Connection) {
		log.Info("MQService: on-reconnect, rebuilding publisher pool and updating consumers...")
		pub.RebuildPool(newConn, cfg.MaxIdle)
		consMgr.SetConnection(newConn)
	}

	go connMgr.MonitorConnection(ctx, &svc.reconnecting)
	go pub.StartPoolMonitor(cfg.MaxIdle, cfg.AlertUsage)

	cache.OnBroadcast = func(data map[string]interface{}) {
		common.BroadcastMessage("sparkline_data", data)
	}

	mqService.Store(svc)
	mqServiceState.Store(serviceRunning)

	log.Info("MQService: RabbitMQ initialized successfully (exchange=%s, uri=%s)", exchangeName, amqpURI)
	return svc
}

// ============================================================
// IsMQEnabled
// ============================================================

func IsMQEnabled() bool {
	svc := mqService.Load()
	if svc == nil {
		return false
	}
	return mqServiceState.Load() == serviceRunning &&
		svc.connMgr != nil &&
		svc.connMgr.IsConnected()
}

// ============================================================
// MQService 公开方法（对外 API，保持向后兼容）
// ============================================================

// RegisterHandler 注册消息处理器
func (s *MQService) RegisterHandler(channel string, handler MQMessageHandler) {
	s.consMgr.RegisterHandler(channel, handler)
}

// Publish 发布消息到 RabbitMQ
func (s *MQService) Publish(channel string, payload *MessagePayload) error {
	_, err := s.pub.Publish(channel, payload)
	return err
}

// PublishTextMessage 发布文本消息通知
func (s *MQService) PublishTextMessage(fromUser, toUser, content, msgID string) error {
	return s.Publish(ChannelText, &MessagePayload{
		Type:      "text",
		FromUser:  fromUser,
		ToUser:    toUser,
		Content:   content,
		MsgID:     msgID,
		Timestamp: time.Now().Unix(),
	})
}

// PublishImageMessage 发布图片消息通知
func (s *MQService) PublishImageMessage(fromUser, toUser, mediaID, picURL string) error {
	return s.Publish(ChannelImage, &MessagePayload{
		Type:      "image",
		FromUser:  fromUser,
		ToUser:    toUser,
		MediaID:   mediaID,
		PicURL:    picURL,
		Timestamp: time.Now().Unix(),
	})
}

// PublishEvent 发布事件通知
func (s *MQService) PublishEvent(eventType, fromUser, toUser string, extra interface{}) error {
	var channel string
	switch eventType {
	case "subscribe":
		channel = ChannelEventSub
	case "unsubscribe":
		channel = ChannelEventUnsub
	case "CLICK", "VIEW":
		channel = ChannelEventClick
	default:
		channel = ChannelEventClick
	}

	eventKey := ""
	if ek, ok := extra.(string); ok {
		eventKey = ek
	}

	return s.Publish(channel, &MessagePayload{
		Type:      "event",
		EventType: eventType,
		FromUser:  fromUser,
		ToUser:    toUser,
		EventKey:  eventKey,
		Timestamp: time.Now().Unix(),
		RawData:   extra,
	})
}

// PublishPayNotify 发布支付回调异步通知
func (s *MQService) PublishPayNotify(outTradeNo, transactionID, openID string, extra map[string]interface{}) error {
	biz := map[string]interface{}{
		"out_trade_no":   outTradeNo,
		"transaction_id": transactionID,
		"openid":         openID,
	}
	for k, v := range extra {
		biz[k] = v
	}
	return s.Publish(ChannelPayNotify, &MessagePayload{
		Type:         "pay_notify",
		FromUser:     openID,
		Timestamp:    time.Now().Unix(),
		BusinessData: biz,
	})
}

// PublishTemplateMsg 发布模板消息到 MQ（支持一对多批量发送）
// 每个 openid 发一条独立消息，消费端限流发送
func (s *MQService) PublishTemplateMsg(toUsers []string, templateID, url string, data map[string]interface{}, extra map[string]interface{}) (int, error) {
	if len(toUsers) == 0 {
		return 0, fmt.Errorf("toUsers is empty")
	}
	successCount := 0
	for _, openID := range toUsers {
		biz := map[string]interface{}{
			"template_id": templateID,
			"openid":      openID,
			"data":        data,
		}
		if url != "" {
			biz["url"] = url
		}
		for k, v := range extra {
			biz[k] = v
		}
		if err := s.Publish(ChannelTemplateMsg, &MessagePayload{
			Type:         "template_send",
			FromUser:     openID,
			Timestamp:    time.Now().Unix(),
			BusinessData: biz,
		}); err != nil {
			log.Warn("MQService: PublishTemplateMsg failed for %s: %v", openID, err)
			continue
		}
		successCount++
	}
	return successCount, nil
}

// PublishCSMsg 发布客服消息到 MQ（异步发送）
func (s *MQService) PublishCSMsg(toUser, msgType string, content interface{}) error {
	biz := map[string]interface{}{
		"openid":   toUser,
		"msg_type": msgType,
		"content":  content,
	}
	return s.Publish(ChannelCSMsg, &MessagePayload{
		Type:         "cs_msg_send",
		FromUser:     toUser,
		Timestamp:    time.Now().Unix(),
		BusinessData: biz,
	})
}

// Context 返回服务上下文
func (s *MQService) Context() context.Context {
	return s.ctx
}

// Close 优雅关闭服务
func (s *MQService) Close() {
	if s == nil {
		return
	}

	s.cancel()

	// 等待消费者退出
	s.consMgr.Stop()
	s.consMgr.Wait()

	// 停止发布者
	s.pub.Stop()

	// 关闭连接
	s.connMgr.Close()

	mqServiceMu.Lock()
	mqServiceState.Store(serviceStopped)
	mqService.Store(nil)
	mqServiceMu.Unlock()

	log.Info("MQService: RabbitMQ closed")
}

// GetServiceStats 获取服务统计信息
func (s *MQService) GetServiceStats() map[string]interface{} {
	return map[string]interface{}{
		"metrics":         metrics.GetMetrics().GetSnapshot(),
		"config_health":   connection.GetConfigHealth(),
		"consumer_health": s.consMgr.GetConsumerHealthSnapshot(),
	}
}
