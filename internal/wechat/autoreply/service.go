// Package autoreply 微信自动回复服务
package autoreply

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type AutoReplyService struct{}

var autoReplyService *AutoReplyService

func GetAutoReplyService() *AutoReplyService {
	if autoReplyService == nil {
		autoReplyService = &AutoReplyService{}
	}
	return autoReplyService
}

// GetAutoReplyInfo 获取自动回复规则
// https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Getting_Rules_for_Auto_Replies.html
func (s *AutoReplyService) GetAutoReplyInfo() (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet("https://api.weixin.qq.com/cgi-bin/get_current_autoreply_info")
	if err != nil {
		return nil, fmt.Errorf("获取自动回复规则失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
