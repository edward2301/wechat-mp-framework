// Package pay 微信支付服务
package pay

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
)

// ============================================================
// 微信支付服务
// 支持：统一下单、查询订单、关闭订单、支付回调、申请退款
// ============================================================

// PayConfig 微信支付配置
type PayConfig struct {
	AppID     string // 公众号 AppID
	MchID     string // 商户号
	APIKey    string // API 密钥
	CertPath  string // 证书文件路径（退款时需要）
	KeyPath   string // 证书密钥文件路径
	NotifyURL string // 支付回调地址
}

// loadPayConfig 加载支付配置
func loadPayConfig() *PayConfig {
	return &PayConfig{
		AppID:     utils.GetConfig("wechat_appid"),
		MchID:     utils.GetConfig("wechat_mch_id"),
		APIKey:    utils.GetConfig("wechat_pay_key"),
		CertPath:  utils.GetConfig("wechat_cert_path"),
		KeyPath:   utils.GetConfig("wechat_key_path"),
		NotifyURL: utils.GetConfig("wechat_pay_notify_url"),
	}
}

// ============================================================
// XML 请求/响应结构体
// ============================================================

// xmlBaseResponse 微信支付基础响应
type xmlBaseResponse struct {
	ReturnCode string `xml:"return_code"`
	ReturnMsg  string `xml:"return_msg"`
}

// xmlPayResponse 微信支付业务响应
type xmlPayResponse struct {
	ReturnCode string `xml:"return_code"`
	ReturnMsg  string `xml:"return_msg"`
	AppID      string `xml:"appid"`
	MchID      string `xml:"mch_id"`
	NonceStr   string `xml:"nonce_str"`
	Sign       string `xml:"sign"`
	ResultCode string `xml:"result_code"`
	ErrCode    string `xml:"err_code"`
	ErrCodeDes string `xml:"err_code_des"`
}

// xmlUnifiedOrderRequest 统一下单请求
type xmlUnifiedOrderRequest struct {
	XMLName        xml.Name `xml:"xml"`
	AppID          string   `xml:"appid"`
	MchID          string   `xml:"mch_id"`
	NonceStr       string   `xml:"nonce_str"`
	Sign           string   `xml:"sign"`
	Body           string   `xml:"body"`
	OutTradeNo     string   `xml:"out_trade_no"`
	TotalFee       int      `xml:"total_fee"`
	SpbillCreateIP string   `xml:"spbill_create_ip"`
	NotifyURL      string   `xml:"notify_url"`
	TradeType      string   `xml:"trade_type"`
	OpenID         string   `xml:"openid"`
	SignType       string   `xml:"sign_type"`
}

// xmlUnifiedOrderResponse 统一下单响应
type xmlUnifiedOrderResponse struct {
	xmlPayResponse
	PrepayID  string `xml:"prepay_id"`
	TradeType string `xml:"trade_type"`
	CodeURL   string `xml:"code_url"`
}

// xmlOrderQueryRequest 查询订单请求
type xmlOrderQueryRequest struct {
	XMLName    xml.Name `xml:"xml"`
	AppID      string   `xml:"appid"`
	MchID      string   `xml:"mch_id"`
	OutTradeNo string   `xml:"out_trade_no"`
	NonceStr   string   `xml:"nonce_str"`
	Sign       string   `xml:"sign"`
}

// xmlOrderQueryResponse 查询订单响应
type xmlOrderQueryResponse struct {
	xmlPayResponse
	OpenID        string `xml:"openid"`
	TradeState    string `xml:"trade_state"`      // SUCCESS—支付成功
	TradeStateDes string `xml:"trade_state_desc"` // 交易状态描述
}

// xmlCloseOrderRequest 关闭订单请求
type xmlCloseOrderRequest struct {
	XMLName    xml.Name `xml:"xml"`
	AppID      string   `xml:"appid"`
	MchID      string   `xml:"mch_id"`
	OutTradeNo string   `xml:"out_trade_no"`
	NonceStr   string   `xml:"nonce_str"`
	Sign       string   `xml:"sign"`
}

// xmlRefundRequest 退款请求
type xmlRefundRequest struct {
	XMLName     xml.Name `xml:"xml"`
	AppID       string   `xml:"appid"`
	MchID       string   `xml:"mch_id"`
	NonceStr    string   `xml:"nonce_str"`
	Sign        string   `xml:"sign"`
	SignType    string   `xml:"sign_type"`
	OutTradeNo  string   `xml:"out_trade_no"`
	OutRefundNo string   `xml:"out_refund_no"`
	TotalFee    int      `xml:"total_fee"`
	RefundFee   int      `xml:"refund_fee"`
	NotifyURL   string   `xml:"notify_url"`
}

// xmlRefundResponse 退款响应
type xmlRefundResponse struct {
	xmlPayResponse
	TransactionID string `xml:"transaction_id"`
	OutTradeNo    string `xml:"out_trade_no"`
	OutRefundNo   string `xml:"out_refund_no"`
	RefundID      string `xml:"refund_id"`
	RefundFee     int    `xml:"refund_fee"`
	TotalFee      int    `xml:"total_fee"`
}

// xmlRefundQueryRequest 查询退款请求
type xmlRefundQueryRequest struct {
	XMLName    xml.Name `xml:"xml"`
	AppID      string   `xml:"appid"`
	MchID      string   `xml:"mch_id"`
	OutTradeNo string   `xml:"out_trade_no"`
	NonceStr   string   `xml:"nonce_str"`
	Sign       string   `xml:"sign"`
}

// xmlRefundQueryResponse 查询退款响应
type xmlRefundQueryResponse struct {
	xmlPayResponse
	TransactionID     string `xml:"transaction_id"`
	OutTradeNo        string `xml:"out_trade_no"`
	RefundCount       int    `xml:"refund_count"`
	OutRefundNo0      string `xml:"out_refund_no_0"`
	RefundID0         string `xml:"refund_id_0"`
	RefundFee0        int    `xml:"refund_fee_0"`
	RefundStatus0     string `xml:"refund_status_0"`
	RefundRecvAccout0 string `xml:"refund_recv_accout_0"`
}

// ============================================================
// 对外结构体
// ============================================================

// UnifiedOrderRequest 统一下单请求
type UnifiedOrderRequest struct {
	Body           string // 商品描述
	OutTradeNo     string // 商户订单号
	TotalFee       int    // 金额（分）
	OpenID         string // 用户 OpenID
	TradeType      string // JSAPI/NATIVE，默认 JSAPI
	SpbillCreateIP string // 用户端 IP
	SignType       string // 签名类型（MD5/HMAC-SHA256）
}

// UnifiedOrderResult 统一下单结果
type UnifiedOrderResult struct {
	PrepayID    string          `json:"prepay_id"`
	TradeType   string          `json:"trade_type"`
	CodeURL     string          `json:"code_url,omitempty"`
	JSAPIConfig *JSAPIPayConfig `json:"jsapi_config,omitempty"`
}

