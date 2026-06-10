package auth

import (
	"net/http"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/auth"
)

// Handler 认证模块处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建认证处理器
func NewHandler() *Handler {
	return &Handler{}
}

// Register POST /auth/register 用户注册
func (h *Handler) Register() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	var req RegisterRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[AUTH] Register failed: invalid request body | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	log.Get().Infof("[AUTH] Register attempt | request_id=%s client_ip=%s username=%s email=%s",
		requestID, clientIP, req.Username, req.Email)

	svc := auth.GetAuthService()
	result, err := svc.Register(&auth.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		Nickname: req.Nickname,
	})
	if err != nil {
		log.ErrorEntry("Register failed").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithField("username", req.Username).
			WithError(err).
			Log()
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	log.Get().Infof("[AUTH] Register success | request_id=%s client_ip=%s username=%s user_id=%v duration=%v",
		requestID, clientIP, req.Username, result, time.Since(startTime))

	h.Success(result)
}

// Login POST /auth/login 用户登录（支持SSO）
func (h *Handler) Login() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userAgent := h.Ctx.Input.Header("User-Agent")

	var req LoginRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[AUTH] Login failed: invalid request body | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	log.Get().Infof("[AUTH] Login attempt | request_id=%s client_ip=%s username=%s",
		requestID, clientIP, req.Username)

	svc := auth.GetAuthService()
	result, err := svc.LoginEx(&auth.LoginRequestEx{
		Username:          req.Username,
		Password:          req.Password,
		DeviceFingerprint: req.DeviceFingerprint,
		IP:                clientIP,
		UserAgent:         userAgent,
	})
	if err != nil {
		log.ErrorEntry("Login failed").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithField("username", req.Username).
			WithError(err).
			Log()
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	log.Get().Infof("[AUTH] Login success | request_id=%s client_ip=%s username=%s has_token=%v duration=%v",
		requestID, clientIP, req.Username, result != nil && result.Token != "", time.Since(startTime))

	h.Success(result)
}

// Logout POST /auth/logout 用户登出
func (h *Handler) Logout() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userAgent := h.Ctx.Input.Header("User-Agent")
	token := h.ExtractBearerToken()

	log.Get().Infof("[AUTH] Logout attempt | request_id=%s client_ip=%s token_prefix=%s...",
		requestID, clientIP, safeTokenPrefix(token))

	if token == "" {
		log.Get().Warnf("[AUTH] Logout failed: missing token | request_id=%s client_ip=%s",
			requestID, clientIP)
		h.Fail(http.StatusUnauthorized, "missing token")
		return
	}

	svc := auth.GetAuthService()
	if err := svc.LogoutEx(token, clientIP, userAgent); err != nil {
		log.ErrorEntry("Logout failed").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithError(err).
			Log()
		h.Fail(http.StatusInternalServerError, err.Error())
		return
	}

	log.Get().Infof("[AUTH] Logout success | request_id=%s client_ip=%s duration=%v",
		requestID, clientIP, time.Since(startTime))
	h.SuccessMsg("logout success")
}

// GetProfile GET /auth/profile 获取用户资料
func (h *Handler) GetProfile() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userAgent := h.Ctx.Input.Header("User-Agent")
	token := h.ExtractBearerToken()
	deviceFP := h.Ctx.Input.Header("X-Device-Fingerprint")

	log.DebugEntry("GetProfile called").
		WithField("request_id", requestID).
		WithField("client_ip", clientIP).
		WithField("token_prefix", safeTokenPrefix(token)).
		Log()

	svc := auth.GetAuthService()
	user, err := svc.VerifyTokenEx(token, clientIP, userAgent, deviceFP)
	if err != nil {
		log.Get().Warnf("[AUTH] GetProfile failed: unauthorized | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	log.Get().Infof("[AUTH] GetProfile success | request_id=%s client_ip=%s user_id=%d username=%s duration=%v",
		requestID, clientIP, user.ID, user.Username, time.Since(startTime))

	h.Success(user)
}

