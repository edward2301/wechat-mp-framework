// Package models 数据模型
package models

import "time"

// ============================================================
// 微信菜单模型
// ============================================================

// WechatMenu 菜单配置表
type WechatMenu struct {
	ID          int64     `json:"id" orm:"column(id);auto"`
	MenuName    string    `json:"menu_name" orm:"column(menu_name);size(50)"`          // 菜单名称
	MenuType    string    `json:"menu_type" orm:"column(menu_type);size(20)"`          // click/view/miniprogram等
	MenuKey     string    `json:"menu_key" orm:"column(menu_key);size(128)"`           // 菜单KEY（click类型）
	MenuURL     string    `json:"menu_url" orm:"column(menu_url);size(500)"`           // 网页链接（view类型）
	AppID       string    `json:"appid" orm:"column(appid);size(50)"`                  // 小程序appid
	PagePath    string    `json:"pagepath" orm:"column(pagepath);size(200)"`           // 小程序页面路径
	MediaID     string    `json:"media_id" orm:"column(media_id);size(100)"`           // 素材ID（media_id类型）
	NotifyMsg   string    `json:"notify_msg" orm:"column(notify_msg);size(200)"`       // 消息通知内容
	ParentID    int64     `json:"parent_id" orm:"column(parent_id);default(0)"`        // 父菜单ID（0为顶级）
	SortOrder   int       `json:"sort_order" orm:"column(sort_order);default(0)"`      // 排序（越小越靠前）
	Status      int8      `json:"status" orm:"column(status);default(1)"`              // 状态：0-禁用，1-启用
	IsPublished int8      `json:"is_published" orm:"column(is_published);default(0)"`  // 是否已发布到微信
	MatchRule   string    `json:"match_rule" orm:"column(match_rule);type(text);null"` // 个性化菜单匹配规则（JSON）
	CreatedAt   time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt   time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (WechatMenu) TableName() string {
	return "wechat_menu"
}

// MenuButton 微信菜单按钮结构（用于API请求）
type MenuButton struct {
	Type      string       `json:"type,omitempty"`       // 菜单类型
	Name      string       `json:"name"`                 // 菜单名称
	Key       string       `json:"key,omitempty"`        // 菜单KEY
	URL       string       `json:"url,omitempty"`        // 网页链接
	AppID     string       `json:"appid,omitempty"`      // 小程序appid
	PagePath  string       `json:"pagepath,omitempty"`   // 小程序页面路径
	MediaID   string       `json:"media_id,omitempty"`   // 素材ID
	SubButton []MenuButton `json:"sub_button,omitempty"` // 子菜单
}

// WechatMenuRequest 创建/更新菜单请求
type WechatMenuRequest struct {
	MenuName  string `json:"menu_name"`
	MenuType  string `json:"menu_type"`
	MenuKey   string `json:"menu_key,omitempty"`
	MenuURL   string `json:"menu_url,omitempty"`
	AppID     string `json:"appid,omitempty"`
	PagePath  string `json:"pagepath,omitempty"`
	MediaID   string `json:"media_id,omitempty"`
	NotifyMsg string `json:"notify_msg,omitempty"`
	ParentID  int64  `json:"parent_id,omitempty"`
	SortOrder int    `json:"sort_order,omitempty"`
	Status    int8   `json:"status,omitempty"`
}
