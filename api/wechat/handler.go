// handler.go - 微信消息处理
package wechat

import (
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/internal/wechat/qrcode"
	"wechat-beego-framework/internal/wechat/server"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
	"wechat-beego-framework/services/storage"
	"wechat-beego-framework/services/wechat_core"
)

// encryptedMessage 微信安全模式外层消息结构
type encryptedMessage struct {
	XMLName    xml.Name `xml:"xml"`
	ToUserName string   `xml:"ToUserName"`
	Encrypt    string   `xml:"Encrypt"`
}

// Handler 微信消息处理
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建微信消息处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetValidate GET /wechat 验证签名
func (h *Handler) GetValidate() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()

	signature := h.GetString("signature")
	timestamp := h.GetString("timestamp")
	nonce := h.GetString("nonce")
	echostr := h.GetString("echostr")
	clientIP := h.GetClientIP()

	log.InfoEntry("==> Wechat GET validate").
		WithField("request_id", requestID).
		WithField("client_ip", clientIP).
		WithField("signature", signature).
		WithField("timestamp", timestamp).
		WithField("nonce", nonce).
		Log()

	if !wechat.ValidateURL(signature, timestamp, nonce) {
		log.Get().Warnf("[WECHAT] signature verification failed | request_id=%s client_ip=%s duration=%v",
			requestID, clientIP, time.Since(startTime))
		h.Fail(http.StatusForbidden, "signature verification failed")
		return
	}

	log.Get().Infof("[WECHAT] signature verification passed | request_id=%s duration=%v",
		requestID, time.Since(startTime))
	h.Ctx.WriteString(echostr)
}

// PostMessage POST /wechat 接收消息
func (h *Handler) PostMessage() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	body, err := io.ReadAll(h.Ctx.Request.Body)
	if err != nil {
		log.ErrorEntry("Failed to read request body").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithError(err).
			Log()
		h.Fail(http.StatusBadRequest, "failed to read request body")
		return
	}

	log.Get().Infof("[WECHAT] Received message | request_id=%s client_ip=%s body_size=%d msg=%s",
		requestID, clientIP, len(body), string(body))

	svc := wechat_core.GetWechatService()

	parseBody := body
	// 安全模式下，先解密外层消息
	if svc.IsSafeMode() {
		var encMsg encryptedMessage
		if err := xml.Unmarshal(body, &encMsg); err == nil && encMsg.Encrypt != "" {
			msgSignature := h.GetString("msg_signature")
			timestamp := h.GetString("timestamp")
			nonce := h.GetString("nonce")

			decrypted, _, err := svc.DecryptMessage(encMsg.Encrypt, msgSignature, timestamp, nonce)
			if err != nil {
				log.ErrorEntry("Failed to decrypt message").
					WithField("request_id", requestID).
					WithField("client_ip", clientIP).
					WithError(err).
					Log()
				h.Fail(http.StatusBadRequest, "failed to decrypt message")
				return
			}
			parseBody = decrypted
			log.Get().Infof("[WECHAT] Message decrypted | request_id=%s decrypted_size=%d", requestID, len(decrypted))
		}
	}

	msg, err := svc.ParseMessage(parseBody)
	if err != nil {
		log.ErrorEntry("Failed to parse message").
			WithField("request_id", requestID).
			WithField("client_ip", clientIP).
			WithField("body", string(parseBody)).
			WithError(err).
			Log()
		h.Fail(http.StatusBadRequest, "failed to parse message")
		return
	}

	log.Get().Infof("[WECHAT] Message parsed | request_id=%s msg_type=%s event=%s from_user=%s to_user=%s msg_id=%s",
		requestID, msg.MsgType, msg.Event, msg.FromUserName, msg.ToUserName, msg.MsgId)

	response, err := svc.HandleMessage(msg)
	if err != nil {
		log.ErrorEntry("Failed to handle message").
			WithField("request_id", requestID).
			WithField("msg_type", msg.MsgType).
			WithField("from_user", msg.FromUserName).
			WithError(err).
			Log()
	}

	// 异步发布到 MQ 进行消息持久化（不阻塞微信 5 秒响应时限）
	go h.publishToMQ(msg)

	// 异步记录扫码事件（带参数二维码扫码统计）
	go h.handleQRCodeScan(msg)

	var responseLen int
	if response != "" {
		responseLen = len(response)
		if svc.IsSafeMode() {
			timestamp := h.GetString("timestamp")
			nonce := h.GetString("nonce")
			encrypted, err := svc.EncryptReply(response, timestamp, nonce)
			if err != nil {
				log.ErrorEntry("Failed to encrypt reply").
					WithField("request_id", requestID).
					WithError(err).
					Log()
				// 加密失败时返回 success 告知微信已收到消息但不回复
				h.Ctx.WriteString("success")
			} else {
				log.Get().Infof("[WECHAT] Reply encrypted | request_id=%s encrypted_size=%d",
					requestID, len(encrypted))
				h.Ctx.Output.Header("Content-Type", "text/xml; charset=utf-8")
				h.Ctx.WriteString(encrypted)
			}
		} else {
			h.Ctx.Output.Header("Content-Type", "text/xml; charset=utf-8")
			h.Ctx.WriteString(response)
		}
	} else {
		// 无回复消息时，返回空字符串告知微信无需回复
		h.Ctx.WriteString("")
	}

	log.Get().Infof("[WECHAT] Message handled | request_id=%s msg_type=%s response_size=%d duration=%v",
		requestID, msg.MsgType, responseLen, time.Since(startTime))

	// 微信消息处理必须阻止 Beego 自动渲染，避免污染响应
	h.StopRun()
}

