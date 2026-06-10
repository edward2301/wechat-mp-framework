// wechat 模块 - DTO 定义
package wechat

// 微信配置信息
type WechatConfig struct {
	AppID       string `json:"appid"`
	AppSecret   string `json:"appsecret"`
	Token       string `json:"token"`
	AESKey      string `json:"aes_key"`
	AccountType string `json:"account_type"`
}

// ============================================================
// 响应 DTO
// ============================================================

// CallbackIPResponse 回调IP响应
type CallbackIPResponse struct {
	IPList    interface{} `json:"ip_list"`
	Count     int         `json:"count"`
	Source    string      `json:"source"`
	Message   string      `json:"message,omitempty"`
	Refreshed string      `json:"refreshed,omitempty"`
}

// CleanupIPsResponse 清理IP响应
type CleanupIPsResponse struct {
	DeletedCount int64 `json:"deleted_count"`
	Days         int   `json:"days"`
}

// ServiceStatus 服务状态
type ServiceStatus struct {
	Connected bool `json:"connected"`
}

// HealthCheckResponse 健康检查响应
type HealthCheckResponse struct {
	Status        string        `json:"status"`
	Service       string        `json:"service"`
	Redis         ServiceStatus `json:"redis"`
	Database      ServiceStatus `json:"database"`
	Storage       ServiceStatus `json:"storage"`
	MQ            ServiceStatus `json:"mq"`
	WechatAccount interface{}   `json:"wechat_account"`
}
