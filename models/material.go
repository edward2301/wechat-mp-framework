// Package models 微信素材管理模型
package models

import "time"

// Material 素材表
type Material struct {
	ID           int64      `json:"id" orm:"column(id);auto;pk"`                          // 主键ID
	MediaID      string     `json:"media_id" orm:"column(media_id);size(100);unique"`     // 微信素材ID
	Name         string     `json:"name" orm:"column(name);size(200)"`                    // 素材名称
	MediaType    string     `json:"media_type" orm:"column(media_type);size(20)"`         // 素材类型：image/video/voice/news/thumb
	IsTemporary  bool       `json:"is_temporary" orm:"column(is_temporary);default(false)"` // 是否临时素材（默认 false = 永久素材）
	ExpiresAt    *time.Time `json:"expires_at,omitempty" orm:"column(expires_at);null"`   // 临时素材过期时间（3天后）
	URL          string     `json:"url" orm:"column(url);size(500)"`                      // 永久素材URL
	ThumbURL     string     `json:"thumb_url" orm:"column(thumb_url);size(500)"`          // 缩略图URL
	LocalPath    string     `json:"local_path" orm:"column(local_path);size(500)"`        // 本地存储路径
	Title        string     `json:"title" orm:"column(title);size(200)"`                  // 标题（视频/图文）
	Description  string     `json:"description" orm:"column(description);type(text)"`     // 描述（视频）
	Introduction string     `json:"introduction" orm:"column(introduction);type(text)"`   // 简介（视频）
	FileSize     int64      `json:"file_size" orm:"column(file_size);default(0)"`         // 文件大小（字节）
	Width        int        `json:"width" orm:"column(width);default(0)"`                 // 宽度（图片）
	Height       int        `json:"height" orm:"column(height);default(0)"`               // 高度（图片）
	Duration     int        `json:"duration" orm:"column(duration);default(0)"`           // 时长（语音/视频，秒）
	ArticleCount int        `json:"article_count" orm:"column(article_count);default(0)"` // 文章数量（图文）
	AppID        string     `json:"appid" orm:"column(appid);size(32)"`                   // 公众号AppID
	UpdateTime   time.Time  `json:"update_time" orm:"column(update_time)"`                // 微信服务器更新时间
	CreatedAt    time.Time  `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (Material) TableName() string {
	return "wechat_material"
}

// MediaTypeImage 图片
const MediaTypeImage = "image"

// MediaTypeVideo 视频
const MediaTypeVideo = "video"

// MediaTypeVoice 语音
const MediaTypeVoice = "voice"

// MediaTypeNews 图文
const MediaTypeNews = "news"

// MediaTypeThumb 缩略图
const MediaTypeThumb = "thumb"
