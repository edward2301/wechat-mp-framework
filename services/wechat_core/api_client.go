package wechat_core

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
)

// ============================================================
// 微信 AccessToken 管理与 HTTP 请求封装
// ============================================================

const (
	accessTokenCacheKey     = "wechat:access_token"
	accessTokenExpireMargin = 300
	httpRequestTimeout      = 10 * time.Second
	stableTokenURL          = "https://api.weixin.qq.com/cgi-bin/stable_token"
	maxForceRefreshPerDay   = 20
	minForceRefreshInterval = 30 * time.Second
)

// WechatAccessToken 微信 AccessToken 响应
type WechatAccessToken struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

// stableTokenRequest 稳定版 AccessToken 请求体
type stableTokenRequest struct {
	GrantType    string `json:"grant_type"`
	AppID        string `json:"appid"`
	Secret       string `json:"secret"`
	ForceRefresh bool   `json:"force_refresh"`
}

// 强制刷新频率控制
var (
	forceRefreshMu       sync.Mutex
	forceRefreshCount    int
	lastForceRefreshTime time.Time
	forceRefreshDate     string
)

// WechatAPIError 微信 API 错误响应
type WechatAPIError struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func (e *WechatAPIError) Error() string {
	// 💡 不暴露原始 errcode/errmsg 给前端（通过 errors.As 可在日志中提取）
	return "微信公众平台接口暂不可用，此为平台限制，请稍后重试"
}

// GetErrCode 实现 WechatAPIErrCodeGetter 接口，供日志提取微信原生错误码
func (e *WechatAPIError) GetErrCode() int { return e.ErrCode }

// GetErrMsg 实现 WechatAPIErrCodeGetter 接口，供日志提取微信原生错误信息
func (e *WechatAPIError) GetErrMsg() string { return e.ErrMsg }

// WechatAPIClient 微信 API 客户端
type WechatAPIClient struct {
	appID         string
	appSecret     string
	mu            sync.RWMutex
	token         string
	tokenExpireAt time.Time
}

// AppID 获取AppID
func (c *WechatAPIClient) AppID() string {
	return c.appID
}

// AppSecret 获取AppSecret
func (c *WechatAPIClient) AppSecret() string {
	return c.appSecret
}

var (
	apiClient     *WechatAPIClient
	apiClientOnce sync.Once
)

// GetWechatAPIClient 获取微信 API 客户端单例
func GetWechatAPIClient() *WechatAPIClient {
	apiClientOnce.Do(func() {
		apiClient = &WechatAPIClient{
			appID:     utils.GetConfig("wechat_appid"),
			appSecret: utils.GetConfig("wechat_secret"),
		}
	})
	return apiClient
}

// GetAccessToken 获取 AccessToken（自动刷新）
func (c *WechatAPIClient) GetAccessToken() (string, error) {
	c.mu.RLock()
	if c.token != "" && time.Now().Before(c.tokenExpireAt) {
		token := c.token
		c.mu.RUnlock()
		return token, nil
	}
	c.mu.RUnlock()

	cachedToken, err := cache.GetCache(accessTokenCacheKey)
	if err == nil && cachedToken != "" {
		c.mu.Lock()
		c.token = cachedToken
		c.tokenExpireAt = time.Now().Add(7000 * time.Second)
		c.mu.Unlock()
		return cachedToken, nil
	}

	return c.refreshAccessToken()
}

// refreshAccessToken 刷新 AccessToken（通过稳定版接口 /cgi-bin/stable_token）
func (c *WechatAPIClient) refreshAccessToken() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// double-check：持有写锁后再检查一次
	if c.token != "" && time.Now().Before(c.tokenExpireAt) {
		return c.token, nil
	}

	// 调用稳定版接口（普通模式，force_refresh=false）
	reqBody := stableTokenRequest{
		GrantType:    "client_credential",
		AppID:        c.appID,
		Secret:       c.appSecret,
		ForceRefresh: false,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal stable token request: %w", err)
	}

	resp, err := httpPost(stableTokenURL, jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to request stable access token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read stable token response: %w", err)
	}

	var tokenResp WechatAccessToken
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse stable token response: %w", err)
	}

	if tokenResp.ErrCode != 0 {
		return "", fmt.Errorf("wechat stable token error: errcode=%d, errmsg=%s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("empty stable access token received")
	}

	c.token = tokenResp.AccessToken
	c.tokenExpireAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn-accessTokenExpireMargin) * time.Second)

	_ = cache.SetCache(accessTokenCacheKey, tokenResp.AccessToken,
		time.Duration(tokenResp.ExpiresIn-accessTokenExpireMargin)*time.Second)

	log.Info("Wechat stable access token refreshed, expires_in=%d", tokenResp.ExpiresIn)
	return c.token, nil
}

