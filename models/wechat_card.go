package models

import "time"

// WechatCard 微信卡券
type WechatCard struct {
	ID        int64     `json:"id" orm:"column(id);auto"`
	CardID    string    `json:"card_id" orm:"column(card_id);size(64);unique"`
	CardType  string    `json:"card_type" orm:"column(card_type);size(32)"`
	CardInfo  string    `json:"card_info" orm:"column(card_info);type(text)"` // 卡券完整 JSON
	Status    string    `json:"status" orm:"column(status);size(20)"`
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 表名
func (WechatCard) TableName() string {
	return "wechat_card"
}
