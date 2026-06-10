package qrcodejump

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/qrcodejump"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Get() {
	svc := qrcodejump.GetQRCodeJumpService()
	result, err := svc.Get()
	if err != nil {
		h.Fail(500, "获取二维码规则失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Add() {
	var req struct {
		Prefix        string `json:"prefix"`
		PermitSubRule string `json:"permit_sub_rule"`
		Path          string `json:"path"`
		OpenVersion   int    `json:"open_version"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := qrcodejump.GetQRCodeJumpService()
	result, err := svc.Add(req.Prefix, req.PermitSubRule, req.Path, req.OpenVersion)
	if err != nil {
		h.Fail(500, "添加二维码规则失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Publish() {
	var req struct {
		Prefix string `json:"prefix"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := qrcodejump.GetQRCodeJumpService()
	result, err := svc.Publish(req.Prefix)
	if err != nil {
		h.Fail(500, "发布二维码规则失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Delete() {
	var req struct {
		Prefix string `json:"prefix"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := qrcodejump.GetQRCodeJumpService()
	result, err := svc.Delete(req.Prefix)
	if err != nil {
		h.Fail(500, "删除二维码规则失败: "+err.Error())
		return
	}
	h.Success(result)
}
