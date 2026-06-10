// Package conversation 微信对话会话服务
package conversation

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// ConversationService 对话服务
type ConversationService struct{}

// MessageService 消息服务
type MessageService struct{}

// ExceptionService 异常服务
type ExceptionService struct{}

var (
	convService                                        *ConversationService
	msgService                                         *MessageService
	exceptService                                      *ExceptionService
	convServiceOnce, msgServiceOnce, exceptServiceOnce sync.Once
)

// GetConversationService 获取对话服务实例
func GetConversationService() *ConversationService {
	convServiceOnce.Do(func() {
		convService = &ConversationService{}
	})
	return convService
}

// GetMessageService 获取消息服务实例
func GetMessageService() *MessageService {
	msgServiceOnce.Do(func() {
		msgService = &MessageService{}
	})
	return msgService
}

// GetExceptionService 获取异常服务实例
func GetExceptionService() *ExceptionService {
	exceptServiceOnce.Do(func() {
		exceptService = &ExceptionService{}
	})
	return exceptService
}

// ============================================================
// 会话管理
// ============================================================

// CreateSession 创建新会话（保存到 Redis）
func (s *ConversationService) CreateSession(openid, appid string, sessionType int8) (*models.ConversationSession, error) {
	sessionID := generateSessionID(openid)
	session := &models.ConversationSession{
		SessionID:   sessionID,
		OpenID:      openid,
		AppID:       appid,
		SessionType: sessionType,
		Status:      models.SessionStatusActive,
		OpenedAt:    time.Now(),
	}

	// 保存到 Redis
	cache.SaveSession(sessionID, session)
	cache.AddActiveSession(sessionID)
	cache.SetUserActiveSession(openid, sessionID)

	log.Info("Created conversation session: %s for openid: %s", sessionID, openid)
	return session, nil
}

// GetSessionByID 根据ID获取会话（优先 Redis，降级 PostgreSQL）
func (s *ConversationService) GetSessionByID(sessionID string) (*models.ConversationSession, error) {
	// 先尝试从 Redis 获取
	var session models.ConversationSession
	err := cache.GetSession(sessionID, &session)
	if err == nil {
		return &session, nil
	}

	// 降级到 PostgreSQL
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("session not found")
	}

	sessionModel := &models.ConversationSession{SessionID: sessionID}
	if err := o.Read(sessionModel, "SessionID"); err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return sessionModel, nil
}

