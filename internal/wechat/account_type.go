// Package wechat 微信相关核心功能
package wechat

import (
	"sync"
)

// AccountType 公众号账号类型
type AccountType string

const (
	// AccountTypeService 服务号
	AccountTypeService AccountType = "service"
	// AccountTypeSubscription 订阅号
	AccountTypeSubscription AccountType = "subscription"
)

// FeaturePermission 功能权限
type FeaturePermission struct {
	// TemplateMessage 模板消息
	TemplateMessage bool
	// WebOAuth 网页授权
	WebOAuth bool
	// CustomMenu 基础自定义菜单
	CustomMenu bool
	// CustomMenuAdvanced 高级自定义菜单(包含小程序、扫码等)
	CustomMenuAdvanced bool
	// WechatPay 微信支付
	WechatPay bool
	// UserManage 用户管理
	UserManage bool
	// MediaManage 素材管理
	MediaManage bool
}

// ServiceAccountPermission 服务号权限
var ServiceAccountPermission = FeaturePermission{
	TemplateMessage:    true,
	WebOAuth:           true,
	CustomMenu:         true,
	CustomMenuAdvanced: true,
	WechatPay:          true,
	UserManage:         true,
	MediaManage:        true,
}

// SubscriptionAccountPermission 订阅号权限
var SubscriptionAccountPermission = FeaturePermission{
	TemplateMessage:    false,
	WebOAuth:           false,
	CustomMenu:         true,
	CustomMenuAdvanced: false,
	WechatPay:          false,
	UserManage:         true,
	MediaManage:        true,
}

// AccountTypeManager 账号类型管理器
type AccountTypeManager struct {
	accountType AccountType
	permission  FeaturePermission
	mu          sync.RWMutex
}

var (
	accountTypeManager *AccountTypeManager
	managerOnce        sync.Once
)

// GetAccountTypeManager 获取账号类型管理器单例
func GetAccountTypeManager() *AccountTypeManager {
	managerOnce.Do(func() {
		accountTypeManager = &AccountTypeManager{
			accountType: AccountTypeService,
			permission:  ServiceAccountPermission,
		}
	})
	return accountTypeManager
}

// InitAccountType 初始化账号类型
func (m *AccountTypeManager) InitAccountType(accountType AccountType) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.accountType = accountType
	switch accountType {
	case AccountTypeService:
		m.permission = ServiceAccountPermission
	case AccountTypeSubscription:
		m.permission = SubscriptionAccountPermission
	default:
		m.permission = ServiceAccountPermission
	}
}

// GetAccountType 获取当前账号类型
func (m *AccountTypeManager) GetAccountType() AccountType {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.accountType
}

// GetPermission 获取当前权限
func (m *AccountTypeManager) GetPermission() FeaturePermission {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.permission
}

// IsServiceAccount 是否为服务号
func (m *AccountTypeManager) IsServiceAccount() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.accountType == AccountTypeService
}

// IsSubscriptionAccount 是否为订阅号
func (m *AccountTypeManager) IsSubscriptionAccount() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.accountType == AccountTypeSubscription
}

// HasPermission 检查是否拥有指定权限
func (m *AccountTypeManager) HasPermission(feature string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	switch feature {
	case "template_message":
		return m.permission.TemplateMessage
	case "web_oauth":
		return m.permission.WebOAuth
	case "custom_menu":
		return m.permission.CustomMenu
	case "custom_menu_advanced":
		return m.permission.CustomMenuAdvanced
	case "wechat_pay":
		return m.permission.WechatPay
	case "user_manage":
		return m.permission.UserManage
	case "media_manage":
		return m.permission.MediaManage
	default:
		return false
	}
}

// GetAccountTypeInfo 获取账号类型信息
func (m *AccountTypeManager) GetAccountTypeInfo() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return map[string]interface{}{
		"account_type": m.accountType,
		"is_service":   m.accountType == AccountTypeService,
		"permission":   m.permission,
	}
}

// IsTemplateMessageEnabled 模板消息是否可用
func (m *AccountTypeManager) IsTemplateMessageEnabled() bool {
	return m.HasPermission("template_message")
}

// IsWebOAuthEnabled 网页授权是否可用
func (m *AccountTypeManager) IsWebOAuthEnabled() bool {
	return m.HasPermission("web_oauth")
}

// IsAdvancedMenuEnabled 高级菜单是否可用
func (m *AccountTypeManager) IsAdvancedMenuEnabled() bool {
	return m.HasPermission("custom_menu_advanced")
}

// GetAllowedMenuTypes 获取允许的菜单类型列表
func (m *AccountTypeManager) GetAllowedMenuTypes() []string {
	if m.IsAdvancedMenuEnabled() {
		return []string{
			"click",
			"view",
			"miniprogram",
			"media_id",
			"view_limited",
			"scancode_push",
			"scancode_waitmsg",
			"pic_sysphoto",
			"pic_photo_or_album",
			"pic_weixin",
			"location_select",
		}
	}
	// 订阅号基础菜单类型
	return []string{
		"click",
		"view",
	}
}

// FilterMenuTypes 过滤不支持的菜单类型
func (m *AccountTypeManager) FilterMenuTypes(menuType string) bool {
	// 空类型是允许的（用于父菜单，可后续添加子菜单）
	if menuType == "" {
		return true
	}
	allowed := m.GetAllowedMenuTypes()
	for _, t := range allowed {
		if t == menuType {
			return true
		}
	}
	return false
}
