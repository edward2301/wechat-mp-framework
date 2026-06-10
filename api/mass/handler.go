// Package mass 群发消息API处理器
package mass

import (
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/mass"
	"wechat-beego-framework/models"
)

// Handler 群发消息处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建群发处理器
func NewHandler() *Handler {
	return &Handler{}
}

// CreateMassSend 创建群发
// @Summary 创建群发消息
// @Description 创建并发送群发消息
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param body body CreateMassSendRequest true "群发请求"
// @Success 200 {object} MassSendRecordResponse
// @Router /wechat/mass [post]
func (h *Handler) CreateMassSend() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	var req CreateMassSendRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	// 设置默认值
	if req.TagID == 0 {
		req.SendToAll = true
	}

	svc := mass.GetMassSendService()
	massReq := &mass.MassSendRequest{
		MsgType:      req.MsgType,
		Content:      req.Content,
		MediaID:      req.MediaID,
		Title:        req.Title,
		Description:  req.Description,
		ThumbMediaID: req.ThumbMediaID,
		TagID:        req.TagID,
		SendToAll:    req.SendToAll,
	}

	record, err := svc.CreateMassSend(massReq)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(convertToResponse(record))
}

// PreviewMassSend 预览群发
// @Summary 预览群发消息
// @Description 预览群发消息，发送到指定用户
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param body body PreviewMassSendRequest true "预览请求"
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass/preview [post]
func (h *Handler) PreviewMassSend() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	var req PreviewMassSendRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	svc := mass.GetMassSendService()
	previewReq := &mass.PreviewRequest{
		MsgType:      req.MsgType,
		Content:      req.Content,
		MediaID:      req.MediaID,
		OpenID:       req.OpenID,
		Title:        req.Title,
		Description:  req.Description,
		ThumbMediaID: req.ThumbMediaID,
	}

	if err := svc.PreviewMassSend(previewReq); err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.SuccessMsg("预览发送成功")
}

// DeleteMassSend 删除群发
// @Summary 删除群发消息
// @Description 删除已发送的群发消息（只能删除已发送的消息）
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param body body DeleteMassSendRequest true "删除请求"
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass [delete]
func (h *Handler) DeleteMassSend() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	var req DeleteMassSendRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	svc := mass.GetMassSendService()
	if err := svc.DeleteMassSend(req.MsgID); err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.SuccessMsg("删除成功")
}

// GetMassSendList 获取群发列表
// @Summary 获取群发列表
// @Description 分页获取群发记录列表
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} MassSendListResponse
// @Router /wechat/mass [get]
func (h *Handler) GetMassSendList() {
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)

	if pageSize > 100 {
		pageSize = 100
	}

	svc := mass.GetMassSendService()
	records, total, err := svc.GetMassSendList(page, pageSize)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	responseRecords := make([]MassSendRecordResponse, len(records))
	for i, record := range records {
		responseRecords[i] = convertToResponse(&record)
	}

	h.Success(MassSendListResponse{
		Records:  responseRecords,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// GetMassSendByID 获取群发详情
// @Summary 获取群发详情
// @Description 根据ID获取群发记录详情
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param id path int true "群发记录ID"
// @Success 200 {object} MassSendRecordResponse
// @Router /wechat/mass/{id} [get]
func (h *Handler) GetMassSendByID() {
	idStr := h.Ctx.Input.Param(":id")
	var id int64
	if idStr != "" {
		var err error
		id, err = h.GetInt64("id", 0)
		if err != nil || id == 0 {
			h.Fail(400, "无效的ID参数")
			return
		}
	} else {
		id, _ = h.GetInt64("id", 0)
		if id == 0 {
			h.Fail(400, "ID参数不能为空")
			return
		}
	}

	svc := mass.GetMassSendService()
	record, err := svc.GetMassSendByID(id)
	if err != nil {
		h.Fail(404, err.Error())
		return
	}

	h.Success(convertToResponse(record))
}

// SetMassSendSpeed 设置群发速度
// @Summary 设置群发速度
// @Description 设置群发消息的发送速度
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Param body body SetSpeedRequest true "速度设置"
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass/speed [post]
func (h *Handler) SetMassSendSpeed() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	var req SetSpeedRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	svc := mass.GetMassSendService()
	if err := svc.SetMassSendSpeed(req.Speed); err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.SuccessMsg("速度设置成功")
}

// GetMassSendSpeed 获取群发速度
// @Summary 获取群发速度
// @Description 获取当前群发消息的发送速度
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Success 200 {object} SpeedResponse
// @Router /wechat/mass/speed [get]
func (h *Handler) GetMassSendSpeed() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	svc := mass.GetMassSendService()
	speed, err := svc.GetMassSendSpeed()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(SpeedResponse{
		Speed:     speed,
		SpeedText: getSpeedText(speed),
	})
}

