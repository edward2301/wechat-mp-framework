package consumer

import (
	"fmt"
	"time"

	"github.com/beego/beego/v2/client/orm"
	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/customservice"
	"wechat-beego-framework/internal/wechat/template"
	"wechat-beego-framework/internal/wechat/user"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq/types"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 默认消息处理器
// ============================================================

func (m *Manager) handleTextMessage(payload *types.MessagePayload) error {
	log.Info("MQ Consumer: text from %s: %s", payload.FromUser, payload.Content)
	cache.RecordSparkline("spark:msg")

	if database.IsDatabaseEnabled() {
		go m.persistMessage(payload)
	}
	if m.shouldAutoReply(payload) {
		go m.sendAutoReply(payload)
	}
	return nil
}

func (m *Manager) handleMediaMessage(payload *types.MessagePayload) error {
	log.Info("MQ Consumer: %s from %s, media=%s", payload.Type, payload.FromUser, payload.MediaID)
	cache.RecordSparkline("spark:msg")

	if database.IsDatabaseEnabled() {
		go m.persistMessage(payload)
	}
	return nil
}

func (m *Manager) handleSubscribeEvent(payload *types.MessagePayload) error {
	log.Info("MQ Consumer: subscribed: %s (msgid=%s)", payload.FromUser, payload.MsgID)
	cache.RecordSparkline("spark:msg")

	if payload.MsgID != "" && isDuplicateDelivery(payload.MsgID) {
		log.Debug("MQ Consumer: subscribe event skipped (duplicate MsgID=%s)", payload.MsgID)
		return nil
	}

	if database.IsDatabaseEnabled() {
		go m.syncUserOnSubscribe(payload.FromUser)
		go m.persistMessage(payload)
	}
	m.sendWelcomeMessage(payload.FromUser)

	common.BroadcastMessage("user_subscribe", map[string]interface{}{
		"openid":    payload.FromUser,
		"event":     "subscribe",
		"timestamp": payload.Timestamp,
	})

	return nil
}

func (m *Manager) handleUnsubscribeEvent(payload *types.MessagePayload) error {
	log.Info("MQ Consumer: unsubscribed: %s (msgid=%s)", payload.FromUser, payload.MsgID)
	cache.RecordSparkline("spark:msg")

	if payload.MsgID != "" && isDuplicateDelivery(payload.MsgID) {
		log.Debug("MQ Consumer: unsubscribe event skipped (duplicate MsgID=%s)", payload.MsgID)
		return nil
	}

	if database.IsDatabaseEnabled() {
		go m.updateUserUnsubscribeStatus(payload.FromUser)
		go m.persistMessage(payload)
	}

	common.BroadcastMessage("user_unsubscribe", map[string]interface{}{
		"openid":    payload.FromUser,
		"event":     "unsubscribe",
		"timestamp": payload.Timestamp,
	})

	return nil
}

func (m *Manager) handleClickEvent(payload *types.MessagePayload) error {
	log.Info("MQ Consumer: click from %s, key=%s", payload.FromUser, payload.EventKey)
	cache.RecordSparkline("spark:msg")

	if database.IsDatabaseEnabled() {
		go m.persistMessage(payload)
	}
	return nil
}

// ============================================================
// 消息持久化
// ============================================================

func (m *Manager) persistMessage(payload *types.MessagePayload) {
	if !database.IsDatabaseEnabled() {
		return
	}

	o := database.GetORM()
	if o == nil {
		log.Error("MQ Consumer: ORM not available")
		return
	}

	// 幂等检查
	if payload.MsgID != "" {
		exist := models.WechatMessage{MsgID: payload.MsgID}
		if err := o.Read(&exist, "MsgID"); err == nil {
			log.Debug("MQ Consumer: persist skipped (duplicate MsgID=%s)", payload.MsgID)
			return
		}
	}

	now := time.Now()
	msg := &models.WechatMessage{
		MsgID:         payload.MsgID,
		ToUserName:    payload.ToUser,
		FromUserName:  payload.FromUser,
		CreateTime:    payload.Timestamp,
		MsgType:       payload.Type,
		Content:       payload.Content,
		MediaID:       payload.MediaID,
		ThumbMediaID:  payload.ThumbMediaID,
		PicURL:        payload.PicURL,
		Event:         payload.EventType,
		EventKey:      payload.EventKey,
		Status:        payload.Status,
		Processed:     1,
		ProcessResult: "persisted",
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if _, err := o.Insert(msg); err != nil {
		log.Error("MQ Consumer: persist failed: %v, type=%s, from=%s", err, payload.Type, payload.FromUser)
	} else {
		log.Info("MQ Consumer: persist success type=%s from=%s event=%s", payload.Type, payload.FromUser, payload.EventType)
	}
}

func (m *Manager) shouldAutoReply(payload *types.MessagePayload) bool {
	return payload.Type == "text" && payload.Content != ""
}

func (m *Manager) sendAutoReply(payload *types.MessagePayload) {
	log.Debug("MQ Consumer: auto-reply for %s", payload.FromUser)
}

func (m *Manager) sendWelcomeMessage(openid string) {
	log.Info("MQ Consumer: welcome message to %s", openid)
}

// ============================================================
// 用户同步
// ============================================================

func (m *Manager) syncUserOnSubscribe(openid string) {
	if err := user.GetUserService().SyncUserOnSubscribe(openid); err != nil {
		log.Warn("MQ Consumer: syncUserOnSubscribe - failed for %s: %v", openid, err)
		return
	}
	log.Info("MQ Consumer: user subscribed and synced: %s", openid)
}

func (m *Manager) updateUserUnsubscribeStatus(openid string) {
	o := database.GetORM()
	if o == nil {
		log.Warn("MQ Consumer: updateUserUnsubscribeStatus - database not available for %s", openid)
		return
	}

	now := time.Now()
	nowUnix := now.Unix()

	var existing models.WechatUserInfo
	if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&existing); err != nil {
		if err == orm.ErrNoRows {
			_, insertErr := o.Insert(&models.WechatUserInfo{
				OpenID:          openid,
				SubscribeStatus: 0,
				UnsubscribeTime: nowUnix,
				AppID:           wechat_core.GetWechatAPIClient().AppID(),
			})
			if insertErr != nil {
				log.Warn("MQ Consumer: updateUserUnsubscribeStatus - failed to insert stub for %s: %v", openid, insertErr)
				return
			}
			log.Info("MQ Consumer: created stub record for unsubscribed user: %s", openid)
			m.upsertDailyUserStat(utils.LocalTodayStr(), 0, 1)
			go cache.InvalidateWechatUserCache(openid)
			return
		}
		log.Warn("MQ Consumer: updateUserUnsubscribeStatus - query failed for %s: %v", openid, err)
		return
	}

	if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("id", existing.ID).Update(orm.Params{
		"subscribe_status": 0,
		"unsubscribe_time": nowUnix,
		"updated_at":       now,
	}); err != nil {
		log.Warn("MQ Consumer: updateUserUnsubscribeStatus - failed to update %s: %v", openid, err)
		return
	}

	if _, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id", existing.ID).Delete(); err != nil {
		log.Warn("MQ Consumer: updateUserUnsubscribeStatus - failed to clean tag relations for %s: %v", openid, err)
	} else {
		log.Info("MQ Consumer: cleaned tag relations for unsubscribed user: %s", openid)
	}

	m.upsertDailyUserStat(utils.LocalTodayStr(), 0, 1)
	go cache.InvalidateWechatUserCache(openid)
	log.Info("MQ Consumer: updated unsubscribe for %s", openid)
}

