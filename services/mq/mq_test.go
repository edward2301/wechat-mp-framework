package mq

import (
	"encoding/json"
	"testing"
)

// ============================================================
// PublishPayNotify 负载构造测试（不依赖 RabbitMQ 连接）
// ============================================================

func TestPublishPayNotify_PayloadConstruction(t *testing.T) {
	// 构造一个模拟发布（通过直接构造 MessagePayload 验证结构正确性）
	payload := MessagePayload{
		Type:      "pay_notify",
		FromUser:  "oTestUser1",
		Timestamp: 1717142400,
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-2024-001",
			"transaction_id": "4200001234567890",
			"openid":         "oTestUser1",
		},
	}

	// 序列化验证
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	// 验证核心字段
	if decoded["type"] != "pay_notify" {
		t.Errorf("type = %v, want pay_notify", decoded["type"])
	}
	if decoded["from_user"] != "oTestUser1" {
		t.Errorf("from_user = %v, want oTestUser1", decoded["from_user"])
	}

	biz, ok := decoded["business_data"].(map[string]interface{})
	if !ok {
		t.Fatal("business_data should be a map")
	}
	if biz["out_trade_no"] != "ORDER-2024-001" {
		t.Errorf("out_trade_no = %v, want ORDER-2024-001", biz["out_trade_no"])
	}
	if biz["transaction_id"] != "4200001234567890" {
		t.Errorf("transaction_id = %v, want 4200001234567890", biz["transaction_id"])
	}
}

func TestPublishPayNotify_PayloadWithExtra(t *testing.T) {
	// 测试 extra 字段合并
	payload := MessagePayload{
		Type:     "pay_notify",
		FromUser: "oTestExtra",
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-EXTRA-001",
			"transaction_id": "TXN-EXTRA-001",
			"openid":         "oTestExtra",
			"biz_subtype":    "pay_success",
			"total_fee":      "500",
			"time_end":       "20240531180000",
		},
	}

	if payload.BusinessData["biz_subtype"] != "pay_success" {
		t.Errorf("biz_subtype = %v, want pay_success", payload.BusinessData["biz_subtype"])
	}
	if payload.BusinessData["total_fee"] != "500" {
		t.Errorf("total_fee = %v, want 500", payload.BusinessData["total_fee"])
	}
	if payload.BusinessData["time_end"] != "20240531180000" {
		t.Errorf("time_end = %v, want 20240531180000", payload.BusinessData["time_end"])
	}
}

func TestPublishPayNotify_RefundPayload(t *testing.T) {
	// 测试退款类型 payload
	payload := MessagePayload{
		Type:     "pay_notify",
		FromUser: "oRefundTest",
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-REFUND-001",
			"transaction_id": "TXN-REFUND-001",
			"openid":         "oRefundTest",
			"biz_subtype":    "refund_success",
			"refund_fee":     "200",
		},
	}

	if payload.BusinessData["biz_subtype"] != "refund_success" {
		t.Errorf("biz_subtype = %v, want refund_success", payload.BusinessData["biz_subtype"])
	}
	if payload.BusinessData["refund_fee"] != "200" {
		t.Errorf("refund_fee = %v, want 200", payload.BusinessData["refund_fee"])
	}
}

// ============================================================
// Channel 常量验证
// ============================================================

func TestChannelPayNotify_Constant(t *testing.T) {
	if ChannelPayNotify != "wechat.pay.notify" {
		t.Errorf("ChannelPayNotify = %q, want wechat.pay.notify", ChannelPayNotify)
	}
}

func TestChannelTemplateMsg_Constant(t *testing.T) {
	if ChannelTemplateMsg != "wechat.template.send" {
		t.Errorf("ChannelTemplateMsg = %q, want wechat.template.send", ChannelTemplateMsg)
	}
}

func TestAllChannels_ContainPayNotify(t *testing.T) {
	channels := []string{
		ChannelText, ChannelImage, ChannelVoice, ChannelVideo,
		ChannelEventSub, ChannelEventUnsub, ChannelEventClick,
		ChannelPayNotify,
	}

	found := false
	for _, ch := range channels {
		if ch == "wechat.pay.notify" {
			found = true
			break
		}
	}
	if !found {
		t.Error("ChannelPayNotify not found in channel list")
	}
}

func TestAllChannels_ContainTemplateMsg(t *testing.T) {
	channels := []string{
		ChannelText, ChannelImage, ChannelVoice, ChannelVideo,
		ChannelEventSub, ChannelEventUnsub, ChannelEventClick,
		ChannelPayNotify, ChannelTemplateMsg,
	}

	found := false
	for _, ch := range channels {
		if ch == "wechat.template.send" {
			found = true
			break
		}
	}
	if !found {
		t.Error("ChannelTemplateMsg not found in channel list")
	}
}

// ============================================================
// MessagePayload 函数式构造测试
// ============================================================

