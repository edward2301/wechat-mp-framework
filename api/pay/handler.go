// Package pay 支付管理控制器
package pay

import (
	"fmt"
	"io"
	"time"

	"wechat-beego-framework/api/common"
	paySvc "wechat-beego-framework/internal/wechat/pay"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
)

// Handler 支付管理控制器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建支付管理处理器
func NewHandler() *Handler {
	return &Handler{}
}

// CreateOrder 统一下单
// POST /wechat/pay/unifiedorder
func (h *Handler) CreateOrder() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-统一下单") {
		return
	}

	var req CreateOrderRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] CreateOrder: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	spbillIP := req.SpbillIP
	if spbillIP == "" {
		spbillIP = clientIP
	}

	result, err := svc.UnifiedOrder(&paySvc.UnifiedOrderRequest{
		Body:           req.Body,
		OutTradeNo:     req.OutTradeNo,
		TotalFee:       req.TotalFee,
		OpenID:         req.OpenID,
		TradeType:      req.TradeType,
		SpbillCreateIP: spbillIP,
		SignType:       req.SignType,
	})
	if err != nil {
		log.Get().Errorf("[PAY] CreateOrder: unified order failed | requestID=%s clientIP=%s out_trade_no=%s error=%v",
			requestID, clientIP, req.OutTradeNo, err)
		h.Fail(2002, "unified order failed: "+err.Error())
		return
	}

	var jsapiConfig *JSAPIConfigDTO
	if result.JSAPIConfig != nil {
		jsapiConfig = &JSAPIConfigDTO{
			AppID:     result.JSAPIConfig.AppID,
			TimeStamp: result.JSAPIConfig.TimeStamp,
			NonceStr:  result.JSAPIConfig.NonceStr,
			Package:   result.JSAPIConfig.Package,
			SignType:  result.JSAPIConfig.SignType,
			PaySign:   result.JSAPIConfig.PaySign,
		}
	}

	log.Get().Infof("[PAY] CreateOrder: success | requestID=%s clientIP=%s out_trade_no=%s prepay_id=%s duration=%v",
		requestID, clientIP, req.OutTradeNo, result.PrepayID, time.Since(startTime))
	h.Success(CreateOrderResponse{
		PrepayID:    result.PrepayID,
		TradeType:   result.TradeType,
		CodeURL:     result.CodeURL,
		JSAPIConfig: jsapiConfig,
	})
}

// QueryOrder 查询订单
// GET /wechat/pay/order/:out_trade_no
func (h *Handler) QueryOrder() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-查询订单") {
		return
	}

	outTradeNo := h.GetString(":out_trade_no")
	if outTradeNo == "" {
		h.Fail(400, "out_trade_no is required")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.QueryOrder(outTradeNo)
	if err != nil {
		log.Get().Errorf("[PAY] QueryOrder: failed | requestID=%s clientIP=%s out_trade_no=%s error=%v",
			requestID, clientIP, outTradeNo, err)
		h.Fail(2002, "query order failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] QueryOrder: success | requestID=%s clientIP=%s out_trade_no=%s trade_state=%s duration=%v",
		requestID, clientIP, outTradeNo, result.TradeState, time.Since(startTime))
	h.Success(QueryOrderResponse{
		TradeState:    result.TradeState,
		TradeStateDes: result.TradeStateDes,
		OpenID:        result.OpenID,
	})
}

// CloseOrder 关闭订单
// POST /wechat/pay/close
func (h *Handler) CloseOrder() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-关闭订单") {
		return
	}

	var req CloseOrderRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] CloseOrder: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	if err := svc.CloseOrder(req.OutTradeNo); err != nil {
		log.Get().Errorf("[PAY] CloseOrder: failed | requestID=%s clientIP=%s out_trade_no=%s error=%v",
			requestID, clientIP, req.OutTradeNo, err)
		h.Fail(2002, "close order failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] CloseOrder: success | requestID=%s clientIP=%s out_trade_no=%s duration=%v",
		requestID, clientIP, req.OutTradeNo, time.Since(startTime))
	h.SuccessMsg("order closed")
}

