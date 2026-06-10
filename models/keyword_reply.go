// Package models 微信关键词回复模型
package models

import "time"

// KeywordReply 关键词回复表
type KeywordReply struct {
	ID          int64     `json:"id" orm:"column(id);auto"`                         // 主键ID
	Keyword     string    `json:"keyword" orm:"column(keyword);size(100)"`          // 关键词
	MatchType   int8      `json:"match_type" orm:"column(match_type);default(1)"`   // 匹配类型：1-精确匹配，2-模糊匹配
	ReplyType   string    `json:"reply_type" orm:"column(reply_type);size(20)"`     // 回复类型：text/news/image/voice/video
	Content     string    `json:"content" orm:"column(content);type(text)"`         // 回复内容（文本）
	MediaID     string    `json:"media_id" orm:"column(media_id);size(100)"`        // 素材ID（图文/图片/语音/视频）
	Title       string    `json:"title" orm:"column(title);size(200)"`              // 标题（图文）
	Description string    `json:"description" orm:"column(description);type(text)"` // 描述（图文）
	PicURL      string    `json:"pic_url" orm:"column(pic_url);size(500)"`          // 图片URL（图文）
	URL         string    `json:"url" orm:"column(url);size(500)"`                  // 链接URL（图文）
	SortOrder   int       `json:"sort_order" orm:"column(sort_order);default(0)"`   // 排序
	Status      int8      `json:"status" orm:"column(status);default(1)"`           // 状态：0-禁用，1-启用
	HitCount    int64     `json:"hit_count" orm:"column(hit_count);default(0)"`     // 命中次数
	AppID       string    `json:"appid" orm:"column(appid);size(32)"`               // 公众号AppID
	CreatedAt   time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt   time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (KeywordReply) TableName() string {
	return "wechat_keyword_reply"
}

// MatchTypeExact 精确匹配
const MatchTypeExact = 1

// MatchTypeFuzzy 模糊匹配
const MatchTypeFuzzy = 2
