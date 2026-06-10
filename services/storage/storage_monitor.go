package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"wechat-beego-framework/pkg/log"
)

// ============================================================
// 连接事件类型
// ============================================================

// ConnectionEventType 连接事件类型
type ConnectionEventType int

const (
	EventConnected         ConnectionEventType = iota // 连接成功
	EventDisconnected                                 // 连接断开
	EventReconnecting                                 // 正在重连
	EventReconnected                                  // 重连成功
	EventReconnectFailed                              // 重连失败
	EventNetworkError                                 // 网络异常
	EventTimeout                                      // 连接超时
	EventAuthFailed                                   // 认证失败
	EventHealthCheckFailed                            // 健康检查失败
	EventRecovery                                     // 服务恢复
)

func (t ConnectionEventType) String() string {
	switch t {
	case EventConnected:
		return "CONNECTED"
	case EventDisconnected:
		return "DISCONNECTED"
	case EventReconnecting:
		return "RECONNECTING"
	case EventReconnected:
		return "RECONNECTED"
	case EventReconnectFailed:
		return "RECONNECT_FAILED"
	case EventNetworkError:
		return "NETWORK_ERROR"
	case EventTimeout:
		return "TIMEOUT"
	case EventAuthFailed:
		return "AUTH_FAILED"
	case EventHealthCheckFailed:
		return "HEALTH_CHECK_FAILED"
	case EventRecovery:
		return "RECOVERY"
	default:
		return "UNKNOWN"
	}
}

// LogLevel 获取事件对应的日志级别
func (t ConnectionEventType) LogLevel() log.Level {
	switch t {
	case EventConnected, EventReconnected, EventRecovery:
		return log.LvInfo
	case EventReconnecting, EventHealthCheckFailed:
		return log.LvWarn
	case EventDisconnected, EventReconnectFailed, EventNetworkError,
		EventTimeout, EventAuthFailed:
		return log.LvError
	default:
		return log.LvWarn
	}
}

// ============================================================
// 连接状态
// ============================================================

// ConnectionStatus 连接状态
type ConnectionStatus int

const (
	StatusUnknown ConnectionStatus = iota
	StatusConnected
	StatusDisconnected
	StatusReconnecting
)

func (s ConnectionStatus) String() string {
	switch s {
	case StatusConnected:
		return "CONNECTED"
	case StatusDisconnected:
		return "DISCONNECTED"
	case StatusReconnecting:
		return "RECONNECTING"
	default:
		return "UNKNOWN"
	}
}

// ============================================================
// 连接事件记录
// ============================================================

// ConnectionEvent 连接事件
type ConnectionEvent struct {
	EventType   ConnectionEventType `json:"event_type"`
	Timestamp   time.Time           `json:"timestamp"`
	Status      ConnectionStatus    `json:"status"`
	Endpoint    string              `json:"endpoint"`
	ErrorMsg    string              `json:"error_msg,omitempty"`
	Attempts    int                 `json:"attempts,omitempty"`
	DurationMs  int64               `json:"duration_ms,omitempty"`
	Recoverable bool                `json:"recoverable"`
	Details     string              `json:"details,omitempty"`
}

// ============================================================
// 连接状态管理器

// ConnectionStateManager MinIO 连接状态管理器
type ConnectionStateManager struct {
	mu            sync.RWMutex
	currentStatus atomic.Value // ConnectionStatus
	endpoint      string

	// 事件历史（环形缓冲区）
	eventHistory    []*ConnectionEvent
	eventHistoryMu  sync.RWMutex
	historyCapacity int
	historyIndex    int

	// 统计信息
	stats   ConnectionStats
	statsMu sync.RWMutex

	logger        *ConnectionLogger
	persistEnable bool
}

// ConnectionStats 连接统计信息
type ConnectionStats struct {
	TotalEvents        int64            `json:"total_events"`
	ConnectedCount     int64            `json:"connected_count"`
	DisconnectedCount  int64            `json:"disconnected_count"`
	ReconnectAttempts  int64            `json:"reconnect_attempts"`
	ReconnectSuccesses int64            `json:"reconnect_successes"`
	ReconnectFailures  int64            `json:"reconnect_failures"`
	NetworkErrors      int64            `json:"network_errors"`
	LastConnectedTime  int64            `json:"last_connected_time"` // Unix timestamp
	LastErrorTime      int64            `json:"last_error_time"`     // Unix timestamp
	LastErrorMsg       string           `json:"last_error_msg"`
	UptimeSeconds      int64            `json:"uptime_seconds"`
	DowntimeSeconds    int64            `json:"downtime_seconds"`
	DowntimeStart      int64            `json:"downtime_start"` // Unix timestamp, 0 if currently up
	EventCounts        map[string]int64 `json:"event_counts"`   // 每个事件类型的计数
}

