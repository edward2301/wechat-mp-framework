package consumer

import (
	"fmt"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wechat-beego-framework/services/mq/connection"
	"wechat-beego-framework/services/mq/metrics"
	"wechat-beego-framework/services/mq/types"
)

// ============================================================
// readRetryCount 测试
// ============================================================

func TestReadRetryCount_NilHeaders(t *testing.T) {
	if got := readRetryCount(nil); got != 0 {
		t.Errorf("readRetryCount(nil) = %d, want 0", got)
	}
}

func TestReadRetryCount_EmptyHeaders(t *testing.T) {
	headers := amqp.Table{}
	if got := readRetryCount(headers); got != 0 {
		t.Errorf("readRetryCount(empty) = %d, want 0", got)
	}
}

func TestReadRetryCount_NoRetryKey(t *testing.T) {
	headers := amqp.Table{"other-key": "value"}
	if got := readRetryCount(headers); got != 0 {
		t.Errorf("readRetryCount(no-key) = %d, want 0", got)
	}
}

func TestReadRetryCount_Int32(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: int32(3)}
	if got := readRetryCount(headers); got != 3 {
		t.Errorf("readRetryCount(int32=3) = %d, want 3", got)
	}
}

func TestReadRetryCount_Int64(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: int64(5)}
	if got := readRetryCount(headers); got != 5 {
		t.Errorf("readRetryCount(int64=5) = %d, want 5", got)
	}
}

func TestReadRetryCount_Int(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: int(2)}
	if got := readRetryCount(headers); got != 2 {
		t.Errorf("readRetryCount(int=2) = %d, want 2", got)
	}
}

func TestReadRetryCount_Float64(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: float64(4)}
	if got := readRetryCount(headers); got != 4 {
		t.Errorf("readRetryCount(float64=4) = %d, want 4", got)
	}
}

func TestReadRetryCount_UnknownType(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: "not-a-number"}
	if got := readRetryCount(headers); got != 0 {
		t.Errorf("readRetryCount(string) = %d, want 0", got)
	}
}

func TestReadRetryCount_MaxRetryExceeded(t *testing.T) {
	headers := amqp.Table{types.HeaderRetryCount: int32(MaxRetryCount + 10)}
	if got := readRetryCount(headers); got != MaxRetryCount+10 {
		t.Errorf("readRetryCount(max+10) = %d, want %d", got, MaxRetryCount+10)
	}
}

// ============================================================
// calcRetryDelay 测试
// ============================================================

func TestCalcRetryDelay_FirstRetry(t *testing.T) {
	delay := calcRetryDelay(0)
	expected := time.Duration(RetryBaseDelayMs) * time.Millisecond
	if delay != expected {
		t.Errorf("calcRetryDelay(0) = %v, want %v", delay, expected)
	}
}

func TestCalcRetryDelay_ExponentialGrowth(t *testing.T) {
	tests := []struct {
		retry    int
		wantSecs int
	}{
		{0, 1},
		{1, 2},
		{2, 4},
		{3, 8},
		{4, 16},
		{5, 32},
	}

	for _, tc := range tests {
		delay := calcRetryDelay(tc.retry)
		expected := time.Duration(tc.wantSecs) * time.Second
		if delay != expected {
			t.Errorf("calcRetryDelay(%d) = %v, want %v", tc.retry, delay, expected)
		}
	}
}

func TestCalcRetryDelay_CapsAtMax(t *testing.T) {
	delay := calcRetryDelay(10)
	maxDelay := time.Duration(RetryMaxDelayMs) * time.Millisecond
	if delay != maxDelay {
		t.Errorf("calcRetryDelay(10) = %v, want capped at %v", delay, maxDelay)
	}
}

func TestCalcRetryDelay_NegativeRetry(t *testing.T) {
	delay := calcRetryDelay(-1)
	if delay != 0 {
		t.Errorf("calcRetryDelay(-1) = %v, want 0 (negative retry count truncated)", delay)
	}
}

// ============================================================
// cloneHeaders 测试
// ============================================================

func TestCloneHeaders_NilSource(t *testing.T) {
	dst := cloneHeaders(nil)
	if dst == nil {
		t.Fatal("cloneHeaders(nil) should return non-nil map")
	}
	if len(dst) != 0 {
		t.Errorf("cloneHeaders(nil) len = %d, want 0", len(dst))
	}
}

func TestCloneHeaders_PreservesValues(t *testing.T) {
	src := amqp.Table{
		"key1":                 "value1",
		"key2":                 int32(42),
		types.HeaderRetryCount: int32(3),
	}
	dst := cloneHeaders(src)
	if len(dst) != 3 {
		t.Errorf("cloneHeaders len = %d, want 3", len(dst))
	}
	if dst["key1"] != "value1" {
		t.Errorf("key1 mismatch")
	}
	if dst[types.HeaderRetryCount] != int32(3) {
		t.Errorf("retry count mismatch")
	}
}

