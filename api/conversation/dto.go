// conversation 模块 - DTO 定义
package conversation

// ============================================================
// 会话管理 DTO
// ============================================================

// CreateSessionRequest 创建会话请求
type CreateSessionRequest struct {
	OpenID      string `json:"openid" valid:"Required"`
	SessionType int8   `json:"session_type"`
	Topic       string `json:"topic"`
	Source      string `json:"source"`
	Priority    int8   `json:"priority"`
}

// SessionRequest 创建会话请求（别名，保持向后兼容）
type SessionRequest = CreateSessionRequest

// UpdateSessionRequest 更新会话请求
type UpdateSessionRequest struct {
	Topic    string `json:"topic"`
	Tags     string `json:"tags"`
	Remark   string `json:"remark"`
	Priority int8   `json:"priority"`
}

// AssignStaffRequest 分配客服请求
type AssignStaffRequest struct {
	StaffID string `json:"staff_id" valid:"Required"`
}

// ============================================================
// 消息管理 DTO
// ============================================================

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	SessionID string  `json:"session_id" valid:"Required"`
	MsgType   string  `json:"msg_type"`
	Content   string  `json:"content"`
	MediaID   string  `json:"media_id"`
	PicURL    string  `json:"pic_url"`
	Title     string  `json:"title"`
	URL       string  `json:"url"`
	LocationX float64 `json:"location_x"`
	LocationY float64 `json:"location_y"`
	Label     string  `json:"label"`
	Duration  int     `json:"duration"`
}

// MessageRequest 发送消息请求（别名，保持向后兼容）
type MessageRequest = SendMessageRequest

// SearchMessagesRequest 搜索消息请求
type SearchMessagesRequest struct {
	Keyword  string `json:"keyword" valid:"Required"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// ============================================================
// 异常管理 DTO
// ============================================================

// RecordExceptionRequest 记录异常请求
type RecordExceptionRequest struct {
	SessionID     string `json:"session_id" valid:"Required"`
	OpenID        string `json:"openid"`
	ExceptionType int8   `json:"exception_type"`
	Level         int8   `json:"level"`
	Content       string `json:"content"`
	ErrorCode     string `json:"error_code"`
	ErrorMsg      string `json:"error_msg"`
	StackTrace    string `json:"stack_trace"`
	Context       string `json:"context"`
}

// ExceptionRequest 记录异常请求（别名，保持向后兼容）
type ExceptionRequest = RecordExceptionRequest

// HandleExceptionRequest 处理异常请求
type HandleExceptionRequest struct {
	HandlerID string `json:"handler_id"`
	Note      string `json:"note"`
	Status    int8   `json:"status"`
}

// RecordSendErrorRequest 记录发送失败请求
type RecordSendErrorRequest struct {
	SessionID string `json:"session_id" valid:"Required"`
	OpenID    string `json:"openid"`
	Content   string `json:"content"`
	ErrorCode string `json:"error_code"`
	ErrorMsg  string `json:"error_msg"`
}

// RecordTimeoutRequest 记录超时请求
type RecordTimeoutRequest struct {
	SessionID string `json:"session_id" valid:"Required"`
	OpenID    string `json:"openid"`
	Content   string `json:"content"`
}

// RecordSystemErrorRequest 记录系统错误请求
type RecordSystemErrorRequest struct {
	SessionID  string `json:"session_id" valid:"Required"`
	OpenID     string `json:"openid"`
	Content    string `json:"content"`
	StackTrace string `json:"stack_trace"`
}

// RecordComplaintRequest 记录投诉请求
type RecordComplaintRequest struct {
	SessionID string `json:"session_id" valid:"Required"`
	OpenID    string `json:"openid"`
	Content   string `json:"content"`
}

// ============================================================
// 响应结构体
// ============================================================

// ConversationOverviewResponse 对话总览响应
type ConversationOverviewResponse struct {
	Timestamp      string      `json:"timestamp"`
	SessionStats   interface{} `json:"session_stats"`
	ExceptionStats interface{} `json:"exception_stats"`
}
