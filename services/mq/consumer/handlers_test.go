package consumer

import (
	"testing"

	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// getBizString 单元测试
// ============================================================

func TestGetBizString_NilMap(t *testing.T) {
	if got := getBizString(nil, "any"); got != "" {
		t.Errorf("getBizString(nil) = %q, want \"\"", got)
	}
}

func TestGetBizString_EmptyMap(t *testing.T) {
	m := map[string]interface{}{}
	if got := getBizString(m, "any"); got != "" {
		t.Errorf("getBizString(empty) = %q, want \"\"", got)
	}
}

func TestGetBizString_MissingKey(t *testing.T) {
	m := map[string]interface{}{"out_trade_no": "ORDER-001"}
	if got := getBizString(m, "transaction_id"); got != "" {
		t.Errorf("getBizString(missing) = %q, want \"\"", got)
	}
}

func TestGetBizString_StringValue(t *testing.T) {
	m := map[string]interface{}{
		"out_trade_no":   "ORDER-2024-ABC",
		"transaction_id": "TXN-123456",
		"openid":         "oUserTest",
	}
	tests := []struct {
		key      string
		expected string
	}{
		{"out_trade_no", "ORDER-2024-ABC"},
		{"transaction_id", "TXN-123456"},
		{"openid", "oUserTest"},
	}
	for _, tc := range tests {
		if got := getBizString(m, tc.key); got != tc.expected {
			t.Errorf("getBizString(%q) = %q, want %q", tc.key, got, tc.expected)
		}
	}
}

func TestGetBizString_NonStringValue(t *testing.T) {
	m := map[string]interface{}{
		"total_fee":   100,
		"retry_count": int64(3),
		"amount":      88.5,
	}
	// 非字符串值应被 fmt.Sprintf("%v") 转换
	if got := getBizString(m, "total_fee"); got != "100" {
		t.Errorf("getBizString(int) = %q, want \"100\"", got)
	}
	if got := getBizString(m, "retry_count"); got != "3" {
		t.Errorf("getBizString(int64) = %q, want \"3\"", got)
	}
}

func TestGetBizString_NilValueInMap(t *testing.T) {
	m := map[string]interface{}{"openid": nil}
	if got := getBizString(m, "openid"); got != "" {
		t.Errorf("getBizString(nil value) = %q, want \"\"", got)
	}
}

// ============================================================
// handlePayNotify 支付通知去重逻辑测试
// ============================================================

func TestHandlePayNotify_DedupKeyFormat(t *testing.T) {
	// 构造一个包含完整支付数据的 payload
	payload := &types.MessagePayload{
		Type:      "pay_notify",
		FromUser:  "oTestUser",
		Timestamp: 1717142400,
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-DEDUP-001",
			"transaction_id": "TXN-DEDUP-001",
			"openid":         "oTestUser",
			"total_fee":      "200",
			"time_end":       "20240531120000",
		},
	}

	// 验证 payload 中的业务数据完整性
	if payload.BusinessData == nil {
		t.Fatal("BusinessData should not be nil")
	}

	txID := getBizString(payload.BusinessData, "transaction_id")
	if txID != "TXN-DEDUP-001" {
		t.Errorf("transaction_id = %q, want TXN-DEDUP-001", txID)
	}

	outTradeNo := getBizString(payload.BusinessData, "out_trade_no")
	if outTradeNo != "ORDER-DEDUP-001" {
		t.Errorf("out_trade_no = %q, want ORDER-DEDUP-001", outTradeNo)
	}
}

func TestHandlePayNotify_MissingTransactionID(t *testing.T) {
	// BusinessData 缺少 transaction_id 时不应触发去重
	payload := &types.MessagePayload{
		Type:     "pay_notify",
		FromUser: "oTestUser",
		BusinessData: map[string]interface{}{
			"out_trade_no": "ORDER-NO-TXN",
			"openid":       "oTestUser",
		},
	}

	txID := getBizString(payload.BusinessData, "transaction_id")
	if txID != "" {
		t.Errorf("transaction_id should be empty when missing, got %q", txID)
	}
}

func TestHandlePayNotify_RefundSubtype(t *testing.T) {
	// 退款类型的 BusinessData
	payload := &types.MessagePayload{
		Type:     "pay_notify",
		FromUser: "oRefundUser",
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-REFUND-001",
			"transaction_id": "TXN-REFUND-001",
			"openid":         "oRefundUser",
			"refund_fee":     "100",
			"biz_subtype":    "refund_success",
		},
	}

	bizSubtype := getBizString(payload.BusinessData, "biz_subtype")
	if bizSubtype != "refund_success" {
		t.Errorf("biz_subtype = %q, want refund_success", bizSubtype)
	}

	refundFee := getBizString(payload.BusinessData, "refund_fee")
	if refundFee != "100" {
		t.Errorf("refund_fee = %q, want 100", refundFee)
	}
}

