package models

import "time"

// WechatPayProfitSharing 微信支付分账记录
type WechatPayProfitSharing struct {
	ID            int64     `json:"id" orm:"column(id);auto"`
	TransactionID string    `json:"transaction_id" orm:"column(transaction_id);size(64)"`
	OutOrderNo    string    `json:"out_order_no" orm:"column(out_order_no);size(64);unique"`
	OrderID       string    `json:"order_id" orm:"column(order_id);size(64)"`
	AppID         string    `json:"appid" orm:"column(appid);size(32)"`
	MchID         string    `json:"mch_id" orm:"column(mch_id);size(32)"`
	Amount        int       `json:"amount" orm:"column(amount)"`
	Description   string    `json:"description" orm:"column(description);size(200)"`
	Status        string    `json:"status" orm:"column(status);size(20)"`              // PROCESSING/SUCCESS/CLOSED
	Receivers     string    `json:"receivers" orm:"column(receivers);type(text);null"` // JSON
	CreatedAt     time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 表名
func (WechatPayProfitSharing) TableName() string {
	return "wechat_pay_profit_sharing"
}
