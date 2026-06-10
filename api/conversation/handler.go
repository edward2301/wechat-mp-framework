// handler.go - 对话控制器
package conversation

import (
	"strconv"
	"strings"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/conversation"
	"wechat-beego-framework/models"
)

// Handler 对话控制器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建对话管理处理器
func NewHandler() *Handler {
	return &Handler{}
}

// CreateSession 创建会话
func (h *Handler) CreateSession() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req SessionRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	if req.SessionType == 0 {
		req.SessionType = models.SessionTypeCustomer
	}

	svc := conversation.GetConversationService()
	session, err := svc.CreateSession(req.OpenID, "", req.SessionType)
	if err != nil {
		h.Fail(500, "failed to create session: "+err.Error())
		return
	}

	if req.Topic != "" {
		session.Topic = req.Topic
		svc.UpdateSession(session)
	}

	if req.Source != "" {
		session.Source = req.Source
		svc.UpdateSession(session)
	}

	if req.Priority > 0 {
		session.Priority = req.Priority
		svc.UpdateSession(session)
	}

	h.Success(session)
}

// GetSession 获取会话详情
func (h *Handler) GetSession() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetConversationService()
	session, err := svc.GetSessionByID(sessionID)
	if err != nil {
		h.Fail(404, "session not found")
		return
	}

	h.Success(session)
}

// GetSessionByOpenID 根据OpenID获取会话
func (h *Handler) GetSessionByOpenID() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	openid := h.GetString(":openid")
	if openid == "" {
		h.Fail(400, "openid is required")
		return
	}

	svc := conversation.GetConversationService()
	session, err := svc.GetSessionByOpenID(openid)
	if err != nil {
		h.Fail(500, "failed to get session: "+err.Error())
		return
	}

	if session == nil {
		h.Success(nil)
		return
	}

	h.Success(session)
}

// GetActiveSessions 获取活跃会话列表
func (h *Handler) GetActiveSessions() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	openid := h.GetString("openid")
	statusStr := h.GetString("status")

	svc := conversation.GetConversationService()
	var sessions []models.ConversationSession
	var total int64
	var err error

	if openid != "" {
		// 按 OpenID 搜索
		var session *models.ConversationSession
		session, err = svc.GetSessionByOpenID(openid)
		if err != nil {
			h.Fail(500, "failed to get session: "+err.Error())
			return
		}
		if session != nil {
			sessions = []models.ConversationSession{*session}
			total = 1
		} else {
			// 从 PostgreSQL 查找已关闭的
			sessions, total, err = svc.GetSessionsByOpenIDAll(openid, page, pageSize)
			if err != nil {
				h.Fail(500, "failed to search sessions: "+err.Error())
				return
			}
		}
	} else if statusStr != "" {
		sessions, total, err = svc.GetSessionsByStatus(statusStr, page, pageSize)
		if err != nil {
			h.Fail(500, "failed to get sessions: "+err.Error())
			return
		}
	} else {
		sessions, total, err = svc.GetActiveSessions(page, pageSize)
		if err != nil {
			h.Fail(500, "failed to get sessions: "+err.Error())
			return
		}
	}

	h.SuccessPage(sessions, total, page, pageSize)
}

// UpdateSession 更新会话
func (h *Handler) UpdateSession() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	var req UpdateSessionRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := conversation.GetConversationService()
	session, err := svc.GetSessionByID(sessionID)
	if err != nil {
		h.Fail(404, "session not found")
		return
	}

	if req.Topic != "" {
		session.Topic = req.Topic
	}
	if req.Tags != "" {
		session.Tags = req.Tags
	}
	if req.Remark != "" {
		session.Remark = req.Remark
	}
	if req.Priority > 0 {
		session.Priority = req.Priority
	}

	if err := svc.UpdateSession(session); err != nil {
		h.Fail(500, "failed to update session: "+err.Error())
		return
	}

	h.Success(session)
}

// CloseSession 关闭会话
func (h *Handler) CloseSession() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetConversationService()
	if err := svc.CloseSession(sessionID); err != nil {
		if strings.HasSuffix(err.Error(), "not found") {
			h.Fail(404, "session not found")
			return
		}
		h.Fail(500, "failed to close session: "+err.Error())
		return
	}

	h.SuccessMsg("session closed successfully")
}

