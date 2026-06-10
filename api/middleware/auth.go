package middleware

import (
	"net/http"
	"strings"

	"github.com/beego/beego/v2/server/web/context"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/auth"
	"wechat-beego-framework/services/database"
)

const (
	// AuthTokenKey 认证token的context key
	AuthTokenKey = "auth_token"
	// AuthUserKey 认证用户的context key
	AuthUserKey = "auth_user"
	// AuthSkipPaths 不需要认证的路径（前缀匹配）
	// /auth       - 登录/注册/Profile等（由Handler自行验证Token）
	// /console    - 控制台页面
	// /static/css,/static/js,/static/img - 静态资源（CSS/JS/图片）
	// /login      - 登录页面
	// /ws         - WebSocket实时通信（无法携带Bearer Token，需保留公开）
	// /index      - 首页别名
	// 注意：素材下载/预览类路径（/wechat/media/download, /wechat/media/temp/download, /wechat/media/preview 等）
	// 不在此处逐条列出，而是在 shouldSkipAuth 中通过 HTTP Method + 路径模式统一判断（见 isPublicMediaGET 函数）。
	AuthSkipPaths = "/auth,/console,/static/css,/static/js,/static/img,/login,/ws,/index"
)

// Auth 认证中间件
func Auth() FilterFunc {
	return func(ctx *context.Context) bool {
		requestID := GetRequestID(ctx)
		clientIP := GetClientIP(ctx)
		path := ctx.Request.URL.Path
		method := ctx.Request.Method

		// 检查是否跳过认证
		if shouldSkipAuth(method, path) {
			return true
		}

		// 提取Bearer Token
		token := extractBearerToken(ctx)
		if token == "" {
			log.Get().Warnf("[AUTH] Missing token | request_id=%s client_ip=%s path=%s",
				requestID, clientIP, path)
			writeUnauthorized(ctx, "missing token")
			return false
		}

		// 验证Token
		svc := auth.GetAuthService()
		user, err := svc.VerifyToken(token)
		if err != nil {
			log.Get().Warnf("[AUTH] Invalid token | request_id=%s client_ip=%s path=%s error=%v",
				requestID, clientIP, path, err)
			writeUnauthorized(ctx, "invalid token")
			return false
		}

		// 将用户信息存储到context
		ctx.Input.SetData(AuthUserKey, user)
		ctx.Input.SetData(AuthTokenKey, token)

		return true
	}
}

// OptionalAuth 可选认证中间件（不强制要求认证）
func OptionalAuth() FilterFunc {
	return func(ctx *context.Context) bool {
		token := extractBearerToken(ctx)
		if token == "" {
			return true
		}

		svc := auth.GetAuthService()
		user, err := svc.VerifyToken(token)
		if err == nil {
			ctx.Input.SetData(AuthUserKey, user)
			ctx.Input.SetData(AuthTokenKey, token)
		}
		return true
	}
}

// extractBearerToken 从请求头提取Bearer Token
func extractBearerToken(ctx *context.Context) string {
	auth := ctx.Request.Header.Get("Authorization")
	if len(auth) > 7 && strings.ToLower(auth[:7]) == "bearer " {
		return auth[7:]
	}
	return ""
}

