// Package oauth 微信网页授权服务
package oauth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 微信网页授权服务
// 用于生成授权URL、换取access_token、获取用户信息
// 文档: https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html
// ============================================================

// Scope 授权作用域常量
const (
	ScopeBase     = "snsapi_base"     // 基础授权，仅获取openid
	ScopeUserInfo = "snsapi_userinfo" // 用户信息授权，获取用户基本信息
	ScopeLogin    = "snsapi_login"    // 微信登录（用于PC扫码登录）
)

// OAuthToken 授权凭证
type OAuthToken struct {
	AccessToken  string `json:"access_token"`  // 接口调用凭证
	ExpiresIn    int    `json:"expires_in"`    // 凭证有效时长（秒）
	RefreshToken string `json:"refresh_token"` // 用户刷新access_token
	OpenID       string `json:"openid"`        // 授权用户唯一标识
	Scope        string `json:"scope"`         // 用户授权的作用域
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

// OAuthUserInfo 授权获取的用户信息
// ⚠ 自 2021-12-27 起微信不再返回 nickname/sex/province/city/country/headimgurl
// 这些字段仅保留用于 JSON 反序列化，始终为默认空值
type OAuthUserInfo struct {
	OpenID     string   `json:"openid"`     // 授权用户唯一标识
	Nickname   string   `json:"nickname"`   // 用户昵称，⚠ 已废弃
	Sex        int      `json:"sex"`        // 性别，⚠ 已废弃
	Province   string   `json:"province"`   // 省份，⚠ 已废弃
	City       string   `json:"city"`       // 城市，⚠ 已废弃
	Country    string   `json:"country"`    // 国家，⚠ 已废弃
	HeadImgURL string   `json:"headimgurl"` // 头像，⚠ 已废弃
	Privilege  []string `json:"privilege"`  // 用户特权信息
	UnionID    string   `json:"unionid"`    // 用户统一标识
	ErrCode    int      `json:"errcode"`
	ErrMsg     string   `json:"errmsg"`
}

// OAuthTokenResponse 授权凭证响应
type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
}

// OAuthURLRequest 生成授权URL请求
type OAuthURLRequest struct {
	RedirectURI string `json:"redirect_uri"` // 重定向URI（必须URLencode）
	Scope       string `json:"scope"`        // 作用域：snsapi_base / snsapi_userinfo
	State       string `json:"state"`        // 随机字符串，用于防止CSRF攻击
}

// OAuthURLResponse 生成授权URL响应
type OAuthURLResponse struct {
	URL     string `json:"url"`      // 授权跳转URL
	State   string `json:"state"`    // 随机state
	FullURL string `json:"full_url"` // 完整的授权URL
}

// OAuthResult 授权结果
type OAuthResult struct {
	Token *OAuthToken    `json:"token"`
	User  *OAuthUserInfo `json:"user,omitempty"`
}

// OAuthListResponse 授权记录列表响应
type OAuthListResponse struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    []models.OAuthState `json:"data"`
	Total   int64               `json:"total"`
	Page    int                 `json:"page"`
}

var oauthService *OAuthService

// ============================================================
// 测试支持：函数变量可在测试中覆写
// ============================================================

// httpGetFn 发送 HTTP GET 请求（测试可覆写）
var httpGetFn = wechat_core.HttpGet

// generateBytesFn 生成随机字节（测试可覆写）
var generateBytesFn = wechat_core.GenerateRandomBytes

// getRedisConnFn 获取 Redis 连接（测试可覆写）
var getRedisConnFn = cache.GetRedisConn

// saveOAuthStateFn 保存 OAuth 状态到 Redis（测试可覆写）
var saveOAuthStateFn = cache.SaveOAuthState

// getOAuthStateFn 从 Redis 获取 OAuth 状态（测试可覆写）
var getOAuthStateFn = cache.GetOAuthState

// deleteOAuthStateFn 从 Redis 删除 OAuth 状态（测试可覆写）
var deleteOAuthStateFn = cache.DeleteOAuthState

// GetOAuthService 获取OAuth服务实例
func GetOAuthService() *OAuthService {
	if oauthService == nil {
		oauthService = &OAuthService{}
		oauthService.InitOAuthService()
	}
	return oauthService
}

// OAuthService 网页授权服务
type OAuthService struct {
	appID     string
	appSecret string
	mu        sync.RWMutex
}

// InitOAuthService 初始化OAuth服务
func (s *OAuthService) InitOAuthService() {
	s.appID = wechat_core.GetWechatAPIClient().AppID()
	s.appSecret = wechat_core.GetWechatAPIClient().AppSecret()
}

