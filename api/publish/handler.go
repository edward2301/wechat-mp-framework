package publish

import (
	apierrors "wechat-beego-framework/api/dto"
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/publish"
)

// Handler 发布能力处理器
type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

// Submit 提交发布
func (h *Handler) Submit() {
	if !h.RequireServiceAccount("发布草稿") {
		return
	}

	var req SubmitRequest
	h.MustParseJSON(&req)

	svc := publish.GetPublishService()
	result, err := svc.Submit(req.MediaID)
	if h.HandleError(err, "提交发布") {
		return
	}
	h.Success(result)
}

// Get 获取发布状态
func (h *Handler) Get() {
	id := h.GetString(":id")
	if id == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "publish_id is required")
		return
	}

	svc := publish.GetPublishService()
	result, err := svc.Get(id)
	if h.HandleError(err, "获取发布状态") {
		return
	}
	h.Success(result)
}

// BatchGet 批量获取发布列表
func (h *Handler) BatchGet() {
	if !h.RequireServiceAccount("发布管理") {
		return
	}

	var req BatchGetRequest
	h.MustParseJSON(&req)

	if req.Count <= 0 {
		req.Count = 20
	}
	if req.Count > 50 {
		req.Count = 50
	}

	svc := publish.GetPublishService()
	result, err := svc.BatchGet(req.Offset, req.Count, req.NoContent != 0)
	if h.HandleError(err, "获取发布列表") {
		return
	}
	h.Success(result)
}

// Delete 删除发布
func (h *Handler) Delete() {
	if !h.RequireServiceAccount("删除发布") {
		return
	}

	articleID := h.GetString(":id")
	if articleID == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "article_id is required")
		return
	}

	var req DeletePublishRequest
	if err := h.ParseJSON(&req); err != nil {
		// 请求体为空时使用默认 index=1
		req.ArticleID = articleID
		req.Index = 1
	} else {
		req.ArticleID = articleID
		if req.Index <= 0 {
			req.Index = 1
		}
	}

	svc := publish.GetPublishService()
	result, err := svc.Delete(req.ArticleID, req.Index)
	if h.HandleError(err, "删除发布") {
		return
	}
	h.Success(result)
}

// GetArticle 获取已发布图文信息
func (h *Handler) GetArticle() {
	articleID := h.GetString(":article_id")
	if articleID == "" {
		// 尝试从请求体获取
		var req GetArticleRequest
		h.MustParseJSON(&req)
		articleID = req.ArticleID
	}

	if articleID == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "article_id is required")
		return
	}

	svc := publish.GetPublishService()
	result, err := svc.GetArticle(articleID)
	if h.HandleError(err, "获取已发布文章") {
		return
	}
	h.Success(result)
}