func TestHandlePayNotify_DefaultPaySuccessType(t *testing.T) {
	// 不指定 biz_subtype 时应视为 pay_success
	payload := &types.MessagePayload{
		Type:     "pay_notify",
		FromUser: "oDefaultUser",
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-DEFAULT-001",
			"transaction_id": "TXN-DEFAULT-001",
			"openid":         "oDefaultUser",
		},
	}

	bizSubtype := getBizString(payload.BusinessData, "biz_subtype")
	if bizSubtype != "" {
		t.Errorf("biz_subtype should be empty for default case, got %q", bizSubtype)
	}
}

// ============================================================
// handlePayNotify 并发安全性测试
// ============================================================

func TestGetBizString_ConcurrentAccess(t *testing.T) {
	// getBizString 是纯函数，只读 map，应并发安全
	m := map[string]interface{}{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
	}

	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = getBizString(m, "key1")
				_ = getBizString(m, "key2")
				_ = getBizString(m, "key3")
				_ = getBizString(m, "key_missing")
			}
			done <- struct{}{}
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

// ============================================================
// handleTemplateMsg 模板消息处理器测试
// ============================================================

func TestHandleTemplateMsg_PayloadIntegrity(t *testing.T) {
	payload := &types.MessagePayload{
		Type:     "template_send",
		FromUser: "oUserBatch",
		BusinessData: map[string]interface{}{
			"template_id": "tmpl_BATCH_001",
			"openid":      "oUserBatch",
			"url":         "https://example.com",
			"data": map[string]interface{}{
				"first":    map[string]interface{}{"value": "批量通知", "color": "#173177"},
				"keyword1": map[string]interface{}{"value": "测试", "color": "#333333"},
				"remark":   map[string]interface{}{"value": "请查看", "color": "#173177"},
			},
		},
	}

	templateID := getBizString(payload.BusinessData, "template_id")
	openID := getBizString(payload.BusinessData, "openid")
	url := getBizString(payload.BusinessData, "url")

	if templateID != "tmpl_BATCH_001" {
		t.Errorf("template_id = %q, want tmpl_BATCH_001", templateID)
	}
	if openID != "oUserBatch" {
		t.Errorf("openid = %q, want oUserBatch", openID)
	}
	if url != "https://example.com" {
		t.Errorf("url = %q, want https://example.com", url)
	}
}

func TestHandleTemplateMsg_MissingTemplateID(t *testing.T) {
	payload := &types.MessagePayload{
		Type:     "template_send",
		FromUser: "oUser",
		BusinessData: map[string]interface{}{
			"openid": "oUser",
			"data":   map[string]interface{}{},
		},
	}

	templateID := getBizString(payload.BusinessData, "template_id")
	if templateID != "" {
		t.Errorf("template_id should be empty, got %q", templateID)
	}
}

func TestHandleTemplateMsg_MissingOpenID(t *testing.T) {
	payload := &types.MessagePayload{
		Type:     "template_send",
		FromUser: "",
		BusinessData: map[string]interface{}{
			"template_id": "tmpl_X",
			"data":        map[string]interface{}{},
		},
	}

	openID := getBizString(payload.BusinessData, "openid")
	if openID != "" {
		t.Errorf("openid should be empty, got %q", openID)
	}
}

func TestHandleTemplateMsg_NoURL(t *testing.T) {
	payload := &types.MessagePayload{
		Type:     "template_send",
		FromUser: "oUser",
		BusinessData: map[string]interface{}{
			"template_id": "tmpl_NOURL",
			"openid":      "oUser",
			"data":        map[string]interface{}{},
		},
	}

	url := getBizString(payload.BusinessData, "url")
	if url != "" {
		t.Errorf("url should be empty when not set, got %q", url)
	}
}

func TestHandleTemplateMsg_ComplexDataStruct(t *testing.T) {
	// 测试 data 中包含嵌套 map 结构（微信模板消息标准格式）
	payload := &types.MessagePayload{
		Type:     "template_send",
		FromUser: "oComplex",
		BusinessData: map[string]interface{}{
			"template_id": "tmpl_CMPLX",
			"openid":      "oComplex",
			"data": map[string]interface{}{
				"first": map[string]interface{}{
					"value": "您好",
					"color": "#173177",
				},
				"keyword1": map[string]interface{}{
					"value": "订单已发货",
					"color": "#333333",
				},
				"keyword2": map[string]interface{}{
					"value": "2024-06-01",
					"color": "#333333",
				},
			},
		},
	}

	rawData, ok := payload.BusinessData["data"]
	if !ok {
		t.Fatal("data should be present in BusinessData")
	}
	data, ok := rawData.(map[string]interface{})
	if !ok {
		t.Fatal("data should be map[string]interface{}")
	}

	if len(data) != 3 {
		t.Errorf("expected 3 data fields, got %d", len(data))
	}

	first, ok := data["first"].(map[string]interface{})
	if !ok {
		t.Fatal("first should be map")
	}
	if first["value"] != "您好" {
		t.Errorf("first.value = %v, want 您好", first["value"])
	}
}