// AssignStaff 分配客服
func (h *Handler) AssignStaff() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	var req AssignStaffRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request: "+err.Error())
		return
	}

	svc := conversation.GetConversationService()
	if err := svc.AssignStaff(sessionID, req.StaffID); err != nil {
		h.Fail(500, "failed to assign staff: "+err.Error())
		return
	}

	h.SuccessMsg("staff assigned successfully")
}

// GetSessionStats 获取会话统计
func (h *Handler) GetSessionStats() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	svc := conversation.GetConversationService()
	stats, err := svc.GetSessionStats()
	if err != nil {
		h.Fail(500, "failed to get stats: "+err.Error())
		return
	}

	h.Success(stats)
}

// GetSessionSummary 获取会话摘要
func (h *Handler) GetSessionSummary() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetConversationService()
	summary, err := svc.GetSessionSummary(sessionID)
	if err != nil {
		if strings.HasSuffix(err.Error(), "not found") {
			h.Fail(404, "session not found")
			return
		}
		h.Fail(500, "failed to get summary: "+err.Error())
		return
	}

	h.Success(summary)
}

// SendMessage 发送消息
func (h *Handler) SendMessage() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req MessageRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if req.MsgType == "" {
		req.MsgType = "text"
	}

	svc := conversation.GetMessageService()

	var msg *models.ConversationMessage
	switch req.MsgType {
	case "text":
		msg = conversation.BuildTextMessage(req.SessionID, "", req.Content, models.SenderTypeStaff, "")
	case "image":
		msg = conversation.BuildImageMessage(req.SessionID, "", req.MediaID, req.PicURL, models.SenderTypeStaff, "")
	case "news":
		news := conversation.NewsItem{
			Title:       req.Title,
			Description: req.Content,
			PicURL:      req.PicURL,
			URL:         req.URL,
		}
		msg = conversation.BuildNewsMessage(req.SessionID, "", news, models.SenderTypeStaff, "")
	default:
		msg = &models.ConversationMessage{
			SessionID: req.SessionID,
			MsgType:   req.MsgType,
			Content:   req.Content,
		}
	}

	result, err := svc.SendMessage(msg)
	if err != nil {
		h.Fail(500, "failed to send message: "+err.Error())
		return
	}

	h.Success(result)
}

// GetMessages 获取会话消息
func (h *Handler) GetMessages() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)

	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetMessageService()
	messages, total, err := svc.GetMessagesBySession(sessionID, page, pageSize)
	if err != nil {
		h.Fail(500, "failed to get messages: "+err.Error())
		return
	}

	h.SuccessPage(messages, total, page, pageSize)
}

// GetUnreadMessages 获取未读消息
func (h *Handler) GetUnreadMessages() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetMessageService()
	messages, err := svc.GetUnreadMessages(sessionID)
	if err != nil {
		h.Fail(500, "failed to get unread messages: "+err.Error())
		return
	}

	h.Success(messages)
}

// MarkRead 标记消息已读
func (h *Handler) MarkRead() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	msgIDStr := h.GetString(":msg_id")
	msgID, _ := strconv.ParseInt(msgIDStr, 10, 64)

	if msgID == 0 {
		h.Fail(400, "message id is required")
		return
	}

	svc := conversation.GetMessageService()
	if err := svc.MarkAsRead(msgID); err != nil {
		errMsg := err.Error()
		if strings.HasSuffix(errMsg, "not found") || strings.Contains(errMsg, "no row found") {
			h.Fail(404, "message not found")
			return
		}
		h.Fail(500, "failed to mark as read: "+errMsg)
		return
	}

	h.SuccessMsg("message marked as read")
}

// MarkSessionRead 标记会话消息已读
func (h *Handler) MarkSessionRead() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	senderType, _ := h.GetInt("sender_type", 1)

	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetMessageService()
	if err := svc.MarkSessionRead(sessionID, int8(senderType)); err != nil {
		h.Fail(500, "failed to mark as read: "+err.Error())
		return
	}

	h.SuccessMsg("session messages marked as read")
}

// SearchMessages 搜索消息
func (h *Handler) SearchMessages() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	keyword := h.GetString("keyword")
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)

	if sessionID == "" || keyword == "" {
		h.Fail(400, "session id and keyword are required")
		return
	}

	svc := conversation.GetMessageService()
	messages, total, err := svc.SearchMessages(sessionID, keyword, page, pageSize)
	if err != nil {
		h.Fail(500, "failed to search messages: "+err.Error())
		return
	}

	h.SuccessPage(messages, total, page, pageSize)
}

