// handler.go - 客服消息管理控制器
package customservice

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/customservice"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/mq"
)

// Handler 客服消息控制器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建客服消息处理器
func NewHandler() *Handler {
	return &Handler{}
}

// ============================================================
// 客服消息发送（走 MQ 异步）
// ============================================================

// SendMessage 发送客服消息（异步，通过 MQ 投递）
// POST /wechat/customservice/message/send
func (h *Handler) SendMessage() {
	if !h.RequireServiceAccount("客服消息") {
		return
	}

	var req SendMessageRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if req.ToUser == "" {
		h.Fail(400, "touser is required")
		return
	}
	if req.MsgType == "" {
		h.Fail(400, "msgtype is required")
		return
	}

	mqSvc := mq.GetMQService()
	if mqSvc == nil || !mq.IsMQEnabled() {
		// 降级为同步发送
		svc := customservice.GetCustomService()
		if err := svc.SendMessage(&customservice.SendMessageRequest{
			ToUser:  req.ToUser,
			MsgType: req.MsgType,
			Text:    buildCSContent(req),
		}); err != nil {
			log.Get().Errorf("[CS] SendMessage: sync failed | openid=%s msg_type=%s err=%v", req.ToUser, req.MsgType, err)
			h.Fail(500, "客服消息发送失败: "+err.Error())
			return
		}
		h.SuccessMsg("客服消息发送成功")
		return
	}

	// 构建内容
	content := map[string]interface{}{}
	switch req.MsgType {
	case customservice.MsgTypeText:
		content["content"] = req.Content
	case customservice.MsgTypeImage, customservice.MsgTypeVoice:
		content["media_id"] = req.MediaID
	}

	if err := mqSvc.PublishCSMsg(req.ToUser, req.MsgType, content); err != nil {
		log.Get().Errorf("[CS] SendMessage: MQ publish failed | openid=%s msg_type=%s err=%v", req.ToUser, req.MsgType, err)
		h.Fail(500, "消息队列发布失败: "+err.Error())
		return
	}

	log.Get().Infof("[CS] SendMessage: published to MQ | openid=%s msg_type=%s", req.ToUser, req.MsgType)
	h.SuccessMsg("客服消息已投递")
}

// SetTyping 设置客服输入状态（同步）
// POST /wechat/customservice/typing
func (h *Handler) SetTyping() {
	if !h.RequireServiceAccount("客服消息") {
		return
	}

	var req SetTypingRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if req.ToUser == "" {
		h.Fail(400, "touser is required")
		return
	}
	if req.Command == "" {
		req.Command = "Typing"
	}

	svc := customservice.GetCustomService()
	if err := svc.SetTyping(req.ToUser, req.Command); err != nil {
		h.Fail(500, "设置输入状态失败: "+err.Error())
		return
	}

	h.SuccessMsg("输入状态设置成功")
}

// ============================================================
// 客服账号管理（占位，后续完善）
// ============================================================

func (h *Handler) AddKfAccount()    { h.Fail(501, "功能开发中") }
func (h *Handler) UpdateKfAccount() { h.Fail(501, "功能开发中") }
func (h *Handler) DeleteKfAccount() { h.Fail(501, "功能开发中") }
func (h *Handler) GetKfList()       { h.Fail(501, "功能开发中") }
func (h *Handler) GetOnlineKfList() { h.Fail(501, "功能开发中") }
func (h *Handler) InviteWorker()    { h.Fail(501, "功能开发中") }
func (h *Handler) UploadHeadimg()   { h.Fail(501, "功能开发中") }

// ============================================================
// 会话控制（占位，后续完善）
// ============================================================

func (h *Handler) CreateSession()  { h.Fail(501, "功能开发中") }
func (h *Handler) CloseSession()   { h.Fail(501, "功能开发中") }
func (h *Handler) GetSession()     { h.Fail(501, "功能开发中") }
func (h *Handler) GetSessionList() { h.Fail(501, "功能开发中") }
func (h *Handler) GetWaitCase()    { h.Fail(501, "功能开发中") }
func (h *Handler) GetMsgList()     { h.Fail(501, "功能开发中") }

// ============================================================
// 辅助函数
// ============================================================

func buildCSContent(req SendMessageRequest) *customservice.TextContent {
	if req.MsgType == customservice.MsgTypeText {
		return &customservice.TextContent{Content: req.Content}
	}
	return nil
}
