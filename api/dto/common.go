package dto

// ============================================================
// 通用请求/响应 DTO
// ============================================================

// PageRequest 通用分页请求
type PageRequest struct {
	Page     int    `json:"page"`      // 页码，从1开始
	PageSize int    `json:"page_size"` // 每页数量
	Sort     string `json:"sort"`      // 排序字段
	Order    string `json:"order"`     // 排序方向：asc/desc
	Keyword  string `json:"keyword"`   // 搜索关键字
}

// PageResponse 通用分页响应
type PageResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Pages    int         `json:"pages"`    // 总页数
	HasMore  bool        `json:"has_more"` // 是否有更多
}

// NewPageResponse 创建分页响应
func NewPageResponse(list interface{}, total int64, page, pageSize int) *PageResponse {
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return &PageResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
		HasMore:  page < pages,
	}
}

// IDRequest ID请求
type IDRequest struct {
	ID int64 `json:"id"`
}

// IDsRequest 批量ID请求
type IDsRequest struct {
	IDs []int64 `json:"ids"`
}

// StatusRequest 状态更新请求
type StatusRequest struct {
	Status int8 `json:"status"`
}

// DeleteRequest 删除请求
type DeleteRequest struct {
	Force bool `json:"force"` // 是否强制删除
}

// StatsResponse 统计响应
type StatsResponse struct {
	Total     int64   `json:"total"`
	Today     int64   `json:"today"`
	Yesterday int64   `json:"yesterday"`
	Week      int64   `json:"week"`
	Month     int64   `json:"month"`
	Percent   float64 `json:"percent"` // 相比上期增长百分比
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string            `json:"status"`    // healthy/unhealthy
	Timestamp int64             `json:"timestamp"` // 检查时间戳
	Services  map[string]string `json:"services"`  // 各服务状态
}
