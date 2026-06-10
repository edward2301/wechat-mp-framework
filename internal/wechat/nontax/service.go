// Package nontax 微信非税票据与缴费服务
package nontax

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type NonTaxService struct{}

var nonTaxService *NonTaxService

func GetNonTaxService() *NonTaxService {
	if nonTaxService == nil {
		nonTaxService = &NonTaxService{}
	}
	return nonTaxService
}

// ============================================================
// 非税票据
// ============================================================

// GetBillAuthUrl 获取授权页链接
func (s *NonTaxService) GetBillAuthUrl(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/getbillauthurl", params)
}

// CreateBillCard 创建财政电子票据模板
func (s *NonTaxService) CreateBillCard(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/createbillcard", params)
}

// InsertBill 票据插入用户卡包
func (s *NonTaxService) InsertBill(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/insertbill", params)
}

// GetAuthData 查询授权信息
func (s *NonTaxService) GetAuthData(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/getauthdata", params)
}

// RejectInsert 拒绝开票
func (s *NonTaxService) RejectInsert(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/rejectinsert", params)
}

// SetUrl 获取开票平台识别码
func (s *NonTaxService) SetUrl(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/seturl", params)
}

// GetPDF 查询已上传的PDF文件
func (s *NonTaxService) GetPDF(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/getpdf", params)
}

// UpdateStatus 更新发票卡券状态
func (s *NonTaxService) UpdateStatus(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/updatestatus", params)
}

// SetPDF 上传发票PDF
func (s *NonTaxService) SetPDF(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/setpdf", params)
}

// ============================================================
// 微信非税缴费
// ============================================================

// QueryFee 查询应收信息
func (s *NonTaxService) QueryFee(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/queryfee", params)
}

// UnifiedOrder 缴费支付下单
func (s *NonTaxService) UnifiedOrder(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/unifiedorder", params)
}

// DownloadBill 下载缴费对帐单
func (s *NonTaxService) DownloadBill(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/downloadbill", params)
}

// NotifyInconsistent 通知不一致订单
func (s *NonTaxService) NotifyInconsistent(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/notifyinconsistentorder", params)
}

// MockNotification 模拟支付结果通知
func (s *NonTaxService) MockNotification(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/mocknotification", params)
}

// MockQueryFee 模拟查询应收信息
func (s *NonTaxService) MockQueryFee(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/mockqueryfee", params)
}

// MicroPay 提交刷卡支付
func (s *NonTaxService) MicroPay(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/micropay", params)
}

// GetOrderList 获取缴费订单列表
func (s *NonTaxService) GetOrderList(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/getorderlist", params)
}

// Refund 缴费订单退款
func (s *NonTaxService) Refund(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/refund", params)
}

// GetOrder 获取缴费订单详情
func (s *NonTaxService) GetOrder(params map[string]any) (map[string]any, error) {
	return s.post("https://api.weixin.qq.com/nontax/getorder", params)
}

func (s *NonTaxService) post(url string, params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost(url, jsonData)
	if err != nil {
		return nil, fmt.Errorf("非税接口请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

func (s *NonTaxService) postInvoice(url string, params map[string]any) (map[string]any, error) {
	return s.post(url, params)
}
