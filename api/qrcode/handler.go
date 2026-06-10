package qrcode

import (
	"strconv"
	"strings"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/qrcode"
	"wechat-beego-framework/pkg/log"
)

// Handler 二维码管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建二维码处理器
func NewHandler() *Handler {
	return &Handler{}
}

// CreateTempQRCode 创建临时二维码
// POST /wechat/qrcode/temp
func (h *Handler) CreateTempQRCode() {
	var req CreateTempQRCodeRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "Invalid request body: "+err.Error())
		return
	}

	if req.SceneID <= 0 {
		h.Fail(400, "scene_id is required and must be positive")
		return
	}

	if req.ExpireSeconds < 0 {
		h.Fail(400, "expire_seconds must be non-negative")
		return
	}
	if req.ExpireSeconds > 2592000 {
		h.Fail(400, "expire_seconds must not exceed 2592000 (30 days)")
		return
	}
	if req.ExpireSeconds == 0 {
		req.ExpireSeconds = 2592000 // 默认30天
	}

	service := qrcode.GetQRCodeService()
	result, err := service.CreateTemporaryQRCode(req.SceneID, req.ExpireSeconds, req.Remark)
	if err != nil {
		if h.HandleError(err, "创建临时二维码") {
			return
		}
		return
	}

	imageURL := service.GetQRCodeImageURL(result.Ticket)

	h.Success(CreateTempQRCodeResponse{
		ID:            result.QRCode.ID,
		SceneID:       result.QRCode.SceneID,
		Ticket:        result.Ticket,
		URL:           result.URL,
		ImageURL:      imageURL,
		ExpireSeconds: result.ExpireSeconds,
		ExpiresAt:     result.ExpiresAt,
		CreatedAt:     result.QRCode.CreatedAt,
	})
}

// CreatePermQRCode 创建永久二维码(数字场景)
// POST /wechat/qrcode/perm
func (h *Handler) CreatePermQRCode() {
	var req CreatePermQRCodeRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "Invalid request body: "+err.Error())
		return
	}

	if req.SceneID <= 0 || req.SceneID > 100000 {
		h.Fail(400, "scene_id must be between 1 and 100000")
		return
	}

	service := qrcode.GetQRCodeService()
	result, err := service.CreatePermanentQRCode(req.SceneID, req.Remark)
	if err != nil {
		if h.HandleError(err, "创建永久二维码") {
			return
		}
		return
	}

	imageURL := service.GetQRCodeImageURL(result.Ticket)

	h.Success(CreatePermQRCodeResponse{
		ID:         result.QRCode.ID,
		SceneID:    result.QRCode.SceneID,
		Ticket:     result.Ticket,
		URL:        result.URL,
		ImageURL:   imageURL,
		ActionName: result.QRCode.ActionName,
		CreatedAt:  result.QRCode.CreatedAt,
	})
}

// CreatePermStrQRCode 创建永久二维码(字符串场景)
// POST /wechat/qrcode/perm/str
func (h *Handler) CreatePermStrQRCode() {
	var req CreatePermStrQRCodeRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "Invalid request body: "+err.Error())
		return
	}

	if req.SceneStr == "" {
		h.Fail(400, "scene_str is required")
		return
	}

	if len(req.SceneStr) > 64 {
		h.Fail(400, "scene_str must be at most 64 characters")
		return
	}

	service := qrcode.GetQRCodeService()
	result, err := service.CreatePermanentStrQRCode(req.SceneStr, req.Remark)
	if err != nil {
		if h.HandleError(err, "创建永久字符串二维码") {
			return
		}
		return
	}

	imageURL := service.GetQRCodeImageURL(result.Ticket)

	h.Success(CreatePermStrQRCodeResponse{
		ID:         result.QRCode.ID,
		SceneStr:   result.QRCode.SceneStr,
		Ticket:     result.Ticket,
		URL:        result.URL,
		ImageURL:   imageURL,
		ActionName: result.QRCode.ActionName,
		CreatedAt:  result.QRCode.CreatedAt,
	})
}

