// Package qrcodejump 微信扫二维码打开小程序服务
package qrcodejump

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type QRCodeJumpService struct{}

var qrCodeJumpService *QRCodeJumpService

func GetQRCodeJumpService() *QRCodeJumpService {
	if qrCodeJumpService == nil {
		qrCodeJumpService = &QRCodeJumpService{}
	}
	return qrCodeJumpService
}

// Get 获取已配置的二维码规则
// https://developers.weixin.qq.com/doc/offiaccount/qrcode_jump/open_miniprogram.html
func (s *QRCodeJumpService) Get() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"action": "get"}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpget", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取二维码规则失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Add 增加或修改二维码规则
func (s *QRCodeJumpService) Add(prefix, permitSubRule, path string, openVersion int) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"prefix":          prefix,
		"permit_sub_rule": permitSubRule,
		"path":            path,
		"open_version":    openVersion,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpadd", jsonData)
	if err != nil {
		return nil, fmt.Errorf("添加二维码规则失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Publish 发布二维码规则
func (s *QRCodeJumpService) Publish(prefix string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"prefix": prefix}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumppublish", jsonData)
	if err != nil {
		return nil, fmt.Errorf("发布二维码规则失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Delete 删除二维码规则
func (s *QRCodeJumpService) Delete(prefix string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"prefix": prefix}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpdelete", jsonData)
	if err != nil {
		return nil, fmt.Errorf("删除二维码规则失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