// GenerateAuthURL 生成授权跳转URL
// 文档: https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html#0
func (s *OAuthService) GenerateAuthURL(req OAuthURLRequest) (*OAuthURLResponse, error) {
	if req.RedirectURI == "" {
		return nil, fmt.Errorf("redirect_uri is required")
	}

	// URL编码redirect_uri
	encodedRedirectURI := url.QueryEscape(req.RedirectURI)

	// 生成随机state
	if req.State == "" {
		state, err := generateRandomState(16)
		if err != nil {
			return nil, fmt.Errorf("failed to generate state: %w", err)
		}
		req.State = state
	}

	// 设置默认scope
	if req.Scope == "" {
		req.Scope = ScopeUserInfo
	}

	// 构建授权URL
	baseURL := fmt.Sprintf("https://open.weixin.qq.com/connect/oauth2/authorize?appid=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s#wechat_redirect",
		s.appID, encodedRedirectURI, req.Scope, req.State)

	return &OAuthURLResponse{
		URL:     baseURL,
		State:   req.State,
		FullURL: baseURL,
	}, nil
}

// GeneratePCLoginURL 生成PC端扫码登录URL
func (s *OAuthService) GeneratePCLoginURL(redirectURI string) (string, error) {
	encodedRedirectURI := url.QueryEscape(redirectURI)
	state, err := generateRandomState(16)
	if err != nil {
		return "", fmt.Errorf("failed to generate state: %w", err)
	}

	url := fmt.Sprintf("https://open.weixin.qq.com/connect/qrconnect?appid=%s&redirect_uri=%s&response_type=code&scope=snsapi_login&state=%s#wechat_redirect",
		s.appID, encodedRedirectURI, state)

	return url, nil
}

// GetAccessToken 通过code换取access_token
// 文档: https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html#1
func (s *OAuthService) GetAccessToken(code string) (*OAuthToken, error) {
	if code == "" {
		return nil, fmt.Errorf("code is required")
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		s.appID, s.appSecret, code)

	resp, err := httpGetFn(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get access_token: %w", err)
	}

	var token OAuthToken
	if err := json.Unmarshal(resp, &token); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if token.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(token.ErrCode, token.ErrMsg, "获取网页授权access_token")
	}

	return &token, nil
}

// RefreshAccessToken 刷新access_token
// 文档: https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html#3
func (s *OAuthService) RefreshAccessToken(refreshToken string) (*OAuthToken, error) {
	if refreshToken == "" {
		return nil, fmt.Errorf("refresh_token is required")
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/sns/oauth2/refresh_token?appid=%s&grant_type=refresh_token&refresh_token=%s",
		s.appID, refreshToken)

	resp, err := httpGetFn(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh access_token: %w", err)
	}

	var token OAuthToken
	if err := json.Unmarshal(resp, &token); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if token.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(token.ErrCode, token.ErrMsg, "刷新网页授权access_token")
	}

	return &token, nil
}

