// Package permission 权限服务
package permission

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

const (
	// CacheKeyUserPermissions 用户权限缓存前缀
	CacheKeyUserPermissions = "user:permissions:"
	// CacheTTL 缓存有效期（分钟）
	CacheTTL = 30
)

var (
	permService     *PermissionService
	permServiceOnce sync.Once
)

// GetPermissionService 获取权限服务单例
func GetPermissionService() *PermissionService {
	permServiceOnce.Do(func() {
		permService = &PermissionService{}
	})
	return permService
}

// PermissionService 权限服务
type PermissionService struct{}

// CheckUserPermission 检查用户是否拥有指定权限
// 采用三级缓存：本地内存 → Redis → 数据库
func (s *PermissionService) CheckUserPermission(userID int64, permissionCode string) bool {
	permissions := s.GetUserPermissions(userID)
	for _, code := range permissions {
		if code == permissionCode {
			return true
		}
	}
	return false
}

// GetUserPermissions 获取用户所有权限（去重）
func (s *PermissionService) GetUserPermissions(userID int64) []string {
	// 第一层：本地内存缓存（进程内）
	if perms, ok := localCache.Get(userID); ok {
		return perms
	}

	// 第二层：Redis 缓存
	cacheKey := fmt.Sprintf("%s%d", CacheKeyUserPermissions, userID)
	if cache.IsRedisEnabled() {
		if cached, err := cache.GetCache(cacheKey); err == nil && cached != "" {
			var perms []string
			if err := json.Unmarshal([]byte(cached), &perms); err == nil {
				// 写入本地内存缓存
				localCache.Set(userID, perms, time.Duration(CacheTTL)*time.Minute)
				return perms
			}
		}
	}

	// 第三层：数据库查询
	perms := s.loadUserPermissionsFromDB(userID)

	// 回填 Redis 缓存
	if cache.IsRedisEnabled() && len(perms) > 0 {
		if data, err := json.Marshal(perms); err == nil {
			cache.SetCache(cacheKey, string(data), time.Duration(CacheTTL)*time.Minute)
		}
	}

	// 写入本地内存缓存
	localCache.Set(userID, perms, time.Duration(CacheTTL)*time.Minute)

	return perms
}

// loadUserPermissionsFromDB 从数据库加载用户权限
func (s *PermissionService) loadUserPermissionsFromDB(userID int64) []string {
	o := database.GetORM()
	if o == nil {
		return nil
	}

	var permissions []string

	// 优先从 user_roles 表加载 RBAC 权限
	var userRoles []models.UserRole
	_, err := o.QueryTable(&models.UserRole{}).Filter("user_id", userID).All(&userRoles)
	if err == nil && len(userRoles) > 0 {
		roleIDs := make([]int64, len(userRoles))
		for i, ur := range userRoles {
			roleIDs[i] = ur.RoleID
		}

		var rolePermissions []models.RolePermission
		_, err = o.QueryTable(&models.RolePermission{}).Filter("role_id__in", roleIDs).All(&rolePermissions)
		if err == nil {
			permIDs := make([]int64, len(rolePermissions))
			for i, rp := range rolePermissions {
				permIDs[i] = rp.PermissionID
			}

			var perms []models.Permission
			if len(permIDs) > 0 {
				_, _ = o.QueryTable(&models.Permission{}).Filter("id__in", permIDs).All(&perms)
			}

			permMap := make(map[string]bool)
			for _, p := range perms {
				permMap[p.Code] = true
			}
			for code := range permMap {
				permissions = append(permissions, code)
			}
		}
	}

	// 如果 user_roles 表无数据，兼容旧的 User.Role 字段
	if len(permissions) == 0 {
		permissions = s.loadUserPermissionsFromLegacyRole(userID)
	}

	return permissions
}

// loadUserPermissionsFromLegacyRole 从 User.Role 字段加载权限（向后兼容）
func (s *PermissionService) loadUserPermissionsFromLegacyRole(userID int64) []string {
	o := database.GetORM()
	if o == nil {
		return nil
	}

	var user models.User
	if err := o.QueryTable(&models.User{}).Filter("id", userID).One(&user); err != nil {
		return nil
	}

	role := user.Role
	if role == "" {
		return nil
	}

	// 根据旧 Role 字段映射权限
	legacyPerms := getLegacyRolePermissions(role)
	return legacyPerms
}

