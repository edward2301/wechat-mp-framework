// Package models 群发消息数据模型
package models

import "time"

// MassSendRecord 群发消息记录表
type MassSendRecord struct {
	ID            int64     `json:"id" orm:"column(id);auto"`                                // 主键ID
	MsgType       string    `json:"msg_type" orm:"column(msg_type);size(20)"`                // 消息类型：text/news/image/voice/video
	Content       string    `json:"content" orm:"column(content);type(text)"`                // 消息内容（文本或素材ID）
	MediaID       string    `json:"media_id" orm:"column(media_id);size(100)"`               // 素材ID（图文/图片/语音/视频）
	Title         string    `json:"title" orm:"column(title);size(200)"`                     // 标题（图文消息）
	Description   string    `json:"description" orm:"column(description);size(500)"`         // 描述
	ThumbMediaID  string    `json:"thumb_media_id" orm:"column(thumb_media_id);size(100)"`   // 缩略图素材ID
	FilterTagID   int64     `json:"filter_tag_id" orm:"column(filter_tag_id);default(0)"`    // 筛选标签ID（0表示全部用户）
	FilterTagName string    `json:"filter_tag_name" orm:"column(filter_tag_name);size(100)"` // 筛选标签名称
	SendToAll     bool      `json:"send_to_all" orm:"column(send_to_all)"`                   // 是否发送给全部用户
	SendCount     int64     `json:"send_count" orm:"column(send_count);default(0)"`          // 发送成功数量
	FilterCount   int64     `json:"filter_count" orm:"column(filter_count);default(0)"`      // 过滤数量
	ErrorCount    int64     `json:"error_count" orm:"column(error_count);default(0)"`        // 发送失败数量
	TotalCount    int64     `json:"total_count" orm:"column(total_count);default(0)"`        // 目标用户总数
	MsgID         string    `json:"msg_id" orm:"column(msg_id);size(100)"`                   // 微信返回的消息ID
	MsgDataID     string    `json:"msg_data_id" orm:"column(msg_data_id);size(50)"`          // 消息数据ID
	Status        int8      `json:"status" orm:"column(status);default(0)"`                  // 状态：0-待发送，1-发送中，2-已发送，3-发送失败，4-已撤回
	ErrorMsg      string    `json:"error_msg" orm:"column(error_msg);size(500)"`             // 错误信息
	ScheduledAt   time.Time `json:"scheduled_at" orm:"column(scheduled_at)"`                 // 定时发送时间
	SentAt        time.Time `json:"sent_at" orm:"column(sent_at)"`                           // 实际发送时间
	AppID         string    `json:"appid" orm:"column(appid);size(32)"`                      // 公众号AppID
	CreatedAt     time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (MassSendRecord) TableName() string {
	return "wechat_mass_send_record"
}

// 群发消息状态常量
const (
	MassSendStatusPending  int8 = 0 // 待发送
	MassSendStatusSending  int8 = 1 // 发送中
	MassSendStatusSent     int8 = 2 // 已发送
	MassSendStatusFailed   int8 = 3 // 发送失败
	MassSendStatusCanceled int8 = 4 // 已撤回
)

// 群发消息类型常量
const (
	MassSendMsgTypeText  string = "text"  // 文本消息
	MassSendMsgTypeImage string = "image" // 图片消息
	MassSendMsgTypeVoice string = "voice" // 语音消息
	MassSendMsgTypeVideo string = "video" // 视频消息
	MassSendMsgTypeNews  string = "news"  // 图文消息
)

// 群发速度常量
const (
	MassSendSpeedInstant int = 0 // 即时发送（速度无限制）
	MassSendSpeedFast    int = 1 // 高速（10000/分钟）
	MassSendSpeedNormal  int = 2 // 正常（1000/分钟）
	MassSendSpeedSlow    int = 3 // 慢速（500/分钟）
)
