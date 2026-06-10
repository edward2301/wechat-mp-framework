package models

import "time"

// WechatPayOrder 微信支付订单
type WechatPayOrder struct {
	ID            int64      `json:"id" orm:"column(id);auto"`
	OutTradeNo    string     `json:"out_trade_no" orm:"column(out_trade_no);size(64);unique"`
	TransactionID string     `json:"transaction_id" orm:"column(transaction_id);size(64)"` // 微信支付订单号
	OpenID        string     `json:"openid" orm:"column(openid);size(64)"`
	AppID         string     `json:"appid" orm:"column(appid);size(32)"`
	MchID         string     `json:"mch_id" orm:"column(mch_id);size(32)"`
	TotalFee      int        `json:"total_fee" orm:"column(total_fee)"`        // 金额（分）
	FeeType       string     `json:"fee_type" orm:"column(fee_type);size(10)"` // 货币类型（CNY）
	Body          string     `json:"body" orm:"column(body);size(200)"`
	Status        string     `json:"status" orm:"column(status);size(20)"`         // NOTPAY/SUCCESS/REFUND/CLOSED
	TradeType     string     `json:"trade_type" orm:"column(trade_type);size(20)"` // JSAPI/NATIVE
	PrepayID      string     `json:"prepay_id" orm:"column(prepay_id);size(100)"`
	CodeURL       string     `json:"code_url" orm:"column(code_url);size(200)"` // NATIVE 模式二维码链接
	NotifyData    string     `json:"notify_data" orm:"column(notify_data);type(text);null"`
	PaidAt        *time.Time `json:"paid_at" orm:"column(paid_at);null;type(timestamp)"`
	CreatedAt     time.Time  `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time  `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 表名
func (WechatPayOrder) TableName() string {
	return "wechat_pay_order"
}