// ExportMessages 导出消息
func (h *Handler) ExportMessages() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	sessionID := h.GetString(":id")
	if sessionID == "" {
		h.Fail(400, "session id is required")
		return
	}

	svc := conversation.GetMessageService()
	messages, err := svc.ExportSessionMessages(sessionID)
	if err != nil {
		h.Fail(500, "failed to export messages: "+err.Error())
		return
	}

	h.Success(messages)
}

// RecordException 记录异常
func (h *Handler) RecordException() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req ExceptionRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if req.Level == 0 {
		req.Level = models.ExceptionLevelMedium
	}
	if req.ExceptionType == 0 {
		req.ExceptionType = models.ExceptionSystemError
	}

	ex := &models.ConversationException{
		SessionID:     req.SessionID,
		OpenID:        req.OpenID,
		ExceptionType: req.ExceptionType,
		Level:         req.Level,
		Content:       req.Content,
		ErrorCode:     req.ErrorCode,
		ErrorMsg:      req.ErrorMsg,
		StackTrace:    req.StackTrace,
		Context:       req.Context,
		Status:        models.ExceptionPending,
	}

	svc := conversation.GetExceptionService()
	if err := svc.RecordException(ex); err != nil {
		h.Fail(500, "failed to record exception: "+err.Error())
		return
	}

	h.Success(ex)
}

// GetExceptions 获取异常列表
func (h *Handler) GetExceptions() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	status, _ := h.GetInt("status", -1)
	level, _ := h.GetInt("level", -1)
	exceptionType, _ := h.GetInt("exception_type", -1)

	svc := conversation.GetExceptionService()
	exceptions, total, err := svc.GetExceptionsFiltered(page, pageSize, int8(status), int8(level), int8(exceptionType))
	if err != nil {
		h.Fail(500, "failed to get exceptions: "+err.Error())
		return
	}

	h.SuccessPage(exceptions, total, page, pageSize)
}

// GetException 获取异常详情
func (h *Handler) GetException() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "exception id is required")
		return
	}

	svc := conversation.GetExceptionService()
	ex, err := svc.GetExceptionByID(id)
	if err != nil {
		h.Fail(404, "exception not found")
		return
	}

	h.Success(ex)
}

// HandleException 处理异常
func (h *Handler) HandleException() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "exception id is required")
		return
	}

	var req HandleExceptionRequest

	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := conversation.GetExceptionService()
	if err := svc.HandleException(id, req.HandlerID, req.Note, req.Status); err != nil {
		h.Fail(500, "failed to handle exception: "+err.Error())
		return
	}

	h.SuccessMsg("exception handled successfully")
}

// GetExceptionStats 获取异常统计
func (h *Handler) GetExceptionStats() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	svc := conversation.GetExceptionService()
	stats, err := svc.GetExceptionStats()
	if err != nil {
		h.Fail(500, "failed to get stats: "+err.Error())
		return
	}

	h.Success(stats)
}

// RecordSendError 记录发送失败异常
func (h *Handler) RecordSendError() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req RecordSendErrorRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	conversation.RecordSendException(req.SessionID, req.OpenID, req.Content, req.ErrorCode, req.ErrorMsg)
	h.SuccessMsg("exception recorded")
}

// RecordTimeout 记录超时异常
func (h *Handler) RecordTimeout() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req RecordTimeoutRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	conversation.RecordTimeoutException(req.SessionID, req.OpenID, req.Content)
	h.SuccessMsg("timeout exception recorded")
}

// RecordSystemError 记录系统异常
func (h *Handler) RecordSystemError() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req RecordSystemErrorRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	conversation.RecordSystemException(req.SessionID, req.OpenID, req.Content, req.StackTrace)
	h.SuccessMsg("system exception recorded")
}

// RecordComplaint 记录投诉
func (h *Handler) RecordComplaint() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	var req RecordComplaintRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	conversation.RecordComplaintException(req.SessionID, req.OpenID, req.Content)
	h.SuccessMsg("complaint recorded")
}

// GetConversationOverview 获取对话总览
func (h *Handler) GetConversationOverview() {
	if !h.RequireServiceAccount("客服会话管理") {
		return
	}

	convSvc := conversation.GetConversationService()
	exSvc := conversation.GetExceptionService()

	convStats, _ := convSvc.GetSessionStats()
	exStats, _ := exSvc.GetExceptionStats()

	h.Success(ConversationOverviewResponse{
		Timestamp:      time.Now().Format("2006-01-02 15:04:05"),
		SessionStats:   convStats,
		ExceptionStats: exStats,
	})
}
