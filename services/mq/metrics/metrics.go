package metrics

import (
	"sync"
	"sync/atomic"
)

// ============================================================
// 指标收集模块
// ============================================================

// PoolStats 连接池统计快照
type PoolStats struct {
	Name         string `json:"name"`
	ActiveCount  int    `json:"active_count"`
	IdleCount    int    `json:"idle_count"`
	MaxActive    int    `json:"max_active"`
	MaxIdle      int    `json:"max_idle"`
	UsagePercent int    `json:"usage_percent"`
	InUse        int    `json:"in_use"`
}

// Metrics MQ 指标收集器
type Metrics struct {
	MessagesPublished atomic.Int64 // 发布的消息总数
	MessagesDLQed     atomic.Int64 // 进入死信队列的消息数
	MessagesRetried   atomic.Int64 // 重试次数

	PoolStatsMu       sync.RWMutex
	LastPubPoolStats  *PoolStats
	LastPoolAlertTime atomic.Int64 // 上次告警时间（Unix秒）
}

var m Metrics

// GetSnapshot 获取指标快照
func (m *Metrics) GetSnapshot() map[string]interface{} {
	var poolStats map[string]interface{}
	m.PoolStatsMu.RLock()
	if m.LastPubPoolStats != nil {
		poolStats = map[string]interface{}{
			"publish": m.LastPubPoolStats,
		}
	}
	m.PoolStatsMu.RUnlock()

	result := map[string]interface{}{
		"messages_published": m.MessagesPublished.Load(),
		"messages_dlqed":     m.MessagesDLQed.Load(),
		"messages_retried":   m.MessagesRetried.Load(),
	}

	if poolStats != nil {
		result["pool_stats"] = poolStats
	}

	return result
}

// RecordPublish 记录消息发布
func RecordPublish() {
	m.MessagesPublished.Add(1)
}

// RecordDLQ 记录进入死信队列
func RecordDLQ() {
	m.MessagesDLQed.Add(1)
}

// RecordRetry 记录消息重试
func RecordRetry() {
	m.MessagesRetried.Add(1)
}

// GetMetrics 获取全局指标实例
func GetMetrics() *Metrics {
	return &m
}

// RecordPoolStats 记录连接池统计快照
func RecordPoolStats(poolName string, activeCount, idleCount, maxActive, maxIdle int) {
	usagePercent := 0
	if maxActive > 0 {
		usagePercent = activeCount * 100 / maxActive
	}

	stats := &PoolStats{
		Name:         poolName,
		ActiveCount:  activeCount,
		IdleCount:    idleCount,
		MaxActive:    maxActive,
		MaxIdle:      maxIdle,
		UsagePercent: usagePercent,
		InUse:        activeCount - idleCount,
	}

	m.PoolStatsMu.Lock()
	if poolName == "publish" {
		m.LastPubPoolStats = stats
	}
	m.PoolStatsMu.Unlock()
}

// LastPoolAlertTime 获取上次告警时间（供外部重置）
func LastPoolAlertTime() *atomic.Int64 {
	return &m.LastPoolAlertTime
}