// HandleNotify 支付回调通知
// POST /wechat/pay/notify
func (h *Handler) HandleNotify() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()

	body, err := io.ReadAll(h.Ctx.Request.Body)
	if err != nil {
		log.Get().Errorf("[PAY] HandleNotify: read body failed | requestID=%s error=%v", requestID, err)
		h.Ctx.WriteString(string(paySvc.GetPayService().BuildNotifyFailResponse("read body failed")))
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.HandleNotify(body)
	if err != nil {
		log.Get().Errorf("[PAY] HandleNotify: process failed | requestID=%s error=%v", requestID, err)
		h.Ctx.WriteString(string(svc.BuildNotifyFailResponse(err.Error())))
		return
	}

	log.Get().Infof("[PAY] HandleNotify: success | requestID=%s out_trade_no=%s transaction_id=%s duration=%v",
		requestID, result.OutTradeNo, result.TransactionID, time.Since(startTime))
	h.Ctx.WriteString(string(svc.BuildNotifySuccessResponse()))
}

// Refund 申请退款
// POST /wechat/pay/refund
func (h *Handler) Refund() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-退款") {
		return
	}

	var req RefundRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] Refund: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.Refund(&paySvc.RefundRequest{
		OutTradeNo:  req.OutTradeNo,
		OutRefundNo: req.OutRefundNo,
		TotalFee:    req.TotalFee,
		RefundFee:   req.RefundFee,
		NotifyURL:   req.NotifyURL,
	})
	if err != nil {
		log.Get().Errorf("[PAY] Refund: failed | requestID=%s clientIP=%s out_trade_no=%s error=%v",
			requestID, clientIP, req.OutTradeNo, err)
		h.Fail(2002, "refund failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] Refund: success | requestID=%s clientIP=%s out_trade_no=%s refund_id=%s duration=%v",
		requestID, clientIP, req.OutTradeNo, result.RefundID, time.Since(startTime))
	h.Success(RefundResponse{
		TransactionID: result.TransactionID,
		OutTradeNo:    result.OutTradeNo,
		OutRefundNo:   result.OutRefundNo,
		RefundID:      result.RefundID,
		RefundFee:     result.RefundFee,
		TotalFee:      result.TotalFee,
	})

	// 异步发布退款成功通知（通过 MQ 发送模板消息）
	go func(outTradeNo, refundID string, refundFee, totalFee int) {
		mqSvc := mq.GetMQService()
		if mqSvc == nil || !mq.IsMQEnabled() {
			log.Get().Warnf("[PAY] Refund: MQ not available, skip notification | out_trade_no=%s", outTradeNo)
			return
		}

		// 查询订单获取 openid
		var order models.WechatPayOrder
		o := database.GetORM()
		if o == nil {
			log.Get().Warnf("[PAY] Refund: ORM not available for notification | out_trade_no=%s", outTradeNo)
			return
		}
		if err := o.QueryTable(new(models.WechatPayOrder)).Filter("out_trade_no", outTradeNo).One(&order); err != nil {
			log.Get().Warnf("[PAY] Refund: failed to query order for notification | out_trade_no=%s err=%v", outTradeNo, err)
			return
		}

		if order.OpenID == "" {
			log.Get().Warnf("[PAY] Refund: order has no openid | out_trade_no=%s", outTradeNo)
			return
		}

		extra := map[string]interface{}{
			"biz_subtype":    "refund_success",
			"transaction_id": result.TransactionID,
			"refund_fee":     fmt.Sprintf("%d", refundFee),
			"total_fee":      fmt.Sprintf("%d", totalFee),
		}
		if err := mqSvc.PublishPayNotify(outTradeNo, result.TransactionID, order.OpenID, extra); err != nil {
			log.Get().Errorf("[PAY] Refund: publish pay notify failed | out_trade_no=%s err=%v", outTradeNo, err)
		} else {
			log.Get().Infof("[PAY] Refund: async notification published | out_trade_no=%s openid=%s",
				outTradeNo, order.OpenID)
		}
	}(req.OutTradeNo, result.RefundID, req.RefundFee, req.TotalFee)
}

