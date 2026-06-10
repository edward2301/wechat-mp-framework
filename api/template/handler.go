package template

import (
	"strings"
	"time"

	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/template"
	"wechat-beego-framework/pkg/crypto"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/mq"
)

// Handler 模板消息处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建模板消息处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetTemplateList 获取模板列表
func (h *Handler) GetTemplateList() {
	if !h.RequireServiceAccount("获取模板列表") {
		return
	}
	svc := template.GetTemplateService()
	templates, err := svc.GetTemplateList()
	if err != nil {
		h.Fail(500, "获取模板列表失败: "+err.Error())
		return
	}
	h.Success(templates)
}

// GetLocalTemplateList 获取本地模板列表
func (h *Handler) GetLocalTemplateList() {
	if !h.RequireServiceAccount("获取本地模板列表") {
		return
	}
	svc := template.GetTemplateService()
	templates, err := svc.GetLocalTemplateList()
	if err != nil {
		h.Fail(500, "获取本地模板列表失败: "+err.Error())
		return
	}
	h.Success(templates)
}

// GetAvailableTemplates 获取可用模板（含字段信息）
func (h *Handler) GetAvailableTemplates() {
	if !h.RequireServiceAccount("获取可用模板") {
		return
	}
	svc := template.GetTemplateService()
	templates, err := svc.GetAvailableTemplates()
	if err != nil {
		h.Fail(500, "获取可用模板失败: "+err.Error())
		return
	}
	h.Success(templates)
}

// AddTemplate 添加模板
func (h *Handler) AddTemplate() {
	if !h.RequireServiceAccount("添加模板") {
		return
	}
	var req AddTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := template.GetTemplateService()
	result, err := svc.AddTemplate(req.ShortID)
	if err != nil {
		h.Fail(500, "添加模板失败: "+err.Error())
		return
	}
	h.Success(result)
}

// SyncTemplates 同步模板
func (h *Handler) SyncTemplates() {
	if !h.RequireServiceAccount("同步模板") {
		return
	}
	svc := template.GetTemplateService()
	count, err := svc.SyncTemplates()
	if err != nil {
		h.Fail(500, "同步模板失败: "+err.Error())
		return
	}
	h.Success(SyncTemplatesResponse{Synced: count})
}

// DeleteTemplate 删除模板
func (h *Handler) DeleteTemplate() {
	if !h.RequireServiceAccount("删除模板") {
		return
	}
	id := h.GetString(":id")
	svc := template.GetTemplateService()
	if err := svc.DeleteTemplate(id); err != nil {
		h.Fail(500, "删除模板失败: "+err.Error())
		return
	}
	h.SuccessMsg("模板已删除")
}

// GetTemplateFields 获取模板字段
func (h *Handler) GetTemplateFields() {
	if !h.RequireServiceAccount("获取模板字段") {
		return
	}
	id := h.GetString(":id")
	svc := template.GetTemplateService()
	fields, err := svc.GetTemplateFields(id)
	if err != nil {
		if strings.HasSuffix(err.Error(), "not found") {
			h.Fail(404, "模板不存在")
			return
		}
		h.Fail(500, "获取模板字段失败: "+err.Error())
		return
	}
	h.Success(fields)
}

// SendTemplateMessage 发送模板消息
func (h *Handler) SendTemplateMessage() {
	if !h.RequireServiceAccount("发送模板消息") {
		return
	}

	var req template.SendTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if req.ToUser == "" || req.TemplateID == "" {
		h.Fail(400, "touser and template_id are required")
		return
	}

	svc := template.GetTemplateService()
	result, err := svc.SendTemplateMessage(&req)
	if err != nil {
		h.Fail(500, "发送失败: "+err.Error())
		return
	}

	h.Success(result)
}

// SendNoticeTemplate 发送通知模板
func (h *Handler) SendNoticeTemplate() {
	if !h.RequireServiceAccount("发送通知模板") {
		return
	}

	var req SendNoticeTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := template.GetTemplateService()
	data := map[string]interface{}{
		"content": map[string]interface{}{
			"value": req.Content,
			"color": "#173177",
		},
	}

	result, err := svc.SendTemplateMessage(&template.SendTemplateRequest{
		ToUser:     req.ToUser,
		TemplateID: req.TemplateID,
		URL:        req.URL,
		Data:       data,
	})
	if err != nil {
		h.Fail(500, "发送失败: "+err.Error())
		return
	}

	h.Success(result)
}

