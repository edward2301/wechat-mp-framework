package draft

import (
	"wechat-beego-framework/api/common"
	apierrors "wechat-beego-framework/api/dto"
	"wechat-beego-framework/internal/wechat/draft"
)

// Handler 草稿管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建草稿处理器
func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) GetSwitch() {
	svc := draft.GetDraftService()
	result, err := svc.GetSwitch()
	if h.HandleError(err, "获取草稿开关") {
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateSwitch() {
	var req SwitchRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(apierrors.ErrCodeBadRequest), err.Error())
		return
	}
	svc := draft.GetDraftService()
	result, err := svc.UpdateSwitch(req.Enabled)
	if h.HandleError(err, "更新草稿开关") {
		return
	}
	h.Success(result)
}

func (h *Handler) AddDraft() {
	var req AddDraftRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(apierrors.ErrCodeBadRequest), err.Error())
		return
	}
	articles := make([]map[string]any, len(req.Articles))
	for i, a := range req.Articles {
		articles[i] = map[string]any{
			"title":              a.Title,
			"author":             a.Author,
			"thumb_media_id":     a.ThumbMediaID,
			"digest":             a.Digest,
			"content":            a.Content,
			"content_source_url": a.ContentSourceURL,
			"show_cover_pic":     a.ShowCoverPic,
		}
	}
	svc := draft.GetDraftService()
	result, err := svc.AddDraft(articles)
	if h.HandleError(err, "添加草稿") {
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateDraft() {
	mediaID := h.GetString(":id")
	if mediaID == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "media_id is required")
		return
	}

	var req UpdateDraftRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(int(apierrors.ErrCodeBadRequest), err.Error())
		return
	}
	// 转为 service 需要的格式
	articles := make([]map[string]any, len(req.Articles))
	for i, a := range req.Articles {
		articles[i] = map[string]any{
			"title":              a.Title,
			"author":             a.Author,
			"thumb_media_id":     a.ThumbMediaID,
			"digest":             a.Digest,
			"content":            a.Content,
			"content_source_url": a.ContentSourceURL,
			"show_cover_pic":     a.ShowCoverPic,
		}
	}
	svc := draft.GetDraftService()
	result, err := svc.UpdateDraft(mediaID, req.Index, articles)
	if h.HandleError(err, "更新草稿") {
		return
	}
	h.Success(result)
}

func (h *Handler) BatchGet() {
	offset, _ := h.GetInt("offset", 0)
	count, _ := h.GetInt("count", 20)
	noContent, _ := h.GetBool("no_content", false)
	if count <= 0 {
		count = 20
	}
	if count > 20 {
		count = 20
	}
	svc := draft.GetDraftService()
	result, err := svc.BatchGet(offset, count, noContent)
	if h.HandleError(err, "获取草稿列表") {
		return
	}
	h.Success(result)
}

func (h *Handler) GetCount() {
	svc := draft.GetDraftService()
	result, err := svc.GetCount()
	if h.HandleError(err, "获取草稿总数") {
		return
	}
	h.Success(result)
}

func (h *Handler) DeleteDraft() {
	id := h.GetString(":id")
	if id == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "media_id is required")
		return
	}
	svc := draft.GetDraftService()
	result, err := svc.DeleteDraft(id)
	if h.HandleError(err, "删除草稿") {
		return
	}
	h.Success(result)
}

func (h *Handler) GetDraft() {
	id := h.GetString(":id")
	if id == "" {
		h.Fail(int(apierrors.ErrCodeMissingRequired), "media_id is required")
		return
	}
	svc := draft.GetDraftService()
	result, err := svc.GetDraft(id)
	if h.HandleError(err, "获取草稿") {
		return
	}
	h.Success(result)
}
