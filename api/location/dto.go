// location 模块 - DTO 定义
package location

// GetHistoryRequest 获取位置历史请求
type GetHistoryRequest struct {
	OpenID   string `json:"openid" valid:"MaxSize(100)"`
	Page     int    `json:"page" valid:"Range(1, 10000)"`
	PageSize int    `json:"page_size" valid:"Range(1, 100)"`
}
