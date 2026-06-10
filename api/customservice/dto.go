package customservice

// SendMessageRequest 发送客服消息请求
type SendMessageRequest struct {
	ToUser  string `json:"touser" valid:"Required"`
	MsgType string `json:"msgtype" valid:"Required"`
	Content string `json:"content"`
	MediaID string `json:"media_id"`
}

// SetTypingRequest 设置输入状态请求
type SetTypingRequest struct {
	ToUser  string `json:"touser" valid:"Required"`
	Command string `json:"command"` // Typing / CancelTyping
}

// AddKfAccountRequest 添加客服账号请求（占位）
type AddKfAccountRequest struct{}

// UpdateKfAccountRequest 更新客服账号请求（占位）
type UpdateKfAccountRequest struct{}

// InviteWorkerRequest 邀请工作号请求（占位）
type InviteWorkerRequest struct{}

// CreateSessionRequest 创建会话请求（占位）
type CreateSessionRequest struct{}

// GetMsgListRequest 获取消息列表请求（占位）
type GetMsgListRequest struct{}
