// Package jssdk 微信 JS-SDK 集成
//
// 提供 JS-SDK 签名生成和配置注入功能。
// 业务流程：
//  1. 前端传入当前页面 URL
//  2. 服务端获取 jsapi_ticket（自动缓存刷新）
//  3. 生成 nonceStr + timestamp + signature
//  4. 返回 appId、timestamp、nonceStr、signature
package jssdk

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 类型定义
// ============================================================

// JSSDKConfig JS-SDK 配置（返回给前端）
type JSSDKConfig struct {
	AppID     string `json:"app_id"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonce_str"`
	Signature string `json:"signature"`
}

// jsapiTicketResponse 微信 jsapi_ticket 响应
type jsapiTicketResponse struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	Ticket    string `json:"ticket"`
	ExpiresIn int64  `json:"expires_in"`
}

// ============================================================
// 服务定义
// ============================================================

// JSSDKService JS-SDK 服务
type JSSDKService struct {
	mu             sync.RWMutex
	ticket         string
	ticketExpireAt time.Time
}

var jssdkService *JSSDKService

// GetJSSDKService 获取 JSSDK 服务单例
func GetJSSDKService() *JSSDKService {
	if jssdkService == nil {
		jssdkService = &JSSDKService{}
	}
	return jssdkService
}

// ============================================================
// 公开方法
// ============================================================

// GetJSSDKConfig 获取 JS-SDK 配置
// url: 当前页面完整 URL（不含 #hash）
func (s *JSSDKService) GetJSSDKConfig(url string) (*JSSDKConfig, error) {
	if url == "" {
		return nil, fmt.Errorf("url is required")
	}

	ticket, err := s.getTicket()
	if err != nil {
		return nil, fmt.Errorf("failed to get jsapi ticket: %w", err)
	}

	nonceStr, err := wechat.GenerateNonce(16)
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	timestamp := time.Now().Unix()
	signature := s.generateSignature(ticket, nonceStr, timestamp, url)

	config := &JSSDKConfig{
		AppID:     wechat_core.GetWechatAPIClient().AppID(),
		Timestamp: timestamp,
		NonceStr:  nonceStr,
		Signature: signature,
	}

	log.Info("JSSDK config generated, url=%s, appid=%s", url, config.AppID)
	return config, nil
}

// ============================================================
// 内部方法
// ============================================================

// getTicket 获取 jsapi_ticket（带内存缓存，自动刷新）
func (s *JSSDKService) getTicket() (string, error) {
	s.mu.RLock()
	if s.ticket != "" && time.Now().Before(s.ticketExpireAt) {
		t := s.ticket
		s.mu.RUnlock()
		return t, nil
	}
	s.mu.RUnlock()

	return s.refreshTicket()
}

// refreshTicket 从微信 API 刷新 jsapi_ticket
func (s *JSSDKService) refreshTicket() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ticket != "" && time.Now().Before(s.ticketExpireAt) {
		return s.ticket, nil
	}

	client := wechat_core.GetWechatAPIClient()
	body, err := client.WechatHTTPGet("https://api.weixin.qq.com/cgi-bin/ticket/getticket?type=jsapi")
	if err != nil {
		return "", fmt.Errorf("wechat api get ticket failed: %w", err)
	}

	var resp jsapiTicketResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("failed to parse ticket response: %w", err)
	}

	if resp.ErrCode != 0 {
		return "", dto.NewWechatAPIError(resp.ErrCode, resp.ErrMsg, "获取jsapi_ticket")
	}

	if resp.Ticket == "" {
		return "", fmt.Errorf("empty ticket received")
	}

	// 提前 5 分钟过期，避免边界情况
	expireMargin := 300 * time.Second
	s.ticket = resp.Ticket
	s.ticketExpireAt = time.Now().Add(time.Duration(resp.ExpiresIn)*time.Second - expireMargin)

	log.Info("JSSDK jsapi_ticket refreshed, expires_in=%d", resp.ExpiresIn)
	return s.ticket, nil
}

// generateSignature 生成 JS-SDK 签名
//
// 签名算法：sha1(jsapi_ticket&noncestr=xxx&timestamp=xxx&url=xxx)
// 参考文档：https://developers.weixin.qq.com/doc/offiaccount/OA_Web_Apps/JS-SDK.html
func (s *JSSDKService) generateSignature(ticket, nonceStr string, timestamp int64, url string) string {
	str := fmt.Sprintf("jsapi_ticket=%s&noncestr=%s&timestamp=%d&url=%s",
		ticket, nonceStr, timestamp, url)
	h := sha1.Sum([]byte(str))
	return fmt.Sprintf("%x", h)
}

// ============================================================
// io 工具（测试用）
// ============================================================

// readAll 封装 io.ReadAll，方便测试替换
var readAll = io.ReadAll