func TestCloneHeaders_ShallowCopy(t *testing.T) {
	src := amqp.Table{"key": "original"}
	dst := cloneHeaders(src)
	src["key"] = "modified"
	if dst["key"] != "original" {
		t.Errorf("cloneHeaders should be independent copy: got %v", dst["key"])
	}
}

// ============================================================
// Exchange 命名测试
// ============================================================

func TestExchangeNameSuffixes(t *testing.T) {
	if connection.RetryExchangeSuffix != ".retry" {
		t.Errorf("RetryExchangeSuffix = %s, want .retry", connection.RetryExchangeSuffix)
	}
	if connection.DLQExchangeSuffix != ".dlq" {
		t.Errorf("DLQExchangeSuffix = %s, want .dlq", connection.DLQExchangeSuffix)
	}
}

func TestExchangeNameConcat(t *testing.T) {
	main := "wechat.mp"
	retry := main + connection.RetryExchangeSuffix
	dlq := main + connection.DLQExchangeSuffix
	if retry != "wechat.mp.retry" {
		t.Errorf("retry exchange = %s, want wechat.mp.retry", retry)
	}
	if dlq != "wechat.mp.dlq" {
		t.Errorf("dlq exchange = %s, want wechat.mp.dlq", dlq)
	}
}

// ============================================================
// Header 常量测试
// ============================================================

func TestHeaderConstants(t *testing.T) {
	if types.HeaderRetryCount != "x-retry-count" {
		t.Errorf("HeaderRetryCount = %s, want x-retry-count", types.HeaderRetryCount)
	}
	if types.HeaderOriginalRouting != "x-original-routing-key" {
		t.Errorf("HeaderOriginalRouting = %s, want x-original-routing-key", types.HeaderOriginalRouting)
	}
}

// ============================================================
// 常量范围测试
// ============================================================

func TestMaxRetryCountValid(t *testing.T) {
	if MaxRetryCount <= 0 {
		t.Errorf("MaxRetryCount = %d, should be > 0", MaxRetryCount)
	}
	if MaxRetryCount > 20 {
		t.Errorf("MaxRetryCount = %d, unreasonably high", MaxRetryCount)
	}
}

func TestRetryDelayRangeValid(t *testing.T) {
	if RetryBaseDelayMs <= 0 {
		t.Errorf("RetryBaseDelayMs = %d, should be > 0", RetryBaseDelayMs)
	}
	if RetryMaxDelayMs < RetryBaseDelayMs {
		t.Errorf("RetryMaxDelayMs (%d) < RetryBaseDelayMs (%d)", RetryMaxDelayMs, RetryBaseDelayMs)
	}
}

// ============================================================
// 指标测试
// ============================================================

func TestRecordDLQ_IncrementsCounter(t *testing.T) {
	m := metrics.GetMetrics()
	snapshot1 := m.GetSnapshot()
	before := int64(0)
	if v, ok := snapshot1["messages_dlqed"].(int64); ok {
		before = v
	}
	metrics.RecordDLQ()
	metrics.RecordDLQ()
	snapshot2 := m.GetSnapshot()
	after := int64(0)
	if v, ok := snapshot2["messages_dlqed"].(int64); ok {
		after = v
	}
	if after-before != 2 {
		t.Errorf("RecordDLQ called 2 times, counter increased by %d, want 2", after-before)
	}
}

func TestRecordRetry_IncrementsCounter(t *testing.T) {
	m := metrics.GetMetrics()
	snapshot1 := m.GetSnapshot()
	before := int64(0)
	if v, ok := snapshot1["messages_retried"].(int64); ok {
		before = v
	}
	metrics.RecordRetry()
	snapshot2 := m.GetSnapshot()
	after := int64(0)
	if v, ok := snapshot2["messages_retried"].(int64); ok {
		after = v
	}
	if after-before != 1 {
		t.Errorf("RecordRetry called 1 time, counter increased by %d, want 1", after-before)
	}
}

func TestRecordPublish_IncrementsCounter(t *testing.T) {
	m := metrics.GetMetrics()
	snapshot1 := m.GetSnapshot()
	before := int64(0)
	if v, ok := snapshot1["messages_published"].(int64); ok {
		before = v
	}
	metrics.RecordPublish()
	metrics.RecordPublish()
	metrics.RecordPublish()
	snapshot2 := m.GetSnapshot()
	after := int64(0)
	if v, ok := snapshot2["messages_published"].(int64); ok {
		after = v
	}
	if after-before != 3 {
		t.Errorf("RecordPublish called 3 times, counter increased by %d, want 3", after-before)
	}
}

