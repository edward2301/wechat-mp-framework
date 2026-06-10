package ai

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/ai"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Translate() {
	var req struct {
		Content string `json:"content"`
		From    string `json:"lfrom"`
		To      string `json:"lto"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := ai.GetAIService()
	result, err := svc.Translate(req.Content, req.From, req.To)
	if err != nil {
		h.Fail(500, "翻译失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) AddVoiceToReco() {
	var req struct {
		VoiceID string `json:"voice_id"`
		Lang    string `json:"lang"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	if req.Lang == "" {
		req.Lang = "zh_CN"
	}
	svc := ai.GetAIService()
	result, err := svc.AddVoiceToReco(req.VoiceID, req.Lang)
	if err != nil {
		h.Fail(500, "提交语音识别失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) QueryRecoResult() {
	var req struct {
		VoiceID string `json:"voice_id"`
		Lang    string `json:"lang"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	if req.Lang == "" {
		req.Lang = "zh_CN"
	}
	svc := ai.GetAIService()
	result, err := svc.QueryRecoResult(req.VoiceID, req.Lang)
	if err != nil {
		h.Fail(500, "查询语音识别结果失败: "+err.Error())
		return
	}
	h.Success(result)
}