// NewConnectionStateManager 创建连接状态管理器
func NewConnectionStateManager(endpoint string) *ConnectionStateManager {
	mgr := &ConnectionStateManager{
		endpoint:        endpoint,
		historyCapacity: 100,
		eventHistory:    make([]*ConnectionEvent, 100),
		logger:          NewConnectionLogger(endpoint),
		persistEnable:   true,
	}

	mgr.currentStatus.Store(StatusUnknown)
	mgr.stats.EventCounts = make(map[string]int64)

	return mgr
}

// ============================================================
// 事件记录
// ============================================================

// RecordEvent 记录连接事件
func (m *ConnectionStateManager) RecordEvent(eventType ConnectionEventType, err error, details string) *ConnectionEvent {
	return m.RecordEventWithAttempts(eventType, err, details, 0, 0)
}

// RecordEventWithAttempts 记录带重试次数的事件
func (m *ConnectionStateManager) RecordEventWithAttempts(eventType ConnectionEventType, err error, details string, attempts int, durationMs int64) *ConnectionEvent {
	event := &ConnectionEvent{
		EventType:  eventType,
		Timestamp:  time.Now(),
		Status:     m.getStatusFromEvent(eventType),
		Endpoint:   m.endpoint,
		ErrorMsg:   "",
		Attempts:   attempts,
		DurationMs: durationMs,
		Details:    details,
	}

	// 设置错误信息
	if err != nil {
		event.ErrorMsg = err.Error()
	}

	// 判断是否可恢复
	event.Recoverable = m.isRecoverable(eventType)

	// 更新状态
	m.updateStatus(event)

	// 更新统计
	m.updateStats(event)

	// 保存到历史
	m.saveToHistory(event)

	// 记录日志
	m.logEvent(event)

	return event
}

// isRecoverable 判断事件是否可恢复
func (m *ConnectionStateManager) isRecoverable(eventType ConnectionEventType) bool {
	switch eventType {
	case EventDisconnected, EventNetworkError, EventTimeout,
		EventReconnectFailed, EventHealthCheckFailed:
		return true
	case EventAuthFailed, EventConnected, EventReconnected:
		return false
	default:
		return true
	}
}

// getStatusFromEvent 根据事件类型获取状态
func (m *ConnectionStateManager) getStatusFromEvent(eventType ConnectionEventType) ConnectionStatus {
	switch eventType {
	case EventConnected, EventReconnected, EventRecovery:
		return StatusConnected
	case EventReconnecting:
		return StatusReconnecting
	case EventDisconnected, EventReconnectFailed, EventNetworkError,
		EventTimeout, EventAuthFailed, EventHealthCheckFailed:
		return StatusDisconnected
	default:
		return StatusUnknown
	}
}

// updateStatus 更新当前状态
func (m *ConnectionStateManager) updateStatus(event *ConnectionEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()

	oldStatus := m.currentStatus.Load().(ConnectionStatus)
	m.currentStatus.Store(event.Status)

	// 记录状态变更
	if oldStatus != event.Status {
		log.Debug("存储监控: 连接状态变更 %s -> %s", oldStatus, event.Status)
	}
}

// updateStats 更新统计信息
func (m *ConnectionStateManager) updateStats(event *ConnectionEvent) {
	m.statsMu.Lock()
	defer m.statsMu.Unlock()

	now := time.Now().Unix()

	m.stats.TotalEvents++

	// 更新事件计数
	eventTypeStr := event.EventType.String()
	m.stats.EventCounts[eventTypeStr]++

	switch event.EventType {
	case EventConnected, EventReconnected, EventRecovery:
		m.stats.ConnectedCount++
		m.stats.LastConnectedTime = now
		if event.EventType == EventReconnected {
			m.stats.ReconnectSuccesses++
		}
		// 如果之前是离线状态，计算离线时长
		if m.stats.DowntimeStart > 0 {
			m.stats.DowntimeSeconds += now - m.stats.DowntimeStart
			m.stats.DowntimeStart = 0
		}
	case EventDisconnected, EventReconnectFailed, EventNetworkError,
		EventTimeout, EventAuthFailed, EventHealthCheckFailed:
		m.stats.DisconnectedCount++
		m.stats.LastErrorTime = now
		m.stats.LastErrorMsg = event.ErrorMsg
		if m.stats.DowntimeStart == 0 {
			m.stats.DowntimeStart = now
		}
		// 累加上一站连接期间的运行时长（而非覆盖，确保多周期累计正确）
		m.stats.UptimeSeconds += now - m.stats.LastConnectedTime
		if event.EventType == EventNetworkError {
			m.stats.NetworkErrors++
		}
		if event.EventType == EventReconnectFailed {
			m.stats.ReconnectFailures++
		}
	case EventReconnecting:
		m.stats.ReconnectAttempts++
	}
}