func (m *Manager) upsertDailyUserStat(date string, newCount, unsubCount int64) {
	user.UpsertDailyStat(date, newCount, unsubCount)
}

// ============================================================
// 支付回调通知处理器
// ============================================================

// handlePayNotify 处理支付/退款回调异步通知
func (m *Manager) handlePayNotify(payload *types.MessagePayload) error {
	transactionID := getBizString(payload.BusinessData, "transaction_id")
	outTradeNo := getBizString(payload.BusinessData, "out_trade_no")
	openID := getBizString(payload.BusinessData, "openid")
	bizSubtype := getBizString(payload.BusinessData, "biz_subtype")

	log.Info("MQ Consumer: pay notify received | type=%s transaction_id=%s out_trade_no=%s openid=%s",
		bizSubtype, transactionID, outTradeNo, openID)

	cache.RecordSparkline("spark:pay")

	// 支付通知去重（用 transaction_id）
	if isDuplicateGeneric("pay", transactionID, dedupTTL) {
		log.Debug("MQ Consumer: pay notify skipped (duplicate transaction_id=%s)", transactionID)
		return nil
	}

	// 发送支付成功模板消息
	if bizSubtype == "pay_success" || bizSubtype == "" {
		m.sendPaySuccessTemplate(openID, outTradeNo, payload.BusinessData)
	}

	// 发送退款成功模板消息
	if bizSubtype == "refund_success" {
		m.sendRefundSuccessTemplate(openID, outTradeNo, payload.BusinessData)
	}

	return nil
}

