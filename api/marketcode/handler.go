package marketcode

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/marketcode"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) ApplyCode() {
	var req struct {
		CodeCount int64 `json:"code_count"`
		IsvAppID  int64 `json:"isv_application_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.ApplyCode(req.CodeCount, req.IsvAppID)
	if err != nil {
		h.Fail(500, "申请二维码失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ApplyCodeQuery() {
	var req struct {
		ApplicationID int64 `json:"application_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.ApplyCodeQuery(req.ApplicationID)
	if err != nil {
		h.Fail(500, "查询二维码申请单失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ApplyCodeDownload() {
	var req struct {
		ApplicationID int64 `json:"application_id"`
		CodeCount     int64 `json:"code_count"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.ApplyCodeDownload(req.ApplicationID, req.CodeCount)
	if err != nil {
		h.Fail(500, "下载二维码包失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) CodeActive() {
	var req struct {
		Code   string `json:"code"`
		OpenID string `json:"openid"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.CodeActive(req.Code, req.OpenID)
	if err != nil {
		h.Fail(500, "激活二维码失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) CodeActiveQuery() {
	var req struct {
		Code   string `json:"code"`
		OpenID string `json:"openid"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.CodeActiveQuery(req.Code, req.OpenID)
	if err != nil {
		h.Fail(500, "查询二维码激活状态失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) TicketToCode() {
	var req struct {
		Ticket string `json:"ticket"`
		OpenID string `json:"openid"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := marketcode.GetMarketCodeService()
	result, err := svc.TicketToCode(req.Ticket, req.OpenID)
	if err != nil {
		h.Fail(500, "TICKET换CODE失败: "+err.Error())
		return
	}
	h.Success(result)
}
