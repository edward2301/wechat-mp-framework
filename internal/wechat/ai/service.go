// Package ai 微信AI开放接口服务
package ai

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type AIService struct{}

var aiService *AIService

func GetAIService() *AIService {
	if aiService == nil {
		aiService = &AIService{}
	}
	return aiService
}

// Translate 微信翻译
// https://developers.weixin.qq.com/doc/offiaccount/Intelligent_Interface/AI_Interface.html
func (s *AIService) Translate(content, from, to string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"content": content,
		"lfrom":   from,
		"lto":     to,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/media/voice/translatecontent", jsonData)
	if err != nil {
		return nil, fmt.Errorf("翻译失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// AddVoiceToReco 提交语音识别请求
// https://developers.weixin.qq.com/doc/offiaccount/Intelligent_Interface/AI_Interface.html
func (s *AIService) AddVoiceToReco(voiceID, lang string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"format":   "mp3",
		"voice_id": voiceID,
		"lang":     lang,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/media/voice/addvoicetorecofortext", jsonData)
	if err != nil {
		return nil, fmt.Errorf("提交语音识别失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// QueryRecoResult 查询语音识别结果
func (s *AIService) QueryRecoResult(voiceID, lang string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{
		"voice_id": voiceID,
		"lang":     lang,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/media/voice/queryrecoresultfortext", jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询语音识别结果失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