// getLegacyRolePermissions 旧角色字段到权限码的映射
func getLegacyRolePermissions(role string) []string {
	switch role {
	case "super_admin":
		return []string{"*"} // 表示拥有所有权限
	case "admin":
		return []string{
			"dashboard:read", "system_user:read", "system_user:write",
			"system_settings:read",
			"wechat_user:read", "wechat_user:write", "wechat_user:delete",
			"tag:read", "tag:write",
			"menu:read", "menu:write",
			"keyword:read", "keyword:write",
			"media:read", "media:write",
			"template:read", "template:write",
			"qrcode:read", "qrcode:write",
			"mass:read", "mass:write",
			"oauth:read", "oauth:write",
			"card:read", "card:write",
			"pay:read", "pay:write",
			"jssdk:read", "jssdk:write",
			"ai:read", "ai:write",
			"location:read", "location:write",
			"server_ip:read", "server_ip:write",
			"conversation:read", "conversation:write", "conversation:delete",
			"stats:read", "stats:write",
		}
	case "operator":
		return []string{
			"dashboard:read", "system_user:read",
			"wechat_user:read", "wechat_user:write",
			"tag:read", "tag:write",
			"menu:read", "menu:write",
			"keyword:read", "keyword:write",
			"media:read", "media:write",
			"template:read", "template:write",
			"qrcode:read", "qrcode:write",
			"mass:read", "mass:write",
			"oauth:read", "oauth:write",
			"ai:read", "ai:write",
			"location:read", "location:write",
			"conversation:read", "conversation:write",
			"stats:read",
		}
	case "viewer":
		return []string{
			"dashboard:read", "system_user:read",
			"wechat_user:read",
			"tag:read",
			"menu:read",
			"keyword:read",
			"media:read",
			"template:read",
			"qrcode:read",
			"mass:read",
			"oauth:read",
			"card:read",
			"pay:read",
			"jssdk:read",
			"ai:read",
			"location:read",
			"server_ip:read",
			"conversation:read",
			"stats:read",
		}
	default:
		return nil
	}
}

// InvalidateUserCache 清除指定用户的权限缓存
func (s *PermissionService) InvalidateUserCache(userID int64) {
	// 清除本地内存缓存
	localCache.Delete(userID)

	// 清除 Redis 缓存
	cacheKey := fmt.Sprintf("%s%d", CacheKeyUserPermissions, userID)
	if err := cache.DeleteCache(cacheKey); err != nil {
		log.Warn("[PermissionService] Failed to delete cache for user %d: %v", userID, err)
	}
}

// InvalidateAllCache 清除所有权限缓存（慎用）
func (s *PermissionService) InvalidateAllCache() {
	localCache.Clear()
	log.Info("[PermissionService] All local permission cache cleared")
}

// GetUserRoles 获取用户的所有角色
func (s *PermissionService) GetUserRoles(userID int64) ([]models.Role, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var userRoles []models.UserRole
	if _, err := o.QueryTable(&models.UserRole{}).Filter("user_id", userID).All(&userRoles); err != nil {
		return nil, err
	}

	if len(userRoles) == 0 {
		// 兼容旧 Role 字段
		var user models.User
		if err := o.QueryTable(&models.User{}).Filter("id", userID).One(&user); err != nil {
			return nil, nil
		}
		if user.Role != "" {
			var roles []models.Role
			if _, err := o.QueryTable(&models.Role{}).Filter("name", user.Role).Limit(1).All(&roles); err == nil && len(roles) > 0 {
				return roles, nil
			}
		}
		return nil, nil
	}

	roleIDs := make([]int64, len(userRoles))
	for i, ur := range userRoles {
		roleIDs[i] = ur.RoleID
	}

	var roles []models.Role
	if _, err := o.QueryTable(&models.Role{}).Filter("id__in", roleIDs).All(&roles); err != nil {
		return nil, err
	}

	return roles, nil
}

