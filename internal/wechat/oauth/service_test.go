package oauth

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/services/cache"
)

// ============================================================
// mockRedisConn — 模拟 redis.Conn 接口
// ============================================================

type mockRedisConn struct {
	mu   sync.Mutex
	data map[string]string // key -> JSON string
}

func newMockRedisConn() *mockRedisConn {
	return &mockRedisConn{data: make(map[string]string)}
}

func (m *mockRedisConn) Close() error { return nil }
func (m *mockRedisConn) Err() error   { return nil }

func (m *mockRedisConn) Do(cmd string, args ...interface{}) (interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch cmd {
	case "SCAN":
		var matchedKeys []interface{}
		for key := range m.data {
			matchedKeys = append(matchedKeys, key)
		}
		return []interface{}{uint64(0), matchedKeys}, nil
	case "GET":
		key := args[0].(string)
		val, ok := m.data[key]
		if !ok {
			return nil, redis.ErrNil
		}
		return val, nil
	case "DEL":
		key := args[0].(string)
		if _, ok := m.data[key]; ok {
			delete(m.data, key)
			return int64(1), nil
		}
		return int64(0), nil
	case "SET":
		key := args[0].(string)
		val := args[1].(string)
		m.data[key] = val
		return "OK", nil
	default:
		return nil, fmt.Errorf("unexpected cmd: %s", cmd)
	}
}

func (m *mockRedisConn) Send(string, ...interface{}) error { return nil }
func (m *mockRedisConn) Flush() error                     { return nil }
func (m *mockRedisConn) Receive() (interface{}, error)    { return nil, nil }

func setupTestService() *OAuthService {
	return &OAuthService{appID: "test_appid", appSecret: "test_secret"}
}

func mockGetSetDelete(conn *mockRedisConn) (restore func()) {
	origConn := getRedisConnFn
	origSave := saveOAuthStateFn
	origGet := getOAuthStateFn
	origDel := deleteOAuthStateFn

	getRedisConnFn = func() redis.Conn { return conn }
	saveOAuthStateFn = func(state string, data interface{}) error {
		b, _ := json.Marshal(data)
		conn.data[cache.PrefixOAuth+"state:"+state] = string(b)
		return nil
	}
	getOAuthStateFn = func(state string, target interface{}) error {
		key := cache.PrefixOAuth + "state:" + state
		data, ok := conn.data[key]
		if !ok {
			return redis.ErrNil
		}
		return json.Unmarshal([]byte(data), target)
	}
	deleteOAuthStateFn = func(state string) error {
		delete(conn.data, cache.PrefixOAuth+"state:"+state)
		return nil
	}
	return func() {
		getRedisConnFn = origConn
		saveOAuthStateFn = origSave
		getOAuthStateFn = origGet
		deleteOAuthStateFn = origDel
	}
}

// ============================================================
// TestGenerateAuthURL
// ============================================================

func TestGenerateAuthURL_Success(t *testing.T) {
	svc := setupTestService()
	resp, err := svc.GenerateAuthURL(OAuthURLRequest{
		RedirectURI: "https://example.com/callback",
		Scope:       ScopeBase,
		State:       "custom_state_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.State != "custom_state_123" {
		t.Errorf("state: want=custom_state_123, got=%s", resp.State)
	}
	wantURL := "https://open.weixin.qq.com/connect/oauth2/authorize?appid=test_appid&redirect_uri=https%3A%2F%2Fexample.com%2Fcallback&response_type=code&scope=snsapi_base&state=custom_state_123#wechat_redirect"
	if resp.URL != wantURL {
		t.Errorf("URL mismatch:\n  want=%s\n  got=%s", wantURL, resp.URL)
	}
	if resp.FullURL != wantURL {
		t.Errorf("FullURL mismatch")
	}
}

func TestGenerateAuthURL_EmptyRedirectURI(t *testing.T) {
	svc := setupTestService()
	_, err := svc.GenerateAuthURL(OAuthURLRequest{RedirectURI: ""})
	if err == nil || !strings.Contains(err.Error(), "redirect_uri") {
		t.Fatalf("expected redirect_uri error, got: %v", err)
	}
}

func TestGenerateAuthURL_DefaultScope(t *testing.T) {
	svc := setupTestService()
	resp, err := svc.GenerateAuthURL(OAuthURLRequest{
		RedirectURI: "https://example.com/callback",
		State:       "s1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.URL, "scope=snsapi_userinfo") {
		t.Errorf("default scope should be snsapi_userinfo, url=%s", resp.URL)
	}
}

func TestGenerateAuthURL_AutoState(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()
	generateBytesFn = func(n int) ([]byte, error) {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i % 62)
		}
		return b, nil
	}

	svc := setupTestService()
	resp, err := svc.GenerateAuthURL(OAuthURLRequest{RedirectURI: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.State) != 16 {
		t.Fatalf("state length: want=16, got=%d", len(resp.State))
	}
	for _, c := range resp.State {
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			t.Errorf("invalid char %c in state", c)
		}
	}
}

