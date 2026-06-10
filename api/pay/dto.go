// Package pay 支付管理 DTO
package pay

// ============================================================
// 支付管理 DTO
// ============================================================

// CreateOrderRequest 统一下单请求
type CreateOrderRequest struct {
	Body       string `json:"body" valid:"Required"`
	OutTradeNo string `json:"out_trade_no" valid:"Required"`
	TotalFee   int    `json:"total_fee" valid:"Required"`
	OpenID     string `json:"openid" valid:"Required"`
	TradeType  string `json:"trade_type"`
	SpbillIP   string `json:"spbill_ip"`
	SignType   string `json:"sign_type"`
}

// CreateOrderResponse 统一下单响应
type CreateOrderResponse struct {
	PrepayID    string          `json:"prepay_id"`
	TradeType   string          `json:"trade_type"`
	CodeURL     string          `json:"code_url,omitempty"`
	JSAPIConfig *JSAPIConfigDTO `json:"jsapi_config,omitempty"`
}

// JSAPIConfigDTO 前端 JSAPI 支付参数
type JSAPIConfigDTO struct {
	AppID     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

// QueryOrderRequest 查询订单请求
type QueryOrderRequest struct {
	OutTradeNo string `json:"out_trade_no" valid:"Required"`
}

// QueryOrderResponse 查询订单响应
type QueryOrderResponse struct {
	TradeState    string `json:"trade_state"`
	TradeStateDes string `json:"trade_state_desc"`
	OpenID        string `json:"openid"`
}

// CloseOrderRequest 关闭订单请求
type CloseOrderRequest struct {
	OutTradeNo string `json:"out_trade_no" valid:"Required"`
}

// RefundRequestDTO 退款请求
type RefundRequestDTO struct {
	OutTradeNo  string `json:"out_trade_no" valid:"Required"`
	OutRefundNo string `json:"out_refund_no" valid:"Required"`
	TotalFee    int    `json:"total_fee" valid:"Required"`
	RefundFee   int    `json:"refund_fee" valid:"Required"`
	NotifyURL   string `json:"notify_url"`
}

// RefundResponse 退款响应
type RefundResponse struct {
	TransactionID string `json:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no"`
	OutRefundNo   string `json:"out_refund_no"`
	RefundID      string `json:"refund_id"`
	RefundFee     int    `json:"refund_fee"`
	TotalFee      int    `json:"total_fee"`
}

// QueryRefundRequest 查询退款请求
type QueryRefundRequest struct {
	OutTradeNo string `json:"out_trade_no" valid:"Required"`
}

// QueryRefundResponse 查询退款响应
type QueryRefundResponse struct {
	TransactionID string       `json:"transaction_id"`
	OutTradeNo    string       `json:"out_trade_no"`
	RefundCount   int          `json:"refund_count"`
	Refunds       []RefundItem `json:"refunds"`
}

// RefundItem 退款项
type RefundItem struct {
	OutRefundNo  string `json:"out_refund_no"`
	RefundID     string `json:"refund_id"`
	RefundFee    int    `json:"refund_fee"`
	RefundStatus string `json:"refund_status"`
}

// ============================================================
// 企业付款到零钱 DTO
// ============================================================

// TransferRequestDTO 企业付款请求
type TransferRequestDTO struct {
	PartnerTradeNo string `json:"partner_trade_no" valid:"Required"`
	OpenID         string `json:"openid" valid:"Required"`
	Amount         int    `json:"amount" valid:"Required"`
	Desc           string `json:"desc" valid:"Required"`
	CheckName      string `json:"check_name" valid:"Required"`
	ReUserName     string `json:"re_user_name"`
	SpbillIP       string `json:"spbill_ip"`
}

// TransferResponse 企业付款响应
type TransferResponse struct {
	PartnerTradeNo string `json:"partner_trade_no"`
	PaymentNo      string `json:"payment_no"`
	PaymentTime    string `json:"payment_time"`
}

// QueryTransferRequestDTO 查询企业付款请求
type QueryTransferRequestDTO struct {
	PartnerTradeNo string `json:"partner_trade_no" valid:"Required"`
}

// QueryTransferResponse 查询企业付款响应
type QueryTransferResponse struct {
	Status         string `json:"status"`
	OpenID         string `json:"openid"`
	TransferTime   string `json:"transfer_time"`
	TransferAmount int    `json:"transfer_amount"`
	TransferRemark string `json:"transfer_remark"`
	PaymentNo      string `json:"payment_no"`
	PartnerTradeNo string `json:"partner_trade_no"`
}

// ============================================================
// 微信分账 DTO
// ============================================================

// ProfitSharingReceiverDTO 分账接收方
type ProfitSharingReceiverDTO struct {
	Type        string `json:"type" valid:"Required"`
	Account     string `json:"account" valid:"Required"`
	Amount      int    `json:"amount" valid:"Required"`
	Description string `json:"description" valid:"Required"`
}

// ProfitSharingRequestDTO 请求单次分账
type ProfitSharingRequestDTO struct {
	TransactionID string                     `json:"transaction_id" valid:"Required"`
	OutOrderNo    string                     `json:"out_order_no" valid:"Required"`
	Receivers     []ProfitSharingReceiverDTO `json:"receivers" valid:"Required"`
}

// ProfitSharingResponse 分账结果
type ProfitSharingResponse struct {
	TransactionID string                     `json:"transaction_id"`
	OutOrderNo    string                     `json:"out_order_no"`
	OrderID       string                     `json:"order_id"`
	Receivers     []ProfitSharingReceiverDTO `json:"receivers"`
}

// QueryProfitSharingRequest 查询分账请求
type QueryProfitSharingRequest struct {
	TransactionID string `json:"transaction_id" valid:"Required"`
	OutOrderNo    string `json:"out_order_no" valid:"Required"`
}

// QueryProfitSharingResponse 查询分账响应
type QueryProfitSharingResponse struct {
	TransactionID string                     `json:"transaction_id"`
	OutOrderNo    string                     `json:"out_order_no"`
	OrderID       string                     `json:"order_id"`
	Status        string                     `json:"status"`
	CloseReason   string                     `json:"close_reason"`
	Amount        int                        `json:"amount"`
	Receivers     []ProfitSharingReceiverDTO `json:"receivers"`
}

// ProfitSharingReceiverConfigDTO 分账接收方配置
type ProfitSharingReceiverConfigDTO struct {
	Type         string `json:"type" valid:"Required"`
	Account      string `json:"account" valid:"Required"`
	Name         string `json:"name"`
	RelationType string `json:"relation_type"`
}

// AddReceiverRequestDTO 添加分账接收方请求
type AddReceiverRequestDTO struct {
	Receiver *ProfitSharingReceiverConfigDTO `json:"receiver" valid:"Required"`
}

// AddReceiverResponseDTO 添加分账接收方响应
type AddReceiverResponseDTO struct {
	Receiver *ProfitSharingReceiverConfigDTO `json:"receiver"`
}

// RemoveReceiverRequestDTO 删除分账接收方请求
type RemoveReceiverRequestDTO struct {
	Receiver *ProfitSharingReceiverConfigDTO `json:"receiver" valid:"Required"`
}

// RemoveReceiverResponseDTO 删除分账接收方响应
type RemoveReceiverResponseDTO struct {
	Receiver *ProfitSharingReceiverConfigDTO `json:"receiver"`
}

// ProfitSharingReturnRequestDTO 分账回退请求
type ProfitSharingReturnRequestDTO struct {
	OrderID           string `json:"order_id"`
	OutOrderNo        string `json:"out_order_no" valid:"Required"`
	OutReturnNo       string `json:"out_return_no" valid:"Required"`
	ReturnAccountType string `json:"return_account_type" valid:"Required"`
	ReturnAccount     string `json:"return_account" valid:"Required"`
	ReturnAmount      int    `json:"return_amount" valid:"Required"`
	Description       string `json:"description" valid:"Required"`
}

// ProfitSharingReturnResponseDTO 分账回退响应
type ProfitSharingReturnResponseDTO struct {
	OrderID           string `json:"order_id"`
	OutOrderNo        string `json:"out_order_no"`
	OutReturnNo       string `json:"out_return_no"`
	ReturnAccountType string `json:"return_account_type"`
	ReturnAccount     string `json:"return_account"`
	ReturnAmount      int    `json:"return_amount"`
	Status            string `json:"status"`
	Description       string `json:"description"`
}