// GetRolePermissions 获取角色的所有权限
func (s *PermissionService) GetRolePermissions(roleID int64) ([]models.Permission, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var rolePermissions []models.RolePermission
	if _, err := o.QueryTable(&models.RolePermission{}).Filter("role_id", roleID).All(&rolePermissions); err != nil {
		return nil, err
	}

	if len(rolePermissions) == 0 {
		return nil, nil
	}

	permIDs := make([]int64, len(rolePermissions))
	for i, rp := range rolePermissions {
		permIDs[i] = rp.PermissionID
	}

	var permissions []models.Permission
	if _, err := o.QueryTable(&models.Permission{}).Filter("id__in", permIDs).All(&permissions); err != nil {
		return nil, err
	}

	return permissions, nil
}

// ListRoles 分页获取角色列表
func (s *PermissionService) ListRoles(offset, limit int) ([]models.Role, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.Role{})
	total, _ := qs.Count()

	var roles []models.Role
	if _, err := qs.OrderBy("-priority", "-id").Offset(offset).Limit(limit).All(&roles); err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

// ListAllPermissions 获取所有权限点（按模块分组）
func (s *PermissionService) ListAllPermissions() ([]models.Permission, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var permissions []models.Permission
	if _, err := o.QueryTable(&models.Permission{}).OrderBy("module", "sort_order").All(&permissions); err != nil {
		return nil, err
	}

	return permissions, nil
}

// CreateRole 创建角色
func (s *PermissionService) CreateRole(name, displayName, description string, priority int) (*models.Role, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	role := &models.Role{
		Name:        name,
		DisplayName: displayName,
		Description: description,
		Priority:    priority,
		Status:      1,
		IsSystem:    false,
	}

	_, err := o.Insert(role)
	if err != nil {
		return nil, err
	}

	return role, nil
}

// UpdateRole 更新角色
func (s *PermissionService) UpdateRole(roleID int64, displayName, description string, priority int, status int8) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	role := &models.Role{ID: roleID}
	if err := o.Read(role); err != nil {
		return err
	}

	role.DisplayName = displayName
	role.Description = description
	role.Priority = priority
	role.Status = status

	_, err := o.Update(role)
	return err
}

// DeleteRole 删除角色（仅限非系统角色）
func (s *PermissionService) DeleteRole(roleID int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	role := &models.Role{ID: roleID}
	if err := o.Read(role); err != nil {
		return err
	}

	if role.IsSystem {
		return fmt.Errorf("system role cannot be deleted")
	}

	// 先清除该角色下所有用户的缓存
	s.invalidateUsersWithRole(roleID)

	_, err := o.Delete(role)
	return err
}

// AssignPermissionsToRole 为角色分配权限
// operatorID: 执行分配操作的管理员ID，用于审计追踪
func (s *PermissionService) AssignPermissionsToRole(roleID int64, permissionIDs []int64, operatorID int64) error {
	// 清除该角色下所有用户的缓存（事务外执行，不影响一致性）
	s.invalidateUsersWithRole(roleID)

	// 事务：先删除旧关联，再插入新关联，保证原子性
	return database.WithTransaction(func(txOrm orm.TxOrmer) error {
		// 先删除旧关联
		if _, err := txOrm.QueryTable(&models.RolePermission{}).Filter("role_id", roleID).Delete(); err != nil {
			return fmt.Errorf("failed to delete old role_permission: %w", err)
		}

		// 插入新关联
		for _, permID := range permissionIDs {
			rp := &models.RolePermission{
				RoleID:       roleID,
				PermissionID: permID,
				CreatedBy:    operatorID,
			}
			if _, err := txOrm.Insert(rp); err != nil {
				return fmt.Errorf("failed to insert role_permission(perm_id=%d): %w", permID, err)
			}
		}
		return nil
	})
}

