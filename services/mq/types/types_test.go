package types

import (
	"encoding/json"
	"testing"
)

// ============================================================
// MessagePayload BusinessData 序列化/反序列化测试
// ============================================================

func TestMessagePayload_BusinessData_Empty(t *testing.T) {
	payload := &MessagePayload{
		Type:      "pay_notify",
		FromUser:  "oTest123",
		Timestamp: 1717142400,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	// BusinessData 为 nil 时，omitempty 应在输出中不含此字段
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if _, ok := raw["business_data"]; ok {
		t.Error("business_data should not appear in JSON when nil (omitempty)")
	}
}

func TestMessagePayload_BusinessData_WithValues(t *testing.T) {
	payload := &MessagePayload{
		Type:     "pay_notify",
		FromUser: "oTest123",
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-2024-001",
			"transaction_id": "420000123456",
			"openid":         "oTest123",
			"total_fee":      "100",
			"biz_subtype":    "pay_success",
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded MessagePayload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if decoded.BusinessData == nil {
		t.Fatal("BusinessData should not be nil after unmarshal")
	}

	tests := []struct {
		key      string
		expected string
	}{
		{"out_trade_no", "ORDER-2024-001"},
		{"transaction_id", "420000123456"},
		{"openid", "oTest123"},
		{"total_fee", "100"},
		{"biz_subtype", "pay_success"},
	}

	for _, tc := range tests {
		v, ok := decoded.BusinessData[tc.key]
		if !ok {
			t.Errorf("BusinessData missing key %q", tc.key)
			continue
		}
		if v != tc.expected {
			t.Errorf("BusinessData[%q] = %q, want %q", tc.key, v, tc.expected)
		}
	}
}

func TestMessagePayload_BusinessData_RoundTrip(t *testing.T) {
	original := &MessagePayload{
		Type:      "pay_notify",
		FromUser:  "oUser001",
		ToUser:    "gh_abc123",
		Timestamp: 1717142400,
		BusinessData: map[string]interface{}{
			"out_trade_no":   "ORDER-RT-999",
			"transaction_id": "TXN-RT-999",
			"total_fee":      "888",
			"time_end":       "20240531120000",
		},
	}

	data, _ := json.Marshal(original)
	var decoded MessagePayload
	json.Unmarshal(data, &decoded)

	// 常规字段
	if decoded.Type != original.Type {
		t.Errorf("Type = %q, want %q", decoded.Type, original.Type)
	}
	if decoded.FromUser != original.FromUser {
		t.Errorf("FromUser = %q, want %q", decoded.FromUser, original.FromUser)
	}
	if decoded.Timestamp != original.Timestamp {
		t.Errorf("Timestamp = %d, want %d", decoded.Timestamp, original.Timestamp)
	}

	// BusinessData
	if len(decoded.BusinessData) != len(original.BusinessData) {
		t.Errorf("BusinessData len = %d, want %d", len(decoded.BusinessData), len(original.BusinessData))
	}
	for k, expectedV := range original.BusinessData {
		if decoded.BusinessData[k] != expectedV {
			t.Errorf("BusinessData[%q] = %v, want %v", k, decoded.BusinessData[k], expectedV)
		}
	}
}

func TestMessagePayload_BusinessData_PreserveExistingFields(t *testing.T) {
	// 确保新增 BusinessData 不影响现有字段的序列化
	payload := &MessagePayload{
		Type:      "text",
		FromUser:  "oOldUser",
		Content:   "hello",
		MsgID:     "msg-12345",
		EventType: "subscribe",
		BusinessData: map[string]interface{}{
			"custom_key": "custom_value",
		},
	}

	data, _ := json.Marshal(payload)

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	// 验证原有字段
	if raw["type"] != "text" {
		t.Errorf("type = %v, want text", raw["type"])
	}
	if raw["from_user"] != "oOldUser" {
		t.Errorf("from_user = %v, want oOldUser", raw["from_user"])
	}
	if raw["content"] != "hello" {
		t.Errorf("content = %v, want hello", raw["content"])
	}
	if raw["msg_id"] != "msg-12345" {
		t.Errorf("msg_id = %v, want msg-12345", raw["msg_id"])
	}
	if raw["event_type"] != "subscribe" {
		t.Errorf("event_type = %v, want subscribe", raw["event_type"])
	}
	// 验证 BusinessData
	biz, ok := raw["business_data"].(map[string]interface{})
	if !ok {
		t.Fatal("business_data should be a map")
	}
	if biz["custom_key"] != "custom_value" {
		t.Errorf("business_data.custom_key = %v, want custom_value", biz["custom_key"])
	}
}