// UpdateProfile PUT /auth/profile 更新用户资料
func (h *Handler) UpdateProfile() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userAgent := h.Ctx.Input.Header("User-Agent")
	token := h.ExtractBearerToken()
	deviceFP := h.Ctx.Input.Header("X-Device-Fingerprint")

	log.Get().Infof("[AUTH] UpdateProfile attempt | request_id=%s client_ip=%s",
		requestID, clientIP)

	user, err := auth.GetAuthService().VerifyTokenEx(token, clientIP, userAgent, deviceFP)
	if err != nil {
		log.Get().Warnf("[AUTH] UpdateProfile failed: unauthorized | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	var req UpdateProfileRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[AUTH] UpdateProfile failed: invalid request | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	if err := auth.GetAuthService().UpdateUserProfile(user.ID, req.Nickname, req.Email); err != nil {
		log.Get().Warnf("[AUTH] UpdateProfile failed: database error | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusInternalServerError, "failed to update profile")
		return
	}

	log.Get().Infof("[AUTH] UpdateProfile success | request_id=%s client_ip=%s user_id=%d nickname=%s email=%s duration=%v",
		requestID, clientIP, user.ID, req.Nickname, req.Email, time.Since(startTime))

	h.Success(ProfileUpdateResponse{
		Nickname: req.Nickname,
		Email:    req.Email,
	})
}

// ChangePassword PUT /auth/password 修改密码
func (h *Handler) ChangePassword() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userAgent := h.Ctx.Input.Header("User-Agent")
	token := h.ExtractBearerToken()
	deviceFP := h.Ctx.Input.Header("X-Device-Fingerprint")

	log.Get().Infof("[AUTH] ChangePassword attempt | request_id=%s client_ip=%s",
		requestID, clientIP)

	user, err := auth.GetAuthService().VerifyTokenEx(token, clientIP, userAgent, deviceFP)
	if err != nil {
		log.Get().Warnf("[AUTH] ChangePassword failed: unauthorized | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	var req ChangePasswordRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[AUTH] ChangePassword failed: invalid request | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	authSvc := auth.GetAuthService()
	if err := authSvc.ChangePassword(user.Username, req.OldPassword, req.NewPassword); err != nil {
		log.ErrorEntry("ChangePassword failed").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithField("user_id", user.ID).
			WithError(err).
			Log()
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	log.Get().Infof("[AUTH] ChangePassword success | request_id=%s client_ip=%s user_id=%d duration=%v",
		requestID, clientIP, user.ID, time.Since(startTime))

	h.SuccessMsg("password changed successfully")
}

// GetSessions GET /auth/sessions 获取当前用户的活跃会话
func (h *Handler) GetSessions() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	token := h.ExtractBearerToken()

	log.Get().Infof("[AUTH] GetSessions | request_id=%s client_ip=%s", requestID, clientIP)

	user, err := auth.GetAuthService().VerifyToken(token)
	if err != nil {
		log.Get().Warnf("[AUTH] GetSessions failed: unauthorized | request_id=%s client_ip=%s error=%v",
			requestID, clientIP, err)
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	sessions, err := auth.GetAuthService().GetUserSessions(user.Username)
	if err != nil {
		log.ErrorEntry("GetSessions failed").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithError(err).
			Log()
		h.Fail(http.StatusInternalServerError, err.Error())
		return
	}

	log.Get().Infof("[AUTH] GetSessions success | request_id=%s client_ip=%s username=%s duration=%v",
		requestID, clientIP, user.Username, time.Since(startTime))

	h.Success(sessions)
}

// ============================================================
// 辅助函数
// ============================================================

// safeTokenPrefix 安全截取token前缀
func safeTokenPrefix(token string) string {
	if len(token) > 8 {
		return token[:8]
	}
	return token
}

// UserHandler 用户认证处理器（向后兼容别名）
// 注意：新代码应使用 auth.Handler
type UserHandler = Handler