// sendPaySuccessTemplate 发送支付成功通知模板消息
func (m *Manager) sendPaySuccessTemplate(openID, outTradeNo string, biz map[string]interface{}) {
	templateID := utils.GetConfig("wechat_pay_success_template_id")
	if templateID == "" {
		log.Debug("MQ Consumer: pay success template ID not configured, skipping")
		return
	}

	amount := getBizString(biz, "total_fee")
	payTime := getBizString(biz, "time_end")

	_, err := template.GetTemplateService().SendPaymentTemplate(&template.PaymentTemplateRequest{
		OpenID:        openID,
		TemplateID:    templateID,
		First:         "支付成功",
		OrderID:       outTradeNo,
		PaymentAmount: fmt.Sprintf("%s分", amount),
		PaymentTime:   payTime,
		PaymentMethod: "微信支付",
		Remark:        "如有疑问请联系客服",
	})
	if err != nil {
		log.Warn("MQ Consumer: send pay success template failed for %s: %v", openID, err)
		return
	}
	log.Info("MQ Consumer: pay success template sent to %s", openID)
}

// sendRefundSuccessTemplate 发送退款成功通知模板消息
func (m *Manager) sendRefundSuccessTemplate(openID, outTradeNo string, biz map[string]interface{}) {
	templateID := utils.GetConfig("wechat_refund_success_template_id")
	if templateID == "" {
		log.Debug("MQ Consumer: refund success template ID not configured, skipping")
		return
	}

	refundFee := getBizString(biz, "refund_fee")

	_, err := template.GetTemplateService().SendOrderTemplate(&template.OrderTemplateRequest{
		OpenID:      openID,
		TemplateID:  templateID,
		First:       "退款已处理",
		OrderID:     outTradeNo,
		OrderStatus: "已退款",
		OrderAmount: fmt.Sprintf("%s分", refundFee),
		OrderTime:   time.Now().Format("2006-01-02 15:04:05"),
		Remark:      "退款将在1-3个工作日内到账",
	})
	if err != nil {
		log.Warn("MQ Consumer: send refund success template failed for %s: %v", openID, err)
		return
	}
	log.Info("MQ Consumer: refund success template sent to %s", openID)
}