func TestGenerateAuthURL_EncodeRedirectURI(t *testing.T) {
	svc := setupTestService()
	resp, err := svc.GenerateAuthURL(OAuthURLRequest{
		RedirectURI: "https://example.com/callback?code=abc&state=xyz",
		State:       "s1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.URL, "redirect_uri=https%3A%2F%2Fexample.com%2Fcallback%3Fcode%3Dabc%26state%3Dxyz") {
		t.Errorf("redirect_uri should be URL-encoded, url=%s", resp.URL)
	}
}

// ============================================================
// TestGeneratePCLoginURL
// ============================================================

func TestGeneratePCLoginURL_Success(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()
	generateBytesFn = func(n int) ([]byte, error) {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i)
		}
		return b, nil
	}

	svc := setupTestService()
	url, err := svc.GeneratePCLoginURL("https://example.com/callback")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "https://open.weixin.qq.com/connect/qrconnect?appid=test_appid") {
		t.Errorf("bad prefix: %s", url)
	}
	if !strings.Contains(url, "scope=snsapi_login") {
		t.Error("missing scope=snsapi_login")
	}
}

func TestGeneratePCLoginURL_RandomError(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()
	expectedErr := errors.New("rng failed")
	generateBytesFn = func(n int) ([]byte, error) {
		return nil, expectedErr
	}

	svc := setupTestService()
	_, err := svc.GeneratePCLoginURL("https://example.com/callback")
	if err == nil || !errors.Is(err, expectedErr) {
		t.Fatalf("expected rng error, got: %v", err)
	}
}

// ============================================================
// TestGetAccessToken
// ============================================================

func TestGetAccessToken_Success(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"access_token":"AT","expires_in":7200,"refresh_token":"RT","openid":"OPENID","scope":"snsapi_userinfo"}`), nil
	}

	svc := setupTestService()
	token, err := svc.GetAccessToken("code")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "AT" || token.ExpiresIn != 7200 || token.RefreshToken != "RT" || token.OpenID != "OPENID" || token.Scope != "snsapi_userinfo" {
		t.Errorf("unexpected token: %+v", token)
	}
}

func TestGetAccessToken_EmptyCode(t *testing.T) {
	_, err := setupTestService().GetAccessToken("")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetAccessToken_WechatError(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"errcode":40013,"errmsg":"invalid appid"}`), nil
	}

	_, err := setupTestService().GetAccessToken("bad")
	if err == nil {
		t.Fatal("expected error")
	}
	var we *dto.WechatAPIError
	if !errors.As(err, &we) || we.ErrCode != 40013 {
		t.Fatalf("unexpected error type: %v", err)
	}
}

func TestGetAccessToken_HTTPError(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return nil, fmt.Errorf("connection failed")
	}

	_, err := setupTestService().GetAccessToken("code")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetAccessToken_BadJSON(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`not json`), nil
	}

	_, err := setupTestService().GetAccessToken("code")
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================
// TestRefreshAccessToken
// ============================================================

func TestRefreshAccessToken_Success(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"access_token":"NEW_AT","expires_in":7200,"refresh_token":"NEW_RT","openid":"O","scope":"snsapi_base"}`), nil
	}

	token, err := setupTestService().RefreshAccessToken("rt")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "NEW_AT" {
		t.Errorf("want NEW_AT, got=%s", token.AccessToken)
	}
}

func TestRefreshAccessToken_Empty(t *testing.T) {
	_, err := setupTestService().RefreshAccessToken("")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRefreshAccessToken_WechatError(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"errcode":40030,"errmsg":"invalid refresh_token"}`), nil
	}

	_, err := setupTestService().RefreshAccessToken("bad")
	var we *dto.WechatAPIError
	if !errors.As(err, &we) || we.ErrCode != 40030 {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ============================================================
// TestGetUserInfo
// ============================================================

func TestGetUserInfo_Success(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"openid":"O","unionid":"U","privilege":["P1"]}`), nil
	}

	info, err := setupTestService().GetUserInfo("at", "O")
	if err != nil {
		t.Fatal(err)
	}
	if info.OpenID != "O" || info.UnionID != "U" || len(info.Privilege) != 1 || info.Privilege[0] != "P1" {
		t.Errorf("unexpected user info: %+v", info)
	}
}

func TestGetUserInfo_EmptyParams(t *testing.T) {
	svc := setupTestService()
	for _, tc := range []struct{ name, at, oid string }{
		{"empty access_token", "", "o"},
		{"empty openid", "at", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.GetUserInfo(tc.at, tc.oid)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestGetUserInfo_WechatError(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"errcode":40003,"errmsg":"invalid openid"}`), nil
	}

	_, err := setupTestService().GetUserInfo("at", "bad")
	var we *dto.WechatAPIError
	if !errors.As(err, &we) {
		t.Fatal("expected WechatAPIError")
	}
}

