package models

import "time"

// WechatPayTransfer 微信企业付款到零钱记录
type WechatPayTransfer struct {
	ID             int64     `json:"id" orm:"column(id);auto"`
	PartnerTradeNo string    `json:"partner_trade_no" orm:"column(partner_trade_no);size(64);unique"`
	OpenID         string    `json:"openid" orm:"column(openid);size(64)"`
	AppID          string    `json:"appid" orm:"column(appid);size(32)"`
	MchID          string    `json:"mch_id" orm:"column(mch_id);size(32)"`
	Amount         int       `json:"amount" orm:"column(amount)"`       // 金额（分）
	Desc           string    `json:"desc" orm:"column(desc);size(200)"` // 付款描述
	SpbillCreateIP string    `json:"spbill_create_ip" orm:"column(spbill_create_ip);size(32)"`
	CheckName      string    `json:"check_name" orm:"column(check_name);size(20)"`     // NO_CHECK / FORCE_CHECK
	ReUserName     string    `json:"re_user_name" orm:"column(re_user_name);size(64)"` // 收款用户姓名
	PaymentNo      string    `json:"payment_no" orm:"column(payment_no);size(64)"`     // 微信付款单号
	Status         string    `json:"status" orm:"column(status);size(20)"`             // SENDING/SENT/FAILED
	TradeTime      string    `json:"trade_time" orm:"column(trade_time);size(20)"`     // 付款成功时间
	CreatedAt      time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt      time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 表名
func (WechatPayTransfer) TableName() string {
	return "wechat_pay_transfer"
}
