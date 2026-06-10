package wechat_core

import (
	"encoding/xml"
	"fmt"
	"sync"
	"time"

	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
)

// WechatService 微信服务
type WechatService struct {
	config *WechatConfig
	crypto *WechatCrypto
}

// WechatConfig 微信配置
type WechatConfig struct {
	AppID          string
	AppSecret      string
	Token          string
	EncodingAESKey string
}

// WechatReceivedMessage 微信接收消息结构
type WechatReceivedMessage struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string   `xml:"ToUserName"`
	FromUserName string   `xml:"FromUserName"`
	CreateTime   int64    `xml:"CreateTime"`
	MsgType      string   `xml:"MsgType"`
	Content      string   `xml:"Content"`
	MsgId        string   `xml:"MsgId"`

	PicUrl       string  `xml:"PicUrl"`
	MediaId      string  `xml:"MediaId"`
	Format       string  `xml:"Format"`
	Recognition  string  `xml:"Recognition"`
	ThumbMediaId string  `xml:"ThumbMediaId"`
	LocationX    string  `xml:"Location_X"`
	LocationY    string  `xml:"Location_Y"`
	Scale        string  `xml:"Scale"`
	Label        string  `xml:"Label"`
	Title        string  `xml:"Title"`
	Description  string  `xml:"Description"`
	Event        string  `xml:"Event"`
	EventKey     string  `xml:"EventKey"`
	Ticket       string  `xml:"Ticket"`
	Url          string  `xml:"Url"`
	Latitude     float64 `xml:"Latitude"`
	Longitude    float64 `xml:"Longitude"`
	Precision    float64 `xml:"Precision"`
	Status       string  `xml:"Status"`
}

var (
	wechatService     *WechatService
	wechatServiceOnce sync.Once
)

// GetWechatService 获取微信服务单例
func GetWechatService() *WechatService {
	wechatServiceOnce.Do(func() {
		cfg := wechat.GetConfig()
		wechatService = &WechatService{
			config: &WechatConfig{
				AppID:          cfg.AppID,
				AppSecret:      cfg.AppSecret,
				Token:          cfg.Token,
				EncodingAESKey: cfg.EncodingAESKey,
			},
		}
		if cfg.EncodingAESKey != "" {
			wechatService.crypto, _ = NewWechatCrypto(cfg.Token, cfg.EncodingAESKey, cfg.AppID)
		}
	})
	return wechatService
}

// GetConfig 获取微信配置
func (s *WechatService) GetConfig() *WechatConfig {
	return s.config
}

// GetCrypto 获取加解密服务
func (s *WechatService) GetCrypto() *WechatCrypto {
	return s.crypto
}

// ValidateURL 验证URL有效性（GET请求时微信服务器验证）
func (s *WechatService) ValidateURL(signature, timestamp, nonce string) bool {
	return wechat.ValidateURL(signature, timestamp, nonce)
}

// ParseMessage 解析接收到的消息
func (s *WechatService) ParseMessage(data []byte) (*WechatReceivedMessage, error) {
	var msg WechatReceivedMessage
	if err := xml.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	return &msg, nil
}

// DecryptMessage 解密消息（安全模式）
func (s *WechatService) DecryptMessage(encryptedMsg, msgSignature, timestamp, nonce string) ([]byte, string, error) {
	if s.crypto == nil {
		return nil, "", fmt.Errorf("crypto not initialized, encodingAESKey may be empty")
	}
	return s.crypto.DecryptMessage(encryptedMsg, msgSignature, timestamp, nonce)
}

// EncryptMessage 加密消息（安全模式）
// 返回: encrypted, signature, timestamp, nonce, error
func (s *WechatService) EncryptMessage(replyMsg string) (string, string, string, string, error) {
	if s.crypto == nil {
		return "", "", "", "", fmt.Errorf("crypto not initialized")
	}
	return s.crypto.EncryptMessage(replyMsg)
}

// BuildTextReply 构建文本回复XML
func (s *WechatService) BuildTextReply(toUser, fromUser, content string) string {
	return BuildTextReply(toUser, fromUser, content)
}

// BuildImageReply 构建图片回复XML
func (s *WechatService) BuildImageReply(toUser, fromUser, mediaId string) string {
	return BuildImageReply(toUser, fromUser, mediaId)
}

// BuildVoiceReply 构建语音回复XML
func (s *WechatService) BuildVoiceReply(toUser, fromUser, mediaId string) string {
	return BuildVoiceReply(toUser, fromUser, mediaId)
}

// BuildVideoReply 构建视频回复XML
func (s *WechatService) BuildVideoReply(toUser, fromUser, mediaId, title, description string) string {
	return BuildVideoReply(toUser, fromUser, mediaId, title, description)
}

// BuildNewsReply 构建图文回复XML
func (s *WechatService) BuildNewsReply(toUser, fromUser string, articles []NewsArticle) string {
	return BuildNewsReply(toUser, fromUser, articles)
}

// MessageHandlerInterface 消息处理器接口
type MessageHandlerInterface interface {
	Handle(msg *WechatReceivedMessage) string
}

