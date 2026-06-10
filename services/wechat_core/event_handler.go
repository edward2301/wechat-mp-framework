package wechat_core

import (
	"wechat-beego-framework/internal/wechat/location"
	"wechat-beego-framework/pkg/log"
)

// ============================================================
// 微信事件处理器
// ============================================================

// EventHandler 事件处理器接口
type EventHandler interface {
	Handle(msg *WechatReceivedMessage) string
}

// SubscribeEventHandler 关注事件处理器
type SubscribeEventHandler struct{}

func (h *SubscribeEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("User %s subscribed", msg.FromUserName)

	description := "感谢您的关注！我们将为您提供优质服务。"
	if msg.Ticket != "" && validateQRCodeTicket != nil {
		if qrCode, err := validateQRCodeTicket(msg.Ticket); err != nil {
			description = "感谢您的关注！您扫描的二维码已失效，请使用最新二维码。"
		} else if qrCode != nil && onQRCodeScanned != nil {
			onQRCodeScanned(qrCode, msg.FromUserName, "subscribe")
		}
	}

	articles := []NewsArticle{
		{
			Title:       "欢迎关注",
			Description: description,
			PicUrl:      "",
			Url:         "",
		},
	}
	return BuildNewsReply(msg.FromUserName, msg.ToUserName, articles)
}

// UnsubscribeEventHandler 取消关注事件处理器
type UnsubscribeEventHandler struct{}

func (h *UnsubscribeEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("User %s unsubscribed", msg.FromUserName)
	return ""
}

// ScanEventHandler 扫码事件处理器
type ScanEventHandler struct{}

func (h *ScanEventHandler) Handle(msg *WechatReceivedMessage) string {
	eventKey := msg.EventKey
	log.Info("User %s scanned QR code, EventKey: %s, Ticket: %s",
		msg.FromUserName, eventKey, msg.Ticket)

	// 校验二维码是否仍有效（防止二维码删除后旧码仍被扫码）
	if msg.Ticket != "" && validateQRCodeTicket != nil {
		if qrCode, err := validateQRCodeTicket(msg.Ticket); err != nil {
			return BuildTextReply(msg.FromUserName, msg.ToUserName,
				"该二维码已失效")
		} else if qrCode != nil && onQRCodeScanned != nil {
			onQRCodeScanned(qrCode, msg.FromUserName, "SCAN")
		}
	}

	return BuildTextReply(msg.FromUserName, msg.ToUserName,
		"扫码成功，场景值: "+eventKey)
}

// LocationEventHandler 上报地理位置事件处理器
type LocationEventHandler struct{}

func (h *LocationEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("User %s reported location: Lat=%.6f, Lng=%.6f, Precision=%.6f",
		msg.FromUserName, msg.Latitude, msg.Longitude, msg.Precision)

	locSvc := location.GetLocationService()
	if _, err := locSvc.SaveLocationFromEvent(msg.FromUserName, msg.Latitude, msg.Longitude, msg.Precision); err != nil {
		log.Warn("Failed to save location from event for %s: %v", msg.FromUserName, err)
	}
	return ""
}

// ClickEventHandler 菜单点击事件处理器
type ClickEventHandler struct{}

func (h *ClickEventHandler) Handle(msg *WechatReceivedMessage) string {
	eventKey := msg.EventKey
	log.Info("User %s clicked menu, EventKey: %s", msg.FromUserName, eventKey)

	switch eventKey {
	case "MENU_ABOUT":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"关于我们：我们致力于提供优质服务！")
	case "MENU_CONTACT":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"客服微信：service_wechat\n工作时间：周一至周五 9:00-18:00")
	case "MENU_HELP":
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"回复以下关键词获取服务：\n1 - 查看功能介绍\n2 - 联系客服\n3 - 关于我们")
	default:
		return BuildTextReply(msg.FromUserName, msg.ToUserName,
			"您点击了菜单: "+eventKey)
	}
}

// ViewEventHandler 菜单跳转事件处理器
type ViewEventHandler struct{}

func (h *ViewEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("User %s viewed menu URL, EventKey: %s", msg.FromUserName, msg.EventKey)
	return ""
}

// TemplatesendjobfinishEventHandler 模板消息发送结果事件处理器
type TemplatesendjobfinishEventHandler struct{}

func (h *TemplatesendjobfinishEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Info("Template message send result for user %s: Status=%s, MsgId=%s",
		msg.FromUserName, msg.Status, msg.MsgId)
	return ""
}

// DefaultEventHandler 默认事件处理器
type DefaultEventHandler struct{}

func (h *DefaultEventHandler) Handle(msg *WechatReceivedMessage) string {
	log.Warn("Unhandled event type: %s from %s, EventKey: %s", msg.Event, msg.FromUserName, msg.EventKey)
	return ""
}
