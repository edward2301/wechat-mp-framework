package productcard

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/productcard"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) GetCardInfo() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := productcard.GetProductCardService()
	result, err := svc.GetCardInfo(req)
	if err != nil {
		h.Fail(500, "获取商品卡片信息失败: "+err.Error())
		return
	}
	h.Success(result)
}
