// keyword 模块 - DTO 定义
package keyword

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ============================================================
// 微信公众平台官方限制常量
// 参考：https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Passive_user_reply_message.html
// ============================================================

const (
	// 关键词相关
	KeywordMaxLen      = 30  // 关键词最大长度（字符数）
	KeywordMinLen      = 1   // 关键词最小长度
	KeywordMaxTotal    = 200 // 关键词总数上限（精确+模糊合计，匹配公众号后台规则上限）
	BatchCreateMaxSize = 50  // 批量创建最大数量

	// 文本回复
	TextContentMaxBytes = 2048 // 文本回复最大字节数（UTF-8编码，约682个中文字符）

	// 图文回复
	NewsTitleMaxLen       = 64  // 图文标题最大字符数
	NewsDescriptionMaxLen = 512 // 图文描述最大字符数

	// URL / PicURL
	URLMaxLen     = 256 // 链接/图片URL最大字符数
	MediaIDMaxLen = 128 // 素材MediaID最大字符数

	// 排序号
	SortOrderMin = 0
	SortOrderMax = 9999
)

// ============================================================
// 请求结构体
// ============================================================

// CreateKeywordRequest 创建关键词请求
type CreateKeywordRequest struct {
	Keyword     string `json:"keyword" valid:"Required"`
	MatchType   int8   `json:"match_type"`
	ReplyType   string `json:"reply_type"`
	Content     string `json:"content"`
	MediaID     string `json:"media_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PicURL      string `json:"pic_url"`
	URL         string `json:"url"`
	SortOrder   int    `json:"sort_order"`
	Status      int8   `json:"status"`
	AppID       string `json:"appid"`
}

// Validate 校验创建关键词请求的所有字段
func (r *CreateKeywordRequest) Validate() error {
	// 1. 关键词基本校验
	if err := validateKeyword(r.Keyword); err != nil {
		return err
	}

	// 2. 匹配方式校验
	if err := validateMatchType(r.MatchType); err != nil {
		return err
	}

	// 3. 回复类型校验
	if r.ReplyType == "" {
		r.ReplyType = "text"
	}
	if err := validateReplyType(r.ReplyType); err != nil {
		return err
	}

	// 4. 按回复类型校验专属字段
	return validateReplyFields(r.ReplyType, r.Content, r.MediaID, r.Title, r.Description, r.PicURL, r.URL)
}

// UpdateKeywordRequest 更新关键词请求
type UpdateKeywordRequest struct {
	Keyword     string `json:"keyword"`
	MatchType   int8   `json:"match_type"`
	ReplyType   string `json:"reply_type"`
	Content     string `json:"content"`
	MediaID     string `json:"media_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PicURL      string `json:"pic_url"`
	URL         string `json:"url"`
	SortOrder   int    `json:"sort_order"`
	Status      int8   `json:"status"`
}

// Validate 校验更新关键词请求的字段（仅校验非空字段）
func (r *UpdateKeywordRequest) Validate() error {
	// 关键词（如果提供）
	if r.Keyword != "" {
		if err := validateKeyword(r.Keyword); err != nil {
			return err
		}
	}

	// 匹配方式（如果提供）
	if r.MatchType != 0 {
		if err := validateMatchType(r.MatchType); err != nil {
			return err
		}
	}

	// 回复类型（如果提供）
	if r.ReplyType != "" {
		if err := validateReplyType(r.ReplyType); err != nil {
			return err
		}
		// 回复类型变更时也校验专属字段
		if err := validateReplyFields(r.ReplyType, r.Content, r.MediaID, r.Title, r.Description, r.PicURL, r.URL); err != nil {
			return err
		}
	}

	// 排序号范围校验（如果提供）
	if r.SortOrder != 0 {
		if r.SortOrder < SortOrderMin || r.SortOrder > SortOrderMax {
			return fmt.Errorf("排序号范围 %d-%d（当前值：%d）", SortOrderMin, SortOrderMax, r.SortOrder)
		}
	}

	return nil
}

// BatchKeywordItem 批量创建关键词项
type BatchKeywordItem struct {
	Keyword   string `json:"keyword" valid:"Required"`
	MatchType int8   `json:"match_type"`
	ReplyType string `json:"reply_type"`
	Content   string `json:"content"`
	SortOrder int    `json:"sort_order"`
}

// BatchCreateKeywordsRequest 批量创建关键词请求
type BatchCreateKeywordsRequest struct {
	Keywords []BatchKeywordItem `json:"keywords" valid:"Required"`
}

// Validate 校验批量创建关键词请求
func (r *BatchCreateKeywordsRequest) Validate() error {
	if len(r.Keywords) == 0 {
		return fmt.Errorf("关键词列表不能为空")
	}
	if len(r.Keywords) > BatchCreateMaxSize {
		return fmt.Errorf("单次批量创建最多 %d 个关键词（当前 %d 个）", BatchCreateMaxSize, len(r.Keywords))
	}
	for i, item := range r.Keywords {
		if err := validateKeyword(item.Keyword); err != nil {
			return fmt.Errorf("第 %d 个：%v", i+1, err)
		}
		if item.MatchType != 0 {
			if err := validateMatchType(item.MatchType); err != nil {
				return fmt.Errorf("第 %d 个：%v", i+1, err)
			}
		}
	}
	return nil
}

