package autoreply

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/autoreply"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) GetAutoReplyInfo() {
	svc := autoreply.GetAutoReplyService()
	result, err := svc.GetAutoReplyInfo()
	if err != nil {
		h.Fail(500, "获取自动回复规则失败: "+err.Error())
		return
	}
	h.Success(result)
}