// ============================================================
// TestCheckAccessToken
// ============================================================

func TestCheckAccessToken(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()

	tests := []struct {
		name    string
		httpRes string
		want    bool
	}{
		{"valid", `{"errcode":0,"errmsg":"ok"}`, true},
		{"invalid", `{"errcode":40001,"errmsg":"invalid"}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			httpGetFn = func(_ string) ([]byte, error) {
				return []byte(tc.httpRes), nil
			}
			valid, err := setupTestService().CheckAccessToken("at", "o")
			if err != nil {
				t.Fatal(err)
			}
			if valid != tc.want {
				t.Errorf("want=%v, got=%v", tc.want, valid)
			}
		})
	}
}

func TestCheckAccessToken_EmptyParams(t *testing.T) {
	svc := setupTestService()
	for _, tc := range []struct{ name, at, oid string }{
		{"both empty", "", ""},
		{"empty access_token", "", "o"},
		{"empty openid", "at", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CheckAccessToken(tc.at, tc.oid)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

// ============================================================
// TestFullOAuthFlow
// ============================================================

func TestFullOAuthFlow_BaseScope(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"access_token":"AT","expires_in":7200,"refresh_token":"RT","openid":"O","scope":"snsapi_base"}`), nil
	}

	svc := setupTestService()
	result, err := svc.FullOAuthFlow("code")
	if err != nil {
		t.Fatal(err)
	}
	if result.Token == nil || result.Token.Scope != "snsapi_base" {
		t.Errorf("bad token: %+v", result.Token)
	}
	if result.User != nil {
		t.Error("snsapi_base should not fetch user info")
	}
}

func TestFullOAuthFlow_UserInfoScope(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	call := 0
	httpGetFn = func(_ string) ([]byte, error) {
		call++
		if call == 1 {
			return []byte(`{"access_token":"AT","expires_in":7200,"refresh_token":"RT","openid":"O","scope":"snsapi_userinfo"}`), nil
		}
		return []byte(`{"openid":"O","unionid":"U"}`), nil
	}

	result, err := setupTestService().FullOAuthFlow("code")
	if err != nil {
		t.Fatal(err)
	}
	if result.User == nil || result.User.UnionID != "U" {
		t.Error("expected user info for snsapi_userinfo")
	}
}

func TestFullOAuthFlow_UserInfoFailedNonFatal(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	call := 0
	httpGetFn = func(_ string) ([]byte, error) {
		call++
		if call == 1 {
			return []byte(`{"access_token":"AT","expires_in":7200,"refresh_token":"RT","openid":"O","scope":"snsapi_userinfo"}`), nil
		}
		return []byte(`{"errcode":40003,"errmsg":"invalid openid"}`), nil
	}

	result, err := setupTestService().FullOAuthFlow("code")
	if err != nil {
		t.Fatal(err)
	}
	if result.Token == nil {
		t.Error("token should be returned even if user info fails")
	}
	if result.User != nil {
		t.Error("user should be nil when API fails")
	}
}

func TestFullOAuthFlow_LoginScope(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	call := 0
	httpGetFn = func(_ string) ([]byte, error) {
		call++
		if call == 1 {
			return []byte(`{"access_token":"AT","expires_in":7200,"refresh_token":"RT","openid":"O","scope":"snsapi_login"}`), nil
		}
		return []byte(`{"openid":"O","unionid":"U"}`), nil
	}

	result, err := setupTestService().FullOAuthFlow("code")
	if err != nil {
		t.Fatal(err)
	}
	if result.User == nil {
		t.Error("snsapi_login should also fetch user info")
	}
}

