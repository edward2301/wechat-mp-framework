// Package server 微信服务器管理服务
package server

import (
	"encoding/json"

	"wechat-beego-framework/models"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 微信服务器IP管理服务
// 用于获取、存储和查询微信服务器的IP地址
// ============================================================

// ServerIPResponse 微信服务器IP响应
type ServerIPResponse struct {
	IPList []string `json:"ip_list"`
}

// ServerIPListResponse 服务器IP列表响应
type ServerIPListResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    []models.ServerIP `json:"data"`
	Total   int               `json:"total"`
}

// IPType IP类型常量
const (
	IPTypeCallback = 1 // 回调IP
	IPTypeAPI      = 2 // API IP
)

var serverService *ServerService

// GetServerService 获取服务器服务实例
func GetServerService() *ServerService {
	if serverService == nil {
		serverService = &ServerService{}
	}
	return serverService
}

// ServerService 服务器服务
type ServerService struct{}

// FetchAndSaveCallbackIP 获取并保存微信回调IP
func (s *ServerService) FetchAndSaveCallbackIP() ([]string, error) {
	// 调用微信API获取IP列表
	client := wechat_core.GetWechatAPIClient()
	ipList, err := client.GetCallbackIP()
	if err != nil {
		return nil, err
	}

	// 保存到数据库
	if err := s.saveIPs(ipList, IPTypeCallback); err != nil {
		return nil, err
	}

	return ipList, nil
}

// FetchAndSaveAPIIP 获取并保存微信API IP
func (s *ServerService) FetchAndSaveAPIIP() ([]string, error) {
	// 调用微信API获取IP列表
	client := wechat_core.GetWechatAPIClient()
	ipList, err := client.GetAPIIP()
	if err != nil {
		return nil, err
	}

	// 保存到数据库
	if err := s.saveIPs(ipList, IPTypeAPI); err != nil {
		return nil, err
	}

	return ipList, nil
}

// saveIPs 保存IP列表到 Redis
func (s *ServerService) saveIPs(ipList []string, ipType int) error {
	if len(ipList) == 0 {
		return nil
	}

	return cache.SaveServerIPs(ipType, ipList)
}

// GetLocalCallbackIP 获取本地存储的回调IP
func (s *ServerService) GetLocalCallbackIP() ([]models.ServerIP, error) {
	ips, err := cache.GetServerIPs(IPTypeCallback)
	if err != nil {
		return nil, err
	}

	var result []models.ServerIP
	for _, ip := range ips {
		result = append(result, models.ServerIP{IPAddress: ip, IPType: IPTypeCallback})
	}
	return result, nil
}

// GetLocalAPIIP 获取本地存储的API IP
func (s *ServerService) GetLocalAPIIP() ([]models.ServerIP, error) {
	ips, err := cache.GetServerIPs(IPTypeAPI)
	if err != nil {
		return nil, err
	}

	var result []models.ServerIP
	for _, ip := range ips {
		result = append(result, models.ServerIP{IPAddress: ip, IPType: IPTypeAPI})
	}
	return result, nil
}

// getLocalIPs 获取本地IP列表（从 Redis）
func (s *ServerService) getLocalIPs(ipType int) ([]models.ServerIP, error) {
	ips, err := cache.GetServerIPs(ipType)
	if err != nil {
		return nil, err
	}

	var result []models.ServerIP
	for _, ip := range ips {
		result = append(result, models.ServerIP{IPAddress: ip, IPType: ipType})
	}
	return result, nil
}

// GetAllLocalIPs 获取所有本地存储的IP（从 Redis）
func (s *ServerService) GetAllLocalIPs() ([]models.ServerIP, error) {
	var allIPs []models.ServerIP

	for _, ipType := range []int{IPTypeCallback, IPTypeAPI} {
		ips, err := cache.GetServerIPs(ipType)
		if err != nil {
			continue
		}
		for _, ip := range ips {
			allIPs = append(allIPs, models.ServerIP{IPAddress: ip, IPType: ipType})
		}
	}

	return allIPs, nil
}

// GetIPListJSON 获取IP列表JSON格式
func (s *ServerService) GetIPListJSON() (string, error) {
	ips, err := s.GetAllLocalIPs()
	if err != nil {
		return "", err
	}

	data := map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    ips,
		"total":   len(ips),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}

// DeleteOldIPs 删除指定天数之前的IP记录
// 由于 Redis TTL 自动处理过期，此操作为空操作，始终返回 0
func (s *ServerService) DeleteOldIPs(days int) (int64, error) {
	_ = days
	return 0, nil
}
