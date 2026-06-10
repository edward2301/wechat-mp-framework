package nontax

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/nontax"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) GetBillAuthUrl() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.GetBillAuthUrl(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) CreateBillCard() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.CreateBillCard(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) InsertBill() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.InsertBill(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetAuthData() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.GetAuthData(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) RejectInsert() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.RejectInsert(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) SetUrl() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.SetUrl(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetPDF() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.GetPDF(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateStatus() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.UpdateStatus(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) SetPDF() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.SetPDF(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) QueryFee() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.QueryFee(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UnifiedOrder() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.UnifiedOrder(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) DownloadBill() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.DownloadBill(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) NotifyInconsistent() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.NotifyInconsistent(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) MockNotification() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.MockNotification(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) MockQueryFee() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.MockQueryFee(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) MicroPay() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.MicroPay(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetOrderList() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.GetOrderList(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Refund() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.Refund(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetOrder() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := nontax.GetNonTaxService()
	result, err := svc.GetOrder(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}