// GetQRCodeList 获取二维码列表
// GET /wechat/qrcode?type=1|2&page=1&page_size=20
// type: 1-临时二维码, 2-永久二维码（推荐指定类型以获得准确分页）
func (h *Handler) GetQRCodeList() {
	page, _ := strconv.Atoi(h.GetString("page", "1"))
	pageSize, _ := strconv.Atoi(h.GetString("page_size", "20"))
	qrType, _ := strconv.Atoi(h.GetString("type", "0"))

	service := qrcode.GetQRCodeService()
	qrcodes, total, err := service.ListQRCodes(page, pageSize, qrType)
	if err != nil {
		if h.HandleError(err, "获取二维码列表") {
			return
		}
		return
	}

	var result []QRCodeListItem
	for _, q := range qrcodes {
		item := QRCodeListItem{
			ID:         q.ID,
			SceneID:    q.SceneID,
			SceneStr:   q.SceneStr,
			ActionName: q.ActionName,
			QRType:     q.QRType,
			Ticket:     q.Ticket,
			URL:        q.URL,
			ImageURL:   service.GetQRCodeImageURL(q.Ticket),
			IsUsed:     q.IsUsed(),
			UsedCount:  q.UsedCount,
			Remark:     q.Remark,
			CreatedAt:  q.CreatedAt,
			UpdatedAt:  q.UpdatedAt,
		}
		if q.QRType == qrcode.QRCodeTypeTemp {
			item.ExpireSeconds = q.ExpireSeconds
			item.ExpiresAt = q.ExpiresAt
		}
		result = append(result, item)
	}

	h.Success(QRCodeListResponse{
		List:     result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// GetQRCode 获取单个二维码
// GET /wechat/qrcode/:id
func (h *Handler) GetQRCode() {
	idStr := h.GetString(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.Fail(400, "Invalid id")
		return
	}

	service := qrcode.GetQRCodeService()
	qrCode, err := service.GetQRCodeByID(id)
	if err != nil {
		if strings.HasSuffix(err.Error(), "not found") {
			h.Fail(404, "二维码不存在")
			return
		}
		if h.HandleError(err, "获取二维码") {
			return
		}
		return
	}

	imageURL := service.GetQRCodeImageURL(qrCode.Ticket)

	resp := QRCodeDetailResponse{
		ID:         qrCode.ID,
		SceneID:    qrCode.SceneID,
		SceneStr:   qrCode.SceneStr,
		ActionName: qrCode.ActionName,
		QRType:     qrCode.QRType,
		Ticket:     qrCode.Ticket,
		URL:        qrCode.URL,
		ImageURL:   imageURL,
		IsUsed:     qrCode.IsUsed(),
		UsedCount:  qrCode.UsedCount,
		Remark:     qrCode.Remark,
		CreatedAt:  qrCode.CreatedAt,
		UpdatedAt:  qrCode.UpdatedAt,
	}
	if qrCode.QRType == qrcode.QRCodeTypeTemp {
		resp.ExpireSeconds = qrCode.ExpireSeconds
		resp.ExpiresAt = qrCode.ExpiresAt
	}

	h.Success(resp)
}

// GetQRCodeByTicket 通过ticket获取二维码
// GET /wechat/qrcode/ticket/:ticket
// 注：ticket 含 Base64 特殊字符（/+=），Beego 框架会正确 URL 解码路径参数
func (h *Handler) GetQRCodeByTicket() {
	ticket := h.GetString(":ticket")
	if ticket == "" {
		h.Fail(400, "ticket is required")
		return
	}

	service := qrcode.GetQRCodeService()
	qrCode, err := service.GetQRCodeByTicket(ticket)
	if err != nil {
		if strings.HasSuffix(err.Error(), "not found") {
			h.Fail(404, "二维码不存在")
			return
		}
		if h.HandleError(err, "通过ticket获取二维码") {
			return
		}
		return
	}

	imageURL := service.GetQRCodeImageURL(qrCode.Ticket)

	resp := QRCodeDetailResponse{
		ID:         qrCode.ID,
		SceneID:    qrCode.SceneID,
		SceneStr:   qrCode.SceneStr,
		ActionName: qrCode.ActionName,
		QRType:     qrCode.QRType,
		Ticket:     qrCode.Ticket,
		URL:        qrCode.URL,
		ImageURL:   imageURL,
		IsUsed:     qrCode.IsUsed(),
		UsedCount:  qrCode.UsedCount,
		Remark:     qrCode.Remark,
		CreatedAt:  qrCode.CreatedAt,
		UpdatedAt:  qrCode.UpdatedAt,
	}
	if qrCode.QRType == qrcode.QRCodeTypeTemp {
		resp.ExpireSeconds = qrCode.ExpireSeconds
		resp.ExpiresAt = qrCode.ExpiresAt
	}

	h.Success(resp)
}

// MarkQRCodeUsed 标记二维码已使用
// POST /wechat/qrcode/:id/use
func (h *Handler) MarkQRCodeUsed() {
	idStr := h.GetString(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.Fail(400, "Invalid id")
		return
	}

	service := qrcode.GetQRCodeService()
	if err := service.MarkAsUsed(id); err != nil {
		errMsg := err.Error()
		if strings.HasSuffix(errMsg, "not found") || strings.HasSuffix(errMsg, "Not found") {
			h.Fail(404, "二维码不存在")
			return
		}
		if h.HandleError(err, "标记二维码已使用") {
			return
		}
		return
	}

	h.SuccessMsg("QRCode marked as used")
}

// DeleteQRCode 删除二维码
// DELETE /wechat/qrcode/:id
func (h *Handler) DeleteQRCode() {
	idStr := h.GetString(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.Fail(400, "Invalid id")
		return
	}

	service := qrcode.GetQRCodeService()
	if err := service.DeleteQRCode(id); err != nil {
		if h.HandleError(err, "删除二维码") {
			return
		}
		return
	}

	h.SuccessMsg("QRCode deleted successfully")
}

// GetQRCodeStats 获取二维码统计
// GET /wechat/qrcode/stats
func (h *Handler) GetQRCodeStats() {
	service := qrcode.GetQRCodeService()
	stats, err := service.GetQRCodeStats()
	if err != nil {
		if h.HandleError(err, "获取二维码统计") {
			return
		}
		return
	}

	h.Success(stats)
}

// GetQRCodeScanLogs 获取指定二维码的扫码日志
// GET /wechat/qrcode/:id/scan-logs?page=1&page_size=20
func (h *Handler) GetQRCodeScanLogs() {
	idStr := h.GetString(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.Fail(400, "Invalid id")
		return
	}

	page, _ := strconv.Atoi(h.GetString("page", "1"))
	pageSize, _ := strconv.Atoi(h.GetString("page_size", "20"))

	service := qrcode.GetQRCodeService()
	logs, total, err := service.GetScanLogs(id, page, pageSize)
	if err != nil {
		if h.HandleError(err, "获取扫码日志") {
			return
		}
		return
	}

	h.Success(ScanLogListResponse{
		List:     logs,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// CleanupExpiredQRCodes 清理过期二维码（手动触发）
// DELETE /wechat/qrcode/cleanup
func (h *Handler) CleanupExpiredQRCodes() {
	service := qrcode.GetQRCodeService()

	var deleted, cleaned int64
	var errMessages []string

	qrDeleted, err := service.CleanupExpiredQRCodes()
	if err != nil {
		errMessages = append(errMessages, "清理二维码失败: "+err.Error())
		log.ErrorEntry("CleanupExpiredQRCodes").WithError(err).Log()
	} else {
		deleted = qrDeleted
	}

	logCleaned, err := service.CleanupExpiredScanLogs(90)
	if err != nil {
		errMessages = append(errMessages, "清理扫码日志失败: "+err.Error())
		log.ErrorEntry("CleanupExpiredScanLogs").WithError(err).Log()
	} else {
		cleaned = logCleaned
	}

	total := deleted + cleaned
	if len(errMessages) > 0 {
		h.Fail(500, "部分清理操作失败: "+errMessages[0]+"; 已清理 "+strconv.FormatInt(total, 10)+" 条记录")
		return
	}

	h.Success(CleanupQRCodesResponse{DeletedCount: total})
}

// QRCodeHandler 向后兼容别名
type QRCodeHandler = Handler
