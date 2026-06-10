package keyword

import (
	"fmt"
	"strconv"
	"strings"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/keyword"
	"wechat-beego-framework/models"
)

// Handler 关键词回复处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建关键词处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetKeywordList 获取关键词列表（支持分页和筛选）
func (h *Handler) GetKeywordList() {
	svc := keyword.GetKeywordService()
	keywords, err := svc.GetKeywordList()
	if err != nil {
		h.Fail(500, "获取关键词列表失败: "+err.Error())
		return
	}

	// 按匹配方式筛选（在分页前过滤）
	matchTypeFilter, _ := h.GetInt("match_type")
	if matchTypeFilter > 0 {
		var filtered []models.KeywordReply
		for _, kw := range keywords {
			if int(kw.MatchType) == matchTypeFilter {
				filtered = append(filtered, kw)
			}
		}
		keywords = filtered
	}

	// 分页参数
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}

	total := len(keywords)
	start := (page - 1) * pageSize
	end := start + pageSize

	var paged []interface{}
	if start < total {
		if end > total {
			end = total
		}
		for _, kw := range keywords[start:end] {
			paged = append(paged, kw)
		}
	} else {
		paged = make([]interface{}, 0)
	}

	h.Success(KeywordListResponse{List: paged, Total: total})
}

// CreateKeyword 创建关键词
func (h *Handler) CreateKeyword() {
	var req CreateKeywordRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	if req.MatchType == 0 {
		req.MatchType = models.MatchTypeExact
	}
	if req.Status == 0 {
		req.Status = 1
	}

	// 统一参数校验（按微信公众平台官方限制）
	if err := req.Validate(); err != nil {
		h.Fail(400, err.Error())
		return
	}

	// 检查精确匹配关键词是否重复
	svc := keyword.GetKeywordService()
	exists, err := svc.CheckKeywordExists(req.Keyword)
	if err != nil {
		h.Fail(500, "检查关键词重复时出错: "+err.Error())
		return
	}
	if exists {
		h.Fail(400, "关键词「"+req.Keyword+"」已存在，请使用其他关键词")
		return
	}

	// 检查关键词总数上限
	count, err := svc.GetKeywordCount()
	if err != nil {
		h.Fail(500, "查询关键词总数时出错: "+err.Error())
		return
	}
	if count >= GetKeywordMaxTotal() {
		h.Fail(400, fmt.Sprintf("关键词总数已达上限 %d 个（共有 %d 个），请删除后再新增", GetKeywordMaxTotal(), count))
		return
	}

	kw := &models.KeywordReply{
		Keyword:     req.Keyword,
		MatchType:   req.MatchType,
		ReplyType:   req.ReplyType,
		Content:     req.Content,
		MediaID:     req.MediaID,
		Title:       req.Title,
		Description: req.Description,
		PicURL:      req.PicURL,
		URL:         req.URL,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
		AppID:       req.AppID,
	}

	id, err := svc.CreateKeyword(kw)
	if err != nil {
		h.Fail(500, "创建关键词失败: "+err.Error())
		return
	}

	h.Success(CreateKeywordResponse{ID: id})
}

// GetKeyword 获取单个关键词
func (h *Handler) GetKeyword() {
	id, _ := h.GetInt(":id")
	svc := keyword.GetKeywordService()
	kw, err := svc.GetKeywordByID(int64(id))
	if err != nil {
		h.Fail(404, "关键词不存在")
		return
	}
	h.Success(kw)
}

// UpdateKeyword 更新关键词
func (h *Handler) UpdateKeyword() {
	id, _ := h.GetInt(":id")

	var req UpdateKeywordRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	// 统一参数校验（按微信公众平台官方限制）
	if err := req.Validate(); err != nil {
		h.Fail(400, err.Error())
		return
	}

	svc := keyword.GetKeywordService()
	kw := &models.KeywordReply{
		Keyword:     req.Keyword,
		MatchType:   req.MatchType,
		ReplyType:   req.ReplyType,
		Content:     req.Content,
		MediaID:     req.MediaID,
		Title:       req.Title,
		Description: req.Description,
		PicURL:      req.PicURL,
		URL:         req.URL,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
	}
	kw.ID = int64(id)

	if err := svc.UpdateKeyword(kw); err != nil {
		h.Fail(500, "更新关键词失败: "+err.Error())
		return
	}

	h.SuccessMsg("关键词已更新")
}

// DeleteKeyword 删除关键词
func (h *Handler) DeleteKeyword() {
	id, _ := h.GetInt(":id")
	svc := keyword.GetKeywordService()
	if err := svc.DeleteKeyword(int64(id)); err != nil {
		if strings.Contains(err.Error(), "keyword not found") {
			h.Fail(404, "关键词不存在")
			return
		}
		h.Fail(500, "删除关键词失败: "+err.Error())
		return
	}
	h.SuccessMsg("关键词已删除")
}

