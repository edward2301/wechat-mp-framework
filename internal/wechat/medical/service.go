// Package medical 微信就医助手服务
package medical

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type MedicalService struct{}

var medicalService *MedicalService

func GetMedicalService() *MedicalService {
	if medicalService == nil {
		medicalService = &MedicalService{}
	}
	return medicalService
}

// SendChannelMsg 消息推送接口
// https://developers.weixin.qq.com/doc/offiaccount/City_Service/Medical_Assistant.html
func (s *MedicalService) SendChannelMsg(params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cityservice/sendchannelmsg", jsonData)
	if err != nil {
		return nil, fmt.Errorf("就医助手消息推送失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