// SendOrderTemplate 发送订单模板
func (h *Handler) SendOrderTemplate() {
	if !h.RequireServiceAccount("发送订单模板") {
		return
	}

	var req SendOrderTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := template.GetTemplateService()
	data := map[string]interface{}{
		"orderNo": map[string]interface{}{"value": req.OrderNo},
		"status":  map[string]interface{}{"value": req.Status},
		"amount":  map[string]interface{}{"value": req.Amount},
		"remark":  map[string]interface{}{"value": req.Remark},
	}

	result, err := svc.SendTemplateMessage(&template.SendTemplateRequest{
		ToUser:     req.ToUser,
		TemplateID: req.TemplateID,
		Data:       data,
	})
	if err != nil {
		h.Fail(500, "发送失败: "+err.Error())
		return
	}

	h.Success(result)
}

// SendPaymentTemplate 发送支付模板
func (h *Handler) SendPaymentTemplate() {
	if !h.RequireServiceAccount("发送支付模板") {
		return
	}

	var req SendPaymentTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := template.GetTemplateService()
	data := map[string]interface{}{
		"orderId": map[string]interface{}{"value": req.OrderNo},
		"amount":  map[string]interface{}{"value": req.Amount},
		"payType": map[string]interface{}{"value": req.PayType},
		"remark":  map[string]interface{}{"value": req.Remark},
	}

	result, err := svc.SendTemplateMessage(&template.SendTemplateRequest{
		ToUser:     req.ToUser,
		TemplateID: req.TemplateID,
		Data:       data,
	})
	if err != nil {
		h.Fail(500, "发送失败: "+err.Error())
		return
	}

	h.Success(result)
}

// SendShippingTemplate 发送发货模板
func (h *Handler) SendShippingTemplate() {
	if !h.RequireServiceAccount("发送发货模板") {
		return
	}

	var req SendShippingTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := template.GetTemplateService()
	data := map[string]interface{}{
		"deliveryNo":   map[string]interface{}{"value": req.DeliveryNo},
		"deliveryName": map[string]interface{}{"value": req.DeliveryName},
		"status":       map[string]interface{}{"value": req.Status},
		"remark":       map[string]interface{}{"value": req.Remark},
	}

	result, err := svc.SendTemplateMessage(&template.SendTemplateRequest{
		ToUser:     req.ToUser,
		TemplateID: req.TemplateID,
		Data:       data,
	})
	if err != nil {
		h.Fail(500, "发送失败: "+err.Error())
		return
	}

	h.Success(result)
}