// getBizString 从 BusinessData 中安全获取字符串值
func getBizString(biz map[string]interface{}, key string) string {
	if biz == nil {
		return ""
	}
	v, ok := biz[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	return s
}

// ============================================================
// 模板消息批量发送处理器
// ============================================================

// handleTemplateMsg 处理模板消息发送（带限流 + 进度追踪）
func (m *Manager) handleTemplateMsg(payload *types.MessagePayload) error {
	templateID := getBizString(payload.BusinessData, "template_id")
	openID := getBizString(payload.BusinessData, "openid")

	if templateID == "" || openID == "" {
		log.Warn("MQ Consumer: template msg missing required fields | template_id=%s openid=%s", templateID, openID)
		return nil // 不可重试的错误，直接 ACK
	}

	log.Info("MQ Consumer: template message | template_id=%s openid=%s", templateID, openID)

	cache.RecordSparkline("spark:template")

	// 限流等待（最多等待 5 分钟）
	limiter := getTemplateRateLimiter()
	if !limiter.Wait(5 * time.Minute) {
		// 限流超时：更新进度失败计数 + WebSocket 广播
		m.updateBatchProgress(payload.BusinessData, false)
		return fmt.Errorf("template rate limit timeout for %s", openID)
	}

	// 从 BusinessData 中提取 data 字段
	var data map[string]interface{}
	if rawData, ok := payload.BusinessData["data"]; ok {
		if d, ok := rawData.(map[string]interface{}); ok {
			data = d
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}

	// 从 BusinessData 中提取 miniprogram 字段
	var miniProgram *template.MiniProgramRequest
	if rawMP, ok := payload.BusinessData["miniprogram"]; ok {
		if mpMap, ok := rawMP.(map[string]interface{}); ok {
			miniProgram = &template.MiniProgramRequest{}
			if appid, ok := mpMap["appid"].(string); ok {
				miniProgram.AppID = appid
			}
			if pagepath, ok := mpMap["pagepath"].(string); ok {
				miniProgram.PagePath = pagepath
			}
		}
	}

	// 构建并发送模板消息
	req := &template.SendTemplateRequest{
		ToUser:      openID,
		TemplateID:  templateID,
		URL:         getBizString(payload.BusinessData, "url"),
		MiniProgram: miniProgram,
		Data:        data,
	}

	_, err := template.GetTemplateService().SendTemplateMessage(req)
	if err != nil {
		log.Warn("MQ Consumer: template send failed | template_id=%s openid=%s err=%v", templateID, openID, err)
		m.updateBatchProgress(payload.BusinessData, false)
		return err
	}

	log.Info("MQ Consumer: template sent | template_id=%s openid=%s", templateID, openID)
	m.updateBatchProgress(payload.BusinessData, true)
	return nil
}

// updateBatchProgress 更新批量发送进度（Redis + WebSocket 广播）
func (m *Manager) updateBatchProgress(biz map[string]interface{}, success bool) {
	batchID := getBizString(biz, "batch_id")
	if batchID == "" {
		return
	}

	key := "template:batch:" + batchID
	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	// 原子更新 Redis 进度
	var field string
	if success {
		field = "sent"
	} else {
		field = "failed"
	}
	conn.Do("HINCRBY", key, field, 1)

	// 读取当前进度
	values, err := redis.Values(conn.Do("HMGET", key, "total", "sent", "failed", "template_id", "status"))
	if err != nil || len(values) < 4 {
		return
	}

	total, _ := redis.Int(values[0], nil)
	sent, _ := redis.Int(values[1], nil)
	failed, _ := redis.Int(values[2], nil)
	tplID := ""
	if v, ok := values[3].([]byte); ok {
		tplID = string(v)
	}

	// 检查是否全部完成
	status := "processing"
	if sent+failed >= total {
		status = "completed"
		conn.Do("HSET", key, "status", status)
	}

	// WebSocket 广播进度（每次进度更新都广播，以确保实时性）
	common.BroadcastMessage("template_batch_progress", map[string]interface{}{
		"batch_id":    batchID,
		"template_id": tplID,
		"total":       total,
		"sent":        sent,
		"failed":      failed,
		"pending":     total - sent - failed,
		"status":      status,
	})
}

// ============================================================
// 客服消息处理器
// ============================================================

// handleCSMsg 处理客服消息异步发送
func (m *Manager) handleCSMsg(payload *types.MessagePayload) error {
	openID := getBizString(payload.BusinessData, "openid")
	msgType := getBizString(payload.BusinessData, "msg_type")

	if openID == "" || msgType == "" {
		log.Warn("MQ Consumer: cs msg missing required fields | openid=%s msg_type=%s", openID, msgType)
		return nil
	}

	log.Info("MQ Consumer: cs message | openid=%s msg_type=%s", openID, msgType)

	cache.RecordSparkline("spark:cs")

	// 构建客服消息请求
	req := &customservice.SendMessageRequest{
		ToUser:  openID,
		MsgType: msgType,
	}

	// 根据消息类型填充内容
	if rawContent, ok := payload.BusinessData["content"]; ok {
		switch msgType {
		case customservice.MsgTypeText:
			if contentMap, ok := rawContent.(map[string]interface{}); ok {
				if text, ok := contentMap["content"].(string); ok {
					req.Text = &customservice.TextContent{Content: text}
				}
			}
		case customservice.MsgTypeImage:
			if contentMap, ok := rawContent.(map[string]interface{}); ok {
				if mediaID, ok := contentMap["media_id"].(string); ok {
					req.Image = &customservice.ImageContent{MediaID: mediaID}
				}
			}
		case customservice.MsgTypeVoice:
			if contentMap, ok := rawContent.(map[string]interface{}); ok {
				if mediaID, ok := contentMap["media_id"].(string); ok {
					req.Voice = &customservice.VoiceContent{MediaID: mediaID}
				}
			}
		}
	}

	svc := customservice.GetCustomService()
	err := svc.SendMessage(req)
	if err != nil {
		log.Warn("MQ Consumer: cs send failed | openid=%s msg_type=%s err=%v", openID, msgType, err)
		return err
	}

	log.Info("MQ Consumer: cs sent | openid=%s msg_type=%s", openID, msgType)

	// WebSocket 广播客服消息状态
	common.BroadcastMessage("cs_msg_status", map[string]interface{}{
		"openid":   openID,
		"msg_type": msgType,
		"status":   "sent",
	})
	return nil
}
