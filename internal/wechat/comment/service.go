// Package comment 微信留言管理服务
package comment

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

// CommentService 留言服务
type CommentService struct{}

var commentService *CommentService

// GetCommentService 获取留言服务实例
func GetCommentService() *CommentService {
	if commentService == nil {
		commentService = &CommentService{}
	}
	return commentService
}

// Open 打开留言
// https://developers.weixin.qq.com/doc/offiaccount/Comments_management/Image_Comments_Management_Interface.html
func (s *CommentService) Open(msgDataID, index int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{"msg_data_id": msgDataID, "index": index}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/open", jsonData)
	if err != nil {
		return nil, fmt.Errorf("打开留言失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Close 关闭留言
func (s *CommentService) Close(msgDataID, index int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{"msg_data_id": msgDataID, "index": index}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/close", jsonData)
	if err != nil {
		return nil, fmt.Errorf("关闭留言失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// List 查看留言列表
func (s *CommentService) List(msgDataID, index, begin, count, typ int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{
		"msg_data_id": msgDataID,
		"index":       index,
		"begin":       begin,
		"count":       count,
		"type":        typ,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/list", jsonData)
	if err != nil {
		return nil, fmt.Errorf("获取留言列表失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// MarkElect 精选留言
func (s *CommentService) MarkElect(msgDataID, index, userCommentID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{
		"msg_data_id":     msgDataID,
		"index":           index,
		"user_comment_id": userCommentID,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/markelect", jsonData)
	if err != nil {
		return nil, fmt.Errorf("精选留言失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// UnmarkElect 取消精选留言
func (s *CommentService) UnmarkElect(msgDataID, index, userCommentID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{
		"msg_data_id":     msgDataID,
		"index":           index,
		"user_comment_id": userCommentID,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/unmarkelect", jsonData)
	if err != nil {
		return nil, fmt.Errorf("取消精选留言失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// Delete 删除留言
func (s *CommentService) Delete(msgDataID, index, userCommentID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{
		"msg_data_id":     msgDataID,
		"index":           index,
		"user_comment_id": userCommentID,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/delete", jsonData)
	if err != nil {
		return nil, fmt.Errorf("删除留言失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// ReplyAdd 添加回复
func (s *CommentService) ReplyAdd(msgDataID, index, userCommentID int64, content string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]any{
		"msg_data_id":     msgDataID,
		"index":           index,
		"user_comment_id": userCommentID,
		"content":         content,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/reply/add", jsonData)
	if err != nil {
		return nil, fmt.Errorf("添加留言回复失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

// ReplyDelete 删除回复
func (s *CommentService) ReplyDelete(msgDataID, index, userCommentID int64) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	body := map[string]int64{
		"msg_data_id":     msgDataID,
		"index":           index,
		"user_comment_id": userCommentID,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/comment/reply/delete", jsonData)
	if err != nil {
		return nil, fmt.Errorf("删除留言回复失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}
