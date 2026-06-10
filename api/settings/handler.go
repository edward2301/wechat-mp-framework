package settings

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/settings"
)

// Handler 基础接口/OpenAPI管理处理器
type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

// GetToken 获取接口调用凭据
func (h *Handler) GetToken() {
	svc := settings.GetSettingsService()
	result, err := svc.GetToken()
	if err != nil {
		h.Fail(500, "获取token失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetStableToken 获取稳定版接口调用凭据
func (h *Handler) GetStableToken() {
	svc := settings.GetSettingsService()
	result, err := svc.GetStableToken()
	if err != nil {
		h.Fail(500, "获取稳定版token失败: "+err.Error())
		return
	}
	h.Success(result)
}

// CheckCallback 网络通信检测
func (h *Handler) CheckCallback() {
	var req struct {
		Action   string `json:"action"`
		Operator string `json:"check_operator"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	if req.Action == "" {
		req.Action = "all"
	}
	if req.Operator == "" {
		req.Operator = "DEFAULT"
	}

	svc := settings.GetSettingsService()
	result, err := svc.CheckCallback(req.Action, req.Operator)
	if err != nil {
		h.Fail(500, "网络检测失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetAPIDomainIP 获取微信API服务器IP
func (h *Handler) GetAPIDomainIP() {
	svc := settings.GetSettingsService()
	result, err := svc.GetAPIDomainIP()
	if err != nil {
		h.Fail(500, "获取API服务器IP失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetCallbackIP 获取微信推送服务器IP
func (h *Handler) GetCallbackIP() {
	svc := settings.GetSettingsService()
	result, err := svc.GetCallbackIP()
	if err != nil {
		h.Fail(500, "获取推送服务器IP失败: "+err.Error())
		return
	}
	h.Success(result)
}

// ClearQuota 重置API调用次数
func (h *Handler) ClearQuota() {
	svc := settings.GetSettingsService()
	result, err := svc.ClearQuota()
	if err != nil {
		h.Fail(500, "重置调用次数失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetQuota 查询API调用额度
func (h *Handler) GetQuota() {
	var req struct {
		CgiPath string `json:"cgi_path"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}

	svc := settings.GetSettingsService()
	result, err := svc.GetQuota(req.CgiPath)
	if err != nil {
		h.Fail(500, "查询调用额度失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetRidInfo 查询rid信息
func (h *Handler) GetRidInfo() {
	var req struct {
		RID string `json:"rid"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	if req.RID == "" {
		h.Fail(400, "rid不能为空")
		return
	}

	svc := settings.GetSettingsService()
	result, err := svc.GetRidInfo(req.RID)
	if err != nil {
		h.Fail(500, "查询rid信息失败: "+err.Error())
		return
	}
	h.Success(result)
}

// ClearQuotaV2 使用AppSecret重置API调用次数
func (h *Handler) ClearQuotaV2() {
	svc := settings.GetSettingsService()
	result, err := svc.ClearQuotaV2()
	if err != nil {
		h.Fail(500, "重置调用次数失败(v2): "+err.Error())
		return
	}
	h.Success(result)
}

// ClearQuotaByAPI 重置指定API调用次数
func (h *Handler) ClearQuotaByAPI() {
	var req struct {
		CgiPath string `json:"cgi_path"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}

	svc := settings.GetSettingsService()
	result, err := svc.ClearQuotaByAPI(req.CgiPath)
	if err != nil {
		h.Fail(500, "重置指定API调用次数失败: "+err.Error())
		return
	}
	h.Success(result)
}
