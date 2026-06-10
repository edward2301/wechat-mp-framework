// Package image 微信图像处理服务
package image

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type ImageService struct{}

var imageService *ImageService

func GetImageService() *ImageService {
	if imageService == nil {
		imageService = &ImageService{}
	}
	return imageService
}

// AICrop AI智能裁剪
// https://developers.weixin.qq.com/doc/offiaccount/Intelligent_Interface/img_ocr.html
func (s *ImageService) AICrop(imgURL string, ratios []string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{"img_url": imgURL, "ratios": ratios}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cv/img/aicrop", jsonData)
	if err != nil {
		return nil, fmt.Errorf("AI裁剪失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// QRCode 识别二维码
// https://developers.weixin.qq.com/doc/offiaccount/Intelligent_Interface/img_ocr.html
func (s *ImageService) QRCode(imgURL string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"img_url": imgURL}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cv/img/qrcode", jsonData)
	if err != nil {
		return nil, fmt.Errorf("识别二维码失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