// GetWechatConfig GET /wechat/config 获取配置信息
// 注意：Token / EncodingAESKey 为敏感信息，脱敏返回（仅展示前 4 位）
func (h *Handler) GetWechatConfig() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	userID := h.GetUserID()

	log.DebugEntry("GetWechatConfig called").
		WithField("request_id", requestID).
		WithField("client_ip", clientIP).
		Log()

	svc := wechat_core.GetWechatService()
	config := svc.GetConfigInfo()

	// 敏感字段脱敏：Token / AESKey 仅展示前 4 位，其余用 * 替换
	safeConfig := &wechat_core.ConfigInfo{
		AppID:          config.AppID,
		Token:          maskSecret(config.Token),
		EncodingAESKey: maskSecret(config.EncodingAESKey),
		SafeMode:       config.SafeMode,
	}

	log.InfoEntry("GetWechatConfig completed").
		WithField("request_id", requestID).
		WithField("client_ip", clientIP).
		WithField("user_id", userID).
		WithField("config_keys", getConfigKeys(config)).
		WithField("duration", time.Since(startTime).String()).
		Log()

	h.Success(safeConfig)
}

// getConfigKeys 获取配置键列表
func getConfigKeys(config *wechat_core.ConfigInfo) []string {
	if config == nil {
		return []string{}
	}
	keys := []string{"AppID", "Token", "SafeMode"}
	if config.EncodingAESKey != "" {
		keys = append(keys, "EncodingAESKey")
	}
	return keys
}

// maskSecret 脱敏处理：长度 <= 4 时全掩码，否则只展示前 4 位
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return s[:4] + strings.Repeat("*", len(s)-4)
}

// GetCallbackIP 获取微信回调IP
// GET /wechat/server/ip
func (h *Handler) GetCallbackIP() {
	svc := server.GetServerService()

	// 先尝试从微信API获取最新数据
	ipList, err := svc.FetchAndSaveCallbackIP()
	if err != nil {
		// 微信API不可用时，降级返回本地数据
		localIPs, localErr := svc.GetLocalCallbackIP()
		if localErr != nil {
			h.Fail(http.StatusInternalServerError, "获取回调IP失败: "+err.Error())
			return
		}
		h.Success(CallbackIPResponse{
			IPList:  localIPs,
			Count:   len(localIPs),
			Source:  "local",
			Message: "微信API不可用，返回本地缓存数据",
		})
		return
	}
	h.Success(CallbackIPResponse{
		IPList: ipList,
		Count:  len(ipList),
		Source: "wechat_api",
	})
}

