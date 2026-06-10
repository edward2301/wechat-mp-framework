// Package mass DTO定义
package mass

// CreateMassSendRequest 创建群发请求
type CreateMassSendRequest struct {
	MsgType      string `json:"msg_type" binding:"required"` // 消息类型：text/news/image/voice/video
	Content      string `json:"content"`                     // 文本内容（text类型必填）
	MediaID      string `json:"media_id"`                    // 素材ID（图文/图片/语音/视频类型必填）
	Title        string `json:"title"`                       // 标题（图文消息选填）
	Description  string `json:"description"`                 // 描述
	ThumbMediaID string `json:"thumb_media_id"`              // 缩略图ID（视频消息必填）
	TagID        int64  `json:"tag_id"`                      // 标签ID（0表示全部用户）
	SendToAll    bool   `json:"send_to_all"`                 // 是否发送给全部用户，默认为true
}

// PreviewMassSendRequest 预览群发请求
type PreviewMassSendRequest struct {
	MsgType      string `json:"msg_type" binding:"required"` // 消息类型
	Content      string `json:"content"`                     // 文本内容
	MediaID      string `json:"media_id"`                    // 素材ID
	OpenID       string `json:"openid" binding:"required"`   // 接收人OpenID
	Title        string `json:"title"`                       // 标题
	Description  string `json:"description"`                 // 描述
	ThumbMediaID string `json:"thumb_media_id"`              // 缩略图ID
}

// SetSpeedRequest 设置群发速度请求
type SetSpeedRequest struct {
	Speed int `json:"speed" binding:"min=0,max=3"` // 速度：0-即时，1-高速，2-正常，3-慢速
}

// MassSendRecordResponse 群发记录响应
type MassSendRecordResponse struct {
	ID            int64  `json:"id"`
	MsgType       string `json:"msg_type"`
	Content       string `json:"content,omitempty"`
	MediaID       string `json:"media_id,omitempty"`
	Title         string `json:"title,omitempty"`
	Description   string `json:"description,omitempty"`
	ThumbMediaID  string `json:"thumb_media_id,omitempty"`
	FilterTagID   int64  `json:"filter_tag_id"`
	FilterTagName string `json:"filter_tag_name"`
	SendToAll     bool   `json:"send_to_all"`
	SendCount     int64  `json:"send_count"`
	FilterCount   int64  `json:"filter_count"`
	ErrorCount    int64  `json:"error_count"`
	TotalCount    int64  `json:"total_count"`
	MsgID         string `json:"msg_id"`
	MsgDataID     string `json:"msg_data_id"`
	Status        int8   `json:"status"`
	StatusText    string `json:"status_text"`
	ErrorMsg      string `json:"error_msg,omitempty"`
	ScheduledAt   string `json:"scheduled_at,omitempty"`
	SentAt        string `json:"sent_at,omitempty"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

// MassSendListResponse 群发列表响应
type MassSendListResponse struct {
	Records  []MassSendRecordResponse `json:"records"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
}

// MassSendStatisticsResponse 群发统计响应
type MassSendStatisticsResponse struct {
	TotalCount     int64 `json:"total_count"`
	SentCount      int64 `json:"sent_count"`
	FailedCount    int64 `json:"failed_count"`
	PendingCount   int64 `json:"pending_count"`
	TotalSendCount int64 `json:"total_send_count"`
}

// SpeedResponse 速度信息响应
type SpeedResponse struct {
	Speed     int    `json:"speed"`
	SpeedText string `json:"speed_text"`
}

// DeleteMassSendRequest 删除群发请求
type DeleteMassSendRequest struct {
	MsgID string `json:"msg_id" binding:"required"` // 微信返回的消息ID
}

// GetMassSendByIDRequest 获取详情请求
type GetMassSendByIDRequest struct {
	ID int64 `json:"id"`
}

// GetMassSendListRequest 获取列表请求
type GetMassSendListRequest struct {
	Page     int `form:"page"`      // 页码
	PageSize int `form:"page_size"` // 每页数量
}

// GetSpeedRequest 获取速度请求
type GetSpeedRequest struct{}