// JSAPIPayConfig 前端 JSAPI 支付参数
type JSAPIPayConfig struct {
	AppID     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

// OrderQueryResult 查询订单结果
type OrderQueryResult struct {
	TradeState    string `json:"trade_state"`
	TradeStateDes string `json:"trade_state_desc"`
	OpenID        string `json:"openid"`
}

// RefundRequest 退款请求
type RefundRequest struct {
	OutTradeNo  string // 商户订单号
	OutRefundNo string // 商户退款单号
	TotalFee    int    // 订单金额（分）
	RefundFee   int    // 退款金额（分）
	NotifyURL   string // 退款回调地址
}

// RefundResult 退款结果
type RefundResult struct {
	TransactionID string `json:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no"`
	OutRefundNo   string `json:"out_refund_no"`
	RefundID      string `json:"refund_id"`
	RefundFee     int    `json:"refund_fee"`
	TotalFee      int    `json:"total_fee"`
}

// RefundQueryResult 查询退款结果
type RefundQueryResult struct {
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

// PayNotifyResult 支付回调通知结果
type PayNotifyResult struct {
	ReturnCode    string `json:"return_code"`
	ReturnMsg     string `json:"return_msg"`
	AppID         string `json:"appid"`
	MchID         string `json:"mch_id"`
	OutTradeNo    string `json:"out_trade_no"`
	TransactionID string `json:"transaction_id"`
	OpenID        string `json:"openid"`
	TotalFee      int    `json:"total_fee"`
	FeeType       string `json:"fee_type"`
	TimeEnd       string `json:"time_end"`
	Sign          string `json:"sign"`
}

// ============================================================
// 企业付款到零钱 XML 结构体
// ============================================================

// xmlTransfersRequest 企业付款请求（字段名与统一下单不同）
type xmlTransfersRequest struct {
	XMLName        xml.Name `xml:"xml"`
	MchAppID       string   `xml:"mch_appid"`
	MchID          string   `xml:"mchid"`
	NonceStr       string   `xml:"nonce_str"`
	Sign           string   `xml:"sign"`
	PartnerTradeNo string   `xml:"partner_trade_no"`
	OpenID         string   `xml:"openid"`
	CheckName      string   `xml:"check_name"`
	ReUserName     string   `xml:"re_user_name"`
	Amount         int      `xml:"amount"`
	Desc           string   `xml:"desc"`
	SpbillCreateIP string   `xml:"spbill_create_ip"`
}

// xmlTransfersResponse 企业付款响应
type xmlTransfersResponse struct {
	ReturnCode     string `xml:"return_code"`
	ReturnMsg      string `xml:"return_msg"`
	MchAppID       string `xml:"mch_appid"`
	MchID          string `xml:"mchid"`
	NonceStr       string `xml:"nonce_str"`
	Sign           string `xml:"sign"`
	ResultCode     string `xml:"result_code"`
	ErrCode        string `xml:"err_code"`
	ErrCodeDes     string `xml:"err_code_des"`
	PartnerTradeNo string `xml:"partner_trade_no"`
	PaymentNo      string `xml:"payment_no"`
	PaymentTime    string `xml:"payment_time"`
}

// xmlTransferQueryRequest 查询企业付款请求
type xmlTransferQueryRequest struct {
	XMLName        xml.Name `xml:"xml"`
	MchAppID       string   `xml:"mch_appid"`
	MchID          string   `xml:"mchid"`
	NonceStr       string   `xml:"nonce_str"`
	Sign           string   `xml:"sign"`
	PartnerTradeNo string   `xml:"partner_trade_no"`
}

// xmlTransferQueryResponse 查询企业付款响应
type xmlTransferQueryResponse struct {
	ReturnCode     string `xml:"return_code"`
	ReturnMsg      string `xml:"return_msg"`
	MchAppID       string `xml:"mch_appid"`
	MchID          string `xml:"mchid"`
	NonceStr       string `xml:"nonce_str"`
	Sign           string `xml:"sign"`
	ResultCode     string `xml:"result_code"`
	ErrCode        string `xml:"err_code"`
	ErrCodeDes     string `xml:"err_code_des"`
	PartnerTradeNo string `xml:"partner_trade_no"`
	PaymentNo      string `xml:"payment_no"`
	Status         string `xml:"status"`
	OpenID         string `xml:"openid"`
	TransferTime   string `xml:"transfer_time"`
	TransferAmount int    `xml:"transfer_amount"`
	TransferRemark string `xml:"transfer_remark"`
}

// ============================================================
// 微信支付分账 XML 结构体
// ============================================================

// xmlProfitSharingRequest 请求单次分账
type xmlProfitSharingRequest struct {
	XMLName       xml.Name `xml:"xml"`
	AppID         string   `xml:"appid"`
	MchID         string   `xml:"mchid"`
	NonceStr      string   `xml:"nonce_str"`
	Sign          string   `xml:"sign"`
	TransactionID string   `xml:"transaction_id"`
	OutOrderNo    string   `xml:"out_order_no"`
	Receivers     string   `xml:"receivers"`
}

// xmlProfitSharingResponse 单次分账响应
type xmlProfitSharingResponse struct {
	xmlPayResponse
	TransactionID string `xml:"transaction_id"`
	OutOrderNo    string `xml:"out_order_no"`
	OrderID       string `xml:"order_id"`
	Receivers     string `xml:"receivers"`
}

// xmlProfitSharingQueryRequest 查询分账结果请求
type xmlProfitSharingQueryRequest struct {
	XMLName       xml.Name `xml:"xml"`
	AppID         string   `xml:"appid"`
	MchID         string   `xml:"mchid"`
	NonceStr      string   `xml:"nonce_str"`
	Sign          string   `xml:"sign"`
	TransactionID string   `xml:"transaction_id"`
	OutOrderNo    string   `xml:"out_order_no"`
}

// xmlProfitSharingQueryResponse 查询分账结果响应
type xmlProfitSharingQueryResponse struct {
	xmlPayResponse
	TransactionID string `xml:"transaction_id"`
	OutOrderNo    string `xml:"out_order_no"`
	OrderID       string `xml:"order_id"`
	Status        string `xml:"status"`
	CloseReason   string `xml:"close_reason"`
	Amount        int    `xml:"amount"`
	Receivers     string `xml:"receivers"`
}

// xmlProfitSharingReceiverRequest 添加/删除分账接收方请求
type xmlProfitSharingReceiverRequest struct {
	XMLName  xml.Name `xml:"xml"`
	AppID    string   `xml:"appid"`
	MchID    string   `xml:"mchid"`
	NonceStr string   `xml:"nonce_str"`
	Sign     string   `xml:"sign"`
	Receiver string   `xml:"receiver"`
}

// xmlProfitSharingReceiverResponse 添加/删除分账接收方响应
type xmlProfitSharingReceiverResponse struct {
	xmlPayResponse
	Receiver string `xml:"receiver"`
}

// xmlProfitSharingReturnRequest 分账回退请求
type xmlProfitSharingReturnRequest struct {
	XMLName           xml.Name `xml:"xml"`
	AppID             string   `xml:"appid"`
	MchID             string   `xml:"mchid"`
	NonceStr          string   `xml:"nonce_str"`
	Sign              string   `xml:"sign"`
	OrderID           string   `xml:"order_id"`
	OutOrderNo        string   `xml:"out_order_no"`
	OutReturnNo       string   `xml:"out_return_no"`
	ReturnAccountType string   `xml:"return_account_type"`
	ReturnAccount     string   `xml:"return_account"`
	ReturnAmount      int      `xml:"return_amount"`
	Description       string   `xml:"description"`
}

// xmlProfitSharingReturnResponse 分账回退响应
type xmlProfitSharingReturnResponse struct {
	xmlPayResponse
	OrderID           string `xml:"order_id"`
	OutOrderNo        string `xml:"out_order_no"`
	OutReturnNo       string `xml:"out_return_no"`
	ReturnAccountType string `xml:"return_account_type"`
	ReturnAccount     string `xml:"return_account"`
	ReturnAmount      int    `xml:"return_amount"`
	Status            string `xml:"status"`
	Description       string `xml:"description"`
}

// ============================================================
// 企业付款到零钱 对外结构体
// ============================================================

// TransferRequest 企业付款请求
type TransferRequest struct {
	PartnerTradeNo string // 商户转账单号
	OpenID         string // 用户 OpenID
	Amount         int    // 金额（分）
	Desc           string // 付款描述
	CheckName      string // NO_CHECK / FORCE_CHECK
	ReUserName     string // 收款用户姓名（FORCE_CHECK 时需要）
	SpbillCreateIP string // 用户端 IP
}

// TransferResult 企业付款结果
type TransferResult struct {
	PartnerTradeNo string `json:"partner_trade_no"`
	PaymentNo      string `json:"payment_no"`
	PaymentTime    string `json:"payment_time"`
}

// TransferQueryResult 查询企业付款结果
type TransferQueryResult struct {
	Status         string `json:"status"`
	OpenID         string `json:"openid"`
	TransferTime   string `json:"transfer_time"`
	TransferAmount int    `json:"transfer_amount"`
	TransferRemark string `json:"transfer_remark"`
	PaymentNo      string `json:"payment_no"`
	PartnerTradeNo string `json:"partner_trade_no"`
}

// ============================================================
// 微信支付分账 对外结构体
// ============================================================

// ProfitSharingReceiver 分账接收方
type ProfitSharingReceiver struct {
	Type        string `json:"type"`
	Account     string `json:"account"`
	Amount      int    `json:"amount"`
	Description string `json:"description"`
}

// ProfitSharingRequest 请求单次分账
type ProfitSharingRequest struct {
	TransactionID string
	OutOrderNo    string
	Receivers     []ProfitSharingReceiver
}

// ProfitSharingResult 单次分账结果
type ProfitSharingResult struct {
	TransactionID string                  `json:"transaction_id"`
	OutOrderNo    string                  `json:"out_order_no"`
	OrderID       string                  `json:"order_id"`
	Receivers     []ProfitSharingReceiver `json:"receivers"`
}

// ProfitSharingQueryResult 查询分账结果
type ProfitSharingQueryResult struct {
	TransactionID string                  `json:"transaction_id"`
	OutOrderNo    string                  `json:"out_order_no"`
	OrderID       string                  `json:"order_id"`
	Status        string                  `json:"status"`
	CloseReason   string                  `json:"close_reason"`
	Amount        int                     `json:"amount"`
	Receivers     []ProfitSharingReceiver `json:"receivers"`
}

// ProfitSharingReceiverConfig 分账接收方配置（添加/删除用）
type ProfitSharingReceiverConfig struct {
	Type         string `json:"type"`
	Account      string `json:"account"`
	Name         string `json:"name,omitempty"`
	RelationType string `json:"relation_type,omitempty"`
}

// AddReceiverRequest 添加分账接收方请求
type AddReceiverRequest struct {
	Receiver *ProfitSharingReceiverConfig
}

// AddReceiverResult 添加分账接收方结果
type AddReceiverResult struct {
	Receiver *ProfitSharingReceiverConfig `json:"receiver"`
}

// RemoveReceiverRequest 删除分账接收方请求
type RemoveReceiverRequest struct {
	Receiver *ProfitSharingReceiverConfig
}

// RemoveReceiverResult 删除分账接收方结果
type RemoveReceiverResult struct {
	Receiver *ProfitSharingReceiverConfig `json:"receiver"`
}

// ProfitSharingReturnRequest 分账回退请求
type ProfitSharingReturnRequest struct {
	OrderID           string
	OutOrderNo        string
	OutReturnNo       string
	ReturnAccountType string
	ReturnAccount     string
	ReturnAmount      int
	Description       string
}

// ProfitSharingReturnResult 分账回退结果
type ProfitSharingReturnResult struct {
	OrderID           string `json:"order_id"`
	OutOrderNo        string `json:"out_order_no"`
	OutReturnNo       string `json:"out_return_no"`
	ReturnAccountType string `json:"return_account_type"`
	ReturnAccount     string `json:"return_account"`
	ReturnAmount      int    `json:"return_amount"`
	Status            string `json:"status"`
	Description       string `json:"description"`
}

// ============================================================
// HTTP 客户端
// ============================================================

var httpClient = &http.Client{Timeout: 30 * time.Second}

// newTLSClient 创建带证书的 TLS 客户端（用于退款）
func newTLSClient(certPath, keyPath string) (*http.Client, error) {
	certData, err := os.ReadFile(certPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read cert file: %w", err)
	}

	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}

	cert, err := tls.X509KeyPair(certData, keyData)
	if err != nil {
		return nil, fmt.Errorf("failed to load cert key pair: %w", err)
	}

	// 解析证书获取 CA
	block, _ := pem.Decode(certData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode cert PEM")
	}
	certObj, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse cert: %w", err)
	}

	pool := x509.NewCertPool()
	pool.AddCert(certObj)

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      pool,
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
	}, nil
}