// saveToHistory 保存到历史记录
func (m *ConnectionStateManager) saveToHistory(event *ConnectionEvent) {
	m.eventHistoryMu.Lock()
	defer m.eventHistoryMu.Unlock()

	m.eventHistory[m.historyIndex] = event
	m.historyIndex = (m.historyIndex + 1) % m.historyCapacity
}

// logEvent 记录事件日志
func (m *ConnectionStateManager) logEvent(event *ConnectionEvent) {
	level := event.EventType.LogLevel()

	// 构建中文日志消息
	msg := fmt.Sprintf("[%s] %s | endpoint=%s | 状态=%s | 重试=%d次 | 耗时=%dms | 可恢复=%v",
		event.EventType.String(),
		event.Timestamp.Format("2006-01-02 15:04:05"),
		event.Endpoint,
		event.Status,
		event.Attempts,
		event.DurationMs,
		event.Recoverable,
	)

	if event.ErrorMsg != "" {
		msg += fmt.Sprintf(" | 错误=%s", event.ErrorMsg)
	}

	if event.Details != "" {
		msg += fmt.Sprintf(" | 详情=%s", event.Details)
	}

	// 根据级别输出日志
	switch level {
	case log.LvInfo:
		log.Info("存储监控: %s", msg)
	case log.LvWarn:
		log.Warn("存储监控: %s", msg)
	case log.LvError:
		log.Error("存储监控: %s", msg)
	default:
		log.Debug("存储监控: %s", msg)
	}

	// 持久化到文件
	if m.persistEnable && m.logger != nil {
		m.logger.LogEvent(event)
	}
}

// GetCurrentStatus 获取当前连接状态
func (m *ConnectionStateManager) GetCurrentStatus() ConnectionStatus {
	return m.currentStatus.Load().(ConnectionStatus)
}

// SetStatus 手动设置当前连接状态
func (m *ConnectionStateManager) SetStatus(status ConnectionStatus) {
	m.currentStatus.Store(status)
}

// GetStats 获取统计信息（只读，不修改内部状态）
// 返回的 DowntimeSeconds 累加了当前正在进行中的离线时长
func (m *ConnectionStateManager) GetStats() ConnectionStats {
	m.statsMu.Lock()
	defer m.statsMu.Unlock()

	// 拷贝一份统计，避免修改内部累积值
	stats := m.stats

	// 如果当前处于离线状态，在副本中累加当前离线时长
	if stats.DowntimeStart > 0 {
		stats.DowntimeSeconds += time.Now().Unix() - stats.DowntimeStart
	}

	return stats
}

// GetRecentEvents 获取最近的事件
func (m *ConnectionStateManager) GetRecentEvents(count int) []*ConnectionEvent {
	m.eventHistoryMu.RLock()
	defer m.eventHistoryMu.Unlock()

	if count <= 0 {
		count = 10
	}
	if count > m.historyCapacity {
		count = m.historyCapacity
	}

	events := make([]*ConnectionEvent, 0, count)
	for i := 0; i < count; i++ {
		idx := (m.historyIndex - 1 - i + m.historyCapacity) % m.historyCapacity
		if m.eventHistory[idx] != nil {
			events = append(events, m.eventHistory[idx])
		}
	}

	return events
}

// GetEventsByType 获取指定类型的事件
func (m *ConnectionStateManager) GetEventsByType(eventType ConnectionEventType, count int) []*ConnectionEvent {
	allEvents := m.GetRecentEvents(m.historyCapacity)

	if count <= 0 {
		count = 10
	}

	var filtered []*ConnectionEvent
	for _, e := range allEvents {
		if e.EventType == eventType {
			filtered = append(filtered, e)
			if len(filtered) >= count {
				break
			}
		}
	}

	return filtered
}

