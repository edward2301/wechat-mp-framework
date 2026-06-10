// media 模块 - DTO 定义
package media

// UploadNewsRequest 上传图文消息请求
type UploadNewsRequest struct {
	Articles []NewsArticleDTO `json:"articles" valid:"Required"`
}

// NewsArticleDTO 图文消息项
type NewsArticleDTO struct {
	Title              string `json:"title" valid:"Required"`
	Author             string `json:"author"`
	Digest             string `json:"digest"`
	Content            string `json:"content" valid:"Required"`
	ContentSourceURL   string `json:"content_source_url"`
	ThumbMediaID       string `json:"thumb_media_id" valid:"Required"`
	ShowCoverPic       int    `json:"show_cover_pic"`
	NeedOpenComment    int    `json:"need_open_comment"`
	OnlyFansCanComment int    `json:"only_fans_can_comment"`
}

// BatchDeleteMaterialsRequest 批量删除素材请求（按 media_id 字符串）
type BatchDeleteMaterialsRequest struct {
	MediaIDs []string `json:"media_ids" valid:"Required"`
}

// BatchDeleteMaterialsByLocalIDsRequest 按本地 DB 主键批量删除素材（兼容 media_id 为空的临时素材）
type BatchDeleteMaterialsByLocalIDsRequest struct {
	LocalIDs []int64 `json:"local_ids" valid:"Required"`
}

// ============================================================
// 响应结构体
// ============================================================

// MaterialListResponse 素材列表分页响应
type MaterialListResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// MaterialTypeItem 素材类型项
type MaterialTypeItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// SyncMaterialResponse 同步素材响应
type SyncMaterialResponse struct {
	Synced      int64  `json:"synced"`
	Failed      int64  `json:"failed"`
	MinioFailed int64  `json:"minio_failed"`
	Total       int64  `json:"total"`
	Message     string `json:"message"`
}

// PreviewMaterialResponse 预览素材响应
type PreviewMaterialResponse struct {
	Ticket string `json:"ticket"`
	URL    string `json:"url"`
}

// BatchDeleteMaterialResponse 批量删除素材响应
type BatchDeleteMaterialResponse struct {
	Deleted int    `json:"deleted"`
	Failed  int    `json:"failed"`
	Message string `json:"message"`
}

// SearchMaterialResponse 搜索素材响应
type SearchMaterialResponse struct {
	List     interface{} `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Keyword  string      `json:"keyword"`
}

// ImageURLResponse 图片链接响应
type ImageURLResponse struct {
	MediaID string `json:"media_id"`
	URL     string `json:"url"`
}