// GetUserInfo 获取用户信息（需用户授权）
// 文档: https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/Wechat_webpage_authorization.html#4
func (s *OAuthService) GetUserInfo(accessToken, openID string) (*OAuthUserInfo, error) {
	if accessToken == "" {
		return nil, fmt.Errorf("access_token is required")
	}
	if openID == "" {
		return nil, fmt.Errorf("openid is required")
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/sns/userinfo?access_token=%s&openid=%s&lang=zh_CN",
		accessToken, openID)

	resp, err := httpGetFn(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	var userInfo OAuthUserInfo
	if err := json.Unmarshal(resp, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if userInfo.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(userInfo.ErrCode, userInfo.ErrMsg, "获取网页授权用户信息")
	}

	return &userInfo, nil
}

// CheckAccessToken 检验access_token是否有效
func (s *OAuthService) CheckAccessToken(accessToken, openID string) (bool, error) {
	if accessToken == "" || openID == "" {
		return false, fmt.Errorf("access_token and openid are required")
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/sns/auth?access_token=%s&openid=%s",
		accessToken, openID)

	resp, err := httpGetFn(apiURL)
	if err != nil {
		return false, fmt.Errorf("failed to check access_token: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.ErrCode == 0, nil
}

// FullOAuthFlow 完整的OAuth授权流程
// 1. 生成授权URL -> 2. 用户授权 -> 3. 获取code -> 4. 换取access_token -> 5. 获取用户信息
func (s *OAuthService) FullOAuthFlow(code string) (*OAuthResult, error) {
	// 1. 获取access_token
	token, err := s.GetAccessToken(code)
	if err != nil {
		return nil, fmt.Errorf("failed to get access_token: %w", err)
	}

	result := &OAuthResult{
		Token: token,
	}

	// 2. 如果scope包含用户信息授权，获取用户信息
	if token.Scope == ScopeUserInfo || token.Scope == ScopeLogin {
		userInfo, err := s.GetUserInfo(token.AccessToken, token.OpenID)
		if err != nil {
			// 用户信息获取失败不影响整体流程
			log.Warn("网页授权-获取用户信息失败: %v", err)
		} else {
			result.User = userInfo
		}
	}

	return result, nil
}

// SaveOAuthState 保存授权状态到 Redis
func (s *OAuthService) SaveOAuthState(state, redirectURI, scope string) error {
	oauthState := &models.OAuthState{
		State:       state,
		RedirectURI: redirectURI,
		Scope:       scope,
		IsUsed:      false,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
		CreatedAt:   time.Now(),
	}

	return saveOAuthStateFn(state, oauthState)
}

// GetOAuthState 获取并验证授权状态（从 Redis）
func (s *OAuthService) GetOAuthState(state string) (*models.OAuthState, error) {
	var oauthState models.OAuthState
	err := getOAuthStateFn(state, &oauthState)
	if err != nil {
		return nil, err
	}

	// 检查是否过期
	if time.Now().After(oauthState.ExpiresAt) {
		_ = deleteOAuthStateFn(state)
		return nil, fmt.Errorf("state expired")
	}

	// 标记为已使用并更新到 Redis
	oauthState.IsUsed = true
	_ = saveOAuthStateFn(state, &oauthState)

	return &oauthState, nil
}

// ListOAuthStates 获取授权状态列表（从 Redis SCAN）
func (s *OAuthService) ListOAuthStates(page, pageSize int) ([]models.OAuthState, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	conn := getRedisConnFn()
	if conn == nil {
		return nil, 0, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	var (
		states    []models.OAuthState
		total     int64
		cursor    uint64 = 0
		allStates []models.OAuthState
	)

	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", cache.PrefixOAuth+"state:*", "COUNT", 100))
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan oauth states: %w", err)
		}

		cursor, _ = redis.Uint64(values[0], nil)
		keys, _ := redis.Strings(values[1], nil)

		for _, key := range keys {
			var oauthState models.OAuthState
			data, err := redis.String(conn.Do("GET", key))
			if err != nil {
				continue
			}
			if err := json.Unmarshal([]byte(data), &oauthState); err != nil {
				continue
			}
			allStates = append(allStates, oauthState)
		}

		if cursor == 0 {
			break
		}
	}

	total = int64(len(allStates))

	// Manual pagination (newest first by CreatedAt)
	for i := len(allStates) - 1; i >= 0; i-- {
		states = append(states, allStates[i])
	}

	start := (page - 1) * pageSize
	if start >= int(total) {
		return nil, total, nil
	}
	end := start + pageSize
	if end > int(total) {
		end = int(total)
	}

	return states[start:end], total, nil
}

// CleanupExpiredStates 清理过期授权状态
// 主动扫描 Redis 中所有 OAuth state，删除已过期的记录
func (s *OAuthService) CleanupExpiredStates() (int64, error) {
	conn := getRedisConnFn()
	if conn == nil {
		return 0, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	var (
		deleted int64
		cursor  uint64
	)

	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", cache.PrefixOAuth+"state:*", "COUNT", 100))
		if err != nil {
			return deleted, fmt.Errorf("failed to scan oauth states: %w", err)
		}

		cursor, _ = redis.Uint64(values[0], nil)
		keys, _ := redis.Strings(values[1], nil)

		for _, key := range keys {
			data, err := redis.String(conn.Do("GET", key))
			if err != nil {
				continue
			}
			var oauthState models.OAuthState
			if err := json.Unmarshal([]byte(data), &oauthState); err != nil {
				continue
			}
			if time.Now().After(oauthState.ExpiresAt) {
				if _, err := conn.Do("DEL", key); err == nil {
					deleted++
				}
			}
		}

		if cursor == 0 {
			break
		}
	}

	return deleted, nil
}

// generateRandomState 生成随机state字符串
func generateRandomState(length int) (string, error) {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

	randBytes, err := generateBytesFn(length)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	bytes := make([]byte, length)
	for i, b := range randBytes {
		bytes[i] = chars[int(b)%len(chars)]
	}
	return string(bytes), nil
}