// TestKeywordRequest 测试关键词请求
type TestKeywordRequest struct {
	Keyword string `json:"keyword" valid:"Required"`
	Content string `json:"content"`
}

// KeywordListResponse 关键词列表分页响应
type KeywordListResponse struct {
	List  []interface{} `json:"list"`
	Total int           `json:"total"`
}

// CreateKeywordResponse 创建关键词响应
type CreateKeywordResponse struct {
	ID int64 `json:"id"`
}

// BatchCreateKeywordsResponse 批量创建关键词响应
type BatchCreateKeywordsResponse struct {
	Created int    `json:"created"`
	Message string `json:"message"`
}

// TestKeywordResponse 测试关键词响应
type TestKeywordResponse struct {
	Matched bool        `json:"matched"`
	Message string      `json:"message,omitempty"`
	Reply   interface{} `json:"reply,omitempty"`
}

// KeywordTypeItem 关键词类型项
type KeywordTypeItem struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

// InitDefaultKeywordsResponse 初始化默认关键词响应
type InitDefaultKeywordsResponse struct {
	Created int    `json:"created"`
	Message string `json:"message"`
}

// ============================================================
// 校验函数
// ============================================================

// validateKeyword 校验关键词字段
func validateKeyword(k string) error {
	k = strings.TrimSpace(k)
	if k == "" {
		return fmt.Errorf("关键词不能为空")
	}
	if utf8.RuneCountInString(k) < KeywordMinLen {
		return fmt.Errorf("关键词至少 %d 个字符", KeywordMinLen)
	}
	if utf8.RuneCountInString(k) > KeywordMaxLen {
		return fmt.Errorf("关键词最多 %d 个字符（当前 %d 个）", KeywordMaxLen, utf8.RuneCountInString(k))
	}
	return nil
}

// validateMatchType 校验匹配方式
func validateMatchType(mt int8) error {
	if mt != 1 && mt != 2 {
		return fmt.Errorf("匹配方式无效（仅支持 1=精确匹配, 2=模糊匹配，当前值：%d）", mt)
	}
	return nil
}

// validateReplyType 校验回复类型
func validateReplyType(rt string) error {
	if !IsValidReplyType(rt) {
		return fmt.Errorf("回复类型无效，仅支持: text, image, voice, video, news（当前值：%s）", rt)
	}
	return nil
}

// validateReplyFields 按回复类型校验专属字段
func validateReplyFields(replyType, content, mediaID, title, description, picURL, url string) error {
	switch replyType {
	case "text":
		content = strings.TrimSpace(content)
		if content == "" {
			return fmt.Errorf("文本回复内容不能为空")
		}
		if len(content) > TextContentMaxBytes {
			// 同时显示字符数和字节数
			charCount := utf8.RuneCountInString(content)
			return fmt.Errorf("文本回复内容不能超过 %d 字节（当前 %d 字节，%d 字符）", TextContentMaxBytes, len(content), charCount)
		}

	case "image", "voice", "video":
		mediaID = strings.TrimSpace(mediaID)
		if mediaID == "" {
			return fmt.Errorf("素材 MediaID 不能为空")
		}
		if len(mediaID) > MediaIDMaxLen {
			return fmt.Errorf("素材 MediaID 不能超过 %d 个字符（当前 %d 个）", MediaIDMaxLen, len(mediaID))
		}

	case "news":
		title = strings.TrimSpace(title)
		if title == "" {
			return fmt.Errorf("图文标题不能为空")
		}
		if utf8.RuneCountInString(title) > NewsTitleMaxLen {
			return fmt.Errorf("图文标题最多 %d 个字符（当前 %d 个）", NewsTitleMaxLen, utf8.RuneCountInString(title))
		}
		if description != "" && utf8.RuneCountInString(description) > NewsDescriptionMaxLen {
			return fmt.Errorf("图文描述最多 %d 个字符（当前 %d 个）", NewsDescriptionMaxLen, utf8.RuneCountInString(description))
		}
		if picURL != "" && len(picURL) > URLMaxLen {
			return fmt.Errorf("封面图 URL 不能超过 %d 个字符（当前 %d 个）", URLMaxLen, len(picURL))
		}
		if url != "" && len(url) > URLMaxLen {
			return fmt.Errorf("跳转链接不能超过 %d 个字符（当前 %d 个）", URLMaxLen, len(url))
		}
	}
	return nil
}

// validReplyTypes 合法的回复类型
var validReplyTypes = map[string]bool{
	"text": true, "image": true, "voice": true, "video": true, "news": true,
}

// IsValidReplyType 检查回复类型是否合法
func IsValidReplyType(t string) bool {
	return validReplyTypes[t]
}

// GetKeywordMaxTotal 获取关键词总数上限
func GetKeywordMaxTotal() int {
	return KeywordMaxTotal
}
