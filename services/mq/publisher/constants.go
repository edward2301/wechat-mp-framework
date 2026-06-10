package publisher

// ============================================================
// Channel 常量（Routing Key，RabbitMQ topic exchange 路由依据）
// ============================================================

const (
	ChannelText        = "wechat.msg.text"
	ChannelImage       = "wechat.msg.image"
	ChannelVoice       = "wechat.msg.voice"
	ChannelVideo       = "wechat.msg.video"
	ChannelEventSub    = "wechat.event.subscribe"
	ChannelEventUnsub  = "wechat.event.unsubscribe"
	ChannelEventClick  = "wechat.event.click"
	ChannelPayNotify   = "wechat.pay.notify"
	ChannelTemplateMsg = "wechat.template.send"
	ChannelCSMsg       = "wechat.cs.msg.send"
)