// AssignRolesToUser 为用户分配角色
// operatorID: 执行分配操作的管理员ID，用于审计追踪
func (s *PermissionService) AssignRolesToUser(userID int64, roleIDs []int64, operatorID int64) error {
	// 清除用户缓存（事务外执行）
	s.InvalidateUserCache(userID)

	// 事务：先删除旧关联，再插入新关联，保证原子性
	err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		// 先删除旧关联
		if _, err := txOrm.QueryTable(&models.UserRole{}).Filter("user_id", userID).Delete(); err != nil {
			return fmt.Errorf("failed to delete old user_role: %w", err)
		}

		// 插入新关联
		for _, roleID := range roleIDs {
			ur := &models.UserRole{
				UserID:    userID,
				RoleID:    roleID,
				CreatedBy: operatorID,
			}
			if _, err := txOrm.Insert(ur); err != nil {
				return fmt.Errorf("failed to insert user_role(role_id=%d): %w", roleID, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 同步旧 Role 字段（事务外，独立 ORM 会话，不影响原子性）
	s.syncLegacyRoleField(userID)
	return nil
}

// syncLegacyRoleField 同步旧 Role 字段为最高优先级角色
func (s *PermissionService) syncLegacyRoleField(userID int64) {
	o := database.GetORM()
	if o == nil {
		return
	}

	user := &models.User{}
	user.ID = userID
	if err := o.Read(user); err != nil {
		return
	}

	var userRoles []models.UserRole
	if _, err := o.QueryTable(&models.UserRole{}).Filter("user_id", userID).All(&userRoles); err != nil || len(userRoles) == 0 {
		return
	}

	roleIDs := make([]int64, len(userRoles))
	for i, ur := range userRoles {
		roleIDs[i] = ur.RoleID
	}

	var roles []models.Role
	if _, err := o.QueryTable(&models.Role{}).Filter("id__in", roleIDs).OrderBy("-priority").Limit(1).All(&roles); err != nil || len(roles) == 0 {
		return
	}

	user.Role = roles[0].Name
	o.Update(user)
}

// invalidateUsersWithRole 清除拥有指定角色的所有用户的缓存
func (s *PermissionService) invalidateUsersWithRole(roleID int64) {
	o := database.GetORM()
	if o == nil {
		return
	}

	var userRoles []models.UserRole
	if _, err := o.QueryTable(&models.UserRole{}).Filter("role_id", roleID).All(&userRoles); err != nil {
		return
	}

	for _, ur := range userRoles {
		s.InvalidateUserCache(ur.UserID)
	}
}

// HasAllPermissions 检查用户是否拥有所有指定权限
func (s *PermissionService) HasAllPermissions(userID int64, permissionCodes []string) bool {
	userPerms := s.GetUserPermissions(userID)
	userPermSet := make(map[string]bool)
	for _, p := range userPerms {
		userPermSet[p] = true
	}

	// super_admin (* 通配符)
	if userPermSet["*"] {
		return true
	}

	for _, code := range permissionCodes {
		if !userPermSet[code] {
			return false
		}
	}
	return true
}

// HasAnyPermission 检查用户是否拥有任意指定权限
func (s *PermissionService) HasAnyPermission(userID int64, permissionCodes []string) bool {
	userPerms := s.GetUserPermissions(userID)
	userPermSet := make(map[string]bool)
	for _, p := range userPerms {
		userPermSet[p] = true
	}

	// super_admin (* 通配符)
	if userPermSet["*"] {
		return true
	}

	for _, code := range permissionCodes {
		if userPermSet[code] {
			return true
		}
	}
	return false
}

// --- 简单的进程内 LRU 本地缓存 ---
type localCacheType struct {
	mu sync.RWMutex
	mp map[int64]cacheEntry
}

type cacheEntry struct {
	permissions []string
	expireAt    time.Time
}

var localCache = &localCacheType{mp: make(map[int64]cacheEntry)}

func (c *localCacheType) Get(userID int64) ([]string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.mp[userID]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expireAt) {
		return nil, false
	}
	return entry.permissions, true
}

func (c *localCacheType) Set(userID int64, perms []string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mp[userID] = cacheEntry{permissions: perms, expireAt: time.Now().Add(ttl)}
}

func (c *localCacheType) Delete(userID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.mp, userID)
}

func (c *localCacheType) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mp = make(map[int64]cacheEntry)
}

// GetRoleByName 根据角色名获取角色
func (s *PermissionService) GetRoleByName(name string) (*models.Role, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var role models.Role
	if err := o.QueryTable(&models.Role{}).Filter("name", name).One(&role); err != nil {
		if err == orm.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &role, nil
}

// CreateUserRole 创建用户角色关联
// operatorID: 执行分配操作的管理员ID，用于审计追踪
func (s *PermissionService) CreateUserRole(userID int64, roleID int64, operatorID int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	ur := &models.UserRole{
		UserID:    userID,
		RoleID:    roleID,
		CreatedBy: operatorID,
	}

	_, err := o.Insert(ur)
	if err != nil {
		return err
	}

	s.InvalidateUserCache(userID)
	s.syncLegacyRoleField(userID)

	return nil
}
