package medical

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/medical"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) SendChannelMsg() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := medical.GetMedicalService()
	result, err := svc.SendChannelMsg(req)
	if err != nil {
		h.Fail(500, "就医助手消息推送失败: "+err.Error())
		return
	}
	h.Success(result)
}
