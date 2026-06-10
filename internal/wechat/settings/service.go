// Package settings 微信基础接口与OpenAPI管理服务
package settings

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

// SettingsService 基础接口服务
type SettingsService struct{}

var settingsService *SettingsService

// GetSettingsService 获取基础接口服务实例
func GetSettingsService() *SettingsService {
	if settingsService == nil {
		settingsService = &SettingsService{}
	}
	return settingsService
}

// ============================================================
// 基础接口
// ============================================================

// GetToken 获取接口调用凭据
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Get_access_token.html
func (s *SettingsService) GetToken() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	token, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取token失败: %w", err)
	}
	return map[string]any{
		"access_token": token,
		"appid":        client.AppID(),
	}, nil
}

// GetStableToken 强制刷新并获取稳定版接口调用凭据
// 使用 force_refresh=true 模式（每天限 20 次，间隔至少 30 秒）
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/getStableAccessToken.html
func (s *SettingsService) GetStableToken() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	token, expiresIn, err := client.ForceRefreshAccessToken()
	if err != nil {
		return nil, fmt.Errorf("强制刷新token失败: %w", err)
	}
	return map[string]any{
		"access_token": token,
		"expires_in":   expiresIn,
		"appid":        client.AppID(),
	}, nil
}

// CheckCallback 网络通信检测
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Network_Detection.html
func (s *SettingsService) CheckCallback(action string, operator string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"action":         action,
		"check_operator": operator,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/callback/check", jsonData)
	if err != nil {
		return nil, fmt.Errorf("网络检测失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetAPIDomainIP 获取微信API服务器IP
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Get_the_WeChat_server_IP_address_list.html
func (s *SettingsService) GetAPIDomainIP() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet("https://api.weixin.qq.com/cgi-bin/get_api_domain_ip")
	if err != nil {
		return nil, fmt.Errorf("获取API服务器IP失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetCallbackIP 获取微信推送服务器IP
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Get_the_WeChat_server_IP_address_list.html
func (s *SettingsService) GetCallbackIP() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	ips, err := client.GetCallbackIP()
	if err != nil {
		return nil, fmt.Errorf("获取推送服务器IP失败: %w", err)
	}
	return map[string]any{"ip_list": ips}, nil
}

// ============================================================
// OpenAPI管理
// ============================================================

// ClearQuota 重置API调用次数
// 文档: https://developers.weixin.qq.com/doc/offiaccount/openApi/get_access_token.html
func (s *SettingsService) ClearQuota() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"appid": client.AppID()}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/clear_quota", jsonData)
	if err != nil {
		return nil, fmt.Errorf("重置调用次数失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetQuota 查询API调用额度
// 文档: https://developers.weixin.qq.com/doc/offiaccount/openApi/get_api_quota.html
func (s *SettingsService) GetQuota(cgiPath string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"cgi_path": cgiPath}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/openapi/quota/get", jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询调用额度失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetRidInfo 查询rid信息
// 文档: https://developers.weixin.qq.com/doc/offiaccount/openApi/get_rid_info.html
func (s *SettingsService) GetRidInfo(rid string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"rid": rid}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/openapi/rid/get", jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询rid信息失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// ClearQuotaV2 使用AppSecret重置API调用次数
// 文档: https://developers.weixin.qq.com/doc/offiaccount/openApi/clearQuota.html
func (s *SettingsService) ClearQuotaV2() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"appid":     client.AppID(),
		"appsecret": client.AppSecret(),
	}
	jsonData, _ := json.Marshal(body)
	resp, err := wechat_core.HttpPost("https://api.weixin.qq.com/cgi-bin/clear_quota/v2", jsonData)
	if err != nil {
		return nil, fmt.Errorf("重置调用次数失败(v2): %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// ClearQuotaByAPI 重置指定API调用次数
// 文档: https://developers.weixin.qq.com/doc/offiaccount/openApi/clear_quota.html
func (s *SettingsService) ClearQuotaByAPI(cgiPath string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"appid":    client.AppID(),
		"cgi_path": cgiPath,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/openapi/quota/clear", jsonData)
	if err != nil {
		return nil, fmt.Errorf("重置指定API调用次数失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}
