// Package jssdk JS-SDK 集成 HTTP DTO
package jssdk

// JSSDKConfigRequest 获取 JS-SDK 配置请求
type JSSDKConfigRequest struct {
	URL string `json:"url" valid:"Required"` // 当前页面完整 URL（不含 #hash）
}

// JSSDKConfigResponse 获取 JS-SDK 配置响应
type JSSDKConfigResponse struct {
	AppID     string `json:"app_id"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonce_str"`
	Signature string `json:"signature"`
}
