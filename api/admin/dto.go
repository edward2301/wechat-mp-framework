// admin 模块 - DTO 定义
package admin

import (
	"wechat-beego-framework/models"
)

// 权限检查请求
type PermissionCheckRequest struct {
	Permission string `json:"permission" valid:"Required"`
	ResourceID string `json:"resource_id"`
}

// 创建用户请求
type UserCreateRequest struct {
	Username string `json:"username" valid:"Required;MinSize(3);MaxSize(50)"`
	Password string `json:"password" valid:"Required;MinSize(6)"`
	Email    string `json:"email" valid:"Email"`
	Nickname string `json:"nickname" valid:"MaxSize(100)"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

// 更新用户请求
type UserUpdateRequest struct {
	Email    string `json:"email" valid:"Email"`
	Nickname string `json:"nickname" valid:"MaxSize(100)"`
	Avatar   string `json:"avatar"`
	Status   int    `json:"status"`
	Role     string `json:"role"`
}

// 修改密码请求
type PasswordChangeRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password" valid:"Required;MinSize(6)"`
}

// 分配角色请求
type AssignRoleRequest struct {
	Role string `json:"role" valid:"Required"`
}

// ============================================================
// 角色管理 DTO
// ============================================================

// RoleCreateRequest 创建角色请求
type RoleCreateRequest struct {
	Name        string `json:"name" valid:"Required;MaxSize(50)"`
	DisplayName string `json:"display_name" valid:"Required;MaxSize(100)"`
	Description string `json:"description" valid:"MaxSize(500)"`
	Priority    int    `json:"priority"`
}

// RoleUpdateRequest 更新角色请求
type RoleUpdateRequest struct {
	DisplayName string `json:"display_name" valid:"Required;MaxSize(100)"`
	Description string `json:"description" valid:"MaxSize(500)"`
	Priority    int    `json:"priority"`
	Status      int8   `json:"status"`
}

// AssignPermissionsRequest 分配权限请求
type AssignPermissionsRequest struct {
	PermissionIDs []int64 `json:"permission_ids"`
}

// AssignUserRolesRequest 分配用户角色请求
type AssignUserRolesRequest struct {
	RoleIDs []int64 `json:"role_ids"`
}

// ============================================================
// 响应 DTO
// ============================================================

// UserDetailResponse 用户详情响应
type UserDetailResponse struct {
	User         *models.User `json:"user"`
	IsSuperAdmin bool         `json:"is_super_admin"`
}

// UserListResponse 用户列表响应
type UserListResponse struct {
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
	Total    int64         `json:"total"`
	Data     []models.User `json:"data"`
}

// UserStatsResponse 用户统计响应
type UserStatsResponse struct {
	TotalUsers    int64           `json:"total_users"`
	ActiveUsers   int64           `json:"active_users"`
	DisabledUsers int64           `json:"disabled_users"`
	WechatUsers   WechatUserStats `json:"wechat_users"`
}

// WechatUserStats 微信用户统计
type WechatUserStats struct {
	Total        int `json:"total"`
	Subscribed   int `json:"subscribed"`
	Unsubscribed int `json:"unsubscribed"`
}

// PermissionCheckResponse 权限检查响应
type PermissionCheckResponse struct {
	HasPermission bool `json:"has_permission"`
}

// UserPermissionsResponse 用户权限与角色响应
type UserPermissionsResponse struct {
	Permissions []string      `json:"permissions"`
	Roles       []models.Role `json:"roles"`
}
