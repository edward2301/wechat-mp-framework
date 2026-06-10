package common

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/beego/beego/v2/server/web"
	"github.com/gorilla/websocket"
)

// ============================================================
// WebSocket 客户端管理器
// ============================================================

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// 允许所有来源（生产环境应限制）
		return true
	},
}

// wsClient 包装 WebSocket 连接，提供并发安全写入
type wsClient struct {
	conn    *websocket.Conn
	writeCh chan []byte // 专用写入 channel，由 run() 中的 writer goroutine 消费
}

// WSClientManager WebSocket 客户端管理器
type WSClientManager struct {
	clients    map[*wsClient]bool
	broadcast  chan []byte
	register   chan *wsClient
	unregister chan *wsClient
	mu         sync.RWMutex
}

var (
	wsManager     *WSClientManager
	wsManagerOnce sync.Once
)

// GetWSManager 获取 WebSocket 管理器
func GetWSManager() *WSClientManager {
	wsManagerOnce.Do(func() {
		wsManager = &WSClientManager{
			clients:    make(map[*wsClient]bool),
			broadcast:  make(chan []byte, 256),
			register:   make(chan *wsClient),
			unregister: make(chan *wsClient),
		}
		go wsManager.run()
	})
	return wsManager
}

// run 运行管理器
func (m *WSClientManager) run() {
	for {
		select {
		case c := <-m.register:
			m.mu.Lock()
			m.clients[c] = true
			m.mu.Unlock()
			// 每个连接启动独立的 writer goroutine，避免并发写竞态（gorilla/websocket 不支持并发写）
			go m.writePump(c)
			log.Printf("WebSocket: client connected, total=%d", m.ClientCount())

		case c := <-m.unregister:
			m.mu.Lock()
			if _, ok := m.clients[c]; ok {
				delete(m.clients, c)
				close(c.writeCh) // 通知 writer goroutine 退出
				c.conn.Close()
			}
			m.mu.Unlock()
			log.Printf("WebSocket: client disconnected, total=%d", m.ClientCount())

		case message := <-m.broadcast:
			m.mu.RLock()
			for c := range m.clients {
				select {
				case c.writeCh <- message:
				default:
					// writeCh 已满（客户端消费慢），丢弃本次广播消息（sparkline 可容忍丢失）
				}
			}
			m.mu.RUnlock()
		}
	}
}

// writePump 每个连接的专用 writer goroutine，消费 writeCh 并安全写入 WebSocket
// 注意：conn.Close() 统一由 unregister 负责，此处不再关闭，避免并发竞态
func (m *WSClientManager) writePump(c *wsClient) {
	for msg := range c.writeCh {
		// 设置写超时防止半开 TCP 连接导致 write() 系统调用永久阻塞
		c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("WebSocket: write error: %v", err)
			return
		}
	}
}

// safeWrite 向指定客户端的 writeCh 发送消息，非阻塞（满时丢弃）
func (c *wsClient) safeWrite(data []byte) {
	select {
	case c.writeCh <- data:
	default:
		log.Printf("WebSocket: write channel full, dropping message")
	}
}

// ClientCount 获取客户端数量
func (m *WSClientManager) ClientCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}

// Broadcast 广播消息
func (m *WSClientManager) Broadcast(msgType string, data interface{}) {
	msg := WebSocketMsg{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("WebSocket: failed to marshal message: %v", err)
		return
	}

	select {
	case m.broadcast <- msgBytes:
	default:
		log.Printf("WebSocket: broadcast channel full, dropping message")
	}
}

// WebSocketMsg WebSocket 消息结构
type WebSocketMsg struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// WSMessage 通用 WebSocket 消息结构
type WSMessage struct {
	Type      string      `json:"type"`
	FromUser  string      `json:"from_user"`
	Content   string      `json:"content"`
	MsgType   string      `json:"msg_type"`
	EventType string      `json:"event_type"`
	Timestamp int64       `json:"timestamp"`
	Raw       interface{} `json:"raw"`
}

// ============================================================
// 外部调用接口
// ============================================================

// BroadcastMessage 广播消息到所有 WebSocket 客户端
func BroadcastMessage(msgType string, data interface{}) {
	manager := GetWSManager()
	manager.Broadcast(msgType, data)
}

// GetWebSocketClientCount 获取 WebSocket 客户端数量
func GetWebSocketClientCount() int {
	manager := GetWSManager()
	return manager.ClientCount()
}

// ============================================================
// ConsoleHandler WebSocket 控制台处理
// ============================================================