// HandleMessageWithHandlers 处理消息（带自定义handlers）
func (s *WechatService) HandleMessageWithHandlers(msg *WechatReceivedMessage, handlers map[string]MessageHandlerInterface) string {
	var handler MessageHandlerInterface

	switch msg.MsgType {
	case "text":
		handler = handlers["text"]
		if handler == nil {
			handler = &TextMessageHandler{}
		}
	case "image":
		handler = handlers["image"]
		if handler == nil {
			handler = &ImageMessageHandler{}
		}
	case "voice":
		handler = handlers["voice"]
		if handler == nil {
			handler = &VoiceMessageHandler{}
		}
	case "video":
		handler = handlers["video"]
		if handler == nil {
			handler = &VideoMessageHandler{}
		}
	case "shortvideo":
		handler = handlers["shortvideo"]
		if handler == nil {
			handler = &ShortVideoMessageHandler{}
		}
	case "location":
		handler = handlers["location"]
		if handler == nil {
			handler = &LocationMessageHandler{}
		}
	case "link":
		handler = handlers["link"]
		if handler == nil {
			handler = &LinkMessageHandler{}
		}
	case "event":
		handler = s.getEventHandler(msg.Event)
	default:
		handler = handlers["default"]
		if handler == nil {
			handler = &DefaultMessageHandler{}
		}
	}

	return handler.Handle(msg)
}

// getEventHandler 获取事件处理器
func (s *WechatService) getEventHandler(event string) MessageHandlerInterface {
	switch event {
	case "subscribe":
		return &SubscribeEventHandler{}
	case "unsubscribe":
		return &UnsubscribeEventHandler{}
	case "SCAN":
		return &ScanEventHandler{}
	case "LOCATION":
		return &LocationEventHandler{}
	case "CLICK":
		return &ClickEventHandler{}
	case "VIEW":
		return &ViewEventHandler{}
	case "templatesendjobfinish":
		return &TemplatesendjobfinishEventHandler{}
	default:
		return &DefaultEventHandler{}
	}
}

// GetAccessToken 获取AccessToken
func (s *WechatService) GetAccessToken() (string, error) {
	return GetWechatAPIClient().GetAccessToken()
}

// WechatMessageJob 微信消息处理任务
type WechatMessageJob struct {
	msg      *WechatReceivedMessage
	reply    string
	fromUser string
	toUser   string
}

// CreateMessageJob 创建消息处理任务
func (s *WechatService) CreateMessageJob(msg *WechatReceivedMessage, reply string) *WechatMessageJob {
	return &WechatMessageJob{
		msg:      msg,
		reply:    reply,
		fromUser: msg.FromUserName,
		toUser:   msg.ToUserName,
	}
}

// LogJob 记录消息日志
func (j *WechatMessageJob) LogJob() {
	log.Info("Wechat message processed: FromUser=%s, ToUser=%s, MsgType=%s, Event=%s, ReplyLen=%d",
		j.fromUser, j.toUser, j.msg.MsgType, j.msg.Event, len(j.reply))
}

// ============================================================
// 辅助函数
// ============================================================

// ============================================================
// QRCode 回调（由 internal/wechat/qrcode 注册，避免循环依赖）
// ============================================================

// validateQRCodeTicket QRCode ticket 校验函数（由 qrcode 包注册）
// 返回 *models.QRCode 方便事件处理器获取二维码信息
var validateQRCodeTicket func(ticket string) (*models.QRCode, error)

// RegisterQRCodeValidator 注册 QRCode ticket 校验函数
func RegisterQRCodeValidator(fn func(ticket string) (*models.QRCode, error)) {
	validateQRCodeTicket = fn
}

// onQRCodeScanned 扫码事件回调（由 qrcode 包注册，处理扫码计数 + 扫码日志）
var onQRCodeScanned func(qrCode *models.QRCode, openID string, eventType string)

// RegisterQRCodeScanHandler 注册扫码事件处理函数
func RegisterQRCodeScanHandler(fn func(qrCode *models.QRCode, openID string, eventType string)) {
	onQRCodeScanned = fn
}

// GetAPIClient 获取API客户端单例
func GetAPIClient() *WechatAPIClient {
	return GetWechatAPIClient()
}

// InitService 初始化服务
func InitService() {
	GetWechatService()
	time.Sleep(100 * time.Millisecond)
}

// HandleMessage 处理消息（API调用版本，不使用自定义handlers）
func (s *WechatService) HandleMessage(msg *WechatReceivedMessage) (string, error) {
	handlers := make(map[string]MessageHandlerInterface)
	return s.HandleMessageWithHandlers(msg, handlers), nil
}

// IsSafeMode 判断是否启用安全模式
func (s *WechatService) IsSafeMode() bool {
	return s.crypto != nil
}

// EncryptReply 加密回复消息
func (s *WechatService) EncryptReply(response, timestamp, nonce string) (string, error) {
	if s.crypto == nil {
		return "", fmt.Errorf("crypto not initialized")
	}
	encrypted, signature, encTimestamp, encNonce, err := s.crypto.EncryptMessage(response)
	if err != nil {
		return "", err
	}
	// 使用加密时内部生成的时间戳和随机串，保证签名与信封数据一致
	result := fmt.Sprintf(`<xml>
<Encrypt><![CDATA[%s]]></Encrypt>
<MsgSignature><![CDATA[%s]]></MsgSignature>
<TimeStamp>%s</TimeStamp>
<Nonce><![CDATA[%s]]></Nonce>
</xml>`, encrypted, signature, encTimestamp, encNonce)
	return result, nil
}

// ConfigInfo 微信配置信息
type ConfigInfo struct {
	AppID          string `json:"app_id"`
	AppSecret      string `json:"-"` // 敏感信息不返回
	Token          string `json:"token"`
	EncodingAESKey string `json:"encoding_aes_key,omitempty"`
	SafeMode       bool   `json:"safe_mode"`
}

// GetConfigInfo 获取配置信息
func (s *WechatService) GetConfigInfo() *ConfigInfo {
	return &ConfigInfo{
		AppID:          s.config.AppID,
		AppSecret:      s.config.AppSecret,
		Token:          s.config.Token,
		EncodingAESKey: s.config.EncodingAESKey,
		SafeMode:       s.crypto != nil,
	}
}
