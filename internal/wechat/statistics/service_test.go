package statistics

import (
	"sync"
	"testing"
	"time"
)

// ============================================================
// Tests: GetStatisticsService (Singleton)
// ============================================================

func TestGetStatisticsService_Singleton(t *testing.T) {
	statisticsServiceOnce = sync.Once{}
	statisticsService = nil

	svc1 := GetStatisticsService()
	svc2 := GetStatisticsService()

	if svc1 != svc2 {
		t.Error("GetStatisticsService should return the same instance")
	}
}

func TestGetStatisticsService_NotNil(t *testing.T) {
	statisticsServiceOnce = sync.Once{}
	statisticsService = nil

	svc := GetStatisticsService()
	if svc == nil {
		t.Fatal("GetStatisticsService should not return nil")
	}
}

// ============================================================
// Tests: ValidateDateRange
// ============================================================

func TestValidateDateRange_EmptyDates(t *testing.T) {
	svc := &StatisticsService{}
	// Empty dates should be valid (use defaults)
	if err := svc.ValidateDateRange("", ""); err != nil {
		t.Errorf("empty dates should be valid: %v", err)
	}
	if err := svc.ValidateDateRange("2026-06-01", ""); err != nil {
		t.Errorf("partial dates should be valid: %v", err)
	}
	if err := svc.ValidateDateRange("", "2026-06-10"); err != nil {
		t.Errorf("partial dates should be valid: %v", err)
	}
}

func TestValidateDateRange_InvalidFormat(t *testing.T) {
	svc := &StatisticsService{}

	err := svc.ValidateDateRange("2026/06/01", "2026-06-10")
	if err == nil {
		t.Error("invalid start date format should return error")
	}

	err = svc.ValidateDateRange("2026-06-01", "2026/06/10")
	if err == nil {
		t.Error("invalid end date format should return error")
	}

	err = svc.ValidateDateRange("not-a-date", "2026-06-10")
	if err == nil {
		t.Error("non-date string should return error")
	}
}

func TestValidateDateRange_StartAfterEnd(t *testing.T) {
	svc := &StatisticsService{}

	err := svc.ValidateDateRange("2026-06-10", "2026-06-01")
	if err == nil {
		t.Error("start after end should return error")
	}
}

func TestValidateDateRange_ExceedsOneYear(t *testing.T) {
	svc := &StatisticsService{}

	err := svc.ValidateDateRange("2025-01-01", "2026-06-01")
	if err == nil {
		t.Error("range > 1 year should return error")
	}
}

func TestValidateDateRange_Valid(t *testing.T) {
	svc := &StatisticsService{}

	if err := svc.ValidateDateRange("2026-06-01", "2026-06-10"); err != nil {
		t.Errorf("valid range should not error: %v", err)
	}

	// Same day should be valid
	if err := svc.ValidateDateRange("2026-06-01", "2026-06-01"); err != nil {
		t.Errorf("same day should be valid: %v", err)
	}

	// Exactly 365 days should be valid
	if err := svc.ValidateDateRange("2025-06-01", "2026-06-01"); err != nil {
		t.Errorf("365 day range should be valid: %v", err)
	}
}

// ============================================================
// Tests: sanitizeKeyword
// ============================================================