// ConsoleHandler 控制台 WebSocket 处理
type ConsoleHandler struct {
	web.Controller
}

// GetConsole WebSocket 连接 - 运营控制台
func (h *ConsoleHandler) GetConsole() {
	conn, err := upgrader.Upgrade(h.Ctx.ResponseWriter, h.Ctx.Request, nil)
	if err != nil {
		log.Printf("WebSocket: upgrade failed: %v", err)
		return
	}

	manager := GetWSManager()
	c := &wsClient{
		conn:    conn,
		writeCh: make(chan []byte, 64), // 缓冲 64 条待发送消息（sparkline 更新 + pong 响应）
	}
	manager.register <- c

	// 发送欢迎消息
	welcome := WebSocketMsg{
		Type:      "system",
		Data:      map[string]interface{}{"message": "Connected to WeChat MP Framework", "clients": manager.ClientCount()},
		Timestamp: time.Now().Unix(),
	}
	if msgBytes, err := json.Marshal(welcome); err == nil {
		c.safeWrite(msgBytes)
	}

	// 处理消息
	go h.handleWebSocketMessages(c)
}

// handleWebSocketMessages 处理 WebSocket 消息（读者 goroutine）
func (h *ConsoleHandler) handleWebSocketMessages(c *wsClient) {
	defer func() {
		GetWSManager().unregister <- c
	}()

	// 首读截止时间：60 秒内未收到任何消息则断开（防止僵尸连接）
	// 后续由每次成功 ReadMessage 后刷新（见循环内 SetReadDeadline）
	// 注意：此处不依赖 WebSocket 协议层 Ping/Pong，因为客户端发送的是应用层 JSON
	// {type:"ping"} 报文（每 50s），由 ReadMessage 返回后自动刷新截止时间
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket: read error: %v", err)
			}
			break
		}

		// 每次成功读取后重置截止时间（否则 60s 后空闲断开，导致 sparkline 闪烁重连）
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		var msg WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("WebSocket: invalid message format: %v", err)
			continue
		}

		h.processWSMessage(c, &msg)
	}
}

// processWSMessage 处理 WebSocket 消息（在读者 goroutine 中执行，写入通过 wsClient.writeCh 安全的跨线程传递）
func (h *ConsoleHandler) processWSMessage(c *wsClient, msg *WSMessage) {
	switch msg.Type {
	case "ping":
		response := WebSocketMsg{Type: "pong", Timestamp: time.Now().Unix()}
		if msgBytes, _ := json.Marshal(response); msgBytes != nil {
			// 通过 writeCh 安全发送 pong，避免与 writePump 中的广播写竞态
			// gorilla/websocket 不支持多个 goroutine 并发写同一连接
			c.safeWrite(msgBytes)
		}
	case "subscribe":
		log.Printf("WebSocket: client subscribed to %s", msg.Content)
	default:
		log.Printf("WebSocket: unknown message type: %s", msg.Type)
	}
}

// GetStatus 获取 WebSocket 状态
func (h *ConsoleHandler) GetStatus() {
	manager := GetWSManager()
	h.Data["json"] = map[string]interface{}{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"websocket_enabled": true,
			"client_count":      manager.ClientCount(),
		},
	}
	h.ServeJSON()
}

// ============================================================
// PushHandler 消息推送处理
// ============================================================

// PushHandler 消息推送 WebSocket 处理
type PushHandler struct {
	web.Controller
}

// PostTemplateRequest 模板消息推送请求
type PostTemplateRequest struct {
	Type       string `json:"type"`
	OpenID     string `json:"openid"`
	TemplateID string `json:"template_id"`
	Status     string `json:"status"`
	MessageID  string `json:"message_id"`
	Error      string `json:"error,omitempty"`
}

// PostTemplate WebSocket 推送模板消息状态
func (h *PushHandler) PostTemplate() {
	var req PostTemplateRequest

	if err := json.Unmarshal(h.Ctx.Input.RequestBody, &req); err != nil {
		h.Data["json"] = map[string]interface{}{
			"code":    1,
			"message": "Invalid request body",
		}
		h.ServeJSON()
		return
	}

	manager := GetWSManager()
	manager.Broadcast("template_status", map[string]interface{}{
		"type":        req.Type,
		"openid":      req.OpenID,
		"template_id": req.TemplateID,
		"status":      req.Status,
		"message_id":  req.MessageID,
		"error":       req.Error,
		"timestamp":   time.Now().Unix(),
	})

	h.Data["json"] = map[string]interface{}{
		"code":    0,
		"message": "Push notification sent",
	}
	h.ServeJSON()
}
