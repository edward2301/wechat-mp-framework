package wechat_core

import (
	"strconv"

	"wechat-beego-framework/internal/wechat/keyword"
	"wechat-beego-framework/internal/wechat/location"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
)

// ============================================================
// 微信消息处理器
// ============================================================

// MessageHandler 消息处理器接口
type MessageHandler interface {
	Handle(msg *WechatReceivedMessage) string
}

// TextMessageHandler 文本消息处理器
type TextMessageHandler struct{}

// Handle 处理文本消息
func (h *TextMessageHandler) Handle(msg *WechatReceivedMessage) string {
	content := msg.Content

	// 优先从 Redis 关键词库匹配
	if keywordReply := matchKeywordReply(content); keywordReply != nil {
		return buildKeywordReply(msg, keywordReply)
	}

	// 硬编码的默认关键词
	switch content {
	case "帮助", "help", "Help", "HELP":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"欢迎使用！回复以下关键词获取服务：\n1 - 查看功能介绍\n2 - 联系客服\n3 - 关于我们")
	case "1":
		return BuildNewsReply(msg.FromUserName, msg.ToUserName, []NewsArticle{
			{
				Title:       "功能介绍",
				Description: "点击查看我们提供的全部功能",
				PicUrl:      "",
				Url:         "",
			},
		})
	case "2":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"客服微信：service_wechat\n工作时间：周一至周五 9:00-18:00")
	case "3":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"我们致力于提供优质服务！")
	default:
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"您发送的消息是: "+content+"\n回复\"帮助\"查看可用指令")
	}
}

// ImageMessageHandler 图片消息处理器
type ImageMessageHandler struct{}

func (h *ImageMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Received image from %s, PicUrl: %s, MediaId: %s", msg.FromUserName, msg.PicUrl, msg.MediaId)
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到您发送的图片，感谢分享！")
}

// VoiceMessageHandler 语音消息处理器
type VoiceMessageHandler struct{}

func (h *VoiceMessageHandler) Handle(msg *WechatReceivedMessage) string {
	recognition := msg.Recognition
	if recognition != "" {
		log.Info("Voice recognition result from %s: %s", msg.FromUserName, recognition)
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"语音识别结果: "+recognition)
	}
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到语音消息，感谢分享！")
}

// VideoMessageHandler 视频消息处理器
type VideoMessageHandler struct{}

func (h *VideoMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Received video from %s, MediaId: %s, ThumbMediaId: %s", msg.FromUserName, msg.MediaId, msg.ThumbMediaId)
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到视频消息，感谢分享！")
}

// ShortVideoMessageHandler 小视频消息处理器
type ShortVideoMessageHandler struct{}

func (h *ShortVideoMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Received short video from %s, MediaId: %s", msg.FromUserName, msg.MediaId)
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到小视频消息，感谢分享！")
}

// LocationMessageHandler 地理位置消息处理器
type LocationMessageHandler struct{}

func (h *LocationMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Received location from %s: X=%s, Y=%s, Scale=%s, Label=%s",
		msg.FromUserName, msg.LocationX, msg.LocationY, msg.Scale, msg.Label)

	locationX := parseFloat(msg.LocationX)
	locationY := parseFloat(msg.LocationY)
	scale := parseFloat(msg.Scale)

	locSvc := location.GetLocationService()
	if _, err := locSvc.SaveLocationFromMessage(msg.FromUserName, locationX, locationY, scale, msg.Label); err != nil {
		log.Warn("Failed to save location from message for %s: %v", msg.FromUserName, err)
	}

	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到您的位置: "+msg.Label)
}

// LinkMessageHandler 链接消息处理器
type LinkMessageHandler struct{}

func (h *LinkMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Received link from %s: Title=%s, Url=%s", msg.FromUserName, msg.Title, msg.Url)
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"已收到链接: "+msg.Title)
}

// DefaultMessageHandler 默认消息处理器
type DefaultMessageHandler struct{}

func (h *DefaultMessageHandler) Handle(msg *WechatReceivedMessage) string {
	log.Warn("Unhandled message type: %s from %s", msg.MsgType, msg.FromUserName)
	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"暂不支持该消息类型: "+msg.MsgType)
}

// toWechatMessageModel 将接收到的消息转换为数据库模型
func toWechatMessageModel(msg *WechatReceivedMessage) map[string]interface{} {
	return map[string]interface{}{
		"to_user_name":   msg.ToUserName,
		"from_user_name": msg.FromUserName,
		"create_time":    msg.CreateTime,
		"msg_type":       msg.MsgType,
		"content":        msg.Content,
		"msg_id":         msg.MsgId,
		"pic_url":        msg.PicUrl,
		"media_id":       msg.MediaId,
		"thumb_media_id": msg.ThumbMediaId,
		"format":         msg.Format,
		"recognition":    msg.Recognition,
		"location_x":     parseFloat(msg.LocationX),
		"location_y":     parseFloat(msg.LocationY),
		"scale":          parseFloat(msg.Scale),
		"label":          msg.Label,
		"title":          msg.Title,
		"description":    msg.Description,
		"url":            msg.Url,
		"event":          msg.Event,
		"event_key":      msg.EventKey,
		"ticket":         msg.Ticket,
		"latitude":       msg.Latitude,
		"longitude":      msg.Longitude,
		"precision":      msg.Precision,
		"status":         msg.Status,
	}
}

func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// matchKeywordReply 从 Redis 匹配关键词回复
func matchKeywordReply(content string) *models.KeywordReply {
	svc := keyword.GetKeywordService()
	reply := svc.MatchKeyword(content)
	if reply != nil {
		log.Info("Keyword auto-reply matched: content=%s, keyword=%s, replyType=%s, id=%d",
			content, reply.Keyword, reply.ReplyType, reply.ID)
	} else {
		log.Info("Keyword auto-reply NOT matched for content=%s, falling back to default", content)
	}
	return reply
}

// buildKeywordReply 根据关键词回复类型构建回复
func buildKeywordReply(msg *WechatReceivedMessage, reply *models.KeywordReply) string {
	switch reply.ReplyType {
	case "text":
		return BuildTextReply(msg.FromUserName, msg.ToUserName, reply.Content)
	case "news":
		return BuildNewsReply(msg.FromUserName, msg.ToUserName, []NewsArticle{
			{
				Title:       reply.Title,
				Description: reply.Description,
				PicUrl:      reply.PicURL,
				Url:         reply.URL,
			},
		})
	case "image":
		return BuildImageReply(msg.FromUserName, msg.ToUserName, reply.MediaID)
	case "voice":
		return BuildVoiceReply(msg.FromUserName, msg.ToUserName, reply.MediaID)
	case "video":
		return BuildVideoReply(msg.FromUserName, msg.ToUserName, reply.MediaID, reply.Title, reply.Description)
	default:
		return BuildTextReply(msg.FromUserName, msg.ToUserName, reply.Content)
	}
}