// ForceRefreshAccessToken 强制刷新 AccessToken
// 使用 /cgi-bin/stable_token 接口的 force_refresh=true 模式
// 官方限制：每天最多 20 次，两次间隔至少 30 秒
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/getStableAccessToken.html
func (c *WechatAPIClient) ForceRefreshAccessToken() (string, int64, error) {
	forceRefreshMu.Lock()
	today := time.Now().Format("2006-01-02")
	if forceRefreshDate != today {
		forceRefreshCount = 0
		forceRefreshDate = today
	}
	if forceRefreshCount >= maxForceRefreshPerDay {
		forceRefreshMu.Unlock()
		return "", 0, fmt.Errorf("force refresh limit reached: max %d per day", maxForceRefreshPerDay)
	}
	if time.Since(lastForceRefreshTime) < minForceRefreshInterval {
		forceRefreshMu.Unlock()
		return "", 0, fmt.Errorf("force refresh too frequent: min interval %v", minForceRefreshInterval)
	}
	forceRefreshCount++
	lastForceRefreshTime = time.Now()
	count := forceRefreshCount
	forceRefreshMu.Unlock()

	reqBody := stableTokenRequest{
		GrantType:    "client_credential",
		AppID:        c.appID,
		Secret:       c.appSecret,
		ForceRefresh: true,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, fmt.Errorf("failed to marshal force refresh request: %w", err)
	}

	resp, err := httpPost(stableTokenURL, jsonData)
	if err != nil {
		return "", 0, fmt.Errorf("failed to force refresh token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("failed to read force refresh response: %w", err)
	}

	var tokenResp WechatAccessToken
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", 0, fmt.Errorf("failed to parse force refresh response: %w", err)
	}

	if tokenResp.ErrCode != 0 {
		return "", 0, fmt.Errorf("wechat force refresh error: errcode=%d, errmsg=%s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	if tokenResp.AccessToken == "" {
		return "", 0, fmt.Errorf("empty force refresh token received")
	}

	// 强制刷新也更新缓存
	c.mu.Lock()
	c.token = tokenResp.AccessToken
	c.tokenExpireAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn-accessTokenExpireMargin) * time.Second)
	c.mu.Unlock()

	_ = cache.SetCache(accessTokenCacheKey, tokenResp.AccessToken,
		time.Duration(tokenResp.ExpiresIn-accessTokenExpireMargin)*time.Second)

	log.Info("Wechat access token force refreshed, expires_in=%d (daily count=%d/%d)",
		tokenResp.ExpiresIn, count, maxForceRefreshPerDay)
	return tokenResp.AccessToken, tokenResp.ExpiresIn, nil
}