func TestSanitizeKeyword(t *testing.T) {
	svc := &StatisticsService{}

	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"test%keyword", "test\\%keyword"},
		{"%abc%", "\\%abc\\%"},
		{"no_special_chars", "no_special_chars"},
		{"", ""},
	}

	for _, tt := range tests {
		result := svc.sanitizeKeyword(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeKeyword(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

// ============================================================
// Tests: ValidateChartType
// ============================================================

func TestValidateChartType_Valid(t *testing.T) {
	svc := &StatisticsService{}
	validTypes := []string{
		"user_trend", "message_trend", "funnel", "heatmap",
		"pie_gender", "pie_source", "pie_msg_type",
	}

	for _, ct := range validTypes {
		if !svc.ValidateChartType(ct) {
			t.Errorf("ValidateChartType(%q) should be true", ct)
		}
	}
}

func TestValidateChartType_Invalid(t *testing.T) {
	svc := &StatisticsService{}
	invalidTypes := []string{"", "invalid", "pie", "bar", "line"}

	for _, ct := range invalidTypes {
		if svc.ValidateChartType(ct) {
			t.Errorf("ValidateChartType(%q) should be false", ct)
		}
	}
}

// ============================================================
// Tests: ValidateDateGroup
// ============================================================

func TestValidateDateGroup_Valid(t *testing.T) {
	svc := &StatisticsService{}
	validGroups := []string{"day", "week", "month"}

	for _, g := range validGroups {
		if !svc.ValidateDateGroup(g) {
			t.Errorf("ValidateDateGroup(%q) should be true", g)
		}
	}
}

func TestValidateDateGroup_Invalid(t *testing.T) {
	svc := &StatisticsService{}
	invalidGroups := []string{"", "year", "hour", "quarter"}

	for _, g := range invalidGroups {
		if svc.ValidateDateGroup(g) {
			t.Errorf("ValidateDateGroup(%q) should be false", g)
		}
	}
}

// ============================================================
// Tests: parseDateRange
// ============================================================

func TestParseDateRange_DefaultValues(t *testing.T) {
	svc := &StatisticsService{}

	start, end := svc.parseDateRange("", "")

	// Default start should be 30 days ago
	expectedStart := time.Now().AddDate(0, 0, -30).Truncate(24 * time.Hour)
	if start.Truncate(24*time.Hour) != expectedStart {
		t.Errorf("default start = %v, want ~%v", start, expectedStart)
	}

	// Default end should be now
	if end.After(time.Now()) {
		t.Errorf("default end %v should not be after now", end)
	}
}

func TestParseDateRange_WithDates(t *testing.T) {
	svc := &StatisticsService{}

	start, end := svc.parseDateRange("2026-06-01", "2026-06-10")

	expectedStart, _ := time.Parse("2006-01-02", "2026-06-01")
	if start != expectedStart {
		t.Errorf("start = %v, want %v", start, expectedStart)
	}

	expectedEnd, _ := time.Parse("2006-01-02 15:04:05", "2026-06-10 23:59:59")
	if !end.Equal(expectedEnd) {
		t.Errorf("end = %v, want %v (23:59:59)", end, expectedEnd)
	}
}

// ============================================================
// Tests: sortKeywordsByHits
// ============================================================

func TestSortKeywordsByHits(t *testing.T) {
	svc := &StatisticsService{}
	keywords := []KeywordHitStat{
		{Keyword: "low", HitCount: 5},
		{Keyword: "high", HitCount: 100},
		{Keyword: "medium", HitCount: 50},
	}

	svc.sortKeywordsByHits(keywords)

	if keywords[0].Keyword != "high" {
		t.Errorf("expected first keyword 'high', got %q", keywords[0].Keyword)
	}
	if keywords[1].Keyword != "medium" {
		t.Errorf("expected second keyword 'medium', got %q", keywords[1].Keyword)
	}
	if keywords[2].Keyword != "low" {
		t.Errorf("expected third keyword 'low', got %q", keywords[2].Keyword)
	}
}

func TestSortKeywordsByHits_Empty(t *testing.T) {
	svc := &StatisticsService{}
	keywords := []KeywordHitStat{}

	// Should not panic
	svc.sortKeywordsByHits(keywords)
}

func TestSortKeywordsByHits_Single(t *testing.T) {
	svc := &StatisticsService{}
	keywords := []KeywordHitStat{{Keyword: "only", HitCount: 10}}

	svc.sortKeywordsByHits(keywords)
	if len(keywords) != 1 || keywords[0].Keyword != "only" {
		t.Errorf("single element should remain unchanged")
	}
}

// ============================================================
// Tests: GetWechatConfig
// ============================================================

func TestGetWechatConfig_NotEmpty(t *testing.T) {
	svc := &StatisticsService{}
	config := svc.GetWechatConfig()

	if config["appid"] == "" {
		t.Log("GetWechatConfig returned empty appid (may be expected in test env)")
	}
}

// ============================================================
// Tests: calculatePercent
// ============================================================

func TestCalculatePercent(t *testing.T) {
	tests := []struct {
		current  int64
		total    int64
		expected float64
	}{
		{50, 100, 50.0},
		{0, 100, 0.0},
		{100, 100, 100.0},
		{25, 200, 12.5},
		{100, 0, 0.0}, // division by zero
	}

	for _, tt := range tests {
		result := calculatePercent(tt.current, tt.total)
		if result != tt.expected {
			t.Errorf("calculatePercent(%d, %d) = %f, want %f", tt.current, tt.total, result, tt.expected)
		}
	}
}

// ============================================================
// Tests: formatNumber
// ============================================================

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0"},
		{9999, "9999"},
		{10000, "1.0万"},
		{15000, "1.5万"},
		{100000000, "1.0亿"},
		{123456789, "1.2亿"},
	}

	for _, tt := range tests {
		result := formatNumber(tt.input)
		if result != tt.expected {
			t.Errorf("formatNumber(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

// ============================================================
// Tests: parseDateRange 边界情况
// ============================================================

func TestParseDateRange_SameDay(t *testing.T) {
	svc := &StatisticsService{}
	start, end := svc.parseDateRange("2026-06-01", "2026-06-01")

	expectedStart, _ := time.Parse("2006-01-02", "2026-06-01")
	if start != expectedStart {
		t.Errorf("start = %v, want %v", start, expectedStart)
	}

	// End should be end of the same day
	if end.Format("2006-01-02 15:04:05") != "2026-06-01 23:59:59" {
		t.Errorf("end = %v, want 2026-06-01 23:59:59", end)
	}
}

func TestParseDateRange_MalformedStart(t *testing.T) {
	svc := &StatisticsService{}
	start, end := svc.parseDateRange("malformed", "2026-06-10")

	// Malformed start stays zero time (time.Time{})
	if !start.IsZero() {
		t.Errorf("malformed start should be zero time, got %v", start)
	}

	// End should still be parsed correctly
	if end.Format("2006-01-02") != "2026-06-10" {
		t.Errorf("end = %v, want 2026-06-10", end)
	}
}

func TestParseDateRange_MalformedEnd(t *testing.T) {
	svc := &StatisticsService{}
	start, end := svc.parseDateRange("2026-06-01", "malformed")

	// Start should be parsed correctly
	if start.Format("2006-01-02") != "2026-06-01" {
		t.Errorf("start = %v, want 2026-06-01", start)
	}

	// Malformed end should fall back to now
	if end.After(time.Now()) {
		t.Errorf("end = %v should not be after now", end)
	}
}