// GetSessionByOpenID 根据OpenID获取活跃会话（从 Redis）
func (s *ConversationService) GetSessionByOpenID(openid string) (*models.ConversationSession, error) {
	// 优先从 Redis 获取用户活跃会话
	activeSessionID, err := cache.GetUserActiveSession(openid)
	if err == nil && activeSessionID != "" {
		var session models.ConversationSession
		if err := cache.GetSession(activeSessionID, &session); err == nil {
			return &session, nil
		}
	}

	// 降级到 PostgreSQL
	o := database.GetORM()
	if o == nil {
		return nil, nil
	}

	var session models.ConversationSession
	qs := o.QueryTable(&models.ConversationSession{}).
		Filter("OpenID", openid).
		Filter("Status", models.SessionStatusActive).
		OrderBy("-OpenedAt")

	if err := qs.One(&session); err != nil {
		if err == orm.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return &session, nil
}

// GetActiveSessions 获取进行中的会话列表（从 Redis）
func (s *ConversationService) GetActiveSessions(page, pageSize int) ([]models.ConversationSession, int64, error) {
	activeIDs, err := cache.GetActiveSessionIDs()
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(activeIDs))

	// 分页
	start := (page - 1) * pageSize
	if start >= len(activeIDs) {
		return nil, total, nil
	}
	end := start + pageSize
	if end > len(activeIDs) {
		end = len(activeIDs)
	}

	var sessions []models.ConversationSession
	for _, id := range activeIDs[start:end] {
		var session models.ConversationSession
		if err := cache.GetSession(id, &session); err != nil {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions, total, nil
}

// UpdateSession 更新会话（Redis + PostgreSQL 双写）
func (s *ConversationService) UpdateSession(session *models.ConversationSession) error {
	// 更新 Redis（仅活跃会话）
	if session.Status == models.SessionStatusActive || session.Status == models.SessionStatusWaiting {
		cache.SaveSession(session.SessionID, session)
	}

	// 同时更新 PostgreSQL（保证数据持久化）
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	_, err := o.Update(session)
	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// CloseSession 关闭会话（从 Redis 删除，保留在 PostgreSQL）
func (s *ConversationService) CloseSession(sessionID string) error {
	session, err := s.GetSessionByID(sessionID)
	if err != nil {
		return err
	}

	session.Status = models.SessionStatusClosed
	session.ClosedAt = time.Now()

	// 更新 PostgreSQL
	o := database.GetORM()
	if o != nil {
		o.Update(session)
	}

	// 从 Redis 删除
	cache.DeleteUserActiveSession(session.OpenID)
	cache.RemoveActiveSession(sessionID)
	cache.DeleteSession(sessionID)

	return nil
}

// AssignStaff 分配客服
func (s *ConversationService) AssignStaff(sessionID, staffID string) error {
	session, err := s.GetSessionByID(sessionID)
	if err != nil {
		return err
	}

	session.StaffID = staffID
	return s.UpdateSession(session)
}

// UpdatePriority 更新优先级
func (s *ConversationService) UpdatePriority(sessionID string, priority int8) error {
	session, err := s.GetSessionByID(sessionID)
	if err != nil {
		return err
	}

	session.Priority = priority
	return s.UpdateSession(session)
}

// GetSessionStats 获取会话统计（Redis + PostgreSQL）
func (s *ConversationService) GetSessionStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 活跃会话数（从 Redis）
	activeIDs, _ := cache.GetActiveSessionIDs()
	stats["active_sessions"] = len(activeIDs)

	// PostgreSQL 统计
	o := database.GetORM()
	if o != nil {
		// 等待中的会话数
		waitingCount, _ := o.QueryTable(&models.ConversationSession{}).
			Filter("Status", models.SessionStatusWaiting).Count()
		stats["waiting_sessions"] = waitingCount

		// 今日会话数
		today := utils.LocalTodayStr()
		todayStart := today + " 00:00:00"
		todaySessions, _ := o.QueryTable(&models.ConversationSession{}).
			Filter("OpenedAt__gte", todayStart).Count()
		stats["today_sessions"] = todaySessions

		// 已关闭会话数
		closedCount, _ := o.QueryTable(&models.ConversationSession{}).
			Filter("Status", models.SessionStatusClosed).Count()
		stats["closed_sessions"] = closedCount
	} else {
		stats["waiting_sessions"] = 0
		stats["today_sessions"] = 0
		stats["closed_sessions"] = 0
	}

	return stats, nil
}

// ============================================================
// 消息管理
// ============================================================

// SendMessage 发送消息
func (s *MessageService) SendMessage(msg *models.ConversationMessage) (*models.ConversationMessage, error) {
	msg.CreatedAt = time.Now()
	msg.SentAt = time.Now()

	// 事务：插入消息 + 更新会话计数器，保证原子性
	if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		if _, err := txOrm.Insert(msg); err != nil {
			return fmt.Errorf("failed to insert message: %w", err)
		}
		// 同一事务中更新会话的消息计数
		if _, err := txOrm.QueryTable(&models.ConversationSession{}).
			Filter("session_id", msg.SessionID).
			Update(orm.Params{
				"last_msg_id":   msg.ID,
				"message_count": orm.ColValue(orm.ColAdd, 1),
				"updated_at":    time.Now(),
			}); err != nil {
			log.Warn("[CONV] SendMessage: failed to update session count: %v", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// 事务外同步 Redis 缓存（不影响一致性）
	convSvc := GetConversationService()
	if session, sErr := convSvc.GetSessionByID(msg.SessionID); sErr == nil {
		session.LastMsgID = msg.ID
		session.MessageCount++
		convSvc.UpdateSession(session)
	}

	log.Info("Message sent in session %s: type=%s", msg.SessionID, msg.MsgType)
	return msg, nil
}

// GetMessagesBySession 获取会话消息列表
func (s *MessageService) GetMessagesBySession(sessionID string, page, pageSize int) ([]models.ConversationMessage, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.ConversationMessage{}).
		Filter("SessionID", sessionID)

	total, _ := qs.Count()

	var messages []models.ConversationMessage
	_, err := qs.OrderBy("-CreatedAt").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&messages)

	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// GetUnreadMessages 获取未读消息
func (s *MessageService) GetUnreadMessages(sessionID string) ([]models.ConversationMessage, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var messages []models.ConversationMessage
	_, err := o.QueryTable(&models.ConversationMessage{}).
		Filter("SessionID", sessionID).
		Filter("IsRead", false).
		OrderBy("CreatedAt").
		All(&messages)

	return messages, err
}

// MarkAsRead 标记消息为已读
func (s *MessageService) MarkAsRead(msgID int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	msg := &models.ConversationMessage{ID: msgID}
	if err := o.Read(msg); err != nil {
		if err == orm.ErrNoRows {
			return fmt.Errorf("message not found")
		}
		return err
	}

	msg.IsRead = true
	msg.ReadAt = time.Now()

	_, err := o.Update(msg, "IsRead", "ReadAt")
	return err
}

// MarkSessionRead 标记会话所有消息为已读
func (s *MessageService) MarkSessionRead(sessionID string, senderType int8) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	_, err := o.QueryTable(&models.ConversationMessage{}).
		Filter("SessionID", sessionID).
		Filter("SenderType", senderType).
		Filter("IsRead", false).
		Update(orm.Params{
			"is_read": true,
			"read_at": time.Now(),
		})

	return err
}

// DeleteMessage 删除消息
func (s *MessageService) DeleteMessage(msgID int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	msg := &models.ConversationMessage{ID: msgID}
	if err := o.Read(msg); err != nil {
		return err
	}

	_, err := o.Delete(msg)
	return err
}

// GetMessageByID 获取消息详情
func (s *MessageService) GetMessageByID(msgID int64) (*models.ConversationMessage, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	msg := &models.ConversationMessage{ID: msgID}
	if err := o.Read(msg); err != nil {
		return nil, err
	}

	return msg, nil
}

// ============================================================
// 异常处理
// ============================================================

// RecordException 记录异常
func (s *ExceptionService) RecordException(ex *models.ConversationException) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	ex.CreatedAt = time.Now()
	ex.UpdatedAt = time.Now()

	_, err := o.Insert(ex)
	if err != nil {
		log.Error("Failed to record exception: %v", err)
		return err
	}

	log.Warn("Conversation exception recorded: session=%s, type=%d, level=%d",
		ex.SessionID, ex.ExceptionType, ex.Level)

	return nil
}

// GetExceptions 获取异常列表（按状态筛选）
func (s *ExceptionService) GetExceptions(page, pageSize int, status int8) ([]models.ConversationException, int64, error) {
	return s.GetExceptionsFiltered(page, pageSize, status, -1, -1)
}

// GetExceptionsFiltered 获取异常列表（多维度筛选）
func (s *ExceptionService) GetExceptionsFiltered(page, pageSize int, status, level, exceptionType int8) ([]models.ConversationException, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.ConversationException{})
	if status >= 0 {
		qs = qs.Filter("Status", status)
	}
	if level >= 0 {
		qs = qs.Filter("Level", level)
	}
	if exceptionType >= 0 {
		qs = qs.Filter("ExceptionType", exceptionType)
	}

	total, _ := qs.Count()

	var exceptions []models.ConversationException
	_, err := qs.OrderBy("-Level", "-CreatedAt").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&exceptions)

	if err != nil {
		return nil, 0, err
	}

	return exceptions, total, nil
}