// wechatPayPost 发送微信支付 XML 请求
func wechatPayPost(url string, xmlBody []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", url, bytes.NewReader(xmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	return body, nil
}

// wechatPaySecurePost 发送带证书的微信支付 XML 请求（退款/企业付款/分账等需要 mTLS 的场景）
func wechatPaySecurePost(url string, xmlBody []byte, certPath, keyPath string) ([]byte, error) {
	tlsClient, err := newTLSClient(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create tls client: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(xmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")

	resp, err := tlsClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("https request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	return body, nil
}

// checkPayBusinessResult 检查支付业务结果
func checkPayBusinessResult(params map[string]string) error {
	if params["result_code"] != "SUCCESS" {
		return fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			params["err_code"], params["err_code_des"])
	}
	return nil
}

// xmlToMap 将 XML 解析为 map
func xmlToMap(xmlData []byte) map[string]string {
	params := make(map[string]string)
	decoder := xml.NewDecoder(bytes.NewReader(xmlData))

	var currentKey string
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch t := token.(type) {
		case xml.StartElement:
			currentKey = t.Name.Local
		case xml.CharData:
			if currentKey != "" && currentKey != "xml" {
				value := strings.TrimSpace(string(t))
				if value != "" {
					params[currentKey] = value
				}
			}
		}
	}
	return params
}

// generateNonceStr 生成随机字符串
func generateNonceStr(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

// ============================================================
// 服务
// ============================================================

var payService *PayService

// GetPayService 获取支付服务实例
func GetPayService() *PayService {
	if payService == nil {
		payService = &PayService{}
	}
	return payService
}

// PayService 支付服务
type PayService struct{}

// GetPayConfig 获取支付配置
func (s *PayService) GetPayConfig() *PayConfig {
	return loadPayConfig()
}

// UnifiedOrder 统一下单
func (s *PayService) UnifiedOrder(req *UnifiedOrderRequest) (*UnifiedOrderResult, error) {
	if req.Body == "" {
		return nil, fmt.Errorf("body is required")
	}
	if req.OutTradeNo == "" {
		return nil, fmt.Errorf("out_trade_no is required")
	}
	if req.TotalFee <= 0 {
		return nil, fmt.Errorf("total_fee must be positive")
	}
	if req.OpenID == "" {
		return nil, fmt.Errorf("openid is required")
	}

	cfg := loadPayConfig()

	if cfg.MchID == "" {
		return nil, fmt.Errorf("mch_id not configured")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("pay key not configured")
	}

	tradeType := req.TradeType
	if tradeType == "" {
		tradeType = "JSAPI"
	}
	signType := req.SignType
	if signType == "" {
		signType = SignTypeMD5
	}
	spbillIP := req.SpbillCreateIP
	if spbillIP == "" {
		spbillIP = "127.0.0.1"
	}
	notifyURL := cfg.NotifyURL
	nonceStr := generateNonceStr(32)

	// Build XML request with sign
	xmlReq := xmlUnifiedOrderRequest{
		AppID:          cfg.AppID,
		MchID:          cfg.MchID,
		NonceStr:       nonceStr,
		Body:           req.Body,
		OutTradeNo:     req.OutTradeNo,
		TotalFee:       req.TotalFee,
		SpbillCreateIP: spbillIP,
		NotifyURL:      notifyURL,
		TradeType:      tradeType,
		OpenID:         req.OpenID,
		SignType:       signType,
	}

	// Build sign params from struct
	signParams := map[string]string{
		"appid":            xmlReq.AppID,
		"mch_id":           xmlReq.MchID,
		"nonce_str":        xmlReq.NonceStr,
		"body":             xmlReq.Body,
		"out_trade_no":     xmlReq.OutTradeNo,
		"total_fee":        fmt.Sprintf("%d", xmlReq.TotalFee),
		"spbill_create_ip": xmlReq.SpbillCreateIP,
		"notify_url":       xmlReq.NotifyURL,
		"trade_type":       xmlReq.TradeType,
		"openid":           xmlReq.OpenID,
		"sign_type":        xmlReq.SignType,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, signType)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml request: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	// Send to WeChat
	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/unifiedorder", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay unifiedorder failed: %w", err)
	}

	// Parse response
	var unifiedResp xmlUnifiedOrderResponse
	if err := xml.Unmarshal(respData, &unifiedResp); err != nil {
		return nil, fmt.Errorf("failed to parse unifiedorder response: %w", err)
	}

	if unifiedResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			unifiedResp.ReturnCode, unifiedResp.ReturnMsg)
	}
	if unifiedResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			unifiedResp.ErrCode, unifiedResp.ErrCodeDes)
	}

	// Build JSAPI config
	var jsapiConfig *JSAPIPayConfig
	if tradeType == "JSAPI" {
		jsapiConfig = s.BuildJSAPIConfig(unifiedResp.PrepayID, signType)
	}

	// Save to local DB
	order := &models.WechatPayOrder{
		OutTradeNo: req.OutTradeNo,
		OpenID:     req.OpenID,
		AppID:      cfg.AppID,
		MchID:      cfg.MchID,
		TotalFee:   req.TotalFee,
		FeeType:    "CNY",
		Body:       req.Body,
		Status:     "NOTPAY",
		TradeType:  tradeType,
		PrepayID:   unifiedResp.PrepayID,
		CodeURL:    unifiedResp.CodeURL,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	o := database.GetORM()
	if o != nil {
		_, err := o.Insert(order)
		if err != nil {
			log.Get().Warnf("[PAY] UnifiedOrder: save to local failed | out_trade_no=%s error=%v", req.OutTradeNo, err)
		} else {
			log.Get().Infof("[PAY] UnifiedOrder: save to local success | out_trade_no=%s prepay_id=%s", req.OutTradeNo, unifiedResp.PrepayID)
		}
	}

	return &UnifiedOrderResult{
		PrepayID:    unifiedResp.PrepayID,
		TradeType:   unifiedResp.TradeType,
		CodeURL:     unifiedResp.CodeURL,
		JSAPIConfig: jsapiConfig,
	}, nil
}

