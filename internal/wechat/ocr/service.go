// Package ocr 微信OCR识别服务
package ocr

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type OCRService struct{}

var ocrService *OCRService

func GetOCRService() *OCRService {
	if ocrService == nil {
		ocrService = &OCRService{}
	}
	return ocrService
}

// Menu 菜单OCR识别
func (s *OCRService) Menu(imgURL string) (map[string]any, error) {
	return s.ocrRequest("https://api.weixin.qq.com/cv/ocr/menu", imgURL)
}

// Common 通用印刷体OCR识别
func (s *OCRService) Common(imgURL string) (map[string]any, error) {
	return s.ocrRequest("https://api.weixin.qq.com/cv/ocr/comm", imgURL)
}

// Driving 行驶证OCR识别
func (s *OCRService) Driving(imgURL string, typ int) (map[string]any, error) {
	body := map[string]any{"img_url": imgURL, "type": typ}
	jsonData, _ := json.Marshal(body)
	return s.postOCR("https://api.weixin.qq.com/cv/ocr/driving", jsonData)
}

// Bankcard 银行卡OCR识别
func (s *OCRService) Bankcard(imgURL string) (map[string]any, error) {
	return s.ocrRequest("https://api.weixin.qq.com/cv/ocr/bankcard", imgURL)
}

// BizLicense 营业执照OCR识别
func (s *OCRService) BizLicense(imgURL string) (map[string]any, error) {
	return s.ocrRequest("https://api.weixin.qq.com/cv/ocr/bizlicense", imgURL)
}

// DrivingLicense 驾驶证OCR识别
func (s *OCRService) DrivingLicense(imgURL string) (map[string]any, error) {
	return s.ocrRequest("https://api.weixin.qq.com/cv/ocr/drivinglicense", imgURL)
}

// IDCard 身份证OCR识别
func (s *OCRService) IDCard(imgURL string, typ int) (map[string]any, error) {
	body := map[string]any{"img_url": imgURL, "type": typ}
	jsonData, _ := json.Marshal(body)
	return s.postOCR("https://api.weixin.qq.com/cv/ocr/idcard", jsonData)
}

func (s *OCRService) ocrRequest(url, imgURL string) (map[string]any, error) {
	body := map[string]string{"img_url": imgURL}
	jsonData, _ := json.Marshal(body)
	return s.postOCR(url, jsonData)
}

func (s *OCRService) postOCR(url string, jsonData []byte) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPPost(url, jsonData)
	if err != nil {
		return nil, fmt.Errorf("OCR请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