func TestFullOAuthFlow_TokenFailed(t *testing.T) {
	orig := httpGetFn
	defer func() { httpGetFn = orig }()
	httpGetFn = func(_ string) ([]byte, error) {
		return []byte(`{"errcode":40029,"errmsg":"invalid code"}`), nil
	}

	_, err := setupTestService().FullOAuthFlow("bad")
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================
// TestSaveOAuthState & TestGetOAuthState
// ============================================================

func TestSaveOAuthState(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	svc := setupTestService()
	err := svc.SaveOAuthState("s1", "https://example.com/cb", "snsapi_userinfo")
	if err != nil {
		t.Fatal(err)
	}

	key := cache.PrefixOAuth + "state:s1"
	data, ok := conn.data[key]
	if !ok {
		t.Fatal("state not saved")
	}
	var saved models.OAuthState
	if err := json.Unmarshal([]byte(data), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.State != "s1" || saved.RedirectURI != "https://example.com/cb" || saved.Scope != "snsapi_userinfo" {
		t.Errorf("bad state: %+v", saved)
	}
	if saved.IsUsed {
		t.Error("new state should not be marked used")
	}
}

func TestGetOAuthState_Valid(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	svc := setupTestService()
	_ = svc.SaveOAuthState("s1", "https://example.com/cb", "snsapi_base")

	retrieved, err := svc.GetOAuthState("s1")
	if err != nil {
		t.Fatal(err)
	}
	if retrieved.State != "s1" || !retrieved.IsUsed {
		t.Error("state should be marked used after retrieval")
	}
}

func TestGetOAuthState_Expired(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	svc := setupTestService()

	// 手动写入过期 state
	state := models.OAuthState{
		State:       "expired",
		RedirectURI: "https://example.com",
		Scope:       "snsapi_base",
		IsUsed:      false,
		ExpiresAt:   time.Now().Add(-1 * time.Minute),
	}
	b, _ := json.Marshal(state)
	conn.data[cache.PrefixOAuth+"state:expired"] = string(b)

	_, err := svc.GetOAuthState("expired")
	if err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expected expired error, got: %v", err)
	}

	// 应被删除
	if _, ok := conn.data[cache.PrefixOAuth+"state:expired"]; ok {
		t.Error("expired state should be deleted")
	}
}

func TestGetOAuthState_NotFound(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	_, err := setupTestService().GetOAuthState("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing state")
	}
}

// ============================================================
// TestListOAuthStates
// ============================================================

