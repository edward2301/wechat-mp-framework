// Package invoice 微信发票管理服务
package invoice

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type InvoiceService struct{}

var invoiceService *InvoiceService

func GetInvoiceService() *InvoiceService {
	if invoiceService == nil {
		invoiceService = &InvoiceService{}
	}
	return invoiceService
}

// ============================================================
// 商户开票接口
// ============================================================

// SetBizAttr 查询与设置授权页与商户信息
func (s *InvoiceService) SetBizAttr(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/setbizattr", params)
}

// GetAuthData 查询授权信息
func (s *InvoiceService) GetAuthData(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/getauthdata", params)
}

// GetAuthUrl 获取授权页链接
func (s *InvoiceService) GetAuthUrl(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/getauthurl", params)
}

// RejectInsert 拒绝开票
func (s *InvoiceService) RejectInsert(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/rejectinsert", params)
}

// ============================================================
// 开票平台
// ============================================================

// SetUrl 获取开票平台识别码
func (s *InvoiceService) SetUrl(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/seturl", params)
}

// GetPDF 查询已上传的PDF文件
func (s *InvoiceService) GetPDF(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/getpdf", params)
}

// UpdateStatus 更新发票卡券状态
func (s *InvoiceService) UpdateStatus(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/updatestatus", params)
}

// SetPDF 上传发票PDF
func (s *InvoiceService) SetPDF(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/setpdf", params)
}

// CreateCard 创建发票卡券模板
func (s *InvoiceService) CreateCard(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/platform/createcard", params)
}

// InsertCard 将电子发票卡券插入用户卡包
func (s *InvoiceService) InsertCard(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/insert", params)
}

// ============================================================
// 发票报销
// ============================================================

// GetInvoiceInfo 查询报销发票信息
func (s *InvoiceService) GetInvoiceInfo(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/reimburse/getinvoiceinfo", params)
}

// UpdateInvoiceStatus 更新报销发票状态
func (s *InvoiceService) UpdateInvoiceStatus(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/reimburse/updateinvoicestatus", params)
}

// UpdateStatusBatch 批量更新报销发票状态
func (s *InvoiceService) UpdateStatusBatch(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/reimburse/updatestatusbatch", params)
}

// GetInvoiceBatch 批量获取报销发票信息
func (s *InvoiceService) GetInvoiceBatch(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/reimburse/getinvoicebatch", params)
}

// ============================================================
// 极速开发票
// ============================================================

// GetUserTitleUrl 录入抬头到用户微信
func (s *InvoiceService) GetUserTitleUrl(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/biz/getusertitleurl", params)
}

// GetSelectTitleUrl 获取商户专属抬头链接
func (s *InvoiceService) GetSelectTitleUrl(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/biz/getselecttitleurl", params)
}

// ScanTitle 解析扫描的抬头二维码
func (s *InvoiceService) ScanTitle(params map[string]any) (map[string]any, error) {
	return s.postInvoice("https://api.weixin.qq.com/card/invoice/scantitle", params)
}

func (s *InvoiceService) postInvoice(url string, params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost(url, jsonData)
	if err != nil {
		return nil, fmt.Errorf("发票接口请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