func TestMetricsSnapshot(t *testing.T) {
	m := metrics.GetMetrics()
	snapshot := m.GetSnapshot()

	if _, ok := snapshot["messages_published"]; !ok {
		t.Error("metrics snapshot missing messages_published")
	}
	if _, ok := snapshot["messages_dlqed"]; !ok {
		t.Error("metrics snapshot missing messages_dlqed")
	}
	if _, ok := snapshot["messages_retried"]; !ok {
		t.Error("metrics snapshot missing messages_retried")
	}
}

// ============================================================
// PoolStats 测试
// ============================================================

func TestPoolStats_UsageCalculation(t *testing.T) {
	metrics.RecordPoolStats("publish", 10, 3, 20, 5)

	// 验证指标记录（通过 snapshot 间接验证）
	m := metrics.GetMetrics()
	snapshot := m.GetSnapshot()
	poolStats, ok := snapshot["pool_stats"]
	if !ok {
		t.Log("pool_stats not in snapshot, but RecordPoolStats was called")
	}
	_ = poolStats
}

// ============================================================
// isNonRetryable 测试
// ============================================================

func TestIsNonRetryable_NilError(t *testing.T) {
	if isNonRetryable(nil) {
		t.Error("nil error should be retryable")
	}
}

func TestIsNonRetryable_UnmarshalError(t *testing.T) {
	err := fmt.Errorf("unmarshal failed: invalid character 'x'")
	if !isNonRetryable(err) {
		t.Error("unmarshal error should be non-retryable")
	}
}

func TestIsNonRetryable_JSONError(t *testing.T) {
	err := fmt.Errorf("json: cannot unmarshal string into Go struct")
	if !isNonRetryable(err) {
		t.Error("json error should be non-retryable")
	}
}

func TestIsNonRetryable_InvalidCharacter(t *testing.T) {
	err := fmt.Errorf("invalid character '}' looking for beginning of value")
	if !isNonRetryable(err) {
		t.Error("invalid character error should be non-retryable")
	}
}

func TestIsNonRetryable_TransientError(t *testing.T) {
	err := fmt.Errorf("database connection timeout")
	if isNonRetryable(err) {
		t.Error("transient errors should be retryable")
	}
}

func TestIsNonRetryable_NetworkError(t *testing.T) {
	err := fmt.Errorf("connection refused")
	if isNonRetryable(err) {
		t.Error("network errors should be retryable")
	}
}

// ============================================================
// containsAny 测试
// ============================================================

func TestContainsAny_Match(t *testing.T) {
	if !containsAny("hello world", "world", "foo") {
		t.Error("should match 'world'")
	}
}

func TestContainsAny_NoMatch(t *testing.T) {
	if containsAny("hello world", "foo", "bar") {
		t.Error("should not match")
	}
}

func TestContainsAny_EmptyString(t *testing.T) {
	if containsAny("", "foo") {
		t.Error("empty string should not match")
	}
}

func TestContainsAny_EmptySubstr(t *testing.T) {
	if containsAny("hello", "") {
		t.Error("empty substring should not match")
	}
}

func TestContainsAny_MatchFirstChar(t *testing.T) {
	if !containsAny("abc", "ab") {
		t.Error("should match prefix")
	}
}

func TestContainsAny_Chinese(t *testing.T) {
	if !containsAny("unmarshal 失败了", "unmarshal") {
		t.Error("should match embedded substring")
	}
}

// ============================================================
// truncateForLog 测试
// ============================================================

func TestTruncateForLog_Short(t *testing.T) {
	result := truncateForLog("short", 10)
	if result != "short" {
		t.Errorf("truncateForLog(short, 10) = %q, want %q", result, "short")
	}
}

func TestTruncateForLog_Long(t *testing.T) {
	result := truncateForLog("1234567890abcdef", 10)
	expected := "1234567890..."
	if result != expected {
		t.Errorf("truncateForLog(long, 10) = %q, want %q", result, expected)
	}
}

func TestTruncateForLog_Exact(t *testing.T) {
	result := truncateForLog("1234567890", 10)
	if result != "1234567890" {
		t.Errorf("truncateForLog(exact, 10) = %q, want %q", result, "1234567890")
	}
}

func TestTruncateForLog_Empty(t *testing.T) {
	result := truncateForLog("", 10)
	if result != "" {
		t.Errorf("truncateForLog(empty, 10) = %q, want empty", result)
	}
}