func TestListOAuthStates_Pagination(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()
	svc := setupTestService()

	// 保存 5 个 state
	for i := 0; i < 5; i++ {
		state := fmt.Sprintf("state_%d", i)
		b, _ := json.Marshal(models.OAuthState{
			State:       state,
			RedirectURI: fmt.Sprintf("https://example.com/%d", i),
			Scope:       "snsapi_base",
			ExpiresAt:   time.Now().Add(10 * time.Minute),
			CreatedAt:   time.Now(),
		})
		conn.data[cache.PrefixOAuth+"state:"+state] = string(b)
	}

	// 每页 2 条，第 1 页
	items, total, err := svc.ListOAuthStates(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 {
		t.Errorf("total: want=5, got=%d", total)
	}
	if len(items) != 2 {
		t.Errorf("page items: want=2, got=%d", len(items))
	}

	// 第 3 页（最后一项）
	items, total, err = svc.ListOAuthStates(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("last page items: want=1, got=%d", len(items))
	}

	// 第 4 页（超出范围）
	items, total, err = svc.ListOAuthStates(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if items != nil {
		t.Error("out-of-range page should return nil list")
	}
}

func TestListOAuthStates_DefaultPagination(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	// page <=0, pageSize <=0 应使用默认值
	items, total, err := setupTestService().ListOAuthStates(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Errorf("total: want=0, got=%d", total)
	}
	if len(items) != 0 {
		t.Errorf("items length: want=0, got=%d", len(items))
	}
}

func TestListOAuthStates_RedisUnavailable(t *testing.T) {
	orig := getRedisConnFn
	defer func() { getRedisConnFn = orig }()
	getRedisConnFn = func() redis.Conn { return nil }

	_, _, err := setupTestService().ListOAuthStates(1, 10)
	if err != cache.ErrRedisUnavailable {
		t.Fatalf("expected ErrRedisUnavailable, got: %v", err)
	}
}

// ============================================================
// TestCleanupExpiredStates
// ============================================================

func TestCleanupExpiredStates_Success(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	// 3 个过期 + 2 个有效
	for i := 0; i < 3; i++ {
		state := models.OAuthState{
			State:       fmt.Sprintf("expired_%d", i),
			ExpiresAt:   time.Now().Add(-1 * time.Minute),
			CreatedAt:   time.Now().Add(-30 * time.Minute),
		}
		b, _ := json.Marshal(state)
		conn.data[cache.PrefixOAuth+"state:expired_"+fmt.Sprint(i)] = string(b)
	}
	for i := 0; i < 2; i++ {
		state := models.OAuthState{
			State:       fmt.Sprintf("valid_%d", i),
			ExpiresAt:   time.Now().Add(10 * time.Minute),
			CreatedAt:   time.Now(),
		}
		b, _ := json.Marshal(state)
		conn.data[cache.PrefixOAuth+"state:valid_"+fmt.Sprint(i)] = string(b)
	}

	deleted, err := setupTestService().CleanupExpiredStates()
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 3 {
		t.Errorf("deleted count: want=3, got=%d", deleted)
	}
	// 有效 state 应保留
	for i := 0; i < 2; i++ {
		key := cache.PrefixOAuth + "state:valid_" + fmt.Sprint(i)
		if _, ok := conn.data[key]; !ok {
			t.Errorf("valid state %s should not be deleted", key)
		}
	}
}

func TestCleanupExpiredStates_RedisUnavailable(t *testing.T) {
	orig := getRedisConnFn
	defer func() { getRedisConnFn = orig }()
	getRedisConnFn = func() redis.Conn { return nil }

	_, err := setupTestService().CleanupExpiredStates()
	if err != cache.ErrRedisUnavailable {
		t.Fatalf("expected ErrRedisUnavailable, got: %v", err)
	}
}

func TestCleanupExpiredStates_Empty(t *testing.T) {
	conn := newMockRedisConn()
	defer mockGetSetDelete(conn)()

	deleted, err := setupTestService().CleanupExpiredStates()
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 0 {
		t.Errorf("expected 0 deleted, got=%d", deleted)
	}
}

// ============================================================
// TestGenerateRandomState
// ============================================================

func TestGenerateRandomState_LengthAndChars(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()
	generateBytesFn = func(n int) ([]byte, error) {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i)
		}
		return b, nil
	}

	state, err := generateRandomState(32)
	if err != nil {
		t.Fatal(err)
	}
	if len(state) != 32 {
		t.Errorf("length: want=32, got=%d", len(state))
	}
	for _, c := range state {
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			t.Errorf("invalid char %c", c)
		}
	}
}

func TestGenerateRandomState_RandomError(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()
	generateBytesFn = func(n int) ([]byte, error) {
		return nil, fmt.Errorf("random error")
	}

	_, err := generateRandomState(16)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateRandomState_Deterministic(t *testing.T) {
	orig := generateBytesFn
	defer func() { generateBytesFn = orig }()

	// 相同随机字节应产生相同 state
	generateBytesFn = func(n int) ([]byte, error) {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i)
		}
		return b, nil
	}

	s1, _ := generateRandomState(16)
	s2, _ := generateRandomState(16)
	if s1 != s2 {
		t.Error("same random bytes should produce same state (for testing)")
	}

	// 不同长度
	s3, _ := generateRandomState(8)
	if len(s3) != 8 {
		t.Errorf("length: want=8, got=%d", len(s3))
	}
}

// ============================================================
// TestInitOAuthService Coverage
// ============================================================

// TestInitOAuthService 验证服务结构体初始化
// InitOAuthService 内部调用 GetWechatAPIClient 获取配置
// 在测试环境中这会是零值，所以我们要确保它不会 panic
func TestInitOAuthService_NoPanic(t *testing.T) {
	svc := &OAuthService{}
	// 不传参直接调用（此时 AppID/AppSecret 为空字符串）
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("InitOAuthService panicked: %v", r)
		}
	}()
	svc.InitOAuthService()

	// 验证 URL 生成不会 panic 即使 appID 为空
	_, err := svc.GenerateAuthURL(OAuthURLRequest{
		RedirectURI: "https://example.com",
		State:       "s1",
	})
	if err != nil {
		t.Fatalf("GenerateAuthURL failed with empty appID: %v", err)
	}
}

// ============================================================
// TestGetOAuthService — 单例模式
// ============================================================

func TestGetOAuthService_Singleton(t *testing.T) {
	// 重置单例（先保存原始值，测试后恢复）
	orig := oauthService
	oauthService = nil
	defer func() { oauthService = orig }()

	s1 := GetOAuthService()
	s2 := GetOAuthService()
	if s1 != s2 {
		t.Error("GetOAuthService should return the same instance")
	}
}
