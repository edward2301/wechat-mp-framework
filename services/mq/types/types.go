package types

import (
	"sync"
	"time"
)

// ============================================================
// 消息处理相关类型
// ============================================================

// MQMessageHandler 消息处理函数
type MQMessageHandler func(payload *MessagePayload) error

// MessagePayload 消息负载
type MessagePayload struct {
	Type         string      `json:"type"`
	EventType    string      `json:"event_type"`
	FromUser     string      `json:"from_user"`
	ToUser       string      `json:"to_user"`
	Content      string      `json:"content"`
	MsgID        string      `json:"msg_id"`
	MediaID      string      `json:"media_id"`
	ThumbMediaID string      `json:"thumb_media_id"`
	PicURL       string      `json:"pic_url"`
	EventKey     string      `json:"event_key"`
	Status       string      `json:"status"`
	Timestamp    int64       `json:"timestamp"`
	RawData      interface{} `json:"raw_data"`
	// BusinessData 通用业务扩展字段，承载支付/模板/客服等非消息类业务数据
	BusinessData map[string]interface{} `json:"business_data,omitempty"`
}

// ============================================================
// 断连原因分类
// ============================================================

type DisconnectReason string

const (
	DisconnectNetworkError    DisconnectReason = "network_error"
	DisconnectIdleTimeout     DisconnectReason = "idle_timeout"
	DisconnectHandlerBlocked  DisconnectReason = "handler_blocked"
	DisconnectServerInitiated DisconnectReason = "server_initiated"
	DisconnectContextCanceled DisconnectReason = "context_canceled"
	DisconnectUnknown         DisconnectReason = "unknown"
)

// ============================================================
// 连接状态
// ============================================================

type ConnectionState int32

const (
	StateDisconnected ConnectionState = iota
	StateConnecting
	StateConsuming
	StateConnected
	StateReconnecting
)

func (s ConnectionState) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateConsuming:
		return "consuming"
	case StateConnected:
		return "connected"
	case StateReconnecting:
		return "reconnecting"
	default:
		return "unknown"
	}
}

// ============================================================
// Channel 健康监控（由消费者 goroutine 更新，外部只读）
// ============================================================

type ChannelHealth struct {
	mu                    sync.RWMutex
	Channel               string           `json:"channel"`
	State                 ConnectionState  `json:"state"`
	ConnectedAt           time.Time        `json:"connected_at"`
	LastMessageAt         time.Time        `json:"last_message_at"`
	LastPingAt            time.Time        `json:"last_ping_at"`
	LastError             string           `json:"last_error"`
	LastDisconnectReason  DisconnectReason `json:"last_disconnect_reason"`
	ConsecutiveFailures   int              `json:"consecutive_failures"`
	TotalReconnects       int64            `json:"total_reconnects"`
	TotalMessagesReceived int64            `json:"total_messages_received"`
	LastDisconnectAt      time.Time        `json:"last_disconnect_at"`
	ConnectionDuration    time.Duration    `json:"connection_duration"`
	LargeMessageCount     int64            `json:"large_message_count"`
	SlowHandlerCount      int64            `json:"slow_handler_count"`
}

func (h *ChannelHealth) UpdateState(state ConnectionState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.State = state
	if state == StateConnected {
		h.ConnectedAt = time.Now()
	}
}

func (h *ChannelHealth) RecordMessage(size int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.LastMessageAt = time.Now()
	h.TotalMessagesReceived++
	if size > LargeMessageThreshold {
		h.LargeMessageCount++
	}
}

func (h *ChannelHealth) RecordPing() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.LastPingAt = time.Now()
}

func (h *ChannelHealth) RecordDisconnect(reason DisconnectReason, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()

	if !h.ConnectedAt.IsZero() {
		h.ConnectionDuration = now.Sub(h.ConnectedAt)
	}

	h.State = StateDisconnected
	h.LastDisconnectAt = now
	h.LastDisconnectReason = reason
	if err != nil {
		h.LastError = err.Error()
	}
	h.TotalReconnects++
}

func (h *ChannelHealth) RecordFailure() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ConsecutiveFailures++
}

func (h *ChannelHealth) ResetFailures() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ConsecutiveFailures = 0
}

func (h *ChannelHealth) RecordSlowHandler() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.SlowHandlerCount++
}

func (h *ChannelHealth) GetConsecutiveFailures() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.ConsecutiveFailures
}

func (h *ChannelHealth) GetTotalReconnects() int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.TotalReconnects
}

func (h *ChannelHealth) Snapshot() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	snapshot := map[string]interface{}{
		"channel":                h.Channel,
		"state":                  h.State.String(),
		"consecutive_failures":   h.ConsecutiveFailures,
		"total_reconnects":       h.TotalReconnects,
		"total_messages":         h.TotalMessagesReceived,
		"large_message_count":    h.LargeMessageCount,
		"slow_handler_count":     h.SlowHandlerCount,
		"last_disconnect_reason": string(h.LastDisconnectReason),
		"last_error":             h.LastError,
	}

	if !h.ConnectedAt.IsZero() {
		snapshot["connected_at"] = h.ConnectedAt.Format(time.RFC3339)
		snapshot["uptime"] = time.Since(h.ConnectedAt).Round(time.Second).String()
	}
	if !h.LastMessageAt.IsZero() {
		snapshot["last_message_at"] = h.LastMessageAt.Format(time.RFC3339)
		snapshot["idle_since"] = time.Since(h.LastMessageAt).Round(time.Second).String()
	}
	if !h.LastPingAt.IsZero() {
		snapshot["last_ping_at"] = h.LastPingAt.Format(time.RFC3339)
	}
	if !h.LastDisconnectAt.IsZero() {
		snapshot["last_disconnect_at"] = h.LastDisconnectAt.Format(time.RFC3339)
	}
	if h.ConnectionDuration > 0 {
		snapshot["last_connection_duration"] = h.ConnectionDuration.Round(time.Second).String()
	}

	return snapshot
}

// ============================================================
// 共享常量（跨包使用的阈值和 Header 字段名）
// ============================================================

const (
	// 大消息阈值（字节），超过此值记录告警
	LargeMessageThreshold = 64 * 1024 // 64KB
)

const (
	// HeaderRetryCount 消息头中的重试计数字段
	HeaderRetryCount = "x-retry-count"
	// HeaderOriginalRouting 消息头中的原始路由字段
	HeaderOriginalRouting = "x-original-routing-key"
)