// GetLocalCallbackIP 获取本地存储的回调IP
// GET /wechat/server/ip/local
func (h *Handler) GetLocalCallbackIP() {
	svc := server.GetServerService()
	ips, err := svc.GetLocalCallbackIP()
	if err != nil {
		h.Fail(http.StatusInternalServerError, "获取本地回调IP失败: "+err.Error())
		return
	}
	h.Success(CallbackIPResponse{
		IPList: ips,
		Count:  len(ips),
		Source: "local",
	})
}

// GetLocalAPIIP 获取本地存储的API IP
// GET /wechat/server/ip/local/api
func (h *Handler) GetLocalAPIIP() {
	svc := server.GetServerService()
	ips, err := svc.GetLocalAPIIP()
	if err != nil {
		h.Fail(http.StatusInternalServerError, "获取本地API IP失败: "+err.Error())
		return
	}
	h.Success(CallbackIPResponse{
		IPList: ips,
		Count:  len(ips),
		Source: "local",
	})
}

// GetAllLocalIP 获取所有本地存储的IP
// GET /wechat/server/ip/local/all
func (h *Handler) GetAllLocalIP() {
	svc := server.GetServerService()
	ips, err := svc.GetAllLocalIPs()
	if err != nil {
		h.Fail(http.StatusInternalServerError, "获取本地IP列表失败: "+err.Error())
		return
	}
	h.Success(CallbackIPResponse{
		IPList: ips,
		Count:  len(ips),
		Source: "local",
	})
}

// RefreshCallbackIP 刷新回调IP
// POST /wechat/server/ip/refresh
func (h *Handler) RefreshCallbackIP() {
	svc := server.GetServerService()

	// 先尝试从微信API刷新
	ipList, err := svc.FetchAndSaveCallbackIP()
	if err != nil {
		// 微信API不可用时，返回本地数据
		localIPs, localErr := svc.GetLocalCallbackIP()
		if localErr != nil {
			h.Fail(http.StatusInternalServerError, "刷新回调IP失败: "+err.Error())
			return
		}
		h.Success(CallbackIPResponse{
			IPList:    localIPs,
			Count:     len(localIPs),
			Source:    "local",
			Message:   "微信API不可用，返回本地缓存数据",
			Refreshed: time.Now().Format("2006-01-02 15:04:05"),
		})
		return
	}
	h.Success(CallbackIPResponse{
		IPList:    ipList,
		Count:     len(ipList),
		Source:    "wechat_api",
		Message:   "回调IP已刷新",
		Refreshed: time.Now().Format("2006-01-02 15:04:05"),
	})
}

// CleanupOldIPs 清理旧IP记录
// DELETE /wechat/server/ip/cleanup
func (h *Handler) CleanupOldIPs() {
	days, _ := h.GetInt("days", 30)
	if days <= 0 {
		days = 30
	}

	svc := server.GetServerService()
	count, err := svc.DeleteOldIPs(days)
	if err != nil {
		h.Fail(http.StatusInternalServerError, "清理IP记录失败: "+err.Error())
		return
	}
	h.Success(CleanupIPsResponse{
		DeletedCount: count,
		Days:         days,
	})
}

// ConvertOpenID 转换OpenID
// POST /wechat/openid/convert
func (h *Handler) ConvertOpenID() {
	h.Fail(501, "功能开发中")
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	redisOK := cache.IsRedisEnabled()
	dbOK := database.IsDatabaseEnabled()
	storageOK := storage.IsStorageEnabled()
	mqOK := mq.IsMQEnabled()

	accountTypeMgr := wechat.GetAccountTypeManager()

	log.DebugEntry("HealthCheck completed").
		WithField("request_id", requestID).
		WithField("client_ip", clientIP).
		WithField("redis_connected", redisOK).
		WithField("db_connected", dbOK).
		WithField("storage_connected", storageOK).
		WithField("mq_connected", mqOK).
		WithField("account_type", accountTypeMgr.GetAccountType()).
		WithField("duration", time.Since(startTime).String()).
		Log()

	h.Success(HealthCheckResponse{
		Status:        "healthy",
		Service:       "wechat-mp-framework",
		Redis:         ServiceStatus{Connected: redisOK},
		Database:      ServiceStatus{Connected: dbOK},
		Storage:       ServiceStatus{Connected: storageOK},
		MQ:            ServiceStatus{Connected: mqOK},
		WechatAccount: accountTypeMgr.GetAccountTypeInfo(),
	})
}