// BuildJSAPIConfig 构建前端 JSAPI 支付参数
func (s *PayService) BuildJSAPIConfig(prepayID, signType string) *JSAPIPayConfig {
	if signType == "" {
		signType = SignTypeMD5
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)
	timeStamp := fmt.Sprintf("%d", time.Now().Unix())
	packageStr := "prepay_id=" + prepayID

	signParams := map[string]string{
		"appId":     cfg.AppID,
		"timeStamp": timeStamp,
		"nonceStr":  nonceStr,
		"package":   packageStr,
		"signType":  signType,
	}

	paySign := PaySign(signParams, cfg.APIKey, signType)

	return &JSAPIPayConfig{
		AppID:     cfg.AppID,
		TimeStamp: timeStamp,
		NonceStr:  nonceStr,
		Package:   packageStr,
		SignType:  signType,
		PaySign:   paySign,
	}
}

// QueryOrder 查询订单
func (s *PayService) QueryOrder(outTradeNo string) (*OrderQueryResult, error) {
	if outTradeNo == "" {
		return nil, fmt.Errorf("out_trade_no is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	xmlReq := xmlOrderQueryRequest{
		AppID:      cfg.AppID,
		MchID:      cfg.MchID,
		OutTradeNo: outTradeNo,
		NonceStr:   nonceStr,
	}

	signParams := map[string]string{
		"appid":        xmlReq.AppID,
		"mch_id":       xmlReq.MchID,
		"out_trade_no": xmlReq.OutTradeNo,
		"nonce_str":    xmlReq.NonceStr,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/orderquery", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay orderquery failed: %w", err)
	}

	var queryResp xmlOrderQueryResponse
	if err := xml.Unmarshal(respData, &queryResp); err != nil {
		return nil, fmt.Errorf("failed to parse orderquery response: %w", err)
	}

	if queryResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			queryResp.ReturnCode, queryResp.ReturnMsg)
	}
	if queryResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			queryResp.ErrCode, queryResp.ErrCodeDes)
	}

	return &OrderQueryResult{
		TradeState:    queryResp.TradeState,
		TradeStateDes: queryResp.TradeStateDes,
		OpenID:        queryResp.OpenID,
	}, nil
}

