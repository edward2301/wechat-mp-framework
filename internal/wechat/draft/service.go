// Package draft 微信草稿管理服务
package draft

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"wechat-beego-framework/services/wechat_core"
)

// DraftService 草稿服务
type DraftService struct {
	mu                sync.RWMutex
	draftUnavailable  bool      // 微信提示草稿功能不可用（errcode=53400）
	draftCheckedAt    time.Time // 上次检查时间
}

const recheckInterval = 1 * time.Hour

var draftService *DraftService
var draftServiceOnce sync.Once

// GetDraftService 获取草稿服务实例
func GetDraftService() *DraftService {
	draftServiceOnce.Do(func() {
		draftService = &DraftService{}
	})
	return draftService
}

// wechatDraftUnavailableErr 检查微信错误是否表示草稿功能不可用
func (s *DraftService) wechatDraftUnavailableErr(err error) bool {
	var wechatErr *wechat_core.WechatAPIError
	if errors.As(err, &wechatErr) {
		// 53400: 账号未开通草稿功能; 45009: API 配额耗尽(也意味着功能不可用)
		return wechatErr.ErrCode == 53400 || wechatErr.ErrCode == 45009
	}
	return false
}

// isDraftAvailable 检查草稿功能是否可用（默认可用，缓存不可用状态1小时）
func (s *DraftService) isDraftAvailable() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.draftUnavailable {
		return true
	}
	// 超过1小时重新尝试
	return time.Since(s.draftCheckedAt) > recheckInterval
}

// setDraftUnavailable 标记草稿功能不可用
func (s *DraftService) setDraftUnavailable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draftUnavailable = true
	s.draftCheckedAt = time.Now()
}

// AddDraft 添加草稿
// https://developers.weixin.qq.com/doc/offiaccount/Draft_Box/Add_draft.html
func (s *DraftService) AddDraft(articles []map[string]any) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return nil, fmt.Errorf("该公众号未开通草稿功能")
	}
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{"articles": articles}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/add", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return nil, fmt.Errorf("该公众号未开通草稿功能")
		}
		return nil, fmt.Errorf("添加草稿失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetDraft 获取草稿
func (s *DraftService) GetDraft(mediaID string) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return nil, fmt.Errorf("该公众号未开通草稿功能")
	}
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"media_id": mediaID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/get", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return nil, fmt.Errorf("该公众号未开通草稿功能")
		}
		return nil, fmt.Errorf("获取草稿失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// DeleteDraft 删除草稿
func (s *DraftService) DeleteDraft(mediaID string) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return nil, fmt.Errorf("该公众号未开通草稿功能")
	}
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"media_id": mediaID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/delete", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return nil, fmt.Errorf("该公众号未开通草稿功能")
		}
		return nil, fmt.Errorf("删除草稿失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// UpdateDraft 更新草稿
func (s *DraftService) UpdateDraft(mediaID string, index int, articles []map[string]any) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return nil, fmt.Errorf("该公众号未开通草稿功能")
	}
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"media_id": mediaID,
		"index":    index,
		"articles": articles,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/update", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return nil, fmt.Errorf("该公众号未开通草稿功能")
		}
		return nil, fmt.Errorf("更新草稿失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetCount 获取草稿总数
func (s *DraftService) GetCount() (map[string]any, error) {
	if !s.isDraftAvailable() {
		return map[string]any{"total_count": 0, "item_count": 0}, nil
	}
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet("https://api.weixin.qq.com/cgi-bin/draft/count")
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return map[string]any{"total_count": 0, "item_count": 0}, nil
		}
		return nil, fmt.Errorf("获取草稿总数失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// BatchGet 批量获取草稿
func (s *DraftService) BatchGet(offset, count int, noContent bool) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return map[string]any{"item": []any{}, "total_count": 0}, nil
	}
	client := wechat_core.GetWechatAPIClient()
	noContentInt := 0
	if noContent {
		noContentInt = 1
	}
	body := map[string]any{
		"offset":     offset,
		"count":      count,
		"no_content": noContentInt, // 微信 API 要求 0/1 整数
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/batchget", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return map[string]any{"item": []any{}, "total_count": 0}, nil
		}
		return nil, fmt.Errorf("批量获取草稿失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetSwitch 获取草稿开关（必须用 POST 方法，微信 API 不支持 GET）
func (s *DraftService) GetSwitch() (map[string]any, error) {
	if !s.isDraftAvailable() {
		return map[string]any{"can_be_draft": 0}, nil
	}
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/switch", []byte("{}"))
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return map[string]any{"can_be_draft": 0}, nil
		}
		return nil, fmt.Errorf("获取草稿开关失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// UpdateSwitch 更新草稿开关
func (s *DraftService) UpdateSwitch(enabled bool) (map[string]any, error) {
	if !s.isDraftAvailable() {
		return map[string]any{"can_be_draft": 0}, nil
	}
	client := wechat_core.GetWechatAPIClient()
	body := map[string]bool{"switch": enabled}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/draft/switch", jsonData)
	if err != nil {
		if s.wechatDraftUnavailableErr(err) {
			s.setDraftUnavailable()
			return map[string]any{"can_be_draft": 0}, nil
		}
		return nil, fmt.Errorf("更新草稿开关失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
