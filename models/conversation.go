// Package models 微信对话会话模型
package models

import "time"

// ConversationSession 对话会话表
type ConversationSession struct {
	ID           int64     `json:"id" orm:"column(id);auto"`                             // 主键ID
	SessionID    string    `json:"session_id" orm:"column(session_id);size(64);unique"`  // 会话ID
	OpenID       string    `json:"openid" orm:"column(openid);size(64)"`                 // 用户OpenID
	AppID        string    `json:"appid" orm:"column(appid);size(32)"`                   // 公众号AppID
	SessionType  int8      `json:"session_type" orm:"column(session_type);default(1)"`   // 会话类型：1-客服会话，2-智能会话
	Status       int8      `json:"status" orm:"column(status);default(1)"`               // 会话状态：0-已关闭，1-进行中，2-等待中
	Priority     int8      `json:"priority" orm:"column(priority);default(0)"`           // 优先级：0-普通，1-高，2-紧急
	StaffID      string    `json:"staff_id" orm:"column(staff_id);size(64)"`             // 客服人员ID
	AdminID      int64     `json:"admin_id" orm:"column(admin_id);default(0)"`           // 管理员ID
	Topic        string    `json:"topic" orm:"column(topic);size(200)"`                  // 会话主题
	FirstMsgID   int64     `json:"first_msg_id" orm:"column(first_msg_id);default(0)"`   // 首条消息ID
	LastMsgID    int64     `json:"last_msg_id" orm:"column(last_msg_id);default(0)"`     // 最后消息ID
	MessageCount int       `json:"message_count" orm:"column(message_count);default(0)"` // 消息计数
	Source       string    `json:"source" orm:"column(source);size(50)"`                 // 来源渠道
	Tags         string    `json:"tags" orm:"column(tags);size(200)"`                    // 会话标签，逗号分隔
	Remark       string    `json:"remark" orm:"column(remark);type(text)"`               // 备注信息
	OpenedAt     time.Time `json:"opened_at" orm:"column(opened_at)"`                    // 开始时间
	ClosedAt     time.Time `json:"closed_at" orm:"column(closed_at);null"`               // 关闭时间
	UpdatedAt    time.Time `json:"updated_at" orm:"column(updated_at)"`
	CreatedAt    time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (ConversationSession) TableName() string {
	return "wechat_conversation_session"
}

// ConversationMessage 对话消息表
type ConversationMessage struct {
	ID           int64     `json:"id" orm:"column(id);auto"`                             // 主键ID
	SessionID    string    `json:"session_id" orm:"column(session_id);size(64)"`         // 会话ID
	MsgID        int64     `json:"msg_id" orm:"column(msg_id);default(0)"`               // 消息ID
	OpenID       string    `json:"openid" orm:"column(openid);size(64)"`                 // 用户OpenID
	AppID        string    `json:"appid" orm:"column(appid);size(32)"`                   // 公众号AppID
	MsgType      string    `json:"msg_type" orm:"column(msg_type);size(20)"`             // 消息类型：text/image/voice/video/location/link
	Content      string    `json:"content" orm:"column(content);type(text)"`             // 消息内容
	MediaID      string    `json:"media_id" orm:"column(media_id);size(100)"`            // 媒体ID
	PicURL       string    `json:"pic_url" orm:"column(pic_url);size(500)"`              // 图片URL
	Format       string    `json:"format" orm:"column(format);size(20)"`                 // 语音格式
	Recognition  string    `json:"recognition" orm:"column(recognition);type(text)"`     // 语音识别结果
	LocationX    float64   `json:"location_x" orm:"column(location_x)"`                  // 地理位置纬度
	LocationY    float64   `json:"location_y" orm:"column(location_y)"`                  // 地理位置经度
	Scale        float64   `json:"scale" orm:"column(scale)"`                            // 地图缩放
	Label        string    `json:"label" orm:"column(label);size(200)"`                  // 地理位置信息
	Title        string    `json:"title" orm:"column(title);size(200)"`                  // 链接标题
	Description  string    `json:"description" orm:"column(description);type(text)"`     // 链接描述
	URL          string    `json:"url" orm:"column(url);size(500)"`                      // 链接URL
	Duration     int       `json:"duration" orm:"column(duration);default(0)"`           // 语音/视频时长（秒）
	SenderType   int8      `json:"sender_type" orm:"column(sender_type);default(1)"`     // 发送者类型：1-用户，2-客服，3-系统
	SenderID     string    `json:"sender_id" orm:"column(sender_id);size(64)"`           // 发送者ID
	ReplyToID    int64     `json:"reply_to_id" orm:"column(reply_to_id);default(0)"`     // 回复的消息ID
	IsRead       bool      `json:"is_read" orm:"column(is_read);default(false)"`         // 是否已读
	IsReplied    bool      `json:"is_replied" orm:"column(is_replied);default(false)"`   // 是否已回复
	ReplyType    string    `json:"reply_type" orm:"column(reply_type);size(20)"`         // 回复类型
	ReplyContent string    `json:"reply_content" orm:"column(reply_content);type(text)"` // 回复内容
	SentAt       time.Time `json:"sent_at" orm:"column(sent_at)"`                        // 发送时间
	ReadAt       time.Time `json:"read_at" orm:"column(read_at);null"`                   // 读取时间
	CreatedAt    time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (ConversationMessage) TableName() string {
	return "wechat_conversation_message"
}

// ConversationException 对话异常记录表
type ConversationException struct {
	ID            int64     `json:"id" orm:"column(id);auto"`                               // 主键ID
	SessionID     string    `json:"session_id" orm:"column(session_id);size(64)"`           // 会话ID
	OpenID        string    `json:"openid" orm:"column(openid);size(64)"`                   // 用户OpenID
	ExceptionType int8      `json:"exception_type" orm:"column(exception_type);default(1)"` // 异常类型：1-消息发送失败，2-超时，3-系统错误，4-用户投诉
	Level         int8      `json:"level" orm:"column(level);default(1)"`                   // 严重等级：1-低，2-中，3-高
	Content       string    `json:"content" orm:"column(content);type(text)"`               // 异常描述
	ErrorCode     string    `json:"error_code" orm:"column(error_code);size(50)"`           // 错误码
	ErrorMsg      string    `json:"error_msg" orm:"column(error_msg);type(text)"`           // 错误信息
	StackTrace    string    `json:"stack_trace" orm:"column(stack_trace);type(text)"`       // 堆栈信息
	Context       string    `json:"context" orm:"column(context);type(text)"`               // 上下文信息
	Status        int8      `json:"status" orm:"column(status);default(0)"`                 // 处理状态：0-待处理，1-处理中，2-已解决，3-已忽略
	HandlerID     string    `json:"handler_id" orm:"column(handler_id);size(64)"`           // 处理人ID
	HandleNote    string    `json:"handle_note" orm:"column(handle_note);type(text)"`       // 处理备注
	HandledAt     time.Time `json:"handled_at" orm:"column(handled_at);null"`               // 处理时间
	CreatedAt     time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (ConversationException) TableName() string {
	return "wechat_conversation_exception"
}

// 会话类型常量
const (
	SessionTypeCustomer = 1 // 客服会话
	SessionTypeAI       = 2 // 智能会话
)

// 会话状态常量
const (
	SessionStatusClosed  = 0 // 已关闭
	SessionStatusActive  = 1 // 进行中
	SessionStatusWaiting = 2 // 等待中
)

// 消息发送者类型常量
const (
	SenderTypeUser   = 1 // 用户
	SenderTypeStaff  = 2 // 客服
	SenderTypeSystem = 3 // 系统
)

// 异常类型常量
const (
	ExceptionSendFailed  = 1 // 消息发送失败
	ExceptionTimeout     = 2 // 超时
	ExceptionSystemError = 3 // 系统错误
	ExceptionComplaint   = 4 // 用户投诉
)

// 异常等级常量
const (
	ExceptionLevelLow    = 1 // 低
	ExceptionLevelMedium = 2 // 中
	ExceptionLevelHigh   = 3 // 高
)

// 异常状态常量
const (
	ExceptionPending  = 0 // 待处理
	ExceptionHandling = 1 // 处理中
	ExceptionResolved = 2 // 已解决
	ExceptionIgnored  = 3 // 已忽略
)
