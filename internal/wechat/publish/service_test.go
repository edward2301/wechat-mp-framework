package publish

import (
	"sync"
	"testing"
)

// ============================================================
// Tests: GetPublishService (singleton & thread safety)
// ============================================================

func TestGetPublishService_Singleton(t *testing.T) {
	// Reset singleton for test
	publishServiceOnce = sync.Once{}
	publishService = nil

	svc1 := GetPublishService()
	svc2 := GetPublishService()

	if svc1 != svc2 {
		t.Error("GetPublishService should return the same instance")
	}
}

func TestGetPublishService_NotNil(t *testing.T) {
	publishServiceOnce = sync.Once{}
	publishService = nil

	svc := GetPublishService()
	if svc == nil {
		t.Fatal("GetPublishService should not return nil")
	}
}

// ============================================================
// Tests: Service method parameter correctness
// ============================================================

func TestSubmit_EmptyMediaID(t *testing.T) {
	// Ensure calling with empty media_id doesn't panic
	svc := &PublishService{}
	// This may fail with WeChat API error (no actual API call), but should not panic
	result, err := svc.Submit("")
	if err != nil && result == nil {
		t.Logf("Submit with empty media_id returned expected error: %v", err)
	}
	if result != nil {
		t.Log("Submit result returned without error")
	}
}

func TestGet_EmptyID(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.Get("")
	if err != nil && result == nil {
		t.Logf("Get with empty ID returned expected error: %v", err)
	}
}

func TestDelete_DefaultIndex(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.Delete("test_article", 1)
	if err != nil && result == nil {
		t.Logf("Delete with default index returned expected error: %v", err)
	}
}

func TestDelete_CustomIndex(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.Delete("test_article", 2)
	if err != nil && result == nil {
		t.Logf("Delete with custom index returned expected error: %v", err)
	}
}

func TestBatchGet_Params(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.BatchGet(0, 20, true)
	if err != nil && result == nil {
		t.Logf("BatchGet returned expected network error: %v", err)
	}
}

func TestBatchGet_WithContent(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.BatchGet(0, 10, false)
	if err != nil && result == nil {
		t.Logf("BatchGet with no_content=false returned expected error: %v", err)
	}
}

func TestGetArticle_EmptyID(t *testing.T) {
	svc := &PublishService{}
	result, err := svc.GetArticle("")
	if err != nil && result == nil {
		t.Logf("GetArticle with empty ID returned expected error: %v", err)
	}
}

// ============================================================
// Concurrency test: ensure no race condition on singleton
// ============================================================

func TestGetPublishService_Concurrent(t *testing.T) {
	publishServiceOnce = sync.Once{}
	publishService = nil

	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			_ = GetPublishService()
			done <- struct{}{}
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}

	if publishService == nil {
		t.Error("publishService should not be nil after concurrent access")
	}
}

// ============================================================
// NOTE: Full HTTP integration tests require WeChat API credentials.
// Run the shell-based integration tests in tests/api_test.sh
// against a running server with proper configuration.
// ============================================================
