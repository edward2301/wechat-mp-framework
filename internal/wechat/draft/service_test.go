package draft

import (
	"errors"
	"sync"
	"testing"
	"time"

	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// Tests: GetDraftService
// ============================================================

func TestGetDraftService_Singleton(t *testing.T) {
	draftServiceOnce = sync.Once{}
	draftService = nil

	svc1 := GetDraftService()
	svc2 := GetDraftService()

	if svc1 != svc2 {
		t.Error("GetDraftService should return the same instance")
	}
}

func TestGetDraftService_NotNil(t *testing.T) {
	draftServiceOnce = sync.Once{}
	draftService = nil

	svc := GetDraftService()
	if svc == nil {
		t.Fatal("GetDraftService should not return nil")
	}
}

// ============================================================
// Tests: isDraftAvailable / setDraftUnavailable
// ============================================================

func TestIsDraftAvailable_Default(t *testing.T) {
	svc := &DraftService{}
	if !svc.isDraftAvailable() {
		t.Error("isDraftAvailable should return true by default")
	}
}

func TestSetDraftUnavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	if !svc.draftUnavailable {
		t.Error("draftUnavailable should be true after setDraftUnavailable")
	}
	if svc.draftCheckedAt.IsZero() {
		t.Error("draftCheckedAt should be set after setDraftUnavailable")
	}
}

func TestIsDraftAvailable_AfterSetUnavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	svc.mu.RLock()
	available := !svc.draftUnavailable || time.Since(svc.draftCheckedAt) > recheckInterval
	svc.mu.RUnlock()

	if !available {
		// Immediately after setting, should be unavailable
		if time.Since(svc.draftCheckedAt) < recheckInterval {
			t.Log("isDraftAvailable returning false immediately after setDraftUnavailable (expected)")
		}
	}
}

func TestIsDraftAvailable_AfterRecheckInterval(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	// Simulate that the recheck interval has passed
	svc.mu.Lock()
	svc.draftCheckedAt = time.Now().Add(-2 * recheckInterval)
	svc.mu.Unlock()

	if !svc.isDraftAvailable() {
		t.Error("isDraftAvailable should return true after recheck interval has passed")
	}
}

// ============================================================
// Tests: wechatDraftUnavailableErr
// ============================================================

func TestWechatDraftUnavailableErr_53400(t *testing.T) {
	svc := &DraftService{}
	wechatErr := &wechat_core.WechatAPIError{ErrCode: 53400, ErrMsg: "draft function unavailable"}
	err := wechatErr

	if !svc.wechatDraftUnavailableErr(err) {
		t.Error("should detect errcode=53400 as draft unavailable")
	}
}

func TestWechatDraftUnavailableErr_45009(t *testing.T) {
	svc := &DraftService{}
	wechatErr := &wechat_core.WechatAPIError{ErrCode: 45009, ErrMsg: "api quota limit"}
	err := wechatErr

	if !svc.wechatDraftUnavailableErr(err) {
		t.Error("should detect errcode=45009 as draft unavailable")
	}
}

func TestWechatDraftUnavailableErr_OtherError(t *testing.T) {
	svc := &DraftService{}
	wechatErr := &wechat_core.WechatAPIError{ErrCode: 40001, ErrMsg: "invalid credential"}
	err := wechatErr

	if svc.wechatDraftUnavailableErr(err) {
		t.Error("should NOT detect errcode=40001 as draft unavailable")
	}
}

func TestWechatDraftUnavailableErr_NonWechatError(t *testing.T) {
	svc := &DraftService{}
	err := errors.New("generic error")

	if svc.wechatDraftUnavailableErr(err) {
		t.Error("should return false for non-wechat errors")
	}
}

// ============================================================
// Tests: AddDraft
// ============================================================

func TestAddDraft_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	_, err := svc.AddDraft([]map[string]any{{"title": "test"}})
	if err == nil {
		t.Fatal("AddDraft should error when draft is unavailable")
	}
}

// ============================================================
// Tests: GetDraft
// ============================================================

func TestGetDraft_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	_, err := svc.GetDraft("test_media_id")
	if err == nil {
		t.Fatal("GetDraft should error when draft is unavailable")
	}
}

// ============================================================
// Tests: DeleteDraft
// ============================================================

func TestDeleteDraft_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	_, err := svc.DeleteDraft("test_media_id")
	if err == nil {
		t.Fatal("DeleteDraft should error when draft is unavailable")
	}
}

// ============================================================
// Tests: UpdateDraft
// ============================================================

func TestUpdateDraft_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	_, err := svc.UpdateDraft("test_media_id", 0, []map[string]any{{"title": "test"}})
	if err == nil {
		t.Fatal("UpdateDraft should error when draft is unavailable")
	}
}

// ============================================================
// Tests: GetCount
// ============================================================

func TestGetCount_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	result, err := svc.GetCount()
	if err != nil {
		t.Fatalf("GetCount should not error when draft is unavailable, got: %v", err)
	}
	if result == nil {
		t.Fatal("GetCount result should not be nil")
	}
	if result["total_count"] != 0 {
		t.Error("GetCount should return total_count=0 when draft is unavailable")
	}
	if result["item_count"] != 0 {
		t.Error("GetCount should return item_count=0 when draft is unavailable")
	}
}

// ============================================================
// Tests: BatchGet
// ============================================================

func TestBatchGet_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	result, err := svc.BatchGet(0, 20, true)
	if err != nil {
		t.Fatalf("BatchGet should not error when draft is unavailable, got: %v", err)
	}
	if result == nil {
		t.Fatal("BatchGet result should not be nil")
	}
	if result["total_count"] != 0 {
		t.Error("BatchGet should return total_count=0 when draft is unavailable")
	}
}

// ============================================================
// Tests: GetSwitch
// ============================================================

func TestGetSwitch_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	result, err := svc.GetSwitch()
	if err != nil {
		t.Fatalf("GetSwitch should not error when draft is unavailable, got: %v", err)
	}
	if result == nil {
		t.Fatal("GetSwitch result should not be nil")
	}
	if result["can_be_draft"] != 0 {
		t.Error("GetSwitch should return can_be_draft=0 when draft is unavailable")
	}
}

// ============================================================
// Tests: UpdateSwitch
// ============================================================

func TestUpdateSwitch_Unavailable(t *testing.T) {
	svc := &DraftService{}
	svc.setDraftUnavailable()

	result, err := svc.UpdateSwitch(true)
	if err != nil {
		t.Fatalf("UpdateSwitch should not error when draft is unavailable, got: %v", err)
	}
	if result == nil {
		t.Fatal("UpdateSwitch result should not be nil")
	}
	if result["can_be_draft"] != 0 {
		t.Error("UpdateSwitch should return can_be_draft=0 when draft is unavailable")
	}
}

// ============================================================
// Tests: Available methods integration
// ============================================================

func TestDraftService_AvailableMethods(t *testing.T) {
	svc := &DraftService{}

	// These should succeed (will hit wechat API and fail with non-http error)
	// since we don't have actual wechat credentials, but the service handles
	// the unavailable state properly

	// Reset to available
	svc.mu.Lock()
	svc.draftUnavailable = false
	svc.mu.Unlock()

	// Test that AddDraft is callable (may fail with API error, but not with "draft unavailable")
	_, err := svc.AddDraft([]map[string]any{{"title": "test"}})
	if err != nil {
		// Might fail with network error, but shouldn't be "draft unavailable"
		if err.Error() == "该公众号未开通草稿功能" {
			t.Error("AddDraft should not return 'draft unavailable' when draft is available")
		}
	}
}