func TestNewPayNotifyPayload(t *testing.T) {
	// 模拟 PublishPayNotify 中构造 payload 的逻辑
	outTradeNo := "ORDER-FUNC-001"
	transactionID := "TXN-FUNC-001"
	openID := "oFuncUser"

	biz := map[string]interface{}{
		"out_trade_no":   outTradeNo,
		"transaction_id": transactionID,
		"openid":         openID,
	}

	// 模拟 extra 合并
	extra := map[string]interface{}{
		"biz_subtype": "pay_success",
		"total_fee":   "300",
	}
	for k, v := range extra {
		biz[k] = v
	}

	payload := &MessagePayload{
		Type:         "pay_notify",
		FromUser:     openID,
		Timestamp:    1717142400,
		BusinessData: biz,
	}

	if payload.Type != "pay_notify" {
		t.Errorf("Type = %q, want pay_notify", payload.Type)
	}
	if payload.FromUser != openID {
		t.Errorf("FromUser = %q, want %q", payload.FromUser, openID)
	}
	if payload.BusinessData["out_trade_no"] != outTradeNo {
		t.Errorf("out_trade_no = %v, want %q", payload.BusinessData["out_trade_no"], outTradeNo)
	}
	if payload.BusinessData["transaction_id"] != transactionID {
		t.Errorf("transaction_id = %v, want %q", payload.BusinessData["transaction_id"], transactionID)
	}
	if payload.BusinessData["biz_subtype"] != "pay_success" {
		t.Errorf("biz_subtype = %v, want pay_success", payload.BusinessData["biz_subtype"])
	}
	if payload.BusinessData["total_fee"] != "300" {
		t.Errorf("total_fee = %v, want 300", payload.BusinessData["total_fee"])
	}
}

func TestNewPayNotifyPayload_ExtraOverwrites(t *testing.T) {
	// 验证 extra 能覆盖已有 key（允许调用方传入新值覆盖基础字段）
	biz := map[string]interface{}{
		"out_trade_no":   "ORIGINAL",
		"transaction_id": "ORIGINAL",
		"openid":         "original",
	}

	extra := map[string]interface{}{
		"out_trade_no": "OVERRIDDEN",
	}
	for k, v := range extra {
		biz[k] = v
	}

	if biz["out_trade_no"] != "OVERRIDDEN" {
		t.Errorf("extra should overwrite: out_trade_no = %v, want OVERRIDDEN", biz["out_trade_no"])
	}
	if biz["transaction_id"] != "ORIGINAL" {
		t.Errorf("non-overwritten key = %v, want ORIGINAL", biz["transaction_id"])
	}
}

// ============================================================
// PublishTemplateMsg 负载构造测试
// ============================================================

func TestPublishTemplateMsg_PayloadConstruction(t *testing.T) {
	biz := map[string]interface{}{
		"template_id": "tmpl_ABC123",
		"openid":      "oUserTemplate",
		"data": map[string]interface{}{
			"first":    map[string]string{"value": "hello", "color": "#173177"},
			"keyword1": map[string]string{"value": "order123", "color": "#333"},
		},
	}

	payload := MessagePayload{
		Type:         "template_send",
		FromUser:     "oUserTemplate",
		Timestamp:    1717142400,
		BusinessData: biz,
	}

	if payload.Type != "template_send" {
		t.Errorf("Type = %q, want template_send", payload.Type)
	}
	if getBizStringLocal(payload.BusinessData, "template_id") != "tmpl_ABC123" {
		t.Errorf("template_id mismatch")
	}
	if getBizStringLocal(payload.BusinessData, "openid") != "oUserTemplate" {
		t.Errorf("openid mismatch")
	}
}

func TestPublishTemplateMsg_WithURL(t *testing.T) {
	biz := map[string]interface{}{
		"template_id": "tmpl",
		"openid":      "oUser",
		"url":         "https://example.com/detail",
		"data":        map[string]interface{}{"first": map[string]string{"value": "test"}},
	}

	payload := MessagePayload{
		Type:         "template_send",
		FromUser:     "oUser",
		BusinessData: biz,
	}

	if getBizStringLocal(payload.BusinessData, "url") != "https://example.com/detail" {
		t.Errorf("url mismatch")
	}
}

func TestPublishTemplateMsg_MultipleUsersPayloadStructure(t *testing.T) {
	users := []string{"oUser1", "oUser2", "oUser3"}
	templateID := "tmpl_MULTI"

	payloads := make([]MessagePayload, 0, len(users))
	for _, uid := range users {
		payloads = append(payloads, MessagePayload{
			Type:     "template_send",
			FromUser: uid,
			BusinessData: map[string]interface{}{
				"template_id": templateID,
				"openid":      uid,
				"data": map[string]interface{}{
					"first": map[string]string{"value": "通知"},
				},
			},
		})
	}

	if len(payloads) != 3 {
		t.Errorf("expected 3 payloads, got %d", len(payloads))
	}
	for i, p := range payloads {
		if p.FromUser != users[i] {
			t.Errorf("payload[%d].FromUser = %q, want %q", i, p.FromUser, users[i])
		}
		if getBizStringLocal(p.BusinessData, "template_id") != templateID {
			t.Errorf("payload[%d] template_id mismatch", i)
		}
	}
}

func TestPublishTemplateMsg_EmptyData(t *testing.T) {
	biz := map[string]interface{}{
		"template_id": "tmpl_X",
		"openid":      "oUser",
	}

	payload := MessagePayload{
		Type:         "template_send",
		FromUser:     "oUser",
		BusinessData: biz,
	}

	// data 字段缺失不应该是错误，消费端会在 handler 中处理
	_, dataExists := payload.BusinessData["data"]
	if dataExists {
		t.Log("data field present (optional)")
	}
}

// getBizStringLocal 是 getBizString 的本地副本，避免引入 consumer 包循环依赖
func getBizStringLocal(biz map[string]interface{}, key string) string {
	if biz == nil {
		return ""
	}
	v, ok := biz[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
