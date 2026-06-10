package draft

// ArticleItem 图文消息项
type ArticleItem struct {
	Title            string `json:"title" valid:"Required"`
	Author           string `json:"author,omitempty"`
	ThumbMediaID     string `json:"thumb_media_id" valid:"Required"`
	Digest           string `json:"digest,omitempty"`
	Content          string `json:"content" valid:"Required"`
	ContentSourceURL string `json:"content_source_url,omitempty"`
	ShowCoverPic     int    `json:"show_cover_pic"`
}

// AddDraftRequest 新增草稿请求
type AddDraftRequest struct {
	Articles []ArticleItem `json:"articles" valid:"Required"`
}

// AddDraftResponse 新增草稿响应
type AddDraftResponse struct {
	MediaID string `json:"media_id"`
}

// UpdateDraftRequest 更新草稿请求
type UpdateDraftRequest struct {
	MediaID  string        `json:"media_id" valid:"Required"`
	Index    int           `json:"index"`
	Articles []ArticleItem `json:"articles" valid:"Required"`
}

// BatchGetRequest 获取草稿列表请求
type BatchGetRequest struct {
	Offset    int  `json:"offset"`
	Count     int  `json:"count"`
	NoContent bool `json:"no_content"`
}

// BatchGetResponse 获取草稿列表响应
type BatchGetResponse struct {
	TotalCount int                    `json:"total_count"`
	ItemCount  int                    `json:"item_count"`
	Item       []map[string]any       `json:"item"`
}

// SwitchRequest 开关设置请求
type SwitchRequest struct {
	Enabled bool `json:"switch"`
}
