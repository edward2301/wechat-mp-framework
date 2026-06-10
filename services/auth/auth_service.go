// Package auth 提供用户认证、单点登录（SSO）等服务
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/jwt"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// ============================================================
// 单点登录互踢机制常量
// ============================================================
const (
	// SSO 相关配置
	SSOEnabled             = true                // 是否启用单点登录
	SSOMaxSessionsPerUser  = 1                   // 每个用户最大活跃会话数（1 = 单点登录）
	SSOTokenVersionPrefix  = "auth:sso:version:" // 用户Token版本号 Key 前缀
	SSOCurrentTokenPrefix  = "auth:sso:current:" // 用户当前有效Token Key 前缀
	SSOTokenMetaPrefix     = "auth:sso:meta:"    // Token元数据 Key 前缀
	SSODeviceSessionPrefix = "auth:sso:device:"  // 设备会话 Key 前缀
	TokenBlacklistPrefix   = "auth:blacklist:"   // Token黑名单 Key 前缀

	// Token 安全配置
	SSOMaxTokenAge        = 24 * time.Hour   // Token最大有效期
	SSOMinRefreshInterval = 5 * time.Minute  // 最小刷新间隔
	SSOReuseWindow        = 30 * time.Second // Token重用检测窗口

	// 风险控制
	SSOMaxTokensPerIP       = 10       // 单IP最大Token数
	SSOTokenBindingStrength = "strict" // 绑定强度: strict/medium/loose
)

// ============================================================
// SSO 相关结构体
// ============================================================

// SSOTokenMeta Token元数据
type SSOTokenMeta struct {
	TokenHash         string `json:"token_hash"`         // Token哈希（用于快速查找）
	Username          string `json:"username"`           // 用户名
	Version           int64  `json:"version"`            // Token版本号
	DeviceFingerprint string `json:"device_fingerprint"` // 设备指纹
	IP                string `json:"ip"`                 // IP地址
	UserAgent         string `json:"user_agent"`         // User-Agent
	CreatedAt         int64  `json:"created_at"`         // 创建时间戳
	ExpiresAt         int64  `json:"expires_at"`         // 过期时间戳
	LastActiveAt      int64  `json:"last_active_at"`     // 最后活跃时间
	IsCurrent         bool   `json:"is_current"`         // 是否为当前Token
}

// SSOSessionInfo SSO会话信息
type SSOSessionInfo struct {
	Username       string          `json:"username"`
	CurrentVersion int64           `json:"current_version"`
	CurrentToken   string          `json:"current_token"`
	ActiveSessions []*SSOTokenMeta `json:"active_sessions"`
}

// SSOLoginResult SSO登录结果
type SSOLoginResult struct {
	Token             string   `json:"token"`
	ExpiresAt         int64    `json:"expires_at"`
	Version           int64    `json:"version"`
	DeviceFingerprint string   `json:"device_fingerprint"`
	IsNewSession      bool     `json:"is_new_session"`
	PreviousRevoked   bool     `json:"previous_revoked"`
	KickedDevices     []string `json:"kicked_devices,omitempty"`
}

// SSOTokenValidation SSOToken验证结果
type SSOTokenValidation struct {
	Valid           bool          `json:"valid"`
	Reason          string        `json:"reason,omitempty"`
	Username        string        `json:"username,omitempty"`
	Version         int64         `json:"version,omitempty"`
	Meta            *SSOTokenMeta `json:"meta,omitempty"`
	IsRevoked       bool          `json:"is_revoked,omitempty"`
	VersionMismatch bool          `json:"version_mismatch,omitempty"`
	BindingMismatch bool          `json:"binding_mismatch,omitempty"`
}

// SSOSecurityEvent SSO安全事件
type SSOSecurityEvent struct {
	Type        string `json:"type"` // token_reused, ip_changed, device_changed, forced_logout
	Username    string `json:"username"`
	TokenHash   string `json:"token_hash"`
	IP          string `json:"ip"`
	DeviceFP    string `json:"device_fp"`
	Timestamp   int64  `json:"timestamp"`
	Description string `json:"description"`
}

// SSOService 单点登录服务
type SSOService struct {
	mu                sync.RWMutex
	tokenReuseTracker map[string]int64 // Token重用追踪器
	eventChannel      chan *SSOSecurityEvent
}

var (
	ssoService     *SSOService
	ssoServiceOnce sync.Once
)

