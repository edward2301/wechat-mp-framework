package consumer

import (
	"testing"
	"time"
)

// ============================================================
// isDuplicateGeneric 参数验证与格式测试
// ============================================================

func TestIsDuplicateGeneric_EmptyID(t *testing.T) {
	// ID 为空时，isDuplicateGeneric 应直接返回 false（不去重）
	if result := isDuplicateGeneric("pay", "", 24*time.Hour); result != false {
		t.Error("isDuplicateGeneric with empty id should return false")
	}
	if result := isDuplicateGeneric("msg", "", 10*time.Minute); result != false {
		t.Error("isDuplicateGeneric with empty id should return false")
	}
}

func TestIsDuplicateGeneric_EmptyTag(t *testing.T) {
	// Tag 为空但仍然传递有效 ID，作为正常调用不应 panic
	// 这个测试主要验证不会因为空 tag 而崩溃
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("isDuplicateGeneric with empty tag panicked: %v", r)
		}
	}()
	// 注意：此调用会因 Redis 不可用而返回 false，但不应 panic
	_ = isDuplicateGeneric("", "test-id-123", 1*time.Hour)
}

func TestIsDuplicateGeneric_VariousTags(t *testing.T) {
	// 验证不同 tag 使用不同 key 格式
	// 在 Redis 不可用时都应安全返回 false，不应 panic
	tags := []string{"pay", "refund", "msg", "template", "event"}
	for _, tag := range tags {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("isDuplicateGeneric with tag %q panicked: %v", tag, r)
				}
			}()
			result := isDuplicateGeneric(tag, "test-id-"+tag, 1*time.Hour)
			// Redis 不可用时 expected false
			if result != false {
				t.Logf("isDuplicateGeneric(%q) = %v (Redis may be available)", tag, result)
			}
		}()
	}
}

func TestIsDuplicateGeneric_VariousTTL(t *testing.T) {
	// 验证不同 TTL 值不会导致 panic
	ttls := []time.Duration{
		1 * time.Second,
		5 * time.Minute,
		1 * time.Hour,
		24 * time.Hour,
		72 * time.Hour,
	}

	for _, ttl := range ttls {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("isDuplicateGeneric with TTL %v panicked: %v", ttl, r)
				}
			}()
			_ = isDuplicateGeneric("test", "ttl-test-id", ttl)
		}()
	}
}

func TestIsDuplicateGeneric_SpecialCharactersInID(t *testing.T) {
	// 包含特殊字符的 ID，如 transaction_id 中可能有特殊字符
	specialIDs := []string{
		"4200001234567890",
		"order_2024_abc-123",
		"refund/2024/001",
		"user@wechat",
		"transaction.with.dots",
	}

	for _, id := range specialIDs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("isDuplicateGeneric with special ID %q panicked: %v", id, r)
				}
			}()
			_ = isDuplicateGeneric("pay", id, 24*time.Hour)
		}()
	}
}

// ============================================================
// isDuplicateDelivery 向后兼容性测试
// ============================================================

func TestIsDuplicateDelivery_EmptyID(t *testing.T) {
	// 原有 isDuplicateDelivery 也应支持空 ID（委托给 isDuplicateGeneric）
	if result := isDuplicateDelivery(""); result != false {
		t.Error("isDuplicateDelivery with empty id should return false")
	}
}

func TestIsDuplicateDelivery_NormalMsgID(t *testing.T) {
	// normal msg id without Redis should not panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("isDuplicateDelivery on normal msgID panicked: %v", r)
			}
		}()
		_ = isDuplicateDelivery("msg-normal-12345")
	}()
}

// ============================================================
// dedupKeyPrefix 常量验证
// ============================================================

func TestDedupKeyPrefix_Constant(t *testing.T) {
	if dedupKeyPrefix != "mq:dedup" {
		t.Errorf("dedupKeyPrefix = %q, want \"mq:dedup\"", dedupKeyPrefix)
	}
}

func TestDedupTTL_Constant(t *testing.T) {
	if dedupTTL != 24*time.Hour {
		t.Errorf("dedupTTL = %v, want 24h", dedupTTL)
	}
}