// GetExceptionByID 获取异常详情
func (s *ExceptionService) GetExceptionByID(id int64) (*models.ConversationException, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	ex := &models.ConversationException{ID: id}
	if err := o.Read(ex); err != nil {
		return nil, err
	}

	return ex, nil
}

// HandleException 处理异常
func (s *ExceptionService) HandleException(id int64, handlerID, note string, status int8) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	ex := &models.ConversationException{ID: id}
	if err := o.Read(ex); err != nil {
		return err
	}

	ex.HandlerID = handlerID
	ex.HandleNote = note
	ex.Status = status
	ex.HandledAt = time.Now()
	ex.UpdatedAt = time.Now()

	_, err := o.Update(ex)
	return err
}

// GetExceptionStats 获取异常统计
func (s *ExceptionService) GetExceptionStats() (map[string]interface{}, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	stats := make(map[string]interface{})

	// 待处理异常数
	pendingCount, _ := o.QueryTable(&models.ConversationException{}).
		Filter("Status", models.ExceptionPending).Count()
	stats["pending"] = pendingCount

	// 高等级异常数
	highLevelCount, _ := o.QueryTable(&models.ConversationException{}).
		Filter("Level", models.ExceptionLevelHigh).
		Filter("Status__in", models.ExceptionPending, models.ExceptionHandling).Count()
	stats["high_level"] = highLevelCount

	// 今日异常数
	today := utils.LocalTodayStr()
	todayStart := today + " 00:00:00"
	todayCount, _ := o.QueryTable(&models.ConversationException{}).
		Filter("CreatedAt__gte", todayStart).Count()
	stats["today"] = todayCount

	return stats, nil
}

