// Package productcard 微信商品卡片服务
package productcard

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type ProductCardService struct{}

var productCardService *ProductCardService

func GetProductCardService() *ProductCardService {
	if productCardService == nil {
		productCardService = &ProductCardService{}
	}
	return productCardService
}

// GetCardInfo 获取商品卡片信息
func (s *ProductCardService) GetCardInfo(params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/product/get", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取商品卡片信息失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
