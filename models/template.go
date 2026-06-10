// Package models 数据模型
package models

import "time"

// ============================================================
// 微信模板消息模型
// ============================================================

// WechatTemplate 模板消息配置表
type WechatTemplate struct {
	ID              int64     `json:"id" orm:"column(id);auto"`
	TemplateID      string    `json:"template_id" orm:"column(template_id);size(100);unique"`   // 模板ID
	Title           string    `json:"title" orm:"column(title);size(100)"`                      // 模板标题
	PrimaryIndustry string    `json:"primary_industry" orm:"column(primary_industry);size(50)"` // 主行业
	DeputyIndustry  string    `json:"deputy_industry" orm:"column(deputy_industry);size(50)"`   // 副行业
	Content         string    `json:"content" orm:"column(content);type(text)"`                 // 模板内容
	Example         string    `json:"example" orm:"column(example);type(text)"`                 // 模板示例
	AppID           string    `json:"appid" orm:"column(appid);size(32)"`                       // 所属公众号AppID
	Status          int8      `json:"status" orm:"column(status);default(1)"`                   // 状态：0-禁用，1-启用
	CreatedAt       time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt       time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (WechatTemplate) TableName() string {
	return "wechat_template"
}

// WechatTemplateMessage 模板消息发送记录表
type WechatTemplateMessage struct {
	ID            int64  `json:"id" orm:"column(id);auto"`
	OpenID        string `json:"openid" orm:"column(openid);size(64)"`                    // 用户openid
	TemplateID    string `json:"template_id" orm:"column(template_id);size(100)"`         // 模板ID
	TemplateMsgID string `json:"template_msg_id" orm:"column(template_msg_id);size(100)"` // 微信返回的msgid
	URL           string `json:"url" orm:"column(url);size(500)"`                         // 点击详情跳转链接
	MiniProgram   string `json:"miniprogram" orm:"column(miniprogram);size(500)"`         // 小程序配置（JSON）
	// TopColor 已于微信平台废弃，设置无效
	Data      string    `json:"data" orm:"column(data);type(text)"`       // 模板数据（JSON）
	Status    int8      `json:"status" orm:"column(status);default(0)"`   // 状态：0-待发送，1-已发送，2-发送失败
	ErrCode   int       `json:"errcode" orm:"column(errcode);default(0)"` // 错误码
	ErrMsg    string    `json:"errmsg" orm:"column(errmsg);size(200)"`    // 错误信息
	SendTime  time.Time `json:"send_time" orm:"column(send_time)"`        // 发送时间
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// TableName 设置表名
func (WechatTemplateMessage) TableName() string {
	return "wechat_template_message"
}

// TemplateSendRequest 发送模板消息请求
type TemplateSendRequest struct {
	OpenID      string               `json:"openid" valid:"Required"`      // 用户openid
	TemplateID  string               `json:"template_id" valid:"Required"` // 模板ID
	URL         string               `json:"url"`                          // 点击跳转链接
	MiniProgram *TemplateMiniProgram `json:"miniprogram"`                  // 小程序配置
	// TopColor 已于微信平台废弃，设置无效
	Data map[string]TemplateDataItem `json:"data" valid:"Required"` // 模板数据
}

// TemplateMiniProgram 模板消息小程序配置
type TemplateMiniProgram struct {
	AppID    string `json:"appid"`    // 小程序appid
	PagePath string `json:"pagepath"` // 小程序页面路径
}

// TemplateDataItem 模板数据项
type TemplateDataItem struct {
	Value string `json:"value"` // 消息内容
	Color string `json:"color"` // 字体颜色
}
