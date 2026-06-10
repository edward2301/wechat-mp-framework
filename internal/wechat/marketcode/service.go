// Package marketcode 微信一物一码服务
package marketcode

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type MarketCodeService struct{}

var marketCodeService *MarketCodeService

func GetMarketCodeService() *MarketCodeService {
	if marketCodeService == nil {
		marketCodeService = &MarketCodeService{}
	}
	return marketCodeService
}

// ApplyCode 申请二维码
// https://developers.weixin.qq.com/doc/offiaccount/Unique_Item_Code/Apply_Code.html
func (s *MarketCodeService) ApplyCode(codeCount, isvAppID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{"code_count": codeCount, "isv_application_id": isvAppID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/applycode", jsonData)
	if err != nil {
		return nil, fmt.Errorf("申请二维码失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// ApplyCodeQuery 查询二维码申请单
func (s *MarketCodeService) ApplyCodeQuery(applicationID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{"application_id": applicationID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/applycodequery", jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询二维码申请单失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// ApplyCodeDownload 下载二维码包
func (s *MarketCodeService) ApplyCodeDownload(applicationID, codeCount int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{"application_id": applicationID, "code_count": codeCount}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/applycodedownload", jsonData)
	if err != nil {
		return nil, fmt.Errorf("下载二维码包失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// CodeActive 激活二维码
func (s *MarketCodeService) CodeActive(code, openid string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"code": code, "openid": openid}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/codeactive", jsonData)
	if err != nil {
		return nil, fmt.Errorf("激活二维码失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// CodeActiveQuery 查询二维码激活状态
func (s *MarketCodeService) CodeActiveQuery(code, openid string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"code": code, "openid": openid}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/codeactivequery", jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询二维码激活状态失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// TicketToCode CODE_TICKET换CODE
func (s *MarketCodeService) TicketToCode(ticket, openid string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"ticket": ticket, "openid": openid}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/intp/marketcode/tickettocode", jsonData)
	if err != nil {
		return nil, fmt.Errorf("TICKET换CODE失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
