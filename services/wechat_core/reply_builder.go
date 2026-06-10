package wechat_core

import (
	"fmt"
	"time"
)

// ============================================================
// 微信被动回复消息构建器
// 所有回复函数均使用 CDATA 包裹文本字段，符合微信 XML 规范
// ============================================================

// NewsArticle 图文消息条目
type NewsArticle struct {
	Title       string
	Description string
	PicUrl      string
	Url         string
}

// BuildTextReply 构建文本回复XML（所有文本字段使用CDATA包裹，符合微信规范）
func BuildTextReply(toUser, fromUser, content string) string {
	return fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[text]]></MsgType>
<Content><![CDATA[%s]]></Content>
</xml>`, toUser, fromUser, time.Now().Unix(), content)
}

// BuildImageReply 构建图片回复XML（CDATA 包裹）
func BuildImageReply(toUser, fromUser, mediaId string) string {
	return fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[image]]></MsgType>
<Image>
<MediaId><![CDATA[%s]]></MediaId>
</Image>
</xml>`, toUser, fromUser, time.Now().Unix(), mediaId)
}

// BuildVoiceReply 构建语音回复XML（CDATA 包裹）
func BuildVoiceReply(toUser, fromUser, mediaId string) string {
	return fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[voice]]></MsgType>
<Voice>
<MediaId><![CDATA[%s]]></MediaId>
</Voice>
</xml>`, toUser, fromUser, time.Now().Unix(), mediaId)
}

// BuildVideoReply 构建视频回复XML（CDATA 包裹，符合微信规范）
func BuildVideoReply(toUser, fromUser, mediaId, title, description string) string {
	return fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[video]]></MsgType>
<Video>
<MediaId><![CDATA[%s]]></MediaId>
<Title><![CDATA[%s]]></Title>
<Description><![CDATA[%s]]></Description>
</Video>
</xml>`, toUser, fromUser, time.Now().Unix(), mediaId, title, description)
}

// BuildMusicReply 构建音乐回复XML（CDATA 包裹，符合微信规范）
func BuildMusicReply(toUser, fromUser, title, description, musicUrl, hqMusicUrl, thumbMediaId string) string {
	return fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[music]]></MsgType>
<Music>
<Title><![CDATA[%s]]></Title>
<Description><![CDATA[%s]]></Description>
<MusicUrl><![CDATA[%s]]></MusicUrl>
<HQMusicUrl><![CDATA[%s]]></HQMusicUrl>
<ThumbMediaId><![CDATA[%s]]></ThumbMediaId>
</Music>
</xml>`, toUser, fromUser, time.Now().Unix(), title, description, musicUrl, hqMusicUrl, thumbMediaId)
}

// BuildNewsReply 构建图文回复XML（最多8条，CDATA 包裹所有文本字段）
func BuildNewsReply(toUser, fromUser string, articles []NewsArticle) string {
	if len(articles) > 8 {
		articles = articles[:8]
	}

	now := time.Now().Unix()
	buf := fmt.Sprintf(`<xml>
<ToUserName><![CDATA[%s]]></ToUserName>
<FromUserName><![CDATA[%s]]></FromUserName>
<CreateTime>%d</CreateTime>
<MsgType><![CDATA[news]]></MsgType>
<ArticleCount>%d</ArticleCount>
<Articles>
`, toUser, fromUser, now, len(articles))

	for _, a := range articles {
		buf += fmt.Sprintf(`<item>
<Title><![CDATA[%s]]></Title>
<Description><![CDATA[%s]]></Description>
<PicUrl><![CDATA[%s]]></PicUrl>
<Url><![CDATA[%s]]></Url>
</item>
`, a.Title, a.Description, a.PicUrl, a.Url)
	}

	buf += `</Articles>
</xml>`
	return buf
}

// BuildTextReplySafe 构建文本回复XML（所有文本字段使用CDATA）
// 已废弃：BuildTextReply 已改为 CDATA 实现，此函数保留向后兼容
func BuildTextReplySafe(toUser, fromUser, content string) string {
	return BuildTextReply(toUser, fromUser, content)
}