// CloseOrder 关闭订单
func (s *PayService) CloseOrder(outTradeNo string) error {
	if outTradeNo == "" {
		return fmt.Errorf("out_trade_no is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	xmlReq := xmlCloseOrderRequest{
		AppID:      cfg.AppID,
		MchID:      cfg.MchID,
		OutTradeNo: outTradeNo,
		NonceStr:   nonceStr,
	}

	signParams := map[string]string{
		"appid":        xmlReq.AppID,
		"mch_id":       xmlReq.MchID,
		"out_trade_no": xmlReq.OutTradeNo,
		"nonce_str":    xmlReq.NonceStr,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/closeorder", xmlData)
	if err != nil {
		return fmt.Errorf("wechat pay closeorder failed: %w", err)
	}

	var base xmlBaseResponse
	if err := xml.Unmarshal(respData, &base); err != nil {
		return fmt.Errorf("failed to parse closeorder response: %w", err)
	}

	if base.ReturnCode != "SUCCESS" {
		return fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			base.ReturnCode, base.ReturnMsg)
	}

	return nil
}

// HandleNotify 处理支付回调通知
// 同步阶段：验签 + 更新订单状态 → 微信确认，确保 5 秒内返回
// 异步阶段：通过 MQ 发送模板消息通知用户（由 consumer 处理）
func (s *PayService) HandleNotify(xmlData []byte) (*PayNotifyResult, error) {
	cfg := loadPayConfig()

	params := xmlToMap(xmlData)

	// 验证签名
	sign, hasSign := params["sign"]
	if !hasSign {
		return nil, fmt.Errorf("missing sign in notify")
	}

	signType := params["sign_type"]
	if signType == "" {
		signType = SignTypeMD5
	}

	if !VerifySign(params, cfg.APIKey, sign, signType) {
		return nil, fmt.Errorf("sign verification failed")
	}

	// 验证业务结果
	if params["return_code"] != "SUCCESS" || params["result_code"] != "SUCCESS" {
		return nil, fmt.Errorf("payment failed: return_code=%s, result_code=%s",
			params["return_code"], params["result_code"])
	}

	outTradeNo := params["out_trade_no"]
	transactionID := params["transaction_id"]
	openID := params["openid"]
	totalFee := 0
	fmt.Sscanf(params["total_fee"], "%d", &totalFee)
	timeEnd := params["time_end"]

	// 同步阶段：更新本地订单状态（必须完成才能返回微信确认）
	o := database.GetORM()
	if o != nil {
		order := &models.WechatPayOrder{OutTradeNo: outTradeNo}
		if err := o.Read(order, "OutTradeNo"); err == nil {
			order.TransactionID = transactionID
			order.Status = "SUCCESS"
			now := time.Now()
			order.PaidAt = &now
			order.NotifyData = string(xmlData)
			order.UpdatedAt = now
			o.Update(order, "TransactionID", "Status", "PaidAt", "NotifyData", "UpdatedAt")
			log.Get().Infof("[PAY] HandleNotify: order updated | out_trade_no=%s transaction_id=%s", outTradeNo, transactionID)
		}
	}

	// 异步阶段：通过 MQ 发布支付成功通知，触发后续动作（发模板消息等）
	if mqSvc := mq.GetMQService(); mqSvc != nil {
		go func() {
			extra := map[string]interface{}{
				"biz_subtype": "pay_success",
				"total_fee":   fmt.Sprintf("%d", totalFee),
				"time_end":    timeEnd,
			}
			if err := mqSvc.PublishPayNotify(outTradeNo, transactionID, openID, extra); err != nil {
				log.Get().Warnf("[PAY] HandleNotify: async MQ publish failed | out_trade_no=%s error=%v", outTradeNo, err)
			}
		}()
	}

	return &PayNotifyResult{
		ReturnCode:    params["return_code"],
		ReturnMsg:     params["return_msg"],
		AppID:         params["appid"],
		MchID:         params["mch_id"],
		OutTradeNo:    outTradeNo,
		TransactionID: transactionID,
		OpenID:        openID,
		TotalFee:      totalFee,
		FeeType:       params["fee_type"],
		TimeEnd:       timeEnd,
		Sign:          sign,
	}, nil
}

// BuildNotifySuccessResponse 构建支付回调成功响应（XML）
func (s *PayService) BuildNotifySuccessResponse() []byte {
	return []byte("<xml><return_code><![CDATA[SUCCESS]]></return_code><return_msg><![CDATA[OK]]></return_msg></xml>")
}

// BuildNotifyFailResponse 构建支付回调失败响应（XML）
func (s *PayService) BuildNotifyFailResponse(msg string) []byte {
	return []byte(fmt.Sprintf("<xml><return_code><![CDATA[FAIL]]></return_code><return_msg><![CDATA[%s]]></return_msg></xml>", msg))
}

// Refund 申请退款（需要证书）
func (s *PayService) Refund(req *RefundRequest) (*RefundResult, error) {
	if req.OutTradeNo == "" {
		return nil, fmt.Errorf("out_trade_no is required")
	}
	if req.OutRefundNo == "" {
		return nil, fmt.Errorf("out_refund_no is required")
	}
	if req.TotalFee <= 0 {
		return nil, fmt.Errorf("total_fee must be positive")
	}
	if req.RefundFee <= 0 {
		return nil, fmt.Errorf("refund_fee must be positive")
	}

	cfg := loadPayConfig()
	if cfg.CertPath == "" || cfg.KeyPath == "" {
		return nil, fmt.Errorf("cert path and key path required for refund")
	}

	nonceStr := generateNonceStr(32)
	notifyURL := req.NotifyURL
	if notifyURL == "" {
		notifyURL = cfg.NotifyURL
	}

	xmlReq := xmlRefundRequest{
		AppID:       cfg.AppID,
		MchID:       cfg.MchID,
		NonceStr:    nonceStr,
		SignType:    SignTypeMD5,
		OutTradeNo:  req.OutTradeNo,
		OutRefundNo: req.OutRefundNo,
		TotalFee:    req.TotalFee,
		RefundFee:   req.RefundFee,
		NotifyURL:   notifyURL,
	}

	signParams := map[string]string{
		"appid":         xmlReq.AppID,
		"mch_id":        xmlReq.MchID,
		"nonce_str":     xmlReq.NonceStr,
		"sign_type":     xmlReq.SignType,
		"out_trade_no":  xmlReq.OutTradeNo,
		"out_refund_no": xmlReq.OutRefundNo,
		"total_fee":     fmt.Sprintf("%d", xmlReq.TotalFee),
		"refund_fee":    fmt.Sprintf("%d", xmlReq.RefundFee),
		"notify_url":    xmlReq.NotifyURL,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPaySecurePost("https://api.mch.weixin.qq.com/secapi/pay/refund", xmlData, cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("wechat pay refund failed: %w", err)
	}

	var refundResp xmlRefundResponse
	if err := xml.Unmarshal(respData, &refundResp); err != nil {
		return nil, fmt.Errorf("failed to parse refund response: %w", err)
	}

	if refundResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			refundResp.ReturnCode, refundResp.ReturnMsg)
	}
	if refundResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			refundResp.ErrCode, refundResp.ErrCodeDes)
	}

	return &RefundResult{
		TransactionID: refundResp.TransactionID,
		OutTradeNo:    refundResp.OutTradeNo,
		OutRefundNo:   refundResp.OutRefundNo,
		RefundID:      refundResp.RefundID,
		RefundFee:     refundResp.RefundFee,
		TotalFee:      refundResp.TotalFee,
	}, nil
}