// shouldSkipAuth 检查请求是否应该跳过认证
// 同时检查 HTTP Method，确保只有安全的 GET 类内容交付接口可以匿名访问
func shouldSkipAuth(method, path string) bool {
	// 精确路径跳过认证（不走前缀匹配，避免误伤子路径）
	exactSkipPaths := map[string]bool{
		"/":                  true, // 根路径
		"/index":             true, // 首页别名
		"/admin":             true, // 管理后台SPA入口页面（静态HTML，登录页需公开访问）
		"/wechat":            true, // 微信服务器回调（GET验证签名、POST消息处理）
		"/wechat/health":     true, // 微信健康检查（公开接口）
		"/wechat/pay/notify": true, // 微信支付结果通知（微信服务器回调，无JWT）
		// 注意：/wechat/config 已从白名单移除 —— 该接口返回 AppID/Token/AESKey 等敏感信息，必须要求认证
	}
	if exactSkipPaths[path] {
		return true
	}

	// 素材/文件类内容交付接口（GET 请求）—— 被 img / video / audio 等 HTML 标签作为 src 引用，
	// 浏览器不会在这些请求中携带 Authorization 头，因此必须对 GET 请求放开认证
	if strings.HasPrefix(path, "/wechat/media/") && method == "GET" {
		if isPublicMediaGET(path) {
			return true
		}
	}

	skipPaths := strings.Split(AuthSkipPaths, ",")
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// isPublicMediaGET 判断某个 GET 请求的 /wechat/media/* 路径是否可以公开访问（无需认证）
// 所有内容是素材的下载/预览类接口均应在此统一声明，不再逐条追加到 AuthSkipPaths 全局常量
func isPublicMediaGET(path string) bool {
	// 素材下载（永久素材）      GET /wechat/media/download/:mediaId
	// 素材下载（临时素材）      GET /wechat/media/temp/download/:mediaId
	// 素材预览                GET /wechat/media/preview
	switch {
	case strings.HasPrefix(path, "/wechat/media/download/"):
		return true
	case strings.HasPrefix(path, "/wechat/media/temp/download/"):
		return true
	case path == "/wechat/media/preview":
		return true
	}
	return false
}

// writeUnauthorized 返回未授权响应
func writeUnauthorized(ctx *context.Context, message string) {
	ctx.ResponseWriter.Header().Set("Content-Type", "application/json")
	ctx.ResponseWriter.WriteHeader(http.StatusUnauthorized)
	ctx.ResponseWriter.Write([]byte(`{"code":401,"message":"` + message + `"}`))
	// 标记响应已写入，阻止后续 handler 执行
	ctx.ResponseWriter.Started = true
}

// GetAuthUser 获取当前认证用户
func GetAuthUser(ctx *context.Context) interface{} {
	return ctx.Input.GetData(AuthUserKey)
}

// GetAuthToken 获取当前认证token
func GetAuthToken(ctx *context.Context) string {
	token, _ := ctx.Input.GetData(AuthTokenKey).(string)
	return token
}

// RequireRole 角色验证中间件工厂
// 支持的角色：admin, operator, viewer
func RequireRole(roles ...string) FilterFunc {
	return func(ctx *context.Context) bool {
		user := GetAuthUser(ctx)
		if user == nil {
			writeForbidden(ctx, "unauthorized")
			return false
		}

		// 获取用户角色
		role := getUserRoleFromContext(ctx)
		if role == "" {
			writeForbidden(ctx, "role not found")
			return false
		}

		// 如果没有指定角色列表，则只要求已登录
		if len(roles) == 0 {
			return true
		}

		// 检查用户角色是否在允许的角色列表中
		for _, allowedRole := range roles {
			if role == allowedRole {
				return true
			}
		}

		writeForbidden(ctx, "insufficient permissions")
		return false
	}
}

// getUserRoleFromContext 从 context 获取用户角色
func getUserRoleFromContext(ctx *context.Context) string {
	user := GetAuthUser(ctx)
	if user == nil {
		return ""
	}

	// 类型断言获取用户信息
	if authUser, ok := user.(map[string]interface{}); ok {
		if role, exists := authUser["role"]; exists {
			if roleStr, ok := role.(string); ok {
				return roleStr
			}
		}
	}

	// 兼容旧格式：从 username 字段查询数据库
	if authUser, ok := user.(map[string]interface{}); ok {
		if username, exists := authUser["username"]; exists {
			if usernameStr, ok := username.(string); ok {
				return getUserRoleFromDB(usernameStr)
			}
		}
	}

	return ""
}

// getUserRoleFromDB 从数据库获取用户角色
func getUserRoleFromDB(username string) string {
	if username == "" {
		return ""
	}

	o := database.GetORM()
	if o == nil {
		return ""
	}

	var user struct {
		Role string `orm:"column(role)"`
	}
	err := o.QueryTable("users").Filter("username", username).One(&user)
	if err != nil {
		return ""
	}
	return user.Role
}

// writeForbidden 返回禁止访问响应
func writeForbidden(ctx *context.Context, message string) {
	ctx.ResponseWriter.Header().Set("Content-Type", "application/json")
	ctx.ResponseWriter.WriteHeader(http.StatusForbidden)
	ctx.ResponseWriter.Write([]byte(`{"code":403,"message":"` + message + `"}`))
	// 标记响应已写入，阻止后续 handler 执行
	ctx.ResponseWriter.Started = true
}