// publishToMQ 将微信消息异步发布到 MQ，由消费者持久化到 wechat_message 表
func (h *Handler) publishToMQ(msg *wechat_core.WechatReceivedMessage) {
	mqSvc := mq.GetMQService()
	if mqSvc == nil {
		log.Warn("MQService: publish skipped, service unavailable | type=%s from=%s to=%s",
			msg.MsgType, msg.FromUserName, msg.ToUserName)
		return
	}

	var channel string
	var payload *mq.MessagePayload

	switch msg.MsgType {
	case "text":
		channel = mq.ChannelText
		payload = &mq.MessagePayload{
			Type: "text", FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			Content: msg.Content, MsgID: msg.MsgId, Timestamp: msg.CreateTime,
		}
	case "image":
		channel = mq.ChannelImage
		payload = &mq.MessagePayload{
			Type: "image", FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			MediaID: msg.MediaId, PicURL: msg.PicUrl, MsgID: msg.MsgId,
			Timestamp: msg.CreateTime,
		}
	case "voice":
		channel = mq.ChannelVoice
		payload = &mq.MessagePayload{
			Type: "voice", FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			MediaID: msg.MediaId, MsgID: msg.MsgId, Timestamp: msg.CreateTime,
		}
	case "video", "shortvideo":
		channel = mq.ChannelVideo
		payload = &mq.MessagePayload{
			Type: msg.MsgType, FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			MediaID: msg.MediaId, ThumbMediaID: msg.ThumbMediaId, MsgID: msg.MsgId,
			Timestamp: msg.CreateTime,
		}
	case "event":
		channel = mq.ChannelEventClick
		switch msg.Event {
		case "subscribe":
			channel = mq.ChannelEventSub
		case "unsubscribe":
			channel = mq.ChannelEventUnsub
		}
		payload = &mq.MessagePayload{
			Type: "event", EventType: msg.Event, FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			EventKey: msg.EventKey, MsgID: msg.MsgId, Timestamp: msg.CreateTime,
			Status: msg.Status,
		}
	case "location":
		channel = mq.ChannelText
		payload = &mq.MessagePayload{
			Type: "location", FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			Content: msg.Label, MsgID: msg.MsgId, Timestamp: msg.CreateTime,
		}
	default:
		channel = mq.ChannelText
		payload = &mq.MessagePayload{
			Type: msg.MsgType, FromUser: msg.FromUserName, ToUser: msg.ToUserName,
			MsgID: msg.MsgId, Timestamp: msg.CreateTime,
		}
	}

	if err := mqSvc.Publish(channel, payload); err != nil {
		log.Error("MQService: publish failed | channel=%s type=%s from=%s to=%s msg_id=%s error=%v",
			channel, payload.Type, payload.FromUser, payload.ToUser, payload.MsgID, err)
	}
}

// handleQRCodeScan 处理带参数二维码扫码事件（异步，不影响微信 5 秒回复时限）
func (h *Handler) handleQRCodeScan(msg *wechat_core.WechatReceivedMessage) {
	if msg.MsgType != "event" {
		return
	}

	// 只有携带 Ticket 的 subscribe/SCAN 事件才是二维码扫码
	if msg.Ticket == "" {
		return
	}

	qrSvc := qrcode.GetQRCodeService()

	// 通过 ticket 查找对应二维码
	qr, err := qrSvc.GetQRCodeByTicket(msg.Ticket)
	if err != nil {
		log.Warn("QRCode: scan event ignored, ticket not found | ticket=%s openid=%s",
			msg.Ticket, msg.FromUserName)
		return
	}

	eventType := msg.Event
	if eventType != "subscribe" && eventType != "SCAN" {
		return
	}

	if err := qrSvc.MarkQRAsUsed(qr); err != nil {
		log.Error("QRCode: failed to mark as used | qrcode_id=%d openid=%s error=%v",
			qr.ID, msg.FromUserName, err)
		return
	}

	if err := qrSvc.RecordScanLogWithQR(qr, msg.FromUserName, eventType); err != nil {
		log.Error("QRCode: failed to record scan log | qrcode_id=%d openid=%s event=%s error=%v",
			qr.ID, msg.FromUserName, eventType, err)
	}
}