// ============================================================
// 辅助函数
// ============================================================

// generateSessionID 生成会话ID
func generateSessionID(openid string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("CS_%s_%d", openid[:8], timestamp)
}

// BuildTextMessage 构建文本消息
func BuildTextMessage(sessionID, openid, content string, senderType int8, senderID string) *models.ConversationMessage {
	return &models.ConversationMessage{
		SessionID:  sessionID,
		OpenID:     openid,
		MsgType:    "text",
		Content:    content,
		SenderType: senderType,
		SenderID:   senderID,
	}
}

// BuildImageMessage 构建图片消息
func BuildImageMessage(sessionID, openid, mediaID, picURL string, senderType int8, senderID string) *models.ConversationMessage {
	return &models.ConversationMessage{
		SessionID:  sessionID,
		OpenID:     openid,
		MsgType:    "image",
		MediaID:    mediaID,
		PicURL:     picURL,
		SenderType: senderType,
		SenderID:   senderID,
	}
}

// BuildNewsMessage 构建图文消息
func BuildNewsMessage(sessionID, openid string, news NewsItem, senderType int8, senderID string) *models.ConversationMessage {
	content, _ := json.Marshal(news)
	return &models.ConversationMessage{
		SessionID:  sessionID,
		OpenID:     openid,
		MsgType:    "news",
		Content:    string(content),
		SenderType: senderType,
		SenderID:   senderID,
	}
}

// NewsItem 图文消息项
type NewsItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PicURL      string `json:"pic_url"`
	URL         string `json:"url"`
}

// RecordSendException 记录发送异常
func RecordSendException(sessionID, openid, content, errorCode, errorMsg string) {
	ex := &models.ConversationException{
		SessionID:     sessionID,
		OpenID:        openid,
		ExceptionType: models.ExceptionSendFailed,
		Level:         models.ExceptionLevelMedium,
		Content:       content,
		ErrorCode:     errorCode,
		ErrorMsg:      errorMsg,
		Status:        models.ExceptionPending,
	}

	svc := GetExceptionService()
	svc.RecordException(ex)
}

// RecordTimeoutException 记录超时异常
func RecordTimeoutException(sessionID, openid, content string) {
	ex := &models.ConversationException{
		SessionID:     sessionID,
		OpenID:        openid,
		ExceptionType: models.ExceptionTimeout,
		Level:         models.ExceptionLevelLow,
		Content:       content,
		Status:        models.ExceptionPending,
	}

	svc := GetExceptionService()
	svc.RecordException(ex)
}

// RecordSystemException 记录系统异常
func RecordSystemException(sessionID, openid, content, stackTrace string) {
	ex := &models.ConversationException{
		SessionID:     sessionID,
		OpenID:        openid,
		ExceptionType: models.ExceptionSystemError,
		Level:         models.ExceptionLevelHigh,
		Content:       content,
		StackTrace:    stackTrace,
		Status:        models.ExceptionPending,
	}

	svc := GetExceptionService()
	svc.RecordException(ex)
}

// RecordComplaintException 记录投诉异常
func RecordComplaintException(sessionID, openid, content string) {
	ex := &models.ConversationException{
		SessionID:     sessionID,
		OpenID:        openid,
		ExceptionType: models.ExceptionComplaint,
		Level:         models.ExceptionLevelHigh,
		Content:       content,
		Status:        models.ExceptionPending,
	}

	svc := GetExceptionService()
	svc.RecordException(ex)
}

// ParseKeywordReplyContent 解析关键词回复内容
func ParseKeywordReplyContent(replyType, content string) (string, error) {
	switch replyType {
	case "text":
		return content, nil
	case "news":
		var news NewsItem
		if err := json.Unmarshal([]byte(content), &news); err != nil {
			return "", fmt.Errorf("invalid news format: %w", err)
		}
		result, _ := json.Marshal(news)
		return string(result), nil
	default:
		return content, nil
	}
}

