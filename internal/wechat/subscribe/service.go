// Package subscribe 微信订阅通知服务
package subscribe

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

// SubscribeService 订阅通知服务
type SubscribeService struct{}

var subscribeService *SubscribeService

// GetSubscribeService 获取订阅通知服务实例
func GetSubscribeService() *SubscribeService {
	if subscribeService == nil {
		subscribeService = &SubscribeService{}
	}
	return subscribeService
}

// ============================================================
// 订阅通知模板管理
// ============================================================

// DeleteTemplate 删除模板
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#删除模板
func (s *SubscribeService) DeleteTemplate(priTmplID string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"priTmplId": priTmplID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/wxaapi/newtmpl/deltemplate", jsonData)
	if err != nil {
		return nil, fmt.Errorf("删除订阅模板失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetCategory 获取类目
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#获取类目
func (s *SubscribeService) GetCategory() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet("https://api.weixin.qq.com/wxaapi/newtmpl/getcategory")
	if err != nil {
		return nil, fmt.Errorf("获取订阅类目失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetPubTemplateKeywords 获取模板中的关键词
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#获取模板中的关键词
func (s *SubscribeService) GetPubTemplateKeywords(tid string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"tid": tid}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/wxaapi/newtmpl/getpubtemplatekeywords", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取模板关键词失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetPubTemplateTitles 获取类目下的公共模板
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#获取类目下的公共模板
func (s *SubscribeService) GetPubTemplateTitles(ids []string, start, limit int) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"ids":   ids,
		"start": start,
		"limit": limit,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/wxaapi/newtmpl/getpubtemplatetitles", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取公共模板失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetTemplate 获取已有模板列表
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#获取模板列表
func (s *SubscribeService) GetTemplate() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet("https://api.weixin.qq.com/wxaapi/newtmpl/gettemplate")
	if err != nil {
		return nil, fmt.Errorf("获取订阅模板列表失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// AddTemplate 选用模板
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#选用模板
func (s *SubscribeService) AddTemplate(tid string, kidList []int, sceneDesc string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"tid":       tid,
		"kidList":   kidList,
		"sceneDesc": sceneDesc,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/wxaapi/newtmpl/addtemplate", jsonData)
	if err != nil {
		return nil, fmt.Errorf("选用订阅模板失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// BizSend 发送订阅通知
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Subscription_Messages/api.html#发送订阅通知
func (s *SubscribeService) BizSend(params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/message/subscribe/bizsend", jsonData)
	if err != nil {
		return nil, fmt.Errorf("发送订阅通知失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// SubscribeSend 发送一次性订阅消息
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Message_Management/One-time_subscription_info.html
func (s *SubscribeService) SubscribeSend(touser, templateID, scene, title string, data map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"touser":      touser,
		"template_id": templateID,
		"scene":       scene,
		"title":       title,
		"data":        data,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/message/template/subscribe", jsonData)
	if err != nil {
		return nil, fmt.Errorf("发送一次性订阅消息失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
