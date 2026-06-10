// template 模块 - DTO 定义
package template

// AddTemplateRequest 添加模板请求
type AddTemplateRequest struct {
	ShortID string `json:"short_id" valid:"Required"`
}

// SendNoticeTemplateRequest 发送通知模板请求
type SendNoticeTemplateRequest struct {
	ToUser     string `json:"touser" valid:"Required"`
	TemplateID string `json:"template_id" valid:"Required"`
	Content    string `json:"content" valid:"Required"`
	URL        string `json:"url"`
}

// SendOrderTemplateRequest 发送订单模板请求
type SendOrderTemplateRequest struct {
	ToUser     string `json:"touser" valid:"Required"`
	TemplateID string `json:"template_id" valid:"Required"`
	OrderNo    string `json:"order_no" valid:"Required"`
	Status     string `json:"status" valid:"Required"`
	Amount     string `json:"amount" valid:"Required"`
	Remark     string `json:"remark"`
}

// SendPaymentTemplateRequest 发送支付模板请求
type SendPaymentTemplateRequest struct {
	ToUser     string `json:"touser" valid:"Required"`
	TemplateID string `json:"template_id" valid:"Required"`
	OrderNo    string `json:"order_no" valid:"Required"`
	Amount     string `json:"amount" valid:"Required"`
	PayType    string `json:"pay_type" valid:"Required"`
	Remark     string `json:"remark"`
}

// SendShippingTemplateRequest 发送发货模板请求
type SendShippingTemplateRequest struct {
	ToUser       string `json:"touser" valid:"Required"`
	TemplateID   string `json:"template_id" valid:"Required"`
	DeliveryNo   string `json:"delivery_no" valid:"Required"`
	DeliveryName string `json:"delivery_name" valid:"Required"`
	Status       string `json:"status" valid:"Required"`
	Remark       string `json:"remark"`
}

// SetIndustryRequest 设置所属行业请求
type SetIndustryRequest struct {
	IndustryID1 string `json:"industry_id1" valid:"Required"`
	IndustryID2 string `json:"industry_id2" valid:"Required"`
}

// QueryBlockedTemplateMsgRequest 查询拦截的模板消息请求
type QueryBlockedTemplateMsgRequest struct {
	AppID string `json:"appid"`
}

// SyncTemplatesResponse 同步模板响应
type SyncTemplatesResponse struct {
	Synced int `json:"synced"`
}

// TemplateMessageListResponse 模板消息列表响应
type TemplateMessageListResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// BatchSendTemplateRequest 批量发送模板消息请求
type BatchSendTemplateRequest struct {
	ToUsers     []string               `json:"tousers" valid:"Required"`
	TemplateID  string                 `json:"template_id" valid:"Required"`
	URL         string                 `json:"url"`
	MiniProgram *MiniProgramConfig     `json:"miniprogram"`
	Data        map[string]interface{} `json:"data"`
}

// MiniProgramConfig 小程序配置
type MiniProgramConfig struct {
	AppID    string `json:"appid"`
	PagePath string `json:"pagepath"`
}

// BatchSendTemplateResponse 批量发送模板消息响应
type BatchSendTemplateResponse struct {
	BatchID      string   `json:"batch_id"`      // 批次 ID，用于查询实时进度
	Total        int      `json:"total"`         // 本次请求的用户总数
	Published    int      `json:"published"`     // 成功投递到 MQ 的数量
	FailedOpenID []string `json:"failed_openid"` // MQ 发布失败的用户
}

// BatchProgressResponse 批量发送进度响应
type BatchProgressResponse struct {
	BatchID    string `json:"batch_id"`
	Total      int    `json:"total"`
	Sent       int    `json:"sent"`
	Failed     int    `json:"failed"`
	Pending    int    `json:"pending"`
	Status     string `json:"status"` // "processing" | "completed" | "aborted"
	TemplateID string `json:"template_id"`
	CreatedAt  int64  `json:"created_at"`
}
