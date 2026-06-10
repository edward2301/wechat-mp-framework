package invoice

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/invoice"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) SetBizAttr() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.SetBizAttr(req)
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
	svc := invoice.GetInvoiceService()
	result, err := svc.GetAuthData(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetAuthUrl() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.GetAuthUrl(req)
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
	svc := invoice.GetInvoiceService()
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
	svc := invoice.GetInvoiceService()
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
	svc := invoice.GetInvoiceService()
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
	svc := invoice.GetInvoiceService()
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
	svc := invoice.GetInvoiceService()
	result, err := svc.SetPDF(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) CreateCard() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.CreateCard(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) InsertCard() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.InsertCard(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetInvoiceInfo() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.GetInvoiceInfo(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateInvoiceStatus() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.UpdateInvoiceStatus(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateStatusBatch() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.UpdateStatusBatch(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetInvoiceBatch() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.GetInvoiceBatch(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetUserTitleUrl() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.GetUserTitleUrl(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetSelectTitleUrl() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.GetSelectTitleUrl(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ScanTitle() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := invoice.GetInvoiceService()
	result, err := svc.ScanTitle(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}