// QueryRefund 查询退款
// POST /wechat/pay/refund/query
func (h *Handler) QueryRefund() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-查询退款") {
		return
	}

	var req QueryRefundRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] QueryRefund: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.QueryRefund(req.OutTradeNo)
	if err != nil {
		log.Get().Errorf("[PAY] QueryRefund: failed | requestID=%s clientIP=%s out_trade_no=%s error=%v",
			requestID, clientIP, req.OutTradeNo, err)
		h.Fail(2002, "query refund failed: "+err.Error())
		return
	}

	items := make([]RefundItem, 0, len(result.Refunds))
	for _, r := range result.Refunds {
		items = append(items, RefundItem{
			OutRefundNo:  r.OutRefundNo,
			RefundID:     r.RefundID,
			RefundFee:    r.RefundFee,
			RefundStatus: r.RefundStatus,
		})
	}

	log.Get().Infof("[PAY] QueryRefund: success | requestID=%s clientIP=%s out_trade_no=%s refund_count=%d duration=%v",
		requestID, clientIP, req.OutTradeNo, result.RefundCount, time.Since(startTime))
	h.Success(QueryRefundResponse{
		TransactionID: result.TransactionID,
		OutTradeNo:    result.OutTradeNo,
		RefundCount:   result.RefundCount,
		Refunds:       items,
	})
}

// Transfer 企业付款到零钱
// POST /wechat/pay/transfer
func (h *Handler) Transfer() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-企业付款") {
		return
	}

	var req TransferRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] Transfer: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	spbillIP := req.SpbillIP
	if spbillIP == "" {
		spbillIP = clientIP
	}

	result, err := svc.Transfer(&paySvc.TransferRequest{
		PartnerTradeNo: req.PartnerTradeNo,
		OpenID:         req.OpenID,
		Amount:         req.Amount,
		Desc:           req.Desc,
		CheckName:      req.CheckName,
		ReUserName:     req.ReUserName,
		SpbillCreateIP: spbillIP,
	})
	if err != nil {
		log.Get().Errorf("[PAY] Transfer: failed | requestID=%s clientIP=%s partner_trade_no=%s error=%v",
			requestID, clientIP, req.PartnerTradeNo, err)
		h.Fail(2002, "transfer failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] Transfer: success | requestID=%s clientIP=%s partner_trade_no=%s payment_no=%s duration=%v",
		requestID, clientIP, result.PartnerTradeNo, result.PaymentNo, time.Since(startTime))
	h.Success(TransferResponse{
		PartnerTradeNo: result.PartnerTradeNo,
		PaymentNo:      result.PaymentNo,
		PaymentTime:    result.PaymentTime,
	})
}

// QueryTransfer 查询企业付款
// POST /wechat/pay/transfer/query
func (h *Handler) QueryTransfer() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-查询企业付款") {
		return
	}

	var req QueryTransferRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] QueryTransfer: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.QueryTransfer(req.PartnerTradeNo)
	if err != nil {
		log.Get().Errorf("[PAY] QueryTransfer: failed | requestID=%s clientIP=%s partner_trade_no=%s error=%v",
			requestID, clientIP, req.PartnerTradeNo, err)
		h.Fail(2002, "query transfer failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] QueryTransfer: success | requestID=%s clientIP=%s partner_trade_no=%s status=%s duration=%v",
		requestID, clientIP, req.PartnerTradeNo, result.Status, time.Since(startTime))
	h.Success(QueryTransferResponse{
		Status:         result.Status,
		OpenID:         result.OpenID,
		TransferTime:   result.TransferTime,
		TransferAmount: result.TransferAmount,
		TransferRemark: result.TransferRemark,
		PaymentNo:      result.PaymentNo,
		PartnerTradeNo: result.PartnerTradeNo,
	})
}