// QueryRefund 查询退款
func (s *PayService) QueryRefund(outTradeNo string) (*RefundQueryResult, error) {
	if outTradeNo == "" {
		return nil, fmt.Errorf("out_trade_no is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	xmlReq := xmlRefundQueryRequest{
		AppID:      cfg.AppID,
		MchID:      cfg.MchID,
		OutTradeNo: outTradeNo,
		NonceStr:   nonceStr,
	}

	signParams := map[string]string{
		"appid":        xmlReq.AppID,
		"mch_id":       xmlReq.MchID,
		"out_trade_no": xmlReq.OutTradeNo,
		"nonce_str":    xmlReq.NonceStr,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/refundquery", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay refundquery failed: %w", err)
	}

	var queryResp xmlRefundQueryResponse
	if err := xml.Unmarshal(respData, &queryResp); err != nil {
		return nil, fmt.Errorf("failed to parse refundquery response: %w", err)
	}

	if queryResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			queryResp.ReturnCode, queryResp.ReturnMsg)
	}
	if queryResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			queryResp.ErrCode, queryResp.ErrCodeDes)
	}

	refunds := make([]RefundItem, 0, queryResp.RefundCount)
	if queryResp.RefundCount > 0 {
		item := RefundItem{
			OutRefundNo:  queryResp.OutRefundNo0,
			RefundID:     queryResp.RefundID0,
			RefundFee:    queryResp.RefundFee0,
			RefundStatus: queryResp.RefundStatus0,
		}
		refunds = append(refunds, item)
	}

	return &RefundQueryResult{
		TransactionID: queryResp.TransactionID,
		OutTradeNo:    queryResp.OutTradeNo,
		RefundCount:   queryResp.RefundCount,
		Refunds:       refunds,
	}, nil
}

// ============================================================
// 企业付款到零钱
// ============================================================

// Transfer 企业付款到零钱（需要证书）
func (s *PayService) Transfer(req *TransferRequest) (*TransferResult, error) {
	if req.PartnerTradeNo == "" {
		return nil, fmt.Errorf("partner_trade_no is required")
	}
	if req.OpenID == "" {
		return nil, fmt.Errorf("openid is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if req.Desc == "" {
		return nil, fmt.Errorf("desc is required")
	}
	if req.CheckName == "" {
		return nil, fmt.Errorf("check_name is required (NO_CHECK or FORCE_CHECK)")
	}

	cfg := loadPayConfig()
	if cfg.CertPath == "" || cfg.KeyPath == "" {
		return nil, fmt.Errorf("cert path and key path required for transfer")
	}

	nonceStr := generateNonceStr(32)
	spbillIP := req.SpbillCreateIP
	if spbillIP == "" {
		spbillIP = "127.0.0.1"
	}

	xmlReq := xmlTransfersRequest{
		MchAppID:       cfg.AppID,
		MchID:          cfg.MchID,
		NonceStr:       nonceStr,
		PartnerTradeNo: req.PartnerTradeNo,
		OpenID:         req.OpenID,
		CheckName:      req.CheckName,
		ReUserName:     req.ReUserName,
		Amount:         req.Amount,
		Desc:           req.Desc,
		SpbillCreateIP: spbillIP,
	}

	signParams := map[string]string{
		"mch_appid":        xmlReq.MchAppID,
		"mchid":            xmlReq.MchID,
		"nonce_str":        xmlReq.NonceStr,
		"partner_trade_no": xmlReq.PartnerTradeNo,
		"openid":           xmlReq.OpenID,
		"check_name":       xmlReq.CheckName,
		"amount":           fmt.Sprintf("%d", xmlReq.Amount),
		"desc":             xmlReq.Desc,
		"spbill_create_ip": xmlReq.SpbillCreateIP,
	}
	if xmlReq.ReUserName != "" {
		signParams["re_user_name"] = xmlReq.ReUserName
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPaySecurePost("https://api.mch.weixin.qq.com/mmpaymkttransfers/promotion/transfers",
		xmlData, cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("wechat pay transfer failed: %w", err)
	}

	var transferResp xmlTransfersResponse
	if err := xml.Unmarshal(respData, &transferResp); err != nil {
		return nil, fmt.Errorf("failed to parse transfer response: %w", err)
	}

	if transferResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			transferResp.ReturnCode, transferResp.ReturnMsg)
	}
	if transferResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			transferResp.ErrCode, transferResp.ErrCodeDes)
	}

	// 保存本地记录
	o := database.GetORM()
	if o != nil {
		record := &models.WechatPayTransfer{
			PartnerTradeNo: req.PartnerTradeNo,
			OpenID:         req.OpenID,
			AppID:          cfg.AppID,
			MchID:          cfg.MchID,
			Amount:         req.Amount,
			Desc:           req.Desc,
			SpbillCreateIP: spbillIP,
			CheckName:      req.CheckName,
			ReUserName:     req.ReUserName,
			PaymentNo:      transferResp.PaymentNo,
			Status:         "SENT",
			TradeTime:      transferResp.PaymentTime,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		_, err := o.Insert(record)
		if err != nil {
			log.Get().Warnf("[PAY] Transfer: save to local failed | partner_trade_no=%s error=%v", req.PartnerTradeNo, err)
		} else {
			log.Get().Infof("[PAY] Transfer: save to local success | partner_trade_no=%s payment_no=%s", req.PartnerTradeNo, transferResp.PaymentNo)
		}
	}

	return &TransferResult{
		PartnerTradeNo: transferResp.PartnerTradeNo,
		PaymentNo:      transferResp.PaymentNo,
		PaymentTime:    transferResp.PaymentTime,
	}, nil
}

// QueryTransfer 查询企业付款
func (s *PayService) QueryTransfer(partnerTradeNo string) (*TransferQueryResult, error) {
	if partnerTradeNo == "" {
		return nil, fmt.Errorf("partner_trade_no is required")
	}

	cfg := loadPayConfig()
	if cfg.CertPath == "" || cfg.KeyPath == "" {
		return nil, fmt.Errorf("cert path and key path required for query transfer")
	}

	nonceStr := generateNonceStr(32)

	xmlReq := xmlTransferQueryRequest{
		MchAppID:       cfg.AppID,
		MchID:          cfg.MchID,
		NonceStr:       nonceStr,
		PartnerTradeNo: partnerTradeNo,
	}

	signParams := map[string]string{
		"mch_appid":        xmlReq.MchAppID,
		"mchid":            xmlReq.MchID,
		"nonce_str":        xmlReq.NonceStr,
		"partner_trade_no": xmlReq.PartnerTradeNo,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPaySecurePost("https://api.mch.weixin.qq.com/mmpaymkttransfers/gettransferinfo",
		xmlData, cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("wechat pay query transfer failed: %w", err)
	}

	var queryResp xmlTransferQueryResponse
	if err := xml.Unmarshal(respData, &queryResp); err != nil {
		return nil, fmt.Errorf("failed to parse query transfer response: %w", err)
	}

	if queryResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			queryResp.ReturnCode, queryResp.ReturnMsg)
	}
	if queryResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			queryResp.ErrCode, queryResp.ErrCodeDes)
	}

	return &TransferQueryResult{
		Status:         queryResp.Status,
		OpenID:         queryResp.OpenID,
		TransferTime:   queryResp.TransferTime,
		TransferAmount: queryResp.TransferAmount,
		TransferRemark: queryResp.TransferRemark,
		PaymentNo:      queryResp.PaymentNo,
		PartnerTradeNo: queryResp.PartnerTradeNo,
	}, nil
}

