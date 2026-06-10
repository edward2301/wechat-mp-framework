package store

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/store"
)

type Handler struct {
	common.BaseHandler
}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) GetMerchantCategory() {
	svc := store.GetStoreService()
	result, err := svc.GetMerchantCategory()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ApplyMerchant() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.ApplyMerchant(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetMerchantAuditInfo() {
	svc := store.GetStoreService()
	result, err := svc.GetMerchantAuditInfo()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ModifyMerchant() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.ModifyMerchant(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetDistrict() {
	svc := store.GetStoreService()
	result, err := svc.GetDistrict()
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) SearchMapPOI() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.SearchMapPOI(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) AddStore() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.AddStore(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetStoreInfo() {
	id := h.GetString(":id")
	svc := store.GetStoreService()
	result, err := svc.GetStoreInfo(id)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) GetStoreList() {
	offset, _ := h.GetInt("offset", 0)
	limit, _ := h.GetInt("limit", 20)
	svc := store.GetStoreService()
	result, err := svc.GetStoreList(offset, limit)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) DelStore() {
	id := h.GetString(":id")
	svc := store.GetStoreService()
	result, err := svc.DelStore(id)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UpdateStore() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.UpdateStore(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) CreateMapPOI() {
	var req map[string]any
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := store.GetStoreService()
	result, err := svc.CreateMapPOI(req)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}
	h.Success(result)
}
