package shortlink

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/shortlink"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Shorten() {
	var req struct {
		LongURL string `json:"long_url"`
		Expire  int    `json:"expire_seconds"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := shortlink.GetShortLinkService()
	result, err := svc.Shorten(req.LongURL, req.Expire)
	if err != nil {
		h.Fail(500, "长链转短链失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Fetch() {
	var req struct {
		Action   string `json:"action"`
		ShortKey string `json:"short_key"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := shortlink.GetShortLinkService()
	result, err := svc.Fetch(req.Action, req.ShortKey)
	if err != nil {
		h.Fail(500, "短链获取长链失败: "+err.Error())
		return
	}
	h.Success(result)
}