// WechatHTTPGet 微信 API GET 请求
func (c *WechatAPIClient) WechatHTTPGet(url string) ([]byte, error) {
	const maxRetry = 2
	for retry := 0; retry <= maxRetry; retry++ {
		token, err := c.GetAccessToken()
		if err != nil {
			return nil, fmt.Errorf("failed to get access token: %w", err)
		}

		fullURL := fmt.Sprintf("%s&access_token=%s", url, token)
		if !containsQuestionMark(url) {
			fullURL = fmt.Sprintf("%s?access_token=%s", url, token)
		}

		resp, err := httpGet(fullURL)
		if err != nil {
			return nil, fmt.Errorf("wechat api get failed: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		var apiErr WechatAPIError
		if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.ErrCode != 0 {
			if apiErr.ErrCode == 42001 || apiErr.ErrCode == 40014 {
				if retry >= maxRetry {
					log.Error("Access token refresh retry exhausted, giving up")
					return nil, &apiErr
				}
				log.Warn("Access token expired or invalid, clearing cache and retrying (attempt %d/%d)...", retry+1, maxRetry)
				// 同时清空内存和 Redis 缓存，确保后续调用强制获取新 token
				c.mu.Lock()
				c.token = ""
				c.tokenExpireAt = time.Time{}
				c.mu.Unlock()
				_ = cache.DeleteCache(accessTokenCacheKey)
				continue
			}
			return nil, &apiErr
		}

		cache.RecordSparkline("spark:wxapi")
		return body, nil
	}
	// unreachable
	return nil, fmt.Errorf("unreachable: max retry exceeded")
}

// WechatHTTPPost 微信 API POST 请求
func (c *WechatAPIClient) WechatHTTPPost(url string, data []byte) ([]byte, error) {
	const maxRetry = 2
	for retry := 0; retry <= maxRetry; retry++ {
		token, err := c.GetAccessToken()
		if err != nil {
			return nil, fmt.Errorf("failed to get access token: %w", err)
		}

		fullURL := fmt.Sprintf("%s&access_token=%s", url, token)
		if !containsQuestionMark(url) {
			fullURL = fmt.Sprintf("%s?access_token=%s", url, token)
		}

		resp, err := httpPost(fullURL, data)
		if err != nil {
			return nil, fmt.Errorf("wechat api post failed: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		var apiErr WechatAPIError
		if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.ErrCode != 0 {
			if apiErr.ErrCode == 42001 || apiErr.ErrCode == 40014 {
				if retry >= maxRetry {
					log.Error("Access token refresh retry exhausted, giving up")
					return nil, &apiErr
				}
				log.Warn("Access token expired or invalid, clearing cache and retrying (attempt %d/%d)...", retry+1, maxRetry)
				// 同时清空内存和 Redis 缓存，确保后续调用强制获取新 token
				c.mu.Lock()
				c.token = ""
				c.tokenExpireAt = time.Time{}
				c.mu.Unlock()
				_ = cache.DeleteCache(accessTokenCacheKey)
				continue
			}
			return nil, &apiErr
		}

		cache.RecordSparkline("spark:wxapi")
		return body, nil
	}
	// unreachable
	return nil, fmt.Errorf("unreachable: max retry exceeded")
}

func httpGet(url string) (*http.Response, error) {
	client := &http.Client{Timeout: httpRequestTimeout}
	return client.Get(url)
}

// HttpGet 发送GET请求（不自动添加access_token）
func HttpGet(url string) ([]byte, error) {
	resp, err := httpGet(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func httpPost(url string, data []byte) (*http.Response, error) {
	client := &http.Client{Timeout: httpRequestTimeout}
	return client.Post(url, "application/json; charset=utf-8", bytes.NewReader(data))
}

// WechatHTTPPostRaw 发送微信API POST请求，返回原始 *http.Response
// 调用方负责关闭 resp.Body。用于下载视频等二进制素材（不走JSON解析）
func (c *WechatAPIClient) WechatHTTPPostRaw(url string, data []byte) (*http.Response, error) {
	token, err := c.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	fullURL := fmt.Sprintf("%s&access_token=%s", url, token)
	if !containsQuestionMark(url) {
		fullURL = fmt.Sprintf("%s?access_token=%s", url, token)
	}

	client := &http.Client{Timeout: 120 * time.Second} // 视频下载可能耗时较长
	return client.Post(fullURL, "application/json; charset=utf-8", bytes.NewReader(data))
}

// HttpPost 发送POST请求（不自动添加access_token）
func HttpPost(url string, data []byte) ([]byte, error) {
	resp, err := httpPost(url, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

// GenerateRandomBytes 生成指定长度的随机字节数组
func GenerateRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return nil, err
	}
	return bytes, nil
}

func containsQuestionMark(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '?' {
			return true
		}
	}
	return false
}

// GetCallbackIP 获取微信 callback IP地址
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Get_the_WeChat_server_IP_address_list.html
func (c *WechatAPIClient) GetCallbackIP() ([]string, error) {
	token, err := c.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/getcallbackip?access_token=%s", token)

	resp, err := httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("get callback ip failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiErr WechatAPIError
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.ErrCode != 0 {
		return nil, &apiErr
	}

	var result struct {
		IPList []string `json:"ip_list"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse callback ip response: %w", err)
	}

	return result.IPList, nil
}

// GetAPIIP 获取微信 API IP地址
// 与 GetCallbackIP 类似，返回微信可访问的服务器IP列表
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Basic_Information/Get_the_WeChat_server_IP_address_list.html
func (c *WechatAPIClient) GetAPIIP() ([]string, error) {
	return c.GetCallbackIP()
}

// ============================================================
// 微信用户地理位置服务
// ============================================================

// WechatUserLocation 用户地理位置信息
type WechatUserLocation struct {
	OpenID    string  `json:"openid"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Precision float64 `json:"precision"`
	LocationX float64 `json:"location_x"` // 消息中的地理位置维度
	LocationY float64 `json:"location_y"` // 消息中的地理位置经度
	Scale     float64 `json:"scale"`      // 地图缩放比例
	Label     string  `json:"label"`      // 地理位置信息
	Event     string  `json:"event"`      // 事件类型
	EventKey  string  `json:"event_key"`  // 事件KEY
	CreatedAt int64   `json:"created_at"` // 创建时间戳
}

// UserLocationInfo 用户详细信息（带地址）
type UserLocationInfo struct {
	OpenID     string  `json:"openid"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Precision  float64 `json:"precision"`
	Address    string  `json:"address"`
	Province   string  `json:"province"`
	City       string  `json:"city"`
	District   string  `json:"district"`
	Street     string  `json:"street"`
	ReportTime int64   `json:"report_time"`
}

// ConvertFromMessage 从消息转换为地理位置
func (l *WechatUserLocation) ConvertFromMessage(msgType, event string, locationX, locationY, scale float64, label string) {
	l.LocationX = locationX
	l.LocationY = locationY
	l.Scale = scale
	l.Label = label

	// 如果是从事件消息来的，纬度经度可能在不同字段
	if l.Latitude == 0 && locationX != 0 {
		l.Latitude = locationX
		l.Longitude = locationY
	}
}
