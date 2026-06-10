package oauth

import (
	"strconv"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/oauth"
)

// Handler 网页授权处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建授权处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GenerateAuthURL 生成授权URL
// GET /wechat/oauth/url
func (h *Handler) GenerateAuthURL() {
	if !h.RequireServiceAccount("网页授权-生成授权URL") {
		return
	}

	redirectURI := h.GetString("redirect_uri")
	if redirectURI == "" {
		h.Fail(400, "redirect_uri is required")
		return
	}

	scope := h.GetString("scope", oauth.ScopeUserInfo)
	state := h.GetString("state", "")

	service := oauth.GetOAuthService()
	result, err := service.GenerateAuthURL(oauth.OAuthURLRequest{
		RedirectURI: redirectURI,
		Scope:       scope,
		State:       state,
	})
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	_ = service.SaveOAuthState(result.State, redirectURI, scope)

	h.Success(GenerateAuthURLResponse{
		URL:     result.URL,
		State:   result.State,
		FullURL: result.FullURL,
	})
}

// GetAccessToken 通过code换取access_token
// GET /wechat/oauth/token
func (h *Handler) GetAccessToken() {
	if !h.RequireServiceAccount("网页授权-获取Token") {
		return
	}

	code := h.GetString("code")
	if code == "" {
		h.Fail(400, "code is required")
		return
	}

	service := oauth.GetOAuthService()
	token, err := service.GetAccessToken(code)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(GetAccessTokenResponse{
		AccessToken:  token.AccessToken,
		ExpiresIn:    token.ExpiresIn,
		RefreshToken: token.RefreshToken,
		OpenID:       token.OpenID,
		Scope:        token.Scope,
	})
}

// RefreshToken 刷新access_token
// GET /wechat/oauth/refresh
func (h *Handler) RefreshToken() {
	if !h.RequireServiceAccount("网页授权-刷新Token") {
		return
	}

	refreshToken := h.GetString("refresh_token")
	if refreshToken == "" {
		h.Fail(400, "refresh_token is required")
		return
	}

	service := oauth.GetOAuthService()
	token, err := service.RefreshAccessToken(refreshToken)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(RefreshTokenResponse{
		AccessToken:  token.AccessToken,
		ExpiresIn:    token.ExpiresIn,
		RefreshToken: token.RefreshToken,
		OpenID:       token.OpenID,
		Scope:        token.Scope,
	})
}

// GetUserInfo 获取授权用户信息
// GET /wechat/oauth/userinfo
func (h *Handler) GetUserInfo() {
	if !h.RequireServiceAccount("网页授权-获取用户信息") {
		return
	}

	accessToken := h.GetString("access_token")
	openID := h.GetString("openid")

	if accessToken == "" {
		h.Fail(400, "access_token is required")
		return
	}
	if openID == "" {
		h.Fail(400, "openid is required")
		return
	}

	service := oauth.GetOAuthService()
	userInfo, err := service.GetUserInfo(accessToken, openID)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(userInfo)
}

// CheckToken 检验access_token是否有效
// GET /wechat/oauth/check
func (h *Handler) CheckToken() {
	if !h.RequireServiceAccount("网页授权-检验Token") {
		return
	}

	accessToken := h.GetString("access_token")
	openID := h.GetString("openid")

	if accessToken == "" {
		h.Fail(400, "access_token is required")
		return
	}
	if openID == "" {
		h.Fail(400, "openid is required")
		return
	}

	service := oauth.GetOAuthService()
	valid, err := service.CheckAccessToken(accessToken, openID)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(CheckTokenResponse{Valid: valid})
}

// FullFlow 完整授权流程
// POST /wechat/oauth/flow
func (h *Handler) FullFlow() {
	if !h.RequireServiceAccount("网页授权-完整流程") {
		return
	}

	var req OAuthFlowRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request body")
		return
	}

	if req.Code == "" {
		h.Fail(400, "code is required")
		return
	}

	service := oauth.GetOAuthService()
	result, err := service.FullOAuthFlow(req.Code)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(result)
}

// GetOAuthState 获取授权状态
// GET /wechat/oauth/state/:state
func (h *Handler) GetOAuthState() {
	state := h.GetString(":state")
	if state == "" {
		h.Fail(400, "state is required")
		return
	}

	service := oauth.GetOAuthService()
	oauthState, err := service.GetOAuthState(state)
	if err != nil {
		h.Fail(404, "state not found or expired")
		return
	}

	h.Success(oauthState)
}

// ListOAuthStates 获取授权状态列表
// GET /wechat/oauth/states
func (h *Handler) ListOAuthStates() {
	page, _ := strconv.Atoi(h.GetString("page", "1"))
	pageSize, _ := strconv.Atoi(h.GetString("page_size", "20"))

	service := oauth.GetOAuthService()
	states, total, err := service.ListOAuthStates(page, pageSize)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(ListOAuthStatesResponse{
		List:     states,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// CleanupExpiredStates 清理过期的授权状态
// DELETE /wechat/oauth/cleanup
func (h *Handler) CleanupExpiredStates() {
	service := oauth.GetOAuthService()
	count, err := service.CleanupExpiredStates()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(CleanupStatesResponse{DeletedCount: count})
}

// GeneratePCLoginURL 生成PC端扫码登录URL
// GET /wechat/oauth/pc/url
func (h *Handler) GeneratePCLoginURL() {
	if !h.RequireServiceAccount("网页授权-PC扫码登录") {
		return
	}

	redirectURI := h.GetString("redirect_uri")
	if redirectURI == "" {
		h.Fail(400, "redirect_uri is required")
		return
	}

	service := oauth.GetOAuthService()
	url, err := service.GeneratePCLoginURL(redirectURI)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(PCLoginURLResponse{URL: url})
}

// OAuthHandler 向后兼容别名
type OAuthHandler = Handler
