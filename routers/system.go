package routers

import (
	"wechat-beego-framework/api/admin"
	"wechat-beego-framework/api/auth"
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/api/storage"
	"wechat-beego-framework/api/system"

	"github.com/beego/beego/v2/server/web"
)

// initSystemRoutes 初始化系统管理路由（认证 / 管理员 / 存储 / 系统监控 / 静态页面 / WebSocket）
func initSystemRoutes() {
	// ============================================================
	// 静态页面路由
	// ============================================================
	web.Router("/", &common.APIHandler{}, "get:Index")
	web.Router("/index", &common.APIHandler{}, "get:IndexPage")
	web.Router("/console", &common.APIHandler{}, "get:AdminPage")
	// 注意：/admin 路由在下方管理员后台章节由 adminUserHandler.ServeAdminPage 注册

	// ============================================================
	// RESTful API
	// ============================================================
	web.Router("/api/users", admin.NewUserHandler(), "get:ListUsers")
	web.Router("/api/users/:id", admin.NewUserHandler(), "get:GetUser")

	// ============================================================
	// WebSocket 实时通信
	// ============================================================
	wsHandler := &common.ConsoleHandler{}
	web.Router("/ws/console", wsHandler, "get:GetConsole")
	web.Router("/ws/status", wsHandler, "get:GetStatus")
	pushHandler := &common.PushHandler{}
	web.Router("/ws/push/template", pushHandler, "post:PostTemplate")

	// ============================================================
	// 认证模块
	// ============================================================
	authHandler := auth.NewHandler()
	web.Router("/auth/register", authHandler, "post:Register")
	web.Router("/auth/login", authHandler, "post:Login")
	web.Router("/auth/logout", authHandler, "post:Logout")
	web.Router("/auth/profile", authHandler, "get:GetProfile")
	web.Router("/auth/profile", authHandler, "put:UpdateProfile")
	web.Router("/auth/password", authHandler, "put:ChangePassword")
	web.Router("/auth/sessions", authHandler, "get:GetSessions")

	// ============================================================
	// 管理员后台
	// ============================================================
	adminUserHandler := admin.NewUserHandler()
	adminPermHandler := admin.NewPermissionHandler()

	web.Router("/admin", adminUserHandler, "get:ServeAdminPage")

	// 管理员用户管理
	web.Router("/admin/users", adminUserHandler, "get:ListUsers;post:CreateUser")
	web.Router("/admin/users/stats", adminUserHandler, "get:GetUserStats")
	web.Router("/admin/users/permissions", adminPermHandler, "get:GetUserPermissions")
	web.Router("/admin/users/:id", adminUserHandler, "get:GetUser;put:UpdateUser;delete:DeleteUser")
	web.Router("/admin/users/:id/password", adminUserHandler, "put:ChangeUserPassword")
	web.Router("/admin/users/:id/role", adminUserHandler, "put:AssignUserRole")

	// 角色与权限管理
	web.Router("/admin/roles", adminPermHandler, "get:ListRoles;post:CreateRole")
	web.Router("/admin/roles/:id", adminPermHandler, "get:GetRolePermissions;put:UpdateRole;delete:DeleteRole")
	web.Router("/admin/roles/:id/permissions", adminPermHandler, "put:AssignPermissionsToRole")
	web.Router("/admin/permissions", adminPermHandler, "get:ListAllPermissions")
	web.Router("/admin/users/:id/roles", adminPermHandler, "get:ListUserRoles;put:AssignUserRoles")

	// 权限检查
	web.Router("/admin/users/check-permission", adminPermHandler, "post:CheckPermission")

	// ============================================================
	// 存储管理
	// ============================================================
	storageHandler := storage.NewHandler()
	web.Router("/storage/media", storageHandler, "post:UploadMedia")
	web.Router("/storage/media/:bucket/:path", storageHandler, "get:GetMedia;delete:DeleteMedia")
	web.Router("/storage/presigned/:bucket/:path", storageHandler, "get:GetPresignedURL")
	web.Router("/storage/list/:bucket", storageHandler, "get:ListMedia")
	web.Router("/storage/stats", storageHandler, "get:GetStorageStats")
	web.Router("/storage/health", storageHandler, "get:GetStorageHealth")

	// ============================================================
	// 系统监控
	// ============================================================
	systemHandler := system.NewHandler()
	web.Router("/system/info", systemHandler, "get:GetSystemInfo")
	web.Router("/system/status", systemHandler, "get:GetServiceStatus")
	web.Router("/system/cron", systemHandler, "get:GetCronTasks")
	web.Router("/system/cron/:name", systemHandler, "post:TriggerCronTask")
	web.Router("/system/cron/:name/pause", systemHandler, "post:PauseCronTask")
	web.Router("/system/cron/:name/resume", systemHandler, "post:ResumeCronTask")
	web.Router("/system/cron/:name/schedule", systemHandler, "post:UpdateCronSchedule")
	web.Router("/system/cron/:name/description", systemHandler, "post:UpdateCronDescription")
	web.Router("/system/metrics", systemHandler, "get:GetSystemMetrics")
	web.Router("/system/uptime", systemHandler, "get:GetUptime")
	web.Router("/system/health/alerts", systemHandler, "get:GetHealthAlerts")
}
