// storage 模块 - DTO 定义
package storage

// UploadMediaResponse 上传媒体文件响应
type UploadMediaResponse struct {
	MediaID     string `json:"media_id"`
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	Size        int    `json:"size"`
	ContentType string `json:"content_type"`
}

// PresignedURLResponse 预签名 URL 响应
type PresignedURLResponse struct {
	URL     string `json:"url"`
	Expiry  int    `json:"expiry"`
	Expires string `json:"expires"`
}

// MediaObjectInfo 媒体对象信息
type MediaObjectInfo struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
	LastModified string `json:"last_modified"`
}

// ListMediaResponse 列出媒体文件响应
type ListMediaResponse struct {
	Bucket  string            `json:"bucket"`
	Prefix  string            `json:"prefix"`
	Count   int               `json:"count"`
	Objects []MediaObjectInfo `json:"objects"`
}

// BucketStatsInfo 存储桶统计信息
type BucketStatsInfo struct {
	Size    int64  `json:"size"`
	Objects int    `json:"objects"`
	Error   string `json:"error,omitempty"`
}

// StorageStatsResponse 存储统计响应
type StorageStatsResponse struct {
	TotalSize    int64                      `json:"total_size"`
	TotalObjects int                        `json:"total_objects"`
	Buckets      map[string]BucketStatsInfo `json:"buckets"`
}

// StorageHealthResponse 存储健康检查响应
type StorageHealthResponse struct {
	Connected    bool   `json:"connected"`
	Endpoint     string `json:"endpoint"`
	Bucket       string `json:"bucket"`
	BucketExists bool   `json:"bucket_exists"`
	Error        string `json:"error,omitempty"`
	Message      string `json:"message,omitempty"`
}
