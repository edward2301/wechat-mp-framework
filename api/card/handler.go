// Package card 卡券管理控制器
package card

import (
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/card"
	"wechat-beego-framework/pkg/log"
)

// Handler 卡券管理控制器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建卡券管理处理器
func NewHandler() *Handler {
	return &Handler{}
}

// CreateCard 创建卡券
// POST /wechat/card/create
func (h *Handler) CreateCard() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	var req CreateCardRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[CARD] CreateCard: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := card.GetCardService()
	cardID, err := svc.CreateCard(&card.CreateCardRequest{
		CardType: req.CardType,
		CardInfo: req.CardInfo,
	})
	if err != nil {
		log.Get().Errorf("[CARD] CreateCard: create failed | requestID=%s clientIP=%s card_type=%s error=%v",
			requestID, clientIP, req.CardType, err)
		h.Fail(2001, "create card failed: "+err.Error())
		return
	}

	log.Get().Infof("[CARD] CreateCard: success | requestID=%s clientIP=%s card_id=%s duration=%v",
		requestID, clientIP, cardID, time.Since(startTime))
	h.Success(CreateCardResponse{CardID: cardID})
}

// GetCard 获取卡券详情
// GET /wechat/card/:id
func (h *Handler) GetCard() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	cardID := h.GetString(":id")
	if cardID == "" {
		h.Fail(400, "card_id is required")
		return
	}

	svc := card.GetCardService()
	cardData, err := svc.GetCard(cardID)
	if err != nil {
		log.Get().Errorf("[CARD] GetCard: failed | requestID=%s clientIP=%s card_id=%s error=%v",
			requestID, clientIP, cardID, err)
		h.Fail(2001, "get card failed: "+err.Error())
		return
	}

	log.Get().Infof("[CARD] GetCard: success | requestID=%s clientIP=%s card_id=%s duration=%v",
		requestID, clientIP, cardID, time.Since(startTime))
	h.Success(cardData)
}

// DeleteCard 删除卡券
// DELETE /wechat/card/:id
func (h *Handler) DeleteCard() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	cardID := h.GetString(":id")
	if cardID == "" {
		h.Fail(400, "card_id is required")
		return
	}

	svc := card.GetCardService()
	if err := svc.DeleteCard(cardID); err != nil {
		log.Get().Errorf("[CARD] DeleteCard: failed | requestID=%s clientIP=%s card_id=%s error=%v",
			requestID, clientIP, cardID, err)
		h.Fail(2001, "delete card failed: "+err.Error())
		return
	}

	log.Get().Infof("[CARD] DeleteCard: success | requestID=%s clientIP=%s card_id=%s duration=%v",
		requestID, clientIP, cardID, time.Since(startTime))
	h.SuccessMsg("card deleted")
}

// ConsumeCardCode 核销卡券
// POST /wechat/card/consume
func (h *Handler) ConsumeCardCode() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	var req ConsumeCardCodeRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[CARD] ConsumeCardCode: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := card.GetCardService()
	openid, err := svc.ConsumeCardCode(req.Code, req.CardID)
	if err != nil {
		log.Get().Errorf("[CARD] ConsumeCardCode: failed | requestID=%s clientIP=%s code=%s card_id=%s error=%v",
			requestID, clientIP, req.Code, req.CardID, err)
		h.Fail(2001, "consume card code failed: "+err.Error())
		return
	}

	log.Get().Infof("[CARD] ConsumeCardCode: success | requestID=%s clientIP=%s code=%s card_id=%s openid=%s duration=%v",
		requestID, clientIP, req.Code, req.CardID, openid, time.Since(startTime))
	h.Success(ConsumeCardCodeResponse{OpenID: openid})
}

// GetUserCardList 获取用户卡券列表
// POST /wechat/card/user/list
func (h *Handler) GetUserCardList() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	var req GetUserCardListRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[CARD] GetUserCardList: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := card.GetCardService()
	cardList, err := svc.GetUserCardList(req.OpenID, req.CardID)
	if err != nil {
		log.Get().Errorf("[CARD] GetUserCardList: failed | requestID=%s clientIP=%s openid=%s error=%v",
			requestID, clientIP, req.OpenID, err)
		h.Fail(2001, "get user card list failed: "+err.Error())
		return
	}

	items := make([]UserCardItem, 0, len(cardList))
	for _, c := range cardList {
		items = append(items, UserCardItem{
			Code:   c.Code,
			CardID: c.CardID,
		})
	}

	log.Get().Infof("[CARD] GetUserCardList: success | requestID=%s clientIP=%s openid=%s count=%d duration=%v",
		requestID, clientIP, req.OpenID, len(items), time.Since(startTime))
	h.Success(GetUserCardListResponse{CardList: items})
}