// ProfitSharing 请求单次分账
// POST /wechat/pay/profitsharing
func (h *Handler) ProfitSharing() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-分账") {
		return
	}

	var req ProfitSharingRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] ProfitSharing: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	receivers := make([]paySvc.ProfitSharingReceiver, 0, len(req.Receivers))
	for _, r := range req.Receivers {
		receivers = append(receivers, paySvc.ProfitSharingReceiver{
			Type:        r.Type,
			Account:     r.Account,
			Amount:      r.Amount,
			Description: r.Description,
		})
	}

	result, err := svc.ProfitSharing(&paySvc.ProfitSharingRequest{
		TransactionID: req.TransactionID,
		OutOrderNo:    req.OutOrderNo,
		Receivers:     receivers,
	})
	if err != nil {
		log.Get().Errorf("[PAY] ProfitSharing: failed | requestID=%s clientIP=%s transaction_id=%s out_order_no=%s error=%v",
			requestID, clientIP, req.TransactionID, req.OutOrderNo, err)
		h.Fail(2002, "profit sharing failed: "+err.Error())
		return
	}

	respReceivers := make([]ProfitSharingReceiverDTO, 0, len(result.Receivers))
	for _, r := range result.Receivers {
		respReceivers = append(respReceivers, ProfitSharingReceiverDTO{
			Type:        r.Type,
			Account:     r.Account,
			Amount:      r.Amount,
			Description: r.Description,
		})
	}

	log.Get().Infof("[PAY] ProfitSharing: success | requestID=%s clientIP=%s transaction_id=%s out_order_no=%s order_id=%s duration=%v",
		requestID, clientIP, result.TransactionID, result.OutOrderNo, result.OrderID, time.Since(startTime))
	h.Success(ProfitSharingResponse{
		TransactionID: result.TransactionID,
		OutOrderNo:    result.OutOrderNo,
		OrderID:       result.OrderID,
		Receivers:     respReceivers,
	})
}

// QueryProfitSharing 查询分账结果
// POST /wechat/pay/profitsharing/query
func (h *Handler) QueryProfitSharing() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-查询分账") {
		return
	}

	var req QueryProfitSharingRequest
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] QueryProfitSharing: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.QueryProfitSharing(req.TransactionID, req.OutOrderNo)
	if err != nil {
		log.Get().Errorf("[PAY] QueryProfitSharing: failed | requestID=%s clientIP=%s transaction_id=%s out_order_no=%s error=%v",
			requestID, clientIP, req.TransactionID, req.OutOrderNo, err)
		h.Fail(2002, "query profit sharing failed: "+err.Error())
		return
	}

	respReceivers := make([]ProfitSharingReceiverDTO, 0, len(result.Receivers))
	for _, r := range result.Receivers {
		respReceivers = append(respReceivers, ProfitSharingReceiverDTO{
			Type:        r.Type,
			Account:     r.Account,
			Amount:      r.Amount,
			Description: r.Description,
		})
	}

	log.Get().Infof("[PAY] QueryProfitSharing: success | requestID=%s clientIP=%s transaction_id=%s out_order_no=%s status=%s duration=%v",
		requestID, clientIP, result.TransactionID, result.OutOrderNo, result.Status, time.Since(startTime))
	h.Success(QueryProfitSharingResponse{
		TransactionID: result.TransactionID,
		OutOrderNo:    result.OutOrderNo,
		OrderID:       result.OrderID,
		Status:        result.Status,
		CloseReason:   result.CloseReason,
		Amount:        result.Amount,
		Receivers:     respReceivers,
	})
}

// AddProfitSharingReceiver 添加分账接收方
// POST /wechat/pay/profitsharing/receiver/add
func (h *Handler) AddProfitSharingReceiver() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-添加分账接收方") {
		return
	}

	var req AddReceiverRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] AddProfitSharingReceiver: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.AddProfitSharingReceiver(&paySvc.AddReceiverRequest{
		Receiver: &paySvc.ProfitSharingReceiverConfig{
			Type:         req.Receiver.Type,
			Account:      req.Receiver.Account,
			Name:         req.Receiver.Name,
			RelationType: req.Receiver.RelationType,
		},
	})
	if err != nil {
		log.Get().Errorf("[PAY] AddProfitSharingReceiver: failed | requestID=%s clientIP=%s type=%s account=%s error=%v",
			requestID, clientIP, req.Receiver.Type, req.Receiver.Account, err)
		h.Fail(2002, "add profit sharing receiver failed: "+err.Error())
		return
	}

	respReceiver := &ProfitSharingReceiverConfigDTO{
		Type:         result.Receiver.Type,
		Account:      result.Receiver.Account,
		Name:         result.Receiver.Name,
		RelationType: result.Receiver.RelationType,
	}

	log.Get().Infof("[PAY] AddProfitSharingReceiver: success | requestID=%s clientIP=%s type=%s account=%s duration=%v",
		requestID, clientIP, result.Receiver.Type, result.Receiver.Account, time.Since(startTime))
	h.Success(AddReceiverResponseDTO{
		Receiver: respReceiver,
	})
}

