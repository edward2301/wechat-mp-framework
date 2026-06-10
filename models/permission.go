// Package models 权限相关数据模型
package models

import "time"

// Role 角色表
type Role struct {
	ID          int64     `json:"id" orm:"column(id);auto"`
	Name        string    `json:"name" orm:"column(name);size(50);unique"`
	DisplayName string    `json:"display_name" orm:"column(display_name);size(100)"`
	Description string    `json:"description" orm:"column(description);size(500)"`
	IsSystem    bool      `json:"is_system" orm:"column(is_system)"`
	Priority    int       `json:"priority" orm:"column(priority);default(0)"`
	Status      int8      `json:"status" orm:"column(status);default(1)"`
	CreatedAt   time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt   time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (Role) TableName() string {
	return "roles"
}

// Permission 权限点表
type Permission struct {
	ID          int64     `json:"id" orm:"column(id);auto"`
	Code        string    `json:"code" orm:"column(code);size(100);unique"`
	Name        string    `json:"name" orm:"column(name);size(100)"`
	Module      string    `json:"module" orm:"column(module);size(50)"`
	Action      string    `json:"action" orm:"column(action);size(50)"`
	Description string    `json:"description" orm:"column(description);size(500)"`
	ParentID    int64     `json:"parent_id" orm:"column(parent_id);default(0)"`
	SortOrder   int       `json:"sort_order" orm:"column(sort_order);default(0)"`
	IsSystem    bool      `json:"is_system" orm:"column(is_system)"`
	CreatedAt   time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt   time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (Permission) TableName() string {
	return "permissions"
}

// RolePermission 角色-权限关联表
type RolePermission struct {
	ID           int64     `json:"id" orm:"column(id);auto"`
	RoleID       int64     `json:"role_id" orm:"column(role_id)"`
	PermissionID int64     `json:"permission_id" orm:"column(permission_id)"`
	CreatedBy    int64     `json:"created_by" orm:"column(created_by);default(0)"`
	CreatedAt    time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (RolePermission) TableName() string {
	return "role_permissions"
}

// UserRole 用户-角色关联表
type UserRole struct {
	ID        int64     `json:"id" orm:"column(id);auto"`
	UserID    int64     `json:"user_id" orm:"column(user_id)"`
	RoleID    int64     `json:"role_id" orm:"column(role_id)"`
	CreatedBy int64     `json:"created_by" orm:"column(created_by);default(0)"`
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (UserRole) TableName() string {
	return "user_roles"
}

// RoutePermission 路由-权限映射表
type RoutePermission struct {
	ID             int64     `json:"id" orm:"column(id);auto"`
	RoutePath      string    `json:"route_path" orm:"column(route_path);size(200)"`
	HTTPMethod     string    `json:"http_method" orm:"column(http_method);size(10)"`
	PermissionCode string    `json:"permission_code" orm:"column(permission_code);size(100)"`
	Description    string    `json:"description" orm:"column(description);size(500)"`
	CreatedAt      time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (RoutePermission) TableName() string {
	return "route_permissions"
}