// GetSSOService 获取SSO服务实例
func GetSSOService() *SSOService {
	ssoServiceOnce.Do(func() {
		ssoService = &SSOService{
			tokenReuseTracker: make(map[string]int64),
			eventChannel:      make(chan *SSOSecurityEvent, 100),
		}
		go ssoService.eventProcessor()
	})
	return ssoService
}

// eventProcessor 处理SSO安全事件
func (s *SSOService) eventProcessor() {
	for event := range s.eventChannel {
		log.Warn("SSO Security Event: type=%s user=%s ip=%s desc=%s",
			event.Type, event.Username, event.IP, event.Description)
	}
}

// recordSecurityEvent 记录安全事件
func (s *SSOService) recordSecurityEvent(eventType, username, tokenHash, ip, deviceFP, desc string) {
	select {
	case s.eventChannel <- &SSOSecurityEvent{
		Type:        eventType,
		Username:    username,
		TokenHash:   tokenHash,
		IP:          ip,
		DeviceFP:    deviceFP,
		Timestamp:   time.Now().Unix(),
		Description: desc,
	}:
	default:
		log.Warn("SSO event channel full, dropping event")
	}
}

// ============================================================
// 用户认证服务
// ============================================================

// AuthService 认证服务
type AuthService struct{}

// ============================================================
// SSO Token 版本管理
// ============================================================

// getTokenVersion 获取用户的当前Token版本号
func (s *SSOService) getTokenVersion(username string) int64 {
	key := SSOTokenVersionPrefix + username
	val, err := cache.GetCache(key)
	if err != nil || val == "" {
		return 0
	}
	var version int64
	fmt.Sscanf(val, "%d", &version)
	return version
}

// setTokenVersion 设置用户的Token版本号
func (s *SSOService) setTokenVersion(username string, version int64) error {
	key := SSOTokenVersionPrefix + username
	return cache.SetCache(key, fmt.Sprintf("%d", version), 0)
}