// FormatMessagePreview 格式化消息预览
func FormatMessagePreview(msg *models.ConversationMessage) string {
	switch msg.MsgType {
	case "text":
		if len(msg.Content) > 50 {
			return msg.Content[:50] + "..."
		}
		return msg.Content
	case "image":
		return "[图片]"
	case "voice":
		return "[语音]"
	case "video":
		return "[视频]"
	case "news":
		var news NewsItem
		if err := json.Unmarshal([]byte(msg.Content), &news); err == nil {
			return news.Title
		}
		return "[图文]"
	case "location":
		return "[位置] " + msg.Label
	case "link":
		return "[链接] " + msg.Title
	default:
		return "[" + msg.MsgType + "]"
	}
}

// SearchMessages 搜索消息
func (s *MessageService) SearchMessages(sessionID, keyword string, page, pageSize int) ([]models.ConversationMessage, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.ConversationMessage{}).
		Filter("SessionID", sessionID).
		Filter("Content__icontains", keyword)

	total, _ := qs.Count()

	var messages []models.ConversationMessage
	_, err := qs.OrderBy("-CreatedAt").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&messages)

	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// GetSessionMessagesByTimeRange 按时间范围获取消息
func (s *MessageService) GetSessionMessagesByTimeRange(sessionID string, startTime, endTime time.Time) ([]models.ConversationMessage, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var messages []models.ConversationMessage
	_, err := o.QueryTable(&models.ConversationMessage{}).
		Filter("SessionID", sessionID).
		Filter("CreatedAt__gte", startTime).
		Filter("CreatedAt__lte", endTime).
		OrderBy("CreatedAt").
		All(&messages)

	return messages, err
}

// ExportSessionMessages 导出会话消息
func (s *MessageService) ExportSessionMessages(sessionID string) ([]map[string]interface{}, error) {
	messages, _, err := s.GetMessagesBySession(sessionID, 1, 10000)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, msg := range messages {
		item := map[string]interface{}{
			"id":          msg.ID,
			"msg_type":    msg.MsgType,
			"content":     msg.Content,
			"sender_type": msg.SenderType,
			"sent_at":     msg.SentAt.Format("2006-01-02 15:04:05"),
			"is_read":     msg.IsRead,
		}
		result = append(result, item)
	}

	return result, nil
}

// GetSessionsByStatus 按状态获取会话
func (s *ConversationService) GetSessionsByStatus(status string, page, pageSize int) ([]models.ConversationSession, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.ConversationSession{}).Filter("Status", status)
	total, _ := qs.Count()

	var sessions []models.ConversationSession
	_, err := qs.OrderBy("-OpenedAt").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&sessions)
	if err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

// GetSessionsByOpenIDAll 根据OpenID获取所有会话（含已关闭）
func (s *ConversationService) GetSessionsByOpenIDAll(openid string, page, pageSize int) ([]models.ConversationSession, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.ConversationSession{}).Filter("OpenID", openid)
	total, _ := qs.Count()

	var sessions []models.ConversationSession
	_, err := qs.OrderBy("-OpenedAt").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&sessions)
	if err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

// GetSessionSummary 获取会话摘要
func (s *ConversationService) GetSessionSummary(sessionID string) (map[string]interface{}, error) {
	session, err := s.GetSessionByID(sessionID)
	if err != nil {
		return nil, err
	}

	// 获取消息统计
	msgSvc := GetMessageService()
	_, total, _ := msgSvc.GetMessagesBySession(sessionID, 1, 1)

	// 获取未读消息数
	unread, _ := msgSvc.GetUnreadMessages(sessionID)

	summary := map[string]interface{}{
		"session_id":    session.SessionID,
		"openid":        session.OpenID,
		"status":        session.Status,
		"session_type":  session.SessionType,
		"topic":         session.Topic,
		"staff_id":      session.StaffID,
		"message_count": total,
		"unread_count":  len(unread),
		"opened_at":     session.OpenedAt.Format("2006-01-02 15:04:05"),
		"closed_at":     session.ClosedAt,
		"tags":          strings.Split(session.Tags, ","),
	}

	return summary, nil
}
