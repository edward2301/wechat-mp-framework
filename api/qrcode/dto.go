// qrcode 模块 - DTO 定义
package qrcode

import (
	"time"
)

// ============================================================
// 二维码管理 DTO（请求）
// ============================================================

// CreateTempQRCodeRequest 创建临时二维码请求（保留兼容旧接口）
type CreateTempQRCodeRequest struct {
	SceneID       int64  `json:"scene_id" valid:"Required;Min(1)"`
	ExpireSeconds int    `json:"expire_seconds"`
	Remark        string `json:"remark"`
}

// CreatePermQRCodeRequest 创建永久二维码请求-数字场景（保留兼容旧接口）
type CreatePermQRCodeRequest struct {
	SceneID int64  `json:"scene_id" valid:"Required;Range(1,100000)"`
	Remark  string `json:"remark"`
}

// CreatePermStrQRCodeRequest 创建永久二维码请求-字符串场景（保留兼容旧接口）
type CreatePermStrQRCodeRequest struct {
	SceneStr string `json:"scene_str" valid:"Required;MaxSize(64)"`
	Remark   string `json:"remark"`
}

// ============================================================
// 二维码管理 DTO（响应）
// ============================================================

// CreateTempQRCodeResponse 创建临时二维码响应
type CreateTempQRCodeResponse struct {
	ID            int64     `json:"id"`
	SceneID       int64     `json:"scene_id"`
	Ticket        string    `json:"ticket"`
	URL           string    `json:"url"`
	ImageURL      string    `json:"image_url"`
	ExpireSeconds int       `json:"expire_seconds"`
	ExpiresAt     int64     `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreatePermQRCodeResponse 创建永久二维码（数字场景）响应
type CreatePermQRCodeResponse struct {
	ID         int64     `json:"id"`
	SceneID    int64     `json:"scene_id"`
	Ticket     string    `json:"ticket"`
	URL        string    `json:"url"`
	ImageURL   string    `json:"image_url"`
	ActionName string    `json:"action_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreatePermStrQRCodeResponse 创建永久二维码（字符串场景）响应
type CreatePermStrQRCodeResponse struct {
	ID         int64     `json:"id"`
	SceneStr   string    `json:"scene_str"`
	Ticket     string    `json:"ticket"`
	URL        string    `json:"url"`
	ImageURL   string    `json:"image_url"`
	ActionName string    `json:"action_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// QRCodeDetailResponse 二维码详情响应
type QRCodeDetailResponse struct {
	ID            int64     `json:"id"`
	SceneID       int64     `json:"scene_id"`
	SceneStr      string    `json:"scene_str"`
	ActionName    string    `json:"action_name"`
	QRType        int       `json:"qr_type"`
	Ticket        string    `json:"ticket"`
	URL           string    `json:"url"`
	ImageURL      string    `json:"image_url"`
	IsUsed        bool      `json:"is_used"`
	UsedCount     int       `json:"used_count"`
	Remark        string    `json:"remark"`
	ExpireSeconds int       `json:"expire_seconds,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// QRCodeListItem 二维码列表项
type QRCodeListItem struct {
	ID            int64     `json:"id"`
	SceneID       int64     `json:"scene_id"`
	SceneStr      string    `json:"scene_str"`
	ActionName    string    `json:"action_name"`
	QRType        int       `json:"qr_type"`
	Ticket        string    `json:"ticket"`
	URL           string    `json:"url"`
	ImageURL      string    `json:"image_url"`
	IsUsed        bool      `json:"is_used"`
	UsedCount     int       `json:"used_count"`
	Remark        string    `json:"remark"`
	ExpireSeconds int       `json:"expire_seconds,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// QRCodeListResponse 二维码列表响应
type QRCodeListResponse struct {
	List     []QRCodeListItem `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// ScanLogListResponse 扫码日志列表响应
type ScanLogListResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// CleanupQRCodesResponse 清理过期二维码响应
type CleanupQRCodesResponse struct {
	DeletedCount int64 `json:"deleted_count"`
}