// incrementTokenVersion 递增Token版本号（原子操作）
func (s *SSOService) incrementTokenVersion(username string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn := cache.GetRedisConn()
	if conn == nil {
		return 0, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	key := SSOTokenVersionPrefix + username
	newVersion, err := cache.GetRedisPool().Get().Do("INCR", key)
	if err != nil {
		return 0, err
	}
	return newVersion.(int64), nil
}

// ============================================================
// SSO Token 元数据管理
// ============================================================

// setTokenMeta 存储Token元数据
func (s *SSOService) setTokenMeta(token string, meta *SSOTokenMeta) error {
	key := SSOTokenMetaPrefix + token
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return cache.SetCache(key, string(data), SSOMaxTokenAge)
}

// getTokenMeta 获取Token元数据
func (s *SSOService) getTokenMeta(token string) (*SSOTokenMeta, error) {
	key := SSOTokenMetaPrefix + token
	data, err := cache.GetCache(key)
	if err != nil || data == "" {
		return nil, fmt.Errorf("token meta not found")
	}

	var meta SSOTokenMeta
	if err := json.Unmarshal([]byte(data), &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

// deleteTokenMeta 删除Token元数据
func (s *SSOService) deleteTokenMeta(token string) error {
	key := SSOTokenMetaPrefix + token
	return cache.DeleteCache(key)
}

// ============================================================
// SSO 当前Token管理
// ============================================================

// setCurrentToken 设置用户当前有效的Token
func (s *SSOService) setCurrentToken(username string, token string, version int64) error {
	key := SSOCurrentTokenPrefix + username
	return cache.SetCache(key, fmt.Sprintf("%s:%d", token, version), SSOMaxTokenAge)
}

// getCurrentToken 获取用户当前有效的Token
func (s *SSOService) getCurrentToken(username string) (string, int64, error) {
	key := SSOCurrentTokenPrefix + username
	data, err := cache.GetCache(key)
	if err != nil || data == "" {
		return "", 0, nil
	}

	// 用最后一个冒号分割，因为 token 中没有冒号
	idx := strings.LastIndex(data, ":")
	if idx == -1 {
		return "", 0, fmt.Errorf("invalid token format")
	}
	token := data[:idx]
	var version int64
	fmt.Sscanf(data[idx+1:], "%d", &version)
	return token, version, nil
}

// ============================================================
// SSO 黑名单管理
// ============================================================

// addToBlacklist 将Token加入黑名单
func (s *SSOService) addToBlacklist(token string, reason string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = SSOMaxTokenAge
	}
	key := TokenBlacklistPrefix + token
	return cache.SetCache(key, reason, ttl)
}

// isInBlacklist 检查Token是否在黑名单中
func (s *SSOService) isInBlacklist(token string) (bool, string) {
	key := TokenBlacklistPrefix + token
	val, err := cache.GetCache(key)
	if err != nil || val == "" {
		return false, ""
	}
	return true, val
}

// ============================================================
// SSO 设备会话管理
// ============================================================

// registerDeviceSession 注册设备会话
func (s *SSOService) registerDeviceSession(username, deviceFP, token string) error {
	key := SSODeviceSessionPrefix + username + ":" + deviceFP
	return cache.SetCache(key, token, SSOMaxTokenAge)
}

// getDeviceSession 获取设备会话Token
func (s *SSOService) getDeviceSession(username, deviceFP string) (string, error) {
	key := SSODeviceSessionPrefix + username + ":" + deviceFP
	token, err := cache.GetCache(key)
	if err != nil || token == "" {
		return "", fmt.Errorf("device session not found")
	}
	return token, nil
}

// invalidateDeviceSession 使设备会话失效
func (s *SSOService) invalidateDeviceSession(username, deviceFP string) error {
	key := SSODeviceSessionPrefix + username + ":" + deviceFP
	return cache.DeleteCache(key)
}

// ============================================================
// SSO 核心验证逻辑
// ============================================================

// ValidateSSOToken 验证SSO Token
func (s *SSOService) ValidateSSOToken(token, ip, userAgent, deviceFP string) *SSOTokenValidation {
	result := &SSOTokenValidation{}

	// 1. 检查Token是否在黑名单
	if isRevoked, reason := s.isInBlacklist(token); isRevoked {
		result.Valid = false
		result.Reason = "token has been revoked: " + reason
		result.IsRevoked = true
		log.Debug("SSO Validate: token is in blacklist, reason: %s", reason)
		return result
	}

	// 2. 解析并验证JWT Token
	claims, err := jwt.ValidateToken(token)
	if err != nil {
		result.Valid = false
		result.Reason = "invalid or expired token"
		log.Debug("SSO Validate: JWT validation failed: %v", err)
		return result
	}

	username := claims.Username
	result.Username = username
	log.Debug("SSO Validate: JWT valid for user %s, token_version %d", username, claims.TokenVersion)

	// 3. 获取Token元数据
	meta, err := s.getTokenMeta(token)
	if err != nil {
		result.Valid = false
		result.Reason = "token metadata not found"
		log.Error("SSO Validate: token metadata not found for user %s, key: %s, error: %v", username, SSOTokenMetaPrefix+token, err)
		return result
	}
	result.Meta = meta
	result.Version = meta.Version

	// 4. 检查Token版本号是否匹配
	currentVersion := s.getTokenVersion(username)
	if meta.Version < currentVersion {
		result.Valid = false
		result.Reason = "token version is outdated"
		result.VersionMismatch = true
		return result
	}

	// 5. 检查是否为当前Token
	currentToken, _, _ := s.getCurrentToken(username)
	if currentToken != "" && currentToken != token {
		result.Valid = false
		result.Reason = "token has been superseded by a newer session"
		result.VersionMismatch = true
		return result
	}

	// 6. 设备指纹绑定检查（strict模式）
	if SSOTokenBindingStrength == "strict" && deviceFP != "" && meta.DeviceFingerprint != "" {
		if deviceFP != meta.DeviceFingerprint {
			result.Valid = false
			result.Reason = "device fingerprint mismatch - possible token theft"
			result.BindingMismatch = true
			s.recordSecurityEvent("device_changed", username, s.hashToken(token), ip, deviceFP,
				fmt.Sprintf("Expected: %s, Got: %s", meta.DeviceFingerprint, deviceFP))
			return result
		}
	}

	// 7. IP绑定检查（可选，medium/strict模式）
	if SSOTokenBindingStrength == "strict" && ip != "" && meta.IP != "" {
		if ip != meta.IP {
			log.Warn("SSO: IP changed for user %s: %s -> %s", username, meta.IP, ip)
			// 记录但不拒绝（可能是用户切换网络）
			s.recordSecurityEvent("ip_changed", username, s.hashToken(token), ip, deviceFP,
				fmt.Sprintf("IP changed: %s -> %s", meta.IP, ip))
		}
	}

	// 8. Token重用检测
	tokenHash := s.hashToken(token)
	s.mu.Lock()
	if lastUsed, exists := s.tokenReuseTracker[tokenHash]; exists {
		if time.Since(time.Unix(lastUsed, 0)) < SSOReuseWindow {
			log.Warn("SSO: Token reuse detected for user %s", username)
			s.recordSecurityEvent("token_reused", username, tokenHash, ip, deviceFP, "Token reused within window")
		}
	}
	s.tokenReuseTracker[tokenHash] = time.Now().Unix()
	// 清理旧记录
	for hash, ts := range s.tokenReuseTracker {
		if time.Since(time.Unix(ts, 0)) > SSOReuseWindow*2 {
			delete(s.tokenReuseTracker, hash)
		}
	}
	s.mu.Unlock()

	// 更新最后活跃时间
	meta.LastActiveAt = time.Now().Unix()
	s.setTokenMeta(token, meta)

	result.Valid = true
	return result
}

// hashToken 计算Token哈希
func (s *SSOService) hashToken(token string) string {
	h := sha256.New()
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ============================================================
// SSO 登录管理
// ============================================================

// LoginWithSSO 支持SSO的登录
func (s *SSOService) LoginWithSSO(username, password, ip, userAgent, deviceFP string) (*SSOLoginResult, error) {
	result := &SSOLoginResult{
		DeviceFingerprint: deviceFP,
	}

	// 1. 获取用户
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database connection failed")
	}

	var user models.User
	err := o.QueryTable(&models.User{}).Filter("username", username).One(&user)
	if err != nil {
		if errors.Is(err, orm.ErrNoRows) {
			log.Warn("SSO Login failed: user not found | username=%s ip=%s", username, ip)
			return nil, fmt.Errorf("用户名或密码错误")
		}
		log.Error("SSO Login failed: database query error | username=%s ip=%s error=%v", username, ip, err)
		return nil, fmt.Errorf("database query failed")
	}

	if user.Status != 1 {
		log.Warn("SSO Login failed: user disabled | username=%s user_id=%d ip=%s", username, user.ID, ip)
		return nil, fmt.Errorf("用户已被禁用")
	}

	// 2. 验证密码
	log.Debug("SSO Login: verifying password | username=%s", username)
	if !verifyPassword(password, user.Salt, user.Password) {
		log.Warn("SSO Login failed: invalid password | username=%s user_id=%d ip=%s", username, user.ID, ip)
		return nil, fmt.Errorf("用户名或密码错误")
	}
	log.Debug("SSO Login: password verified | username=%s user_id=%d", username, user.ID)

	// 3. 获取当前版本号
	currentVersion := s.getTokenVersion(username)

	// 4. 如果有旧Token，需要使其失效
	var previousRevoked bool
	var kickedDevices []string

	if currentVersion > 0 {
		oldToken, oldVersion, _ := s.getCurrentToken(username)
		if oldToken != "" {
			// 将旧Token加入黑名单
			if err := s.addToBlacklist(oldToken, "superseded_by_new_login", SSOMaxTokenAge); err != nil {
				log.Error("SSO: failed to blacklist old token: %v", err)
			}
			previousRevoked = true

			// 获取旧Token的元数据
			if oldMeta, err := s.getTokenMeta(oldToken); err == nil && oldMeta != nil {
				if oldMeta.DeviceFingerprint != "" {
					kickedDevices = append(kickedDevices, oldMeta.DeviceFingerprint)
				}
			}

			log.Info("SSO: revoked old token for user %s (version %d)", username, oldVersion)
		}
	}

	// 5. 递增版本号
	newVersion, err := s.incrementTokenVersion(username)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token version")
	}

	// 6. 生成新Token
	token, expiresAt := jwt.GenerateTokenPairWithVersion(username, newVersion)

	// 7. 存储Token元数据
	now := time.Now().Unix()
	meta := &SSOTokenMeta{
		TokenHash:         s.hashToken(token),
		Username:          username,
		Version:           newVersion,
		DeviceFingerprint: deviceFP,
		IP:                ip,
		UserAgent:         userAgent,
		CreatedAt:         now,
		ExpiresAt:         expiresAt,
		LastActiveAt:      now,
		IsCurrent:         true,
	}

	if err := s.setTokenMeta(token, meta); err != nil {
		log.Error("SSO: failed to store token metadata for user %s: %v", username, err)
		return nil, fmt.Errorf("failed to store token metadata")
	}
	log.Debug("SSO: token metadata stored for user %s, version %d, key: %s", username, newVersion, SSOTokenMetaPrefix+token)

	// 8. 设置当前Token
	if err := s.setCurrentToken(username, token, newVersion); err != nil {
		return nil, fmt.Errorf("failed to set current token")
	}

	// 9. 注册设备会话（如果提供了设备指纹）
	if deviceFP != "" {
		s.registerDeviceSession(username, deviceFP, token)
	}

	// 10. 清理旧Token元数据（已通过黑名单机制处理）
	// Token元数据会在过期后自动清理

	result.Token = token
	result.ExpiresAt = expiresAt
	result.Version = newVersion
	result.IsNewSession = previousRevoked
	result.PreviousRevoked = previousRevoked
	result.KickedDevices = kickedDevices

	log.Info("SSO: user %s logged in with version %d, previous revoked: %v", username, newVersion, previousRevoked)

	return result, nil
}

// ForceLogout 强制登出（管理员操作）
func (s *SSOService) ForceLogout(username string) error {
	// 获取当前Token
	currentToken, _, err := s.getCurrentToken(username)
	if err != nil || currentToken == "" {
		return fmt.Errorf("no active session found")
	}

	// 将Token加入黑名单
	if err := s.addToBlacklist(currentToken, "forced_logout_by_admin", SSOMaxTokenAge); err != nil {
		return err
	}

	// 获取Token元数据
	if meta, err := s.getTokenMeta(currentToken); err == nil && meta != nil {
		if meta.DeviceFingerprint != "" {
			s.invalidateDeviceSession(username, meta.DeviceFingerprint)
		}
	}

	// 删除当前Token记录
	key := SSOCurrentTokenPrefix + username
	cache.DeleteCache(key)

	log.Info("SSO: user %s has been force logged out", username)
	return nil
}

// GetUserSessions 获取用户的所有活跃会话
func (s *SSOService) GetUserSessions(username string) (*SSOSessionInfo, error) {
	info := &SSOSessionInfo{
		Username:       username,
		CurrentVersion: s.getTokenVersion(username),
	}

	currentToken, _, _ := s.getCurrentToken(username)
	info.CurrentToken = currentToken

	// 如果有当前Token，获取其元数据
	if currentToken != "" {
		if meta, err := s.getTokenMeta(currentToken); err == nil {
			info.ActiveSessions = append(info.ActiveSessions, meta)
		}
	}

	return info, nil
}

// Logout 登出并使Token失效
func (s *SSOService) Logout(token, ip, userAgent string) error {
	// 将Token加入黑名单
	if err := s.addToBlacklist(token, "user_logout", SSOMaxTokenAge); err != nil {
		log.Error("SSO Logout: failed to add token to blacklist: %v", err)
	}

	// 获取Token元数据
	if meta, err := s.getTokenMeta(token); err == nil && meta != nil {
		// 如果是当前Token，删除当前Token记录
		if currentToken, _, _ := s.getCurrentToken(meta.Username); currentToken == token {
			key := SSOCurrentTokenPrefix + meta.Username
			cache.DeleteCache(key)
		}

		// 使设备会话失效
		if meta.DeviceFingerprint != "" {
			s.invalidateDeviceSession(meta.Username, meta.DeviceFingerprint)
		}
	}

	// 删除Token元数据
	s.deleteTokenMeta(token)

	log.Info("SSO: token logged out successfully")
	return nil
}

// CleanupExpiredTokens 清理过期Token
func (s *SSOService) CleanupExpiredTokens() error {
	log.Info("SSO: starting token cleanup...")
	// 黑名单自动过期，不需要手动清理
	// Token元数据通过过期时间自动清理
	return nil
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email,omitempty"`
	Nickname string `json:"nickname,omitempty"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// AuthResult 认证结果
type AuthResult struct {
	Token     string       `json:"token"`
	ExpiresAt int64        `json:"expires_at"`
	User      *models.User `json:"user"`
}

var authService = &AuthService{}

// GetAuthService 获取认证服务实例
func GetAuthService() *AuthService {
	return authService
}

// Register 用户注册
func (s *AuthService) Register(req *RegisterRequest) (*AuthResult, error) {
	// 输入验证
	if req.Username == "" || req.Password == "" {
		return nil, fmt.Errorf("用户名和密码不能为空")
	}
	if len(req.Username) < 3 || len(req.Username) > 50 {
		return nil, fmt.Errorf("用户名长度应为3-50个字符")
	}
	if len(req.Password) < 6 {
		return nil, fmt.Errorf("密码长度不能少于6个字符")
	}

	// 清理输入
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	// 检查数据库是否可用
	if !database.IsDatabaseEnabled() {
		return nil, fmt.Errorf("数据库服务不可用")
	}

	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库连接失败")
	}

	// 检查用户名是否已存在
	var existingUser models.User
	err := o.QueryTable(&models.User{}).Filter("username", req.Username).One(&existingUser)
	if err == nil {
		return nil, fmt.Errorf("用户名已存在")
	}
	if !errors.Is(err, orm.ErrNoRows) {
		log.Error("AuthService: failed to check existing user: %v", err)
		return nil, fmt.Errorf("数据库查询失败")
	}

	// 生成密码盐值
	salt := generateSalt(16)

	// 哈希密码
	hashedPassword := hashPassword(req.Password, salt)

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Password: hashedPassword,
		Salt:     salt,
		Email:    req.Email,
		Nickname: nickname,
		Status:   1,
	}

	_, err = o.Insert(user)
	if err != nil {
		log.Error("AuthService: failed to create user: %v", err)
		return nil, fmt.Errorf("创建用户失败")
	}

	log.Info("AuthService: user registered: %s", req.Username)

	// 注册后通过 SSO 登录正确初始化会话（生成带版本号的 JWT + 存储 SSO 元数据）
	// 否则 Auth 中间件在 SSO 模式下验证 token 时会因缺少元数据而返回 401
	if SSOEnabled && cache.IsRedisEnabled() {
		sso := GetSSOService()
		ssoResult, err := sso.LoginWithSSO(req.Username, req.Password, "", "", "")
		if err != nil {
			log.Error("AuthService: SSO login after register failed for %s: %v", req.Username, err)
			// 回退：生成不带版本号的兼容 token（仅当 SSO 关闭时中间件走 legacy 路径才有效）
			token, expiresAt := jwt.GenerateTokenPair(req.Username)
			return &AuthResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
		}
		return &AuthResult{
			Token:     ssoResult.Token,
			ExpiresAt: ssoResult.ExpiresAt,
			User:      user,
		}, nil
	}

	// 兼容模式：生成普通 Token（SSO 关闭时）
	token, expiresAt := jwt.GenerateTokenPair(req.Username)
	if cache.IsRedisEnabled() {
		tokenKey := fmt.Sprintf("auth:token:%s", token)
		cache.SetCache(tokenKey, req.Username, 24*time.Hour)
	}

	return &AuthResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

// LoginRequestEx 扩展登录请求（支持SSO）
type LoginRequestEx struct {
	Username          string `json:"username"`
	Password          string `json:"password"`
	DeviceFingerprint string `json:"device_fingerprint,omitempty"`
	IP                string `json:"ip,omitempty"`
	UserAgent         string `json:"user_agent,omitempty"`
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest) (*AuthResult, error) {
	return s.LoginEx(&LoginRequestEx{
		Username: req.Username,
		Password: req.Password,
	})
}

// LoginEx 扩展登录（支持SSO单点登录）
func (s *AuthService) LoginEx(req *LoginRequestEx) (*AuthResult, error) {
	// 输入验证
	if req.Username == "" || req.Password == "" {
		return nil, fmt.Errorf("用户名和密码不能为空")
	}

	// 清理输入
	req.Username = strings.TrimSpace(req.Username)

	// 如果启用SSO且Redis可用，使用SSO登录
	if SSOEnabled && cache.IsRedisEnabled() {
		sso := GetSSOService()
		ssoResult, err := sso.LoginWithSSO(req.Username, req.Password, req.IP, req.UserAgent, req.DeviceFingerprint)
		if err != nil {
			return nil, err
		}

		// 获取用户信息
		o := database.GetORM()
		var user models.User
		o.QueryTable(&models.User{}).Filter("username", req.Username).One(&user)

		log.Info("AuthService: user logged in with SSO: %s, version: %d, previous revoked: %v",
			req.Username, ssoResult.Version, ssoResult.PreviousRevoked)

		return &AuthResult{
			Token:     ssoResult.Token,
			ExpiresAt: ssoResult.ExpiresAt,
			User:      &user,
		}, nil
	}

	// 兼容模式：使用原有登录逻辑
	return s.loginLegacy(req.Username, req.Password)
}

// loginLegacy 原有登录逻辑（无SSO）
func (s *AuthService) loginLegacy(username, password string) (*AuthResult, error) {
	// 检查数据库是否可用
	if !database.IsDatabaseEnabled() {
		return nil, fmt.Errorf("数据库服务不可用")
	}

	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库连接失败")
	}

	// 查询用户
	var user models.User
	err := o.QueryTable(&models.User{}).Filter("username", username).One(&user)
	if err != nil {
		if errors.Is(err, orm.ErrNoRows) {
			log.Warn("AuthService Login (legacy) failed: user not found | username=%s", username)
			return nil, fmt.Errorf("用户名或密码错误")
		}
		log.Error("AuthService Login (legacy) failed: database query error | username=%s error=%v", username, err)
		return nil, fmt.Errorf("数据库查询失败")
	}

	// 检查用户状态
	if user.Status != 1 {
		log.Warn("AuthService Login (legacy) failed: user disabled | username=%s user_id=%d", username, user.ID)
		return nil, fmt.Errorf("用户已被禁用")
	}

	// 验证密码
	log.Debug("AuthService Login (legacy): verifying password | username=%s", username)
	if !verifyPassword(password, user.Salt, user.Password) {
		log.Warn("AuthService Login (legacy) failed: invalid password | username=%s user_id=%d", username, user.ID)
		return nil, fmt.Errorf("用户名或密码错误")
	}
	log.Debug("AuthService Login (legacy): password verified | username=%s user_id=%d", username, user.ID)

	// 生成 Token
	token, expiresAt := jwt.GenerateTokenPair(username)

	// 将 Token 存入 Redis（如果可用）
	if cache.IsRedisEnabled() {
		tokenKey := fmt.Sprintf("auth:token:%s", token)
		cache.SetCache(tokenKey, username, 24*time.Hour)
	}

	log.Info("AuthService: user logged in (legacy): %s", username)

	return &AuthResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      &user,
	}, nil
}

// VerifyToken 验证 Token 有效性
func (s *AuthService) VerifyToken(token string) (*models.User, error) {
	return s.VerifyTokenEx(token, "", "", "")
}

// VerifyTokenEx 扩展Token验证（支持SSO）
func (s *AuthService) VerifyTokenEx(token, ip, userAgent, deviceFP string) (*models.User, error) {
	if token == "" {
		return nil, fmt.Errorf("empty token")
	}

	log.Info("VerifyTokenEx: SSOEnabled=%v, IsRedisEnabled=%v", SSOEnabled, cache.IsRedisEnabled())

	// 如果启用SSO且Redis可用，使用SSO验证
	if SSOEnabled && cache.IsRedisEnabled() {
		sso := GetSSOService()
		result := sso.ValidateSSOToken(token, ip, userAgent, deviceFP)
		log.Info("VerifyTokenEx: ValidateSSOToken result: Valid=%v, Reason=%s", result.Valid, result.Reason)

		if !result.Valid {
			return nil, fmt.Errorf("%s", result.Reason)
		}

		// 如果数据库可用，验证用户是否存在
		if database.IsDatabaseEnabled() {
			o := database.GetORM()
			if o != nil {
				var user models.User
				err := o.QueryTable(&models.User{}).Filter("username", result.Username).One(&user)
				if err != nil {
					if !errors.Is(err, orm.ErrNoRows) {
						log.Error("AuthService: failed to query user for token: %v", err)
					}
					return nil, fmt.Errorf("user not found")
				}
				if user.Status != 1 {
					return nil, fmt.Errorf("user account is disabled")
				}
				return &user, nil
			}
		}

		return &models.User{
			Username: result.Username,
			Status:   1,
		}, nil
	}

	// 兼容模式：使用原有验证逻辑
	return s.verifyTokenLegacy(token)
}

// verifyTokenLegacy 原有Token验证逻辑
func (s *AuthService) verifyTokenLegacy(token string) (*models.User, error) {
	// 检查 Token 是否在黑名单中
	if cache.IsRedisEnabled() {
		blacklistKey := fmt.Sprintf("auth:blacklist:%s", token)
		if exists, _ := cache.GetCache(blacklistKey); exists != "" {
			return nil, fmt.Errorf("token has been revoked")
		}
	}

	// 验证 JWT Token
	claims, err := jwt.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired token")
	}

	// 如果数据库可用，验证用户是否存在
	if database.IsDatabaseEnabled() {
		o := database.GetORM()
		if o != nil {
			var user models.User
			err := o.QueryTable(&models.User{}).Filter("username", claims.Username).One(&user)
			if err != nil {
				if !errors.Is(err, orm.ErrNoRows) {
					log.Error("AuthService: failed to query user for token: %v", err)
				}
				return nil, fmt.Errorf("user not found")
			}
			if user.Status != 1 {
				return nil, fmt.Errorf("user account is disabled")
			}
			return &user, nil
		}
	}

	// 数据库不可用时，返回基础用户信息
	return &models.User{
		Username: claims.Username,
		Status:   1,
	}, nil
}

// Logout 用户登出
func (s *AuthService) Logout(token string) error {
	return s.LogoutEx(token, "", "")
}

// LogoutEx 扩展登出（支持SSO）
func (s *AuthService) LogoutEx(token, ip, userAgent string) error {
	if token == "" {
		return fmt.Errorf("empty token")
	}

	// 如果启用SSO且Redis可用，使用SSO登出
	if SSOEnabled && cache.IsRedisEnabled() {
		sso := GetSSOService()
		return sso.Logout(token, ip, userAgent)
	}

	// 兼容模式：使用原有登出逻辑
	if cache.IsRedisEnabled() {
		blacklistKey := fmt.Sprintf("auth:blacklist:%s", token)
		tokenKey := fmt.Sprintf("auth:token:%s", token)

		cache.DeleteCache(tokenKey)
		cache.SetCache(blacklistKey, "revoked", 24*time.Hour)
	}

	log.Info("AuthService: user logged out, token revoked")
	return nil
}

// ForceLogoutUser 强制登出用户（管理员操作）
func (s *AuthService) ForceLogoutUser(username string) error {
	if !SSOEnabled || !cache.IsRedisEnabled() {
		return fmt.Errorf("SSO is not enabled")
	}
	sso := GetSSOService()
	return sso.ForceLogout(username)
}

// GetUserSessions 获取用户的所有活跃会话
func (s *AuthService) GetUserSessions(username string) (*SSOSessionInfo, error) {
	if !SSOEnabled || !cache.IsRedisEnabled() {
		return nil, fmt.Errorf("SSO is not enabled")
	}
	sso := GetSSOService()
	return sso.GetUserSessions(username)
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(username, oldPassword, newPassword string) error {
	if username == "" || oldPassword == "" || newPassword == "" {
		return fmt.Errorf("参数不能为空")
	}

	if len(newPassword) < 6 {
		return fmt.Errorf("新密码长度不能少于6个字符")
	}

	if !database.IsDatabaseEnabled() {
		return fmt.Errorf("数据库服务不可用")
	}

	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库连接失败")
	}

	var user models.User
	err := o.QueryTable(&models.User{}).Filter("username", username).One(&user)
	if err != nil {
		return fmt.Errorf("用户不存在")
	}

	// 验证旧密码
	if !verifyPassword(oldPassword, user.Salt, user.Password) {
		return fmt.Errorf("原密码错误")
	}

	// 生成新密码盐值并哈希
	newSalt := generateSalt(16)
	newHashedPassword := hashPassword(newPassword, newSalt)

	// 更新密码
	user.Password = newHashedPassword
	user.Salt = newSalt
	_, err = o.Update(&user, "Password", "Salt")
	if err != nil {
		log.Error("AuthService: failed to update password: %v", err)
		return fmt.Errorf("密码更新失败")
	}

	log.Info("AuthService: password changed for user: %s", username)
	return nil
}

// UpdateUserProfile 更新用户资料
func (s *AuthService) UpdateUserProfile(userID int64, nickname, email string) error {
	if !database.IsDatabaseEnabled() {
		return fmt.Errorf("数据库服务不可用")
	}

	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库连接失败")
	}

	var user models.User
	err := o.QueryTable(&models.User{}).Filter("id", userID).One(&user)
	if err != nil {
		return fmt.Errorf("用户不存在")
	}

	// 只更新非空字段
	updateFields := []string{}
	if nickname != "" {
		user.Nickname = nickname
		updateFields = append(updateFields, "Nickname")
	}
	if email != "" {
		user.Email = email
		updateFields = append(updateFields, "Email")
	}

	if len(updateFields) > 0 {
		_, err = o.Update(&user, updateFields...)
		if err != nil {
			log.Error("AuthService: failed to update profile: %v", err)
			return fmt.Errorf("资料更新失败")
		}
	}

	log.Info("AuthService: profile updated for user ID: %d", userID)
	return nil
}

// generateSalt 生成密码盐值
func generateSalt(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		// 回退到基于时间的安全随机
		h := sha256.New()
		h.Write([]byte(fmt.Sprintf("%d%d", time.Now().UnixNano(), length)))
		return hex.EncodeToString(h.Sum(nil))[:length]
	}
	return base64.StdEncoding.EncodeToString(bytes)[:length]
}

// hashPassword 使用 SHA256 加盐哈希密码
func hashPassword(password, salt string) string {
	h := sha256.New()
	h.Write([]byte(password + salt))
	return hex.EncodeToString(h.Sum(nil))
}

// verifyPassword 验证密码
func verifyPassword(password, salt, hashedPassword string) bool {
	return hashPassword(password, salt) == hashedPassword
}