// ============================================================
// 微信支付分账
// ============================================================

// ProfitSharing 请求单次分账（需要证书）
func (s *PayService) ProfitSharing(req *ProfitSharingRequest) (*ProfitSharingResult, error) {
	if req.TransactionID == "" {
		return nil, fmt.Errorf("transaction_id is required")
	}
	if req.OutOrderNo == "" {
		return nil, fmt.Errorf("out_order_no is required")
	}
	if len(req.Receivers) == 0 {
		return nil, fmt.Errorf("receivers is required")
	}
	for i, r := range req.Receivers {
		if r.Type == "" {
			return nil, fmt.Errorf("receivers[%d].type is required", i)
		}
		if r.Account == "" {
			return nil, fmt.Errorf("receivers[%d].account is required", i)
		}
		if r.Amount <= 0 {
			return nil, fmt.Errorf("receivers[%d].amount must be positive", i)
		}
		if r.Description == "" {
			return nil, fmt.Errorf("receivers[%d].description is required", i)
		}
	}

	cfg := loadPayConfig()
	if cfg.CertPath == "" || cfg.KeyPath == "" {
		return nil, fmt.Errorf("cert path and key path required for profit sharing")
	}

	nonceStr := generateNonceStr(32)

	receiverList := map[string][]ProfitSharingReceiver{
		"receiver_list": req.Receivers,
	}
	receiversJSON, err := json.Marshal(receiverList)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal receivers: %w", err)
	}

	xmlReq := xmlProfitSharingRequest{
		AppID:         cfg.AppID,
		MchID:         cfg.MchID,
		NonceStr:      nonceStr,
		TransactionID: req.TransactionID,
		OutOrderNo:    req.OutOrderNo,
		Receivers:     string(receiversJSON),
	}

	signParams := map[string]string{
		"appid":          xmlReq.AppID,
		"mchid":          xmlReq.MchID,
		"nonce_str":      xmlReq.NonceStr,
		"transaction_id": xmlReq.TransactionID,
		"out_order_no":   xmlReq.OutOrderNo,
		"receivers":      xmlReq.Receivers,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPaySecurePost("https://api.mch.weixin.qq.com/secapi/pay/profitsharing",
		xmlData, cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("wechat pay profitsharing failed: %w", err)
	}

	var sharingResp xmlProfitSharingResponse
	if err := xml.Unmarshal(respData, &sharingResp); err != nil {
		return nil, fmt.Errorf("failed to parse profitsharing response: %w", err)
	}
	if sharingResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			sharingResp.ReturnCode, sharingResp.ReturnMsg)
	}
	if sharingResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			sharingResp.ErrCode, sharingResp.ErrCodeDes)
	}

	var receivers []ProfitSharingReceiver
	if sharingResp.Receivers != "" {
		var respReceivers struct {
			ReceiverList []ProfitSharingReceiver `json:"receiver_list"`
		}
		if err := json.Unmarshal([]byte(sharingResp.Receivers), &respReceivers); err == nil {
			receivers = respReceivers.ReceiverList
		}
	}

	o := database.GetORM()
	if o != nil {
		receiversData, _ := json.Marshal(req.Receivers)
		record := &models.WechatPayProfitSharing{
			TransactionID: req.TransactionID,
			OutOrderNo:    req.OutOrderNo,
			OrderID:       sharingResp.OrderID,
			AppID:         cfg.AppID,
			MchID:         cfg.MchID,
			Status:        "PROCESSING",
			Receivers:     string(receiversData),
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if _, err := o.Insert(record); err != nil {
			log.Get().Warnf("[PAY] ProfitSharing: save to local failed | out_order_no=%s error=%v", req.OutOrderNo, err)
		}
	}

	return &ProfitSharingResult{
		TransactionID: sharingResp.TransactionID,
		OutOrderNo:    sharingResp.OutOrderNo,
		OrderID:       sharingResp.OrderID,
		Receivers:     receivers,
	}, nil
}

// QueryProfitSharing 查询分账结果
func (s *PayService) QueryProfitSharing(transactionID, outOrderNo string) (*ProfitSharingQueryResult, error) {
	if transactionID == "" {
		return nil, fmt.Errorf("transaction_id is required")
	}
	if outOrderNo == "" {
		return nil, fmt.Errorf("out_order_no is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	xmlReq := xmlProfitSharingQueryRequest{
		AppID:         cfg.AppID,
		MchID:         cfg.MchID,
		NonceStr:      nonceStr,
		TransactionID: transactionID,
		OutOrderNo:    outOrderNo,
	}

	signParams := map[string]string{
		"appid":          xmlReq.AppID,
		"mchid":          xmlReq.MchID,
		"nonce_str":      xmlReq.NonceStr,
		"transaction_id": xmlReq.TransactionID,
		"out_order_no":   xmlReq.OutOrderNo,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/profitsharingquery", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay profitsharingquery failed: %w", err)
	}

	var queryResp xmlProfitSharingQueryResponse
	if err := xml.Unmarshal(respData, &queryResp); err != nil {
		return nil, fmt.Errorf("failed to parse profitsharingquery response: %w", err)
	}
	if queryResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			queryResp.ReturnCode, queryResp.ReturnMsg)
	}
	if queryResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			queryResp.ErrCode, queryResp.ErrCodeDes)
	}

	var receivers []ProfitSharingReceiver
	if queryResp.Receivers != "" {
		var respReceivers struct {
			ReceiverList []ProfitSharingReceiver `json:"receiver_list"`
		}
		if err := json.Unmarshal([]byte(queryResp.Receivers), &respReceivers); err == nil {
			receivers = respReceivers.ReceiverList
		}
	}

	return &ProfitSharingQueryResult{
		TransactionID: queryResp.TransactionID,
		OutOrderNo:    queryResp.OutOrderNo,
		OrderID:       queryResp.OrderID,
		Status:        queryResp.Status,
		CloseReason:   queryResp.CloseReason,
		Amount:        queryResp.Amount,
		Receivers:     receivers,
	}, nil
}