// GetTemplateMessageList 获取模板消息列表
func (h *Handler) GetTemplateMessageList() {
	if !h.RequireServiceAccount("获取模板消息列表") {
		return
	}
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)

	svc := template.GetTemplateService()
	messages, total, err := svc.GetTemplateMessageList(page, pageSize)
	if err != nil {
		h.Fail(500, "获取消息列表失败: "+err.Error())
		return
	}

	h.Success(TemplateMessageListResponse{
		List:     messages,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// QueryBlockedTemplateMsg 查询拦截的模板消息
func (h *Handler) QueryBlockedTemplateMsg() {
	if !h.RequireServiceAccount("查询拦截模板消息") {
		return
	}
	var req QueryBlockedTemplateMsgRequest
	if h.ParseJSON(&req) != nil {
		return
	}

	svc := template.GetTemplateService()
	result, err := svc.QueryBlockedTemplateMsg(req.AppID)
	if err != nil {
		h.Fail(500, "查询拦截的模板消息失败: "+err.Error())
		return
	}
	h.Success(result)
}

// GetIndustry 获取行业信息
func (h *Handler) GetIndustry() {
	if !h.RequireServiceAccount("获取行业信息") {
		return
	}
	svc := template.GetTemplateService()
	result, err := svc.GetIndustry()
	if err != nil {
		h.Fail(500, "获取行业信息失败: "+err.Error())
		return
	}
	h.Success(result)
}

// SetIndustry 设置所属行业
func (h *Handler) SetIndustry() {
	if !h.RequireServiceAccount("设置行业信息") {
		return
	}
	var req SetIndustryRequest
	if h.ParseJSON(&req) != nil {
		return
	}

	svc := template.GetTemplateService()
	result, err := svc.SetIndustry(req.IndustryID1, req.IndustryID2)
	if err != nil {
		h.Fail(500, "设置所属行业失败: "+err.Error())
		return
	}
	h.Success(result)
}

// SendTemplateBatch 批量发送模板消息（异步，通过 MQ 投递）
// POST /wechat/template/send/batch
func (h *Handler) SendTemplateBatch() {
	if !h.RequireServiceAccount("批量发送模板消息") {
		return
	}

	var req BatchSendTemplateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if len(req.ToUsers) == 0 {
		h.Fail(400, "tousers must not be empty")
		return
	}
	if len(req.ToUsers) > 1000 {
		h.Fail(400, "tousers exceeds max limit of 1000")
		return
	}

	mqSvc := mq.GetMQService()
	if mqSvc == nil || !mq.IsMQEnabled() {
		h.Fail(503, "消息队列服务暂不可用")
		return
	}

	// 生成批次 ID 并存储初始进度（使用 Redis HASH 支持原子自增）
	batchID, _ := crypto.GenerateRandomString(16)
	key := "template:batch:" + batchID
	progressConn := cache.GetRedisConn()
	if progressConn != nil {
		progressConn.Do("HMSET", key,
			"total", len(req.ToUsers),
			"sent", 0,
			"failed", 0,
			"status", "processing",
			"template_id", req.TemplateID,
			"created_at", time.Now().Unix())
		progressConn.Do("EXPIRE", key, 86400)
		progressConn.Close()
	}

	extra := map[string]interface{}{
		"batch_id": batchID,
	}
	if req.MiniProgram != nil {
		extra["miniprogram"] = map[string]string{
			"appid":    req.MiniProgram.AppID,
			"pagepath": req.MiniProgram.PagePath,
		}
	}

	successCount, err := mqSvc.PublishTemplateMsg(req.ToUsers, req.TemplateID, req.URL, req.Data, extra)
	if err != nil {
		log.Get().Errorf("[TEMPLATE] SendTemplateBatch: publish failed | template_id=%s count=%d err=%v",
			req.TemplateID, len(req.ToUsers), err)
		h.Fail(500, "批量发送失败: "+err.Error())
		return
	}

	log.Get().Infof("[TEMPLATE] SendTemplateBatch: published | batch_id=%s template_id=%s total=%d success=%d",
		batchID, req.TemplateID, len(req.ToUsers), successCount)

	h.Success(BatchSendTemplateResponse{
		BatchID:      batchID,
		Total:        len(req.ToUsers),
		Published:    successCount,
		FailedOpenID: nil,
	})
}

// GetSendTemplateBatchProgress 查询批量发送进度
// GET /wechat/template/send/batch/:batch_id/progress
func (h *Handler) GetSendTemplateBatchProgress() {
	if !h.RequireServiceAccount("查询批量发送进度") {
		return
	}
	batchID := h.GetString(":batch_id")
	if batchID == "" {
		h.Fail(400, "batch_id is required")
		return
	}

	key := "template:batch:" + batchID
	conn := cache.GetRedisConn()
	if conn == nil {
		h.Fail(503, "缓存服务暂不可用")
		return
	}
	defer conn.Close()

	values, err := redis.Values(conn.Do("HMGET", key, "total", "sent", "failed", "status", "template_id", "created_at"))
	if err != nil || len(values) < 5 {
		h.Fail(404, "批次不存在或已过期")
		return
	}

	total, _ := redis.Int(values[0], nil)
	sent, _ := redis.Int(values[1], nil)
	failed, _ := redis.Int(values[2], nil)
	status := ""
	if b, ok := values[3].([]byte); ok {
		status = string(b)
	}
	tplID := ""
	if b, ok := values[4].([]byte); ok {
		tplID = string(b)
	}
	createdAt := int64(0)
	if len(values) > 5 {
		createdAt, _ = redis.Int64(values[5], nil)
	}

	progress := BatchProgressResponse{
		BatchID:    batchID,
		Total:      total,
		Sent:       sent,
		Failed:     failed,
		Pending:    total - sent - failed,
		Status:     status,
		TemplateID: tplID,
		CreatedAt:  createdAt,
	}
	h.Success(progress)
}

// TemplateHandler 向后兼容别名
type TemplateHandler = Handler
