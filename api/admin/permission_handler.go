// permission_handler.go - 管理员权限管理控制器
package admin

import (
	"net/http"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/api/middleware"
	"wechat-beego-framework/models"
	"wechat-beego-framework/services/permission"
)

// PermissionHandler 管理员权限管理控制器
type PermissionHandler struct {
	common.BaseHandler
}

// NewPermissionHandler 创建权限管理处理器
func NewPermissionHandler() *PermissionHandler {
	return &PermissionHandler{}
}

// ListRoles 获取角色列表
func (h *PermissionHandler) ListRoles() {
	params := h.GetPageParams()
	permSvc := permission.GetPermissionService()

	roles, total, err := permSvc.ListRoles(params.Offset, params.Limit)
	if h.HandleError(err, "获取角色列表") {
		return
	}

	h.SuccessPage(roles, total, params.Page, params.PageSize)
}

// CreateRole 创建角色
func (h *PermissionHandler) CreateRole() {
	var req RoleCreateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
		return
	}

	permSvc := permission.GetPermissionService()
	role, err := permSvc.CreateRole(req.Name, req.DisplayName, req.Description, req.Priority)
	if h.HandleError(err, "创建角色") {
		return
	}

	h.Success(role)
}

// UpdateRole 更新角色
func (h *PermissionHandler) UpdateRole() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	var req RoleUpdateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
		return
	}

	permSvc := permission.GetPermissionService()
	err := permSvc.UpdateRole(id, req.DisplayName, req.Description, req.Priority, req.Status)
	if h.HandleError(err, "更新角色") {
		return
	}

	h.SuccessMsg("角色更新成功")
}

// DeleteRole 删除角色
func (h *PermissionHandler) DeleteRole() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	permSvc := permission.GetPermissionService()
	if err := permSvc.DeleteRole(id); err != nil {
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	h.SuccessMsg("角色删除成功")
}

// GetRolePermissions 获取角色权限列表
func (h *PermissionHandler) GetRolePermissions() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	permSvc := permission.GetPermissionService()
	perms, err := permSvc.GetRolePermissions(id)
	if h.HandleError(err, "获取角色权限") {
		return
	}

	h.Success(perms)
}

// AssignPermissionsToRole 为角色分配权限
func (h *PermissionHandler) AssignPermissionsToRole() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	var req AssignPermissionsRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
		return
	}

	// 获取当前操作者的ID
	authUser := middleware.GetAuthUser(h.Ctx)
	operatorID := int64(0)
	if authUser != nil {
		operatorID = h.GetUserIDFromAuthUser(authUser)
	}

	permSvc := permission.GetPermissionService()
	if err := permSvc.AssignPermissionsToRole(id, req.PermissionIDs, operatorID); err != nil {
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	h.SuccessMsg("权限分配成功")
}

// ListAllPermissions 获取所有权限点
func (h *PermissionHandler) ListAllPermissions() {
	permSvc := permission.GetPermissionService()
	perms, err := permSvc.ListAllPermissions()
	if h.HandleError(err, "获取权限列表") {
		return
	}

	h.Success(perms)
}

// GetUserPermissions 获取当前登录用户的权限列表
func (h *PermissionHandler) GetUserPermissions() {
	authUser := middleware.GetAuthUser(h.Ctx)
	if authUser == nil {
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	userID := h.GetUserIDFromAuthUser(authUser)
	if userID == 0 {
		h.Fail(http.StatusUnauthorized, "user not found")
		return
	}

	permSvc := permission.GetPermissionService()
	permissions := permSvc.GetUserPermissions(userID)
	roles, _ := permSvc.GetUserRoles(userID)

	h.Success(UserPermissionsResponse{
		Permissions: permissions,
		Roles:       roles,
	})
}

// ListUserRoles 获取指定用户的角色列表
func (h *PermissionHandler) ListUserRoles() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	permSvc := permission.GetPermissionService()
	roles, err := permSvc.GetUserRoles(id)
	if h.HandleError(err, "获取用户角色") {
		return
	}

	h.Success(roles)
}

// AssignUserRoles 为用户分配角色
func (h *PermissionHandler) AssignUserRoles() {
	id, ok := h.GetIDParam("id")
	if !ok {
		return
	}

	var req AssignUserRolesRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
		return
	}

	// 获取当前操作者的ID
	authUser := middleware.GetAuthUser(h.Ctx)
	operatorID := int64(0)
	if authUser != nil {
		operatorID = h.GetUserIDFromAuthUser(authUser)
	}

	permSvc := permission.GetPermissionService()
	if err := permSvc.AssignRolesToUser(id, req.RoleIDs, operatorID); err != nil {
		h.Fail(http.StatusBadRequest, err.Error())
		return
	}

	h.SuccessMsg("角色分配成功")
}

// GetUserIDFromAuthUser 从认证用户信息提取用户 ID
func (h *PermissionHandler) GetUserIDFromAuthUser(authUser interface{}) int64 {
	if authUser == nil {
		return 0
	}

	if user, ok := authUser.(*models.User); ok {
		return user.ID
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

// CheckPermission 检查用户是否拥有指定权限
func (h *PermissionHandler) CheckPermission() {
	var req PermissionCheckRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
		return
	}

	authUser := middleware.GetAuthUser(h.Ctx)
	if authUser == nil {
		h.Fail(http.StatusUnauthorized, "unauthorized")
		return
	}

	userID := h.GetUserIDFromAuthUser(authUser)
	if userID == 0 {
		h.Fail(http.StatusUnauthorized, "user not found")
		return
	}

	permSvc := permission.GetPermissionService()
	hasPermission := permSvc.CheckUserPermission(userID, req.Permission)

	h.Success(PermissionCheckResponse{
		HasPermission: hasPermission,
	})
}
