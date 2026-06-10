// Package middleware HTTP 中间件
package middleware

import (
	"github.com/beego/beego/v2/server/web/context"

	"wechat-beego-framework/services/permission"
)

// RequirePermission 权限验证中间件工厂
// 返回一个 FilterFunc，检查当前用户是否拥有指定权限码
// 如果用户未登录，返回 401；如果权限不足，返回 403
func RequirePermission(permissionCode string) FilterFunc {
	return func(ctx *context.Context) bool {
		// 从 auth 中间件的 context 中获取用户
		authUser := GetAuthUser(ctx)
		if authUser == nil {
			writeForbidden(ctx, "unauthorized")
			return false
		}

		// 获取用户 ID
		userID := extractUserID(authUser)
		if userID == 0 {
			writeForbidden(ctx, "user not found")
			return false
		}

		// 权限验证
		permSvc := permission.GetPermissionService()
		if !permSvc.CheckUserPermission(userID, permissionCode) {
			writeForbidden(ctx, "insufficient permissions")
			return false
		}

		return true
	}
}

// RequireAnyPermission 验证是否拥有任意一个指定权限
func RequireAnyPermission(permissionCodes ...string) FilterFunc {
	return func(ctx *context.Context) bool {
		authUser := GetAuthUser(ctx)
		if authUser == nil {
			writeForbidden(ctx, "unauthorized")
			return false
		}

		userID := extractUserID(authUser)
		if userID == 0 {
			writeForbidden(ctx, "user not found")
			return false
		}

		permSvc := permission.GetPermissionService()
		if !permSvc.HasAnyPermission(userID, permissionCodes) {
			writeForbidden(ctx, "insufficient permissions")
			return false
		}

		return true
	}
}

// RequireAllPermissions 验证是否拥有所有指定权限
func RequireAllPermissions(permissionCodes ...string) FilterFunc {
	return func(ctx *context.Context) bool {
		authUser := GetAuthUser(ctx)
		if authUser == nil {
			writeForbidden(ctx, "unauthorized")
			return false
		}

		userID := extractUserID(authUser)
		if userID == 0 {
			writeForbidden(ctx, "user not found")
			return false
		}

		permSvc := permission.GetPermissionService()
		if !permSvc.HasAllPermissions(userID, permissionCodes) {
			writeForbidden(ctx, "insufficient permissions")
			return false
		}

		return true
	}
}

// extractUserID 从认证用户信息中提取用户 ID
func extractUserID(authUser interface{}) int64 {
	if authUser == nil {
		return 0
	}

	if m, ok := authUser.(map[string]interface{}); ok {
		if id, exists := m["id"]; exists {
			switch v := id.(type) {
			case float64:
				return int64(v)
			case int64:
				return v
			case int:
				return int64(v)
			}
		}
	}

	return 0
}