// ToggleKeywordStatus 切换关键词状态
func (h *Handler) ToggleKeywordStatus() {
	id, _ := h.GetInt(":id")
	svc := keyword.GetKeywordService()
	if err := svc.ToggleKeywordStatus(int64(id)); err != nil {
		if strings.Contains(err.Error(), "keyword not found") {
			h.Fail(404, "关键词不存在")
			return
		}
		h.Fail(500, "切换状态失败: "+err.Error())
		return
	}
	h.SuccessMsg("状态已切换")
}

// SearchKeyword 搜索关键词（支持分页和筛选）
func (h *Handler) SearchKeyword() {
	keywordStr := h.GetString("keyword")
	svc := keyword.GetKeywordService()

	// 获取全部关键词
	keywords, err := svc.GetKeywordList()
	if err != nil {
		h.Fail(500, "搜索失败: "+err.Error())
		return
	}

	// 过滤匹配的关键词
	var result []models.KeywordReply
	for _, kw := range keywords {
		if strings.Contains(kw.Keyword, keywordStr) {
			result = append(result, kw)
		}
	}

	// 按匹配方式筛选（在分页前过滤）
	matchTypeFilter, _ := h.GetInt("match_type")
	if matchTypeFilter > 0 {
		var filtered []models.KeywordReply
		for _, kw := range result {
			if int(kw.MatchType) == matchTypeFilter {
				filtered = append(filtered, kw)
			}
		}
		result = filtered
	}

	// 分页参数
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}

	total := len(result)
	start := (page - 1) * pageSize
	end := start + pageSize

	var paged []interface{}
	if start < total {
		if end > total {
			end = total
		}
		for _, kw := range result[start:end] {
			paged = append(paged, kw)
		}
	} else {
		paged = make([]interface{}, 0)
	}

	h.Success(KeywordListResponse{List: paged, Total: total})
}

// BatchCreateKeywords 批量创建关键词
func (h *Handler) BatchCreateKeywords() {
	var req BatchCreateKeywordsRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	// 统一参数校验
	if err := req.Validate(); err != nil {
		h.Fail(400, err.Error())
		return
	}

	svc := keyword.GetKeywordService()
	created := 0
	for _, kw := range req.Keywords {
		// 跳过空关键词（正则校验已过但数据可能为空）
		if strings.TrimSpace(kw.Keyword) == "" {
			continue
		}
		reply := &models.KeywordReply{
			Keyword:   kw.Keyword,
			MatchType: kw.MatchType,
			ReplyType: kw.ReplyType,
			Content:   kw.Content,
			SortOrder: kw.SortOrder,
			Status:    1,
		}
		if reply.MatchType == 0 {
			reply.MatchType = models.MatchTypeExact
		}
		if reply.ReplyType == "" {
			reply.ReplyType = "text"
		}
		if _, err := svc.CreateKeyword(reply); err == nil {
			created++
		}
	}

	h.Success(BatchCreateKeywordsResponse{
		Created: created,
		Message: "成功创建 " + strconv.Itoa(created) + " 个关键词",
	})
}

// TestKeyword 测试关键词
func (h *Handler) TestKeyword() {
	var req TestKeywordRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := keyword.GetKeywordService()
	result := svc.MatchKeyword(req.Keyword)
	if result == nil {
		h.Success(TestKeywordResponse{Matched: false, Message: "未匹配到关键词"})
		return
	}

	h.Success(TestKeywordResponse{Matched: true, Reply: result})
}

// GetKeywordTypes 获取关键词类型
func (h *Handler) GetKeywordTypes() {
	types := []KeywordTypeItem{
		{Value: 1, Label: "精确匹配"},
		{Value: 2, Label: "模糊匹配"},
	}
	h.Success(types)
}

// InitDefaultKeywords 初始化默认关键词
func (h *Handler) InitDefaultKeywords() {
	svc := keyword.GetKeywordService()

	// 默认关键词列表
	defaults := []struct {
		Keyword   string
		ReplyType string
		Content   string
		MatchType int8
	}{
		{"你好", "text", "你好！欢迎关注我们！", models.MatchTypeExact},
		{"帮助", "text", "回复数字获取服务：\n1. 查询订单\n2. 联系客服", models.MatchTypeExact},
		{"谢谢", "text", "不客气，还有其他问题吗？", models.MatchTypeExact},
	}

	created := 0
	for _, d := range defaults {
		kw := &models.KeywordReply{
			Keyword:   d.Keyword,
			ReplyType: d.ReplyType,
			Content:   d.Content,
			MatchType: d.MatchType,
			Status:    1,
		}
		if _, err := svc.CreateKeyword(kw); err == nil {
			created++
		}
	}

	h.Success(InitDefaultKeywordsResponse{
		Created: created,
		Message: "成功初始化 " + strconv.Itoa(created) + " 个默认关键词",
	})
}

// KeywordHandler 向后兼容别名
type KeywordHandler = Handler
