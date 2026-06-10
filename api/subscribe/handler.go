package subscribe

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/subscribe"
)

// Handler 订阅通知处理器
type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) DeleteTemplate() {
	var req struct {
		PriTmplID string `json:"priTmplId"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.DeleteTemplate(req.PriTmplID)
	if err != nil {
		h.Fail(500, "删除订阅模板失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetCategory() {
	svc := subscribe.GetSubscribeService()
	result, err := svc.GetCategory()
	if err != nil {
		h.Fail(500, "获取订阅类目失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetPubTemplateKeywords() {
	var req struct {
		TID string `json:"tid"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.GetPubTemplateKeywords(req.TID)
	if err != nil {
		h.Fail(500, "获取模板关键词失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetPubTemplateTitles() {
	var req struct {
		IDs   []string `json:"ids"`
		Start int      `json:"start"`
		Limit int      `json:"limit"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.GetPubTemplateTitles(req.IDs, req.Start, req.Limit)
	if err != nil {
		h.Fail(500, "获取公共模板失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetTemplate() {
	svc := subscribe.GetSubscribeService()
	result, err := svc.GetTemplate()
	if err != nil {
		h.Fail(500, "获取订阅模板列表失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) AddTemplate() {
	var req struct {
		TID       string `json:"tid"`
		KidList   []int  `json:"kidList"`
		SceneDesc string `json:"sceneDesc"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.AddTemplate(req.TID, req.KidList, req.SceneDesc)
	if err != nil {
		h.Fail(500, "选用订阅模板失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) BizSend() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.BizSend(req)
	if err != nil {
		h.Fail(500, "发送订阅通知失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) SubscribeSend() {
	var req struct {
		ToUser     string         `json:"touser"`
		TemplateID string         `json:"template_id"`
		Scene      string         `json:"scene"`
		Title      string         `json:"title"`
		Data       map[string]any `json:"data"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := subscribe.GetSubscribeService()
	result, err := svc.SubscribeSend(req.ToUser, req.TemplateID, req.Scene, req.Title, req.Data)
	if err != nil {
		h.Fail(500, "发送一次性订阅消息失败: "+err.Error())
		return
	}
	h.Success(result)
}
