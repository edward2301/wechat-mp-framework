package publish

// SubmitRequest 提交发布请求
type SubmitRequest struct {
	MediaID string `json:"media_id" valid:"Required"`
}

// BatchGetRequest 批量获取发布列表请求
type BatchGetRequest struct {
	Offset    int `json:"offset"`
	Count     int `json:"count"`
	NoContent int `json:"no_content"` // 0/1，微信 API 用数字而非 bool
}

// GetArticleRequest 获取已发布文章请求
type GetArticleRequest struct {
	ArticleID string `json:"article_id"`
}

// DeletePublishRequest 删除发布请求
type DeletePublishRequest struct {
	ArticleID string `json:"article_id"`
	Index     int    `json:"index"`
}
