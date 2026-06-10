// Package models 数据模型
package models

import "time"

// ============================================================
// 微信用户模型（PostgreSQL + ORM 存储）
// ============================================================

// WechatUserInfo 微信用户信息
type WechatUserInfo struct {
	BaseModel       `json:",inline"`
	OpenID          string `json:"openid" orm:"column(openid);size(100);unique"`               // 微信 OpenID（唯一索引）
	UnionID         string `json:"unionid" orm:"column(unionid);size(100);null"`               // 微信 UnionID
	AppID           string `json:"appid" orm:"column(appid);size(100)"`                        // 所属公众号 APPID
	SubscribeStatus int8   `json:"subscribe_status" orm:"column(subscribe_status);default(0)"` // 1=已关注, 0=未关注
	SubscribeTime   int64  `json:"subscribe_time" orm:"column(subscribe_time);default(0)"`     // 关注 Unix 时间戳
	UnsubscribeTime int64  `json:"unsubscribe_time" orm:"column(unsubscribe_time);default(0)"` // 取关 Unix 时间戳
	Remark          string `json:"remark" orm:"column(remark);size(255);null"`                 // 备注名称
	BlacklistStatus int8   `json:"blacklist_status" orm:"column(blacklist_status);default(0)"` // 1=已拉黑, 0=未拉黑
	Source          string `json:"source" orm:"column(source);size(50);null"`                  // 关注来源（subscribe_scene）
	QrScene         int64  `json:"qr_scene" orm:"column(qr_scene);default(0)"`                 // 二维码场景值
	QrSceneStr      string `json:"qr_scene_str" orm:"column(qr_scene_str);size(50);null"`      // 二维码场景值字符串
	Language        string `json:"language" orm:"column(language);size(20);null"`              // 用户语言
	TagIDList       []int  `json:"tagid_list" orm:"-"`                                         // 虚拟字段，从关联表查询后填充
}

// TableName 返回表名
func (WechatUserInfo) TableName() string {
	return "wechat_user_info"
}

// ============================================================
// 用户标签模型
// ============================================================

// WechatUserTag 用户标签
type WechatUserTag struct {
	BaseModel `json:",inline"`
	TagID     int64  `json:"id" orm:"column(tag_id);unique"`             // 微信标签ID（非自增，与微信保持一致）
	Name      string `json:"name" orm:"column(name);size(50)"`           // 标签名称
	Count     int    `json:"count" orm:"column(count);default(0)"`       // 标签下粉丝数
	Remark    string `json:"remark" orm:"column(remark);size(255);null"` // 标签备注
}

// TableName 返回表名
func (WechatUserTag) TableName() string {
	return "wechat_user_tags"
}

// ============================================================
// 用户-标签关联（多对多）
// ============================================================

// WechatUserTagRelation 用户标签关联
type WechatUserTagRelation struct {
	ID        int64     `json:"id" orm:"column(id);auto;pk"`
	UserID    int64     `json:"user_id" orm:"column(user_id)"` // WechatUserInfo.ID
	TagID     int64     `json:"tag_id" orm:"column(tag_id)"`   // WechatUserTag.TagID（微信标签ID）
	CreatedAt time.Time `json:"created_at" orm:"column(created_at);auto_now_add;type(datetime)"`
}

// TableName 返回表名
func (WechatUserTagRelation) TableName() string {
	return "wechat_user_tag_relations"
}

// ============================================================
// 每日用户统计
// ============================================================

// WechatUserStatDaily 每日用户统计
type WechatUserStatDaily struct {
	ID         int64  `json:"id" orm:"column(id);auto;pk"`
	Date       string `json:"date" orm:"column(date);size(10);unique"`          // 日期 YYYY-MM-DD
	NewCount   int64  `json:"new_count" orm:"column(new_count);default(0)"`     // 新增用户数
	UnsubCount int64  `json:"unsub_count" orm:"column(unsub_count);default(0)"` // 取消关注数
	// 关注来源统计（JSON 字符串存储）
	SourceStats string `json:"source_stats" orm:"column(source_stats);type(text);null"`
}

// TableName 返回表名
func (WechatUserStatDaily) TableName() string {
	return "wechat_user_stat_daily"
}
