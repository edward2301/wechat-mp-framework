// Package jssdk JS-SDK 集成 HTTP Handler
package jssdk

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/jssdk"
)

// Handler JS-SDK Handler
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建 Handler 实例
func NewHandler() *Handler {
	return &Handler{}
}

// GetJSSDKConfig 获取 JS-SDK 配置
// POST /wechat/jssdk/config
func (h *Handler) GetJSSDKConfig() {
	var req JSSDKConfigRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "Invalid request: "+err.Error())
		return
	}

	service := jssdk.GetJSSDKService()
	config, err := service.GetJSSDKConfig(req.URL)
	if err != nil {
		h.Fail(500, "Failed to get JSSDK config: "+err.Error())
		return
	}

	resp := JSSDKConfigResponse{
		AppID:     config.AppID,
		Timestamp: config.Timestamp,
		NonceStr:  config.NonceStr,
		Signature: config.Signature,
	}
	h.Success(resp)
}
