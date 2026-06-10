// Package publish 微信发布能力服务
package publish

import (
	"encoding/json"
	"fmt"
	"sync"

	"wechat-beego-framework/services/wechat_core"
)

// PublishService 发布服务
type PublishService struct{}

var (
	publishService     *PublishService
	publishServiceOnce sync.Once
)

// GetPublishService 获取发布服务实例（线程安全）
func GetPublishService() *PublishService {
	publishServiceOnce.Do(func() {
		publishService = &PublishService{}
	})
	return publishService
}

// Submit 提交发布
// https://developers.weixin.qq.com/doc/offiaccount/Publish/Publish.html
func (s *PublishService) Submit(mediaID string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"media_id": mediaID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/freepublish/submit", jsonData)
	if err != nil {
		return nil, fmt.Errorf("提交发布失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Get 获取发布状态
// https://developers.weixin.qq.com/doc/offiaccount/Publish/Get_publish_status.html
func (s *PublishService) Get(publishID string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"publish_id": publishID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/freepublish/get", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取发布状态失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// BatchGet 批量获取发布列表
// https://developers.weixin.qq.com/doc/offiaccount/Publish/Get_publication_records.html
func (s *PublishService) BatchGet(offset, count int, noContent bool) (map[string]any, error) {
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
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/freepublish/batchget", jsonData)
	if err != nil {
		return nil, fmt.Errorf("批量获取发布列表失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Delete 删除发布
// https://developers.weixin.qq.com/doc/offiaccount/Publish/Delete_posts.html
func (s *PublishService) Delete(articleID string, index int) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"article_id": articleID,
		"index":      index,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/freepublish/delete", jsonData)
	if err != nil {
		return nil, fmt.Errorf("删除发布失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// GetArticle 获取已发布文章详情
// https://developers.weixin.qq.com/doc/offiaccount/Publish/Get_article_from_publish.html
func (s *PublishService) GetArticle(articleID string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]string{"article_id": articleID}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/freepublish/getarticle", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取已发布文章失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