// RemoveProfitSharingReceiver 删除分账接收方
// POST /wechat/pay/profitsharing/receiver/remove
func (h *Handler) RemoveProfitSharingReceiver() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-删除分账接收方") {
		return
	}

	var req RemoveReceiverRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] RemoveProfitSharingReceiver: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.RemoveProfitSharingReceiver(&paySvc.RemoveReceiverRequest{
		Receiver: &paySvc.ProfitSharingReceiverConfig{
			Type:         req.Receiver.Type,
			Account:      req.Receiver.Account,
			Name:         req.Receiver.Name,
			RelationType: req.Receiver.RelationType,
		},
	})
	if err != nil {
		log.Get().Errorf("[PAY] RemoveProfitSharingReceiver: failed | requestID=%s clientIP=%s type=%s account=%s error=%v",
			requestID, clientIP, req.Receiver.Type, req.Receiver.Account, err)
		h.Fail(2002, "remove profit sharing receiver failed: "+err.Error())
		return
	}

	respReceiver := &ProfitSharingReceiverConfigDTO{
		Type:         result.Receiver.Type,
		Account:      result.Receiver.Account,
		Name:         result.Receiver.Name,
		RelationType: result.Receiver.RelationType,
	}

	log.Get().Infof("[PAY] RemoveProfitSharingReceiver: success | requestID=%s clientIP=%s type=%s account=%s duration=%v",
		requestID, clientIP, result.Receiver.Type, result.Receiver.Account, time.Since(startTime))
	h.Success(RemoveReceiverResponseDTO{
		Receiver: respReceiver,
	})
}

// ProfitSharingReturn 分账回退
// POST /wechat/pay/profitsharing/return
func (h *Handler) ProfitSharingReturn() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !h.RequireServiceAccount("微信支付-分账回退") {
		return
	}

	var req ProfitSharingReturnRequestDTO
	if err := h.ParseJSON(&req); err != nil {
		log.Get().Warnf("[PAY] ProfitSharingReturn: parse request failed | requestID=%s clientIP=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "invalid request")
		return
	}

	svc := paySvc.GetPayService()
	result, err := svc.ProfitSharingReturn(&paySvc.ProfitSharingReturnRequest{
		OrderID:           req.OrderID,
		OutOrderNo:        req.OutOrderNo,
		OutReturnNo:       req.OutReturnNo,
		ReturnAccountType: req.ReturnAccountType,
		ReturnAccount:     req.ReturnAccount,
		ReturnAmount:      req.ReturnAmount,
		Description:       req.Description,
	})
	if err != nil {
		log.Get().Errorf("[PAY] ProfitSharingReturn: failed | requestID=%s clientIP=%s out_order_no=%s out_return_no=%s error=%v",
			requestID, clientIP, req.OutOrderNo, req.OutReturnNo, err)
		h.Fail(2002, "profit sharing return failed: "+err.Error())
		return
	}

	log.Get().Infof("[PAY] ProfitSharingReturn: success | requestID=%s clientIP=%s out_order_no=%s out_return_no=%s status=%s duration=%v",
		requestID, clientIP, result.OutOrderNo, result.OutReturnNo, result.Status, time.Since(startTime))
	h.Success(ProfitSharingReturnResponseDTO{
		OrderID:           result.OrderID,
		OutOrderNo:        result.OutOrderNo,
		OutReturnNo:       result.OutReturnNo,
		ReturnAccountType: result.ReturnAccountType,
		ReturnAccount:     result.ReturnAccount,
		ReturnAmount:      result.ReturnAmount,
		Status:            result.Status,
		Description:       result.Description,
	})
}
