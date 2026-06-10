// Package models 数据模型
package models

import "time"

// ============================================================
// 微信消息模型
// ============================================================

// WechatMessage 微信消息记录表
type WechatMessage struct {
	ID            int64     `json:"id" orm:"column(id);auto"`
	MsgID         string    `json:"msgid" orm:"column(msg_id);size(64)"`                   // 消息ID（字符串，兼容事件消息无 MsgId 的场景）
	ToUserName    string    `json:"tousername" orm:"column(to_username);size(64)"`         // 开发者微信号
	FromUserName  string    `json:"fromusername" orm:"column(from_username);size(64)"`     // 发送方账号（OpenID）
	CreateTime    int64     `json:"create_time" orm:"column(create_time);default(0)"`      // 微信原始时间戳（Unix秒，用于去重/时序分析）
	MsgType       string    `json:"msgtype" orm:"column(msg_type);size(20)"`               // 消息类型
	Content       string    `json:"content" orm:"column(content);type(text)"`              // 消息内容
	MediaID       string    `json:"mediaid" orm:"column(media_id);size(100)"`              // 媒体ID
	ThumbMediaID  string    `json:"thumb_media_id" orm:"column(thumb_media_id);size(100)"` // 缩略图媒体ID（视频/小视频消息）
	PicURL        string    `json:"picurl" orm:"column(pic_url);size(500)"`                // 图片链接
	Format        string    `json:"format" orm:"column(format);size(20)"`                  // 语音格式
	Recognition   string    `json:"recognition" orm:"column(recognition);size(500)"`       // 语音识别结果
	LocationX     float64   `json:"location_x" orm:"column(location_x);default(0)"`        // 地理位置X坐标
	LocationY     float64   `json:"location_y" orm:"column(location_y);default(0)"`        // 地理位置Y坐标
	Scale         float64   `json:"scale" orm:"column(scale);default(0)"`                  // 缩放级别
	Label         string    `json:"label" orm:"column(label);size(200)"`                   // 地理位置标签
	Title         string    `json:"title" orm:"column(title);size(200)"`                   // 消息标题
	Description   string    `json:"description" orm:"column(description);type(text)"`      // 消息描述
	URL           string    `json:"url" orm:"column(url);size(500)"`                       // 消息链接
	Event         string    `json:"event" orm:"column(event);size(50)"`                    // 事件类型
	EventKey      string    `json:"eventkey" orm:"column(event_key);size(128)"`            // 事件KEY值
	Ticket        string    `json:"ticket" orm:"column(ticket);size(200)"`                 // 二维码ticket
	Latitude      float64   `json:"latitude" orm:"column(latitude);default(0)"`            // 地理位置纬度
	Longitude     float64   `json:"longitude" orm:"column(longitude);default(0)"`          // 地理位置经度
	Precision     float64   `json:"precision" orm:"column(precision);default(0)"`          // 地理位置精度
	Status        string    `json:"status" orm:"column(status);size(50)"`                  // 模板消息发送状态（事件回调）
	Processed     int8      `json:"processed" orm:"column(processed);default(0)"`          // 处理状态：0-未处理，1-已处理
	ProcessResult string    `json:"process_result" orm:"column(process_result);size(500)"` // 处理结果
	CreatedAt     time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (WechatMessage) TableName() string {
	return "wechat_message"
}

// WechatReplyMessage 微信回复消息记录表
type WechatReplyMessage struct {
	ID        int64     `json:"id" orm:"column(id);auto"`
	ToUser    string    `json:"touser" orm:"column(to_user);size(64)"`         // 接收方账号（用户OpenID）
	FromUser  string    `json:"fromuser" orm:"column(from_user);size(64)"`     // 发送方账号（公众号）
	MsgType   string    `json:"msgtype" orm:"column(msg_type);size(20)"`       // 消息类型
	Content   string    `json:"content" orm:"column(content);type(text)"`      // 消息内容
	InReplyTo string    `json:"inreplyto" orm:"column(in_reply_to);size(100)"` // 回复的消息ID
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (WechatReplyMessage) TableName() string {
	return "wechat_reply_message"
}