// GetMassSendStatistics 获取群发统计
// @Summary 获取群发统计
// @Description 获取群发消息的统计信息
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Success 200 {object} MassSendStatisticsResponse
// @Router /wechat/mass/statistics [get]
func (h *Handler) GetMassSendStatistics() {
	if !h.RequireServiceAccount("群发消息") {
		return
	}

	svc := mass.GetMassSendService()
	stats, err := svc.GetMassSendStatistics()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	h.Success(MassSendStatisticsResponse{
		TotalCount:     stats["total_count"].(int64),
		SentCount:      stats["sent_count"].(int64),
		FailedCount:    stats["failed_count"].(int64),
		PendingCount:   stats["pending_count"].(int64),
		TotalSendCount: stats["total_send_count"].(int64),
	})
}

// GetMassSendTypes 获取支持的消息类型
// @Summary 获取消息类型列表
// @Description 获取支持群发的消息类型
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass/types [get]
func (h *Handler) GetMassSendTypes() {
	types := []map[string]string{
		{"value": "text", "label": "文本消息"},
		{"value": "image", "label": "图片消息"},
		{"value": "voice", "label": "语音消息"},
		{"value": "video", "label": "视频消息"},
		{"value": "news", "label": "图文消息"},
	}
	h.Success(types)
}

// GetMassSendStatuses 获取状态列表
// @Summary 获取状态列表
// @Description 获取群发消息的状态说明
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass/statuses [get]
func (h *Handler) GetMassSendStatuses() {
	statuses := []map[string]interface{}{
		{"value": 0, "label": "待发送"},
		{"value": 1, "label": "发送中"},
		{"value": 2, "label": "已发送"},
		{"value": 3, "label": "发送失败"},
		{"value": 4, "label": "已撤回"},
	}
	h.Success(statuses)
}

// GetSpeedOptions 获取速度选项
// @Summary 获取速度选项
// @Description 获取群发速度的可选值
// @Tags 群发消息管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /wechat/mass/speed/options [get]
func (h *Handler) GetSpeedOptions() {
	options := []map[string]interface{}{
		{"value": 0, "label": "即时发送（速度无限制）"},
		{"value": 1, "label": "高速（10000/分钟）"},
		{"value": 2, "label": "正常（1000/分钟）"},
		{"value": 3, "label": "慢速（500/分钟）"},
	}
	h.Success(options)
}

// ============================================================
// 辅助函数
// ============================================================

// convertToResponse 转换为响应结构
func convertToResponse(record *models.MassSendRecord) MassSendRecordResponse {
	return MassSendRecordResponse{
		ID:            record.ID,
		MsgType:       record.MsgType,
		Content:       record.Content,
		MediaID:       record.MediaID,
		Title:         record.Title,
		Description:   record.Description,
		ThumbMediaID:  record.ThumbMediaID,
		FilterTagID:   record.FilterTagID,
		FilterTagName: record.FilterTagName,
		SendToAll:     record.SendToAll,
		SendCount:     record.SendCount,
		FilterCount:   record.FilterCount,
		ErrorCount:    record.ErrorCount,
		TotalCount:    record.TotalCount,
		MsgID:         record.MsgID,
		MsgDataID:     record.MsgDataID,
		Status:        record.Status,
		StatusText:    getStatusText(record.Status),
		ErrorMsg:      record.ErrorMsg,
		ScheduledAt:   formatTime(record.ScheduledAt),
		SentAt:        formatTime(record.SentAt),
		CreatedAt:     formatTime(record.CreatedAt),
		UpdatedAt:     formatTime(record.UpdatedAt),
	}
}

// getStatusText 获取状态文本
func getStatusText(status int8) string {
	switch status {
	case models.MassSendStatusPending:
		return "待发送"
	case models.MassSendStatusSending:
		return "发送中"
	case models.MassSendStatusSent:
		return "已发送"
	case models.MassSendStatusFailed:
		return "发送失败"
	case models.MassSendStatusCanceled:
		return "已撤回"
	default:
		return "未知"
	}
}

// getSpeedText 获取速度文本
func getSpeedText(speed int) string {
	switch speed {
	case models.MassSendSpeedInstant:
		return "即时发送"
	case models.MassSendSpeedFast:
		return "高速"
	case models.MassSendSpeedNormal:
		return "正常"
	case models.MassSendSpeedSlow:
		return "慢速"
	default:
		return "未知"
	}
}

// formatTime 格式化时间
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
