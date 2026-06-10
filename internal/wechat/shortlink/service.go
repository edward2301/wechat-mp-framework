// Package shortlink 微信长链转短链服务
package shortlink

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type ShortLinkService struct{}

var shortLinkService *ShortLinkService

func GetShortLinkService() *ShortLinkService {
	if shortLinkService == nil {
		shortLinkService = &ShortLinkService{}
	}
	return shortLinkService
}

// Shorten 长链转短链
// https://developers.weixin.qq.com/doc/offiaccount/Account_Management/URL_Shortener.html
func (s *ShortLinkService) Shorten(longURL string, expire int) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"action":    "long2short",
		"long_data": longURL,
	}
	if expire > 0 {
		body["expire_seconds"] = expire
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/shorten/gen", jsonData)
	if err != nil {
		return nil, fmt.Errorf("长链转短链失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Fetch 短链获取长链
func (s *ShortLinkService) Fetch(action, shortKey string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"action":    action,
		"short_key": shortKey,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/shorten/fetch", jsonData)
	if err != nil {
		return nil, fmt.Errorf("短链获取长链失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
