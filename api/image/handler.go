package image

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/image"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) AICrop() {
	var req AICropRequest
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := image.GetImageService()
	result, err := svc.AICrop(req.ImgURL, req.Ratios)
	if err != nil {
		h.Fail(500, "AI裁剪失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) QRCode() {
	var req QRCodeRequest
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := image.GetImageService()
	result, err := svc.QRCode(req.ImgURL)
	if err != nil {
		h.Fail(500, "识别二维码失败: "+err.Error())
		return
	}
	h.Success(result)
}
