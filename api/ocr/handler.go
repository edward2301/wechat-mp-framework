package ocr

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/ocr"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Menu() {
	var req struct {
		ImgURL string `json:"img_url"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.Menu(req.ImgURL)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Common() {
	var req struct {
		ImgURL string `json:"img_url"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.Common(req.ImgURL)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Driving() {
	var req struct {
		ImgURL string `json:"img_url"`
		Type   int    `json:"type"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.Driving(req.ImgURL, req.Type)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Bankcard() {
	var req struct {
		ImgURL string `json:"img_url"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.Bankcard(req.ImgURL)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) BizLicense() {
	var req struct {
		ImgURL string `json:"img_url"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.BizLicense(req.ImgURL)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) DrivingLicense() {
	var req struct {
		ImgURL string `json:"img_url"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.DrivingLicense(req.ImgURL)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) IDCard() {
	var req struct {
		ImgURL string `json:"img_url"`
		Type   int    `json:"type"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ocr.GetOCRService()
	result, err := svc.IDCard(req.ImgURL, req.Type)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}