// GetAvailabilityRate 计算可用率
func (m *ConnectionStateManager) GetAvailabilityRate() float64 {
	m.statsMu.Lock()
	defer m.statsMu.Unlock()

	uptime := m.stats.UptimeSeconds
	downtime := m.stats.DowntimeSeconds
	if m.stats.DowntimeStart > 0 {
		downtime += time.Now().Unix() - m.stats.DowntimeStart
	}

	total := uptime + downtime
	if total == 0 {
		return 100.0
	}

	return float64(uptime) / float64(total) * 100
}

// ============================================================
// 日志持久化
// ============================================================

// ConnectionLogger 连接事件日志记录器
type ConnectionLogger struct {
	mu         sync.Mutex
	filePath   string
	logLevel   log.Level // 最小记录级别
	enableJSON bool
}

// NewConnectionLogger 创建连接日志记录器（不再创建独立日志文件）
func NewConnectionLogger(endpoint string) *ConnectionLogger {
	return &ConnectionLogger{
		filePath:   "", // 不创建独立日志文件
		logLevel:   log.LvInfo,
		enableJSON: false,
	}
}

// sanitizeEndpoint 清理 endpoint 用于文件名
func sanitizeEndpoint(endpoint string) string {
	return strings.ReplaceAll(strings.ReplaceAll(endpoint, ":", "_"), ".", "_")
}

// ensureLogDir 确保日志目录存在
func ensureLogDir(filePath string) {
	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0755)
	}
}

// LogEvent 记录事件到文件
func (l *ConnectionLogger) LogEvent(event *ConnectionEvent) {
	if event.EventType.LogLevel() < l.logLevel {
		return
	}

	// 不记录到文件
	if l.filePath == "" {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// 确保目录存在
	ensureLogDir(l.filePath)

	f, err := openFileForAppend(l.filePath)
	if err != nil {
		log.Error("StorageMonitor: failed to open log file: %v", err)
		return
	}
	defer f.Close()

	var line string
	if l.enableJSON {
		data, _ := json.Marshal(event)
		line = string(data) + "\n"
	} else {
		line = l.formatEvent(event) + "\n"
	}

	f.WriteString(line)
}

// formatEvent 格式化事件为文本
func (l *ConnectionLogger) formatEvent(event *ConnectionEvent) string {
	timestamp := event.Timestamp.Format("2006-01-02 15:04:05.000")

	return fmt.Sprintf("[%s] [%s] [MinIO] endpoint=%s | 状态=%s | 重试=%d次 | 耗时=%dms | 可恢复=%v | 错误=%s | 详情=%s",
		timestamp,
		event.EventType.String(),
		event.Endpoint,
		event.Status,
		event.Attempts,
		event.DurationMs,
		event.Recoverable,
		event.ErrorMsg,
		event.Details,
	)
}

// GetRecentLogs 读取最近的日志记录
func (l *ConnectionLogger) GetRecentLogs(lines int) ([]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if lines <= 0 {
		lines = 100
	}

	content, err := readLastLines(l.filePath, lines)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, line := range content {
		if len(line) > 0 {
			result = append(result, line)
		}
	}

	return result, nil
}

func openFileForAppend(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
}

func readLastLines(path string, n int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// 从文件末尾往前读取
	const maxBytes = 1024 * 1024 // 最多读取 1MB
	file.Seek(0, io.SeekEnd)

	var lines []string
	var remaining int = n
	buf := make([]byte, maxBytes)

	for remaining > 0 {
		pos, _ := file.Seek(0, io.SeekCurrent)
		if pos <= 0 {
			break
		}
		readLen := int(pos)
		if readLen > maxBytes {
			file.Seek(-int64(maxBytes), io.SeekCurrent)
		} else {
			file.Seek(-int64(readLen), io.SeekCurrent)
		}

		n, _ := file.Read(buf)
		if n == 0 {
			break
		}

		content := string(buf[:n])
		fileLines := strings.Split(content, "\n")

		for i := len(fileLines) - 1; i >= 0 && remaining > 0; i-- {
			lines = append([]string{fileLines[i]}, lines...)
			remaining--
		}

		if pos <= int64(maxBytes) {
			break
		}
		file.Seek(-int64(maxBytes), io.SeekCurrent)
	}

	return lines, nil
}

// SetLogLevel 设置日志记录级别
func (l *ConnectionLogger) SetLogLevel(level log.Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logLevel = level
}
