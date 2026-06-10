package models

import (
	"encoding/json"
	"time"
)

// QRCode 二维码
// 存储策略：临时二维码存 Redis（有 TTL），永久二维码仅存 PostgreSQL（Redis 只存原子扫码计数器 + ID→ticket 索引）
type QRCode struct {
	ID            int64     `json:"id" orm:"column(id);auto"`
	SceneID       int64     `json:"scene_id" orm:"column(scene_id)"`
	SceneStr      string    `json:"scene_str" orm:"column(scene_str);size(64)"`
	ActionName    string    `json:"action_name" orm:"column(action_name);size(30)"`
	QRType        int       `json:"qr_type" orm:"column(qr_type)"` // 1-临时, 2-永久
	Ticket        string    `json:"ticket" orm:"column(ticket);size(200)"`
	URL           string    `json:"url" orm:"column(url);size(500)"`
	ExpireSeconds int       `json:"expire_seconds" orm:"column(expire_seconds)"`
	ExpiresAt     time.Time `json:"expires_at" orm:"column(expires_at);null"`
	UsedCount     int       `json:"used_count" orm:"column(used_count)"`
	Remark        string    `json:"remark" orm:"column(remark);size(200)"`
	CreatedAt     time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt     time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (QRCode) TableName() string {
	return "wechat_qrcode"
}

// IsUsed 扫码计数 > 0 即视为已使用
func (q *QRCode) IsUsed() bool {
	return q.UsedCount > 0
}

// QRCodeScanLog 二维码扫码日志
// 存储策略：临时二维码扫码日志存 Redis ZSet，永久二维码扫码日志存 PostgreSQL
type QRCodeScanLog struct {
	ID        int64     `json:"id" orm:"column(id);auto"`
	QRCodeID  int64     `json:"qrcode_id" orm:"column(qrcode_id)"`
	OpenID    string    `json:"openid" orm:"column(openid);size(100)"`
	ScanTime  time.Time `json:"scan_time" orm:"column(scan_time)"`
	SceneID   int64     `json:"scene_id" orm:"column(scene_id)"`
	SceneStr  string    `json:"scene_str" orm:"column(scene_str);size(64)"`
	EventType string    `json:"event_type" orm:"column(event_type);size(20)"`
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (QRCodeScanLog) TableName() string {
	return "wechat_qrcode_scan_log"
}

// OAuthState OAuth授权状态
type OAuthState struct {
	ID          int64     `json:"id" orm:"column(id);auto"`
	State       string    `json:"state" orm:"column(state);size(64)"`
	RedirectURI string    `json:"redirect_uri" orm:"column(redirect_uri);size(500)"`
	Scope       string    `json:"scope" orm:"column(scope);size(50)"`
	Code        string    `json:"code" orm:"column(code);size(100)"`
	OpenID      string    `json:"openid" orm:"column(openid);size(100)"`
	IsUsed      bool      `json:"is_used" orm:"column(is_used)"`
	ExpiresAt   time.Time `json:"expires_at" orm:"column(expires_at)"`
	CreatedAt   time.Time `json:"created_at" orm:"column(created_at)"`
}

// TableName 设置表名
func (OAuthState) TableName() string {
	return "wechat_oauth_state"
}

// UserLocation 用户位置（双写策略：Redis 最新位置 + PostgreSQL 持久化历史）
type UserLocation struct {
	ID           int64     `json:"id" orm:"column(id);auto"`
	OpenID       string    `json:"openid" orm:"column(openid);size(100)"`
	Latitude     float64   `json:"latitude" orm:"column(latitude)"`
	Longitude    float64   `json:"longitude" orm:"column(longitude)"`
	Precision    float64   `json:"precision" orm:"column(\"precision\")"`
	LocationType int       `json:"location_type" orm:"column(location_type)"`
	Scale        float64   `json:"scale" orm:"column(scale)"`
	Label        string    `json:"label" orm:"column(label);size(200)"`
	Address      string    `json:"address" orm:"column(address);size(500)"`
	Province     string    `json:"province" orm:"column(province);size(100)"`
	City         string    `json:"city" orm:"column(city);size(100)"`
	District     string    `json:"district" orm:"column(district);size(100)"`
	Street       string    `json:"street" orm:"column(street);size(200)"`
	ReportTime   int64     `json:"report_time" orm:"column(report_time)"`
	CreatedAt    time.Time `json:"created_at" orm:"column(created_at);auto_now_add;type(timestamp)"`
	UpdatedAt    time.Time `json:"updated_at" orm:"column(updated_at);auto_now;type(timestamp)"`
}

// TableName 设置表名
func (UserLocation) TableName() string {
	return "wechat_user_location"
}

// MarshalJSON 自定义序列化，添加 created_at_str 字段
func (l *UserLocation) MarshalJSON() ([]byte, error) {
	type Alias UserLocation
	return json.Marshal(&struct {
		*Alias
		CreatedAtStr string `json:"created_at_str"`
	}{
		Alias:        (*Alias)(l),
		CreatedAtStr: l.CreatedAt.Format("2006-01-02 15:04:05"),
	})
}

// ServerIP 微信服务器IP
type ServerIP struct {
	ID        int64     `json:"id" orm:"column(id);auto"`
	IPAddress string    `json:"ip_address" orm:"column(ip_address);size(50)"`
	IPType    int       `json:"ip_type" orm:"column(ip_type)"` // 1-回调IP, 2-API IP
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (ServerIP) TableName() string {
	return "wechat_server_ip"
}