// AddProfitSharingReceiver 添加分账接收方
func (s *PayService) AddProfitSharingReceiver(req *AddReceiverRequest) (*AddReceiverResult, error) {
	if req.Receiver == nil {
		return nil, fmt.Errorf("receiver is required")
	}
	if req.Receiver.Type == "" {
		return nil, fmt.Errorf("receiver.type is required")
	}
	if req.Receiver.Account == "" {
		return nil, fmt.Errorf("receiver.account is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	receiverJSON, err := json.Marshal(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal receiver: %w", err)
	}

	xmlReq := xmlProfitSharingReceiverRequest{
		AppID:    cfg.AppID,
		MchID:    cfg.MchID,
		NonceStr: nonceStr,
		Receiver: string(receiverJSON),
	}

	signParams := map[string]string{
		"appid":     xmlReq.AppID,
		"mchid":     xmlReq.MchID,
		"nonce_str": xmlReq.NonceStr,
		"receiver":  xmlReq.Receiver,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/profitsharingaddreceiver", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay profitsharingaddreceiver failed: %w", err)
	}

	var receiverResp xmlProfitSharingReceiverResponse
	if err := xml.Unmarshal(respData, &receiverResp); err != nil {
		return nil, fmt.Errorf("failed to parse profitsharingaddreceiver response: %w", err)
	}
	if receiverResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			receiverResp.ReturnCode, receiverResp.ReturnMsg)
	}
	if receiverResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			receiverResp.ErrCode, receiverResp.ErrCodeDes)
	}

	var receiverConfig ProfitSharingReceiverConfig
	if receiverResp.Receiver != "" {
		json.Unmarshal([]byte(receiverResp.Receiver), &receiverConfig)
	}

	return &AddReceiverResult{
		Receiver: &receiverConfig,
	}, nil
}

// RemoveProfitSharingReceiver 删除分账接收方
func (s *PayService) RemoveProfitSharingReceiver(req *RemoveReceiverRequest) (*RemoveReceiverResult, error) {
	if req.Receiver == nil {
		return nil, fmt.Errorf("receiver is required")
	}
	if req.Receiver.Type == "" {
		return nil, fmt.Errorf("receiver.type is required")
	}
	if req.Receiver.Account == "" {
		return nil, fmt.Errorf("receiver.account is required")
	}

	cfg := loadPayConfig()
	nonceStr := generateNonceStr(32)

	receiverJSON, err := json.Marshal(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal receiver: %w", err)
	}

	xmlReq := xmlProfitSharingReceiverRequest{
		AppID:    cfg.AppID,
		MchID:    cfg.MchID,
		NonceStr: nonceStr,
		Receiver: string(receiverJSON),
	}

	signParams := map[string]string{
		"appid":     xmlReq.AppID,
		"mchid":     xmlReq.MchID,
		"nonce_str": xmlReq.NonceStr,
		"receiver":  xmlReq.Receiver,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPayPost("https://api.mch.weixin.qq.com/pay/profitsharingremovereceiver", xmlData)
	if err != nil {
		return nil, fmt.Errorf("wechat pay profitsharingremovereceiver failed: %w", err)
	}

	var receiverResp xmlProfitSharingReceiverResponse
	if err := xml.Unmarshal(respData, &receiverResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	if receiverResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			receiverResp.ReturnCode, receiverResp.ReturnMsg)
	}
	if receiverResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			receiverResp.ErrCode, receiverResp.ErrCodeDes)
	}

	var receiverConfig ProfitSharingReceiverConfig
	if receiverResp.Receiver != "" {
		json.Unmarshal([]byte(receiverResp.Receiver), &receiverConfig)
	}

	return &RemoveReceiverResult{
		Receiver: &receiverConfig,
	}, nil
}

// ProfitSharingReturn 分账回退（需要证书）
func (s *PayService) ProfitSharingReturn(req *ProfitSharingReturnRequest) (*ProfitSharingReturnResult, error) {
	if req.OrderID == "" && req.OutOrderNo == "" {
		return nil, fmt.Errorf("order_id or out_order_no is required")
	}
	if req.OutReturnNo == "" {
		return nil, fmt.Errorf("out_return_no is required")
	}
	if req.ReturnAccountType == "" {
		return nil, fmt.Errorf("return_account_type is required")
	}
	if req.ReturnAccount == "" {
		return nil, fmt.Errorf("return_account is required")
	}
	if req.ReturnAmount <= 0 {
		return nil, fmt.Errorf("return_amount must be positive")
	}
	if req.Description == "" {
		return nil, fmt.Errorf("description is required")
	}

	cfg := loadPayConfig()
	if cfg.CertPath == "" || cfg.KeyPath == "" {
		return nil, fmt.Errorf("cert path and key path required for profit sharing return")
	}

	nonceStr := generateNonceStr(32)

	xmlReq := xmlProfitSharingReturnRequest{
		AppID:             cfg.AppID,
		MchID:             cfg.MchID,
		NonceStr:          nonceStr,
		OrderID:           req.OrderID,
		OutOrderNo:        req.OutOrderNo,
		OutReturnNo:       req.OutReturnNo,
		ReturnAccountType: req.ReturnAccountType,
		ReturnAccount:     req.ReturnAccount,
		ReturnAmount:      req.ReturnAmount,
		Description:       req.Description,
	}

	signParams := map[string]string{
		"appid":               xmlReq.AppID,
		"mchid":               xmlReq.MchID,
		"nonce_str":           xmlReq.NonceStr,
		"order_id":            xmlReq.OrderID,
		"out_order_no":        xmlReq.OutOrderNo,
		"out_return_no":       xmlReq.OutReturnNo,
		"return_account_type": xmlReq.ReturnAccountType,
		"return_account":      xmlReq.ReturnAccount,
		"return_amount":       fmt.Sprintf("%d", xmlReq.ReturnAmount),
		"description":         xmlReq.Description,
	}
	xmlReq.Sign = PaySign(signParams, cfg.APIKey, SignTypeMD5)

	xmlData, err := xml.Marshal(xmlReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal xml: %w", err)
	}
	xmlData = append([]byte(xml.Header), xmlData...)

	respData, err := wechatPaySecurePost("https://api.mch.weixin.qq.com/secapi/pay/profitsharingreturn",
		xmlData, cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("wechat pay profitsharingreturn failed: %w", err)
	}

	var returnResp xmlProfitSharingReturnResponse
	if err := xml.Unmarshal(respData, &returnResp); err != nil {
		return nil, fmt.Errorf("failed to parse profitsharingreturn response: %w", err)
	}
	if returnResp.ReturnCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay error: return_code=%s, return_msg=%s",
			returnResp.ReturnCode, returnResp.ReturnMsg)
	}
	if returnResp.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("wechat pay business error: errcode=%s, errmsg=%s",
			returnResp.ErrCode, returnResp.ErrCodeDes)
	}

	return &ProfitSharingReturnResult{
		OrderID:           returnResp.OrderID,
		OutOrderNo:        returnResp.OutOrderNo,
		OutReturnNo:       returnResp.OutReturnNo,
		ReturnAccountType: returnResp.ReturnAccountType,
		ReturnAccount:     returnResp.ReturnAccount,
		ReturnAmount:      returnResp.ReturnAmount,
		Status:            returnResp.Status,
		Description:       returnResp.Description,
	}, nil
}
