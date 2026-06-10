// Package customservice 微信客服消息服务
// 提供客服消息发送、账号管理、会话控制等 API 封装
// 消息发送支持通过 MQ 异步处理
package customservice

import (
	"encoding/json"
	"fmt"
	"sync"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 客服消息类型常量
// ============================================================

const (
	MsgTypeText   = "text"
	MsgTypeImage  = "image"
	MsgTypeVoice  = "voice"
	MsgTypeVideo  = "video"
	MsgTypeMusic  = "music"
	MsgTypeNews   = "news"
	MsgTypeMpNews = "mpnews"
	MsgTypeMenu   = "msgmenu"
	MsgTypeCard   = "wxcard"
)

// ============================================================
// 数据结构
// ============================================================

// CustomService 客服消息服务
type CustomService struct{}

// SendMessageRequest 发送客服消息请求
type SendMessageRequest struct {
	ToUser  string      `json:"touser"`
	MsgType string      `json:"msgtype"`
	Content interface{} `json:"-"`
	// 文本
	Text *TextContent `json:"text,omitempty"`
	// 图片
	Image *ImageContent `json:"image,omitempty"`
	// 语音
	Voice *VoiceContent `json:"voice,omitempty"`
	// 视频
	Video *VideoContent `json:"video,omitempty"`
	// 音乐
	Music *MusicContent `json:"music,omitempty"`
	// 图文（外链）
	News *NewsContent `json:"news,omitempty"`
	// 图文（素材）
	MpNews *MpNewsContent `json:"mpnews,omitempty"`
	// 菜单消息
	MsgMenu *MsgMenuContent `json:"msgmenu,omitempty"`
	// 卡券
	WxCard *WxCardContent `json:"wxcard,omitempty"`
	// 客服输入状态
	Command string `json:"command,omitempty"`
}

// TextContent 文本内容
type TextContent struct {
	Content string `json:"content"`
}

// ImageContent 图片内容
type ImageContent struct {
	MediaID string `json:"media_id"`
}

// VoiceContent 语音内容
type VoiceContent struct {
	MediaID string `json:"media_id"`
}

// VideoContent 视频内容
type VideoContent struct {
	MediaID      string `json:"media_id"`
	ThumbMediaID string `json:"thumb_media_id"`
	Title        string `json:"title,omitempty"`
	Description  string `json:"description,omitempty"`
}

// MusicContent 音乐内容
type MusicContent struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	MusicURL     string `json:"musicurl"`
	HQMusicURL   string `json:"hqmusicurl"`
	ThumbMediaID string `json:"thumb_media_id"`
}

// NewsContent 图文（外链）内容
type NewsContent struct {
	Articles []NewsArticle `json:"articles"`
}

// NewsArticle 图文（外链）条目
type NewsArticle struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	PicURL      string `json:"picurl"`
}

// MpNewsContent 图文（素材）内容
type MpNewsContent struct {
	MediaID string `json:"media_id"`
}

// MsgMenuContent 菜单消息内容
type MsgMenuContent struct {
	HeadContent string        `json:"head_content"`
	List        []MsgMenuItem `json:"list"`
	TailContent string        `json:"tail_content"`
}

// MsgMenuItem 菜单消息条目
type MsgMenuItem struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

// WxCardContent 卡券内容
type WxCardContent struct {
	CardID string `json:"card_id"`
}

// WechatAPIResponse 微信 API 通用响应
type WechatAPIResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// ============================================================
// 单例
// ============================================================

var (
	service     *CustomService
	serviceOnce sync.Once
)

// GetCustomService 获取客服消息服务实例
func GetCustomService() *CustomService {
	serviceOnce.Do(func() {
		service = &CustomService{}
	})
	return service
}

// ============================================================
// 客服消息发送 API
// ============================================================

// SendMessage 发送客服消息
func (s *CustomService) SendMessage(req *SendMessageRequest) error {
	// 构建请求体
	body := map[string]interface{}{
		"touser":  req.ToUser,
		"msgtype": req.MsgType,
	}

	switch req.MsgType {
	case MsgTypeText:
		if req.Text != nil {
			body["text"] = req.Text
		}
	case MsgTypeImage:
		if req.Image != nil {
			body["image"] = req.Image
		}
	case MsgTypeVoice:
		if req.Voice != nil {
			body["voice"] = req.Voice
		}
	case MsgTypeVideo:
		if req.Video != nil {
			body["video"] = req.Video
		}
	case MsgTypeMusic:
		if req.Music != nil {
			body["music"] = req.Music
		}
	case MsgTypeNews:
		if req.News != nil {
			body["news"] = req.News
		}
	case MsgTypeMpNews:
		if req.MpNews != nil {
			body["mpnews"] = req.MpNews
		}
	case MsgTypeMenu:
		if req.MsgMenu != nil {
			body["msgmenu"] = req.MsgMenu
		}
	case MsgTypeCard:
		if req.WxCard != nil {
			body["wxcard"] = req.WxCard
		}
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request failed: %w", err)
	}

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/custom/send",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("wechat API call failed: %w", err)
	}

	var apiResp WechatAPIResponse
	if err := json.Unmarshal(resp, &apiResp); err != nil {
		return fmt.Errorf("parse response failed: %w", err)
	}

	if apiResp.ErrCode != 0 {
		return &wechat_core.WechatAPIError{
			ErrCode: apiResp.ErrCode,
			ErrMsg:  apiResp.ErrMsg,
		}
	}

	return nil
}

// SetTyping 设置客服输入状态
// command: "Typing" 表示正在输入, "CancelTyping" 表示取消输入
func (s *CustomService) SetTyping(openID, command string) error {
	body := map[string]interface{}{
		"touser":  openID,
		"command": command,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request failed: %w", err)
	}

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/custom/typing",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("wechat API call failed: %w", err)
	}

	var apiResp WechatAPIResponse
	if err := json.Unmarshal(resp, &apiResp); err != nil {
		return fmt.Errorf("parse response failed: %w", err)
	}

	if apiResp.ErrCode != 0 {
		return &wechat_core.WechatAPIError{
			ErrCode: apiResp.ErrCode,
			ErrMsg:  apiResp.ErrMsg,
		}
	}

	log.Info("[CS] SetTyping: openid=%s command=%s success", openID, command)
	return nil
}
