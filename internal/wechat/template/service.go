// Package template 微信模板消息服务
package template

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/wechat_core"
)

// DoubleWriteTemplateRequest 模板双写请求（扩展模板信息）
type DoubleWriteTemplateRequest struct {
	TemplateID string `json:"template_id"`
	Title      string `json:"title"`
	ShortID    string `json:"short_id"`
}

// ============================================================
// 微信模板消息服务
// 支持模板消息发送、模板管理
// ============================================================

// TemplateService 模板服务
type TemplateService struct{}

var templateService *TemplateService

// GetTemplateService 获取模板服务实例
func GetTemplateService() *TemplateService {
	if templateService == nil {
		templateService = &TemplateService{}
	}
	return templateService
}

// GetTemplateList 获取模板列表
func (s *TemplateService) GetTemplateList() (*TemplateListResp, error) {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/template/get_all_private_template",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get template list: %w", err)
	}

	var result TemplateListResp
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// TemplateListResp 模板列表响应
type TemplateListResp struct {
	TemplateList []TemplateInfo `json:"template_list"`
}

// TemplateInfo 模板信息
type TemplateInfo struct {
	TemplateID      string `json:"template_id"`
	Title           string `json:"title"`
	PrimaryIndustry string `json:"primary_industry"`
	DeputyIndustry  string `json:"deputy_industry"`
	Content         string `json:"content"`
	Example         string `json:"example"`
}

// GetAvailableTemplates 获取可用模板（含字段信息）
func (s *TemplateService) GetAvailableTemplates() ([]TemplateInfo, error) {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/template/get_all_private_template",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get available templates: %w", err)
	}

	var result TemplateListResp
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	for i := range result.TemplateList {
		fields := s.parseTemplateFields(result.TemplateList[i].Content)
		result.TemplateList[i].Content = fields
	}

	return result.TemplateList, nil
}

// parseTemplateFields 解析模板字段
func (s *TemplateService) parseTemplateFields(content string) string {
	var fields []string
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "{{") && strings.Contains(line, ".DATA}}") {
			fields = append(fields, line)
		}
	}
	return strings.Join(fields, "\n")
}

// GetTemplateFields 获取模板字段
func (s *TemplateService) GetTemplateFields(templateID string) ([]string, error) {
	templates, err := s.GetTemplateList()
	if err != nil {
		return nil, err
	}

	for _, t := range templates.TemplateList {
		if t.TemplateID == templateID {
			var fields []string
			lines := strings.Split(t.Content, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, "{{") && strings.Contains(line, ".DATA}}") {
					start := strings.Index(line, "{{")
					end := strings.Index(line, ".DATA}}")
					if start != -1 && end != -1 {
						field := strings.TrimSpace(line[start+2 : end])
						fields = append(fields, field)
					}
				}
			}
			return fields, nil
		}
	}

	return nil, fmt.Errorf("template not found")
}

// AddTemplate 添加模板（存储到 Redis）
// 1. 调用微信 API 获取 template_id
// 2. 保存到 Redis
func (s *TemplateService) AddTemplate(shortID string) (*TemplateInfo, error) {
	// 调用微信 API 添加模板
	reqBody := map[string]string{"template_id_short": shortID}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/template/api_add_template",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to add template: %w", err)
	}

	var result struct {
		TemplateID string `json:"template_id"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "添加模板")
	}

	// 保存到 Redis
	template := &models.WechatTemplate{
		TemplateID: result.TemplateID,
		Title:      shortID,
	}
	s.saveTemplateToRedis(template)

	return &TemplateInfo{TemplateID: result.TemplateID}, nil
}

// saveTemplateToRedis 保存模板到 Redis
func (s *TemplateService) saveTemplateToRedis(template *models.WechatTemplate) error {
	key := cache.PrefixTemplate + template.TemplateID
	if err := cache.SetJSON(key, template, 0); err != nil {
		log.Get().Warnf("[TEMPLATE] saveTemplateToRedis: failed | template_id=%s error=%v", template.TemplateID, err)
		return err
	}
	cache.SetAdd(cache.PrefixTemplate+"ids", template.TemplateID)
	return nil
}

// deleteTemplateFromRedis 从 Redis 删除模板
func (s *TemplateService) deleteTemplateFromRedis(templateID string) error {
	key := cache.PrefixTemplate + templateID
	if err := cache.DeleteKey(key); err != nil {
		return err
	}
	cache.SetRemove(cache.PrefixTemplate+"ids", templateID)
	return nil
}

// DeleteTemplate 删除模板
func (s *TemplateService) DeleteTemplate(templateID string) error {
	// 调用微信 API 删除模板
	reqBody := map[string]string{"template_id": templateID}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/template/del",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "删除模板")
	}

	// 从 Redis 删除
	s.deleteTemplateFromRedis(templateID)

	return nil
}

// SendTemplateMessage 发送模板消息
func (s *TemplateService) SendTemplateMessage(req *SendTemplateRequest) (string, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/template/send",
		jsonData,
	)
	if err != nil {
		return "", fmt.Errorf("failed to send template message: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		MsgID   int64  `json:"msgid"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return "", dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "发送模板消息")
	}

	msgID := fmt.Sprintf("%d", result.MsgID)

	s.recordTemplateMessage(req.ToUser, req.TemplateID, msgID, "sent", 0, "")

	return msgID, nil
}

// SendTemplateRequest 发送模板消息请求
type SendTemplateRequest struct {
	ToUser      string              `json:"touser"`
	TemplateID  string              `json:"template_id"`
	URL         string              `json:"url,omitempty"`
	MiniProgram *MiniProgramRequest `json:"miniprogram,omitempty"`
	Data        map[string]any      `json:"data"`
	OpenID      string              `json:"openid,omitempty"`
}

// MiniProgramRequest 小程序跳转配置
type MiniProgramRequest struct {
	AppID    string `json:"appid"`
	PagePath string `json:"pagepath"`
}

// recordTemplateMessage 记录模板消息
func (s *TemplateService) recordTemplateMessage(openid, templateID, msgID string, status string, errCode int, errMsg string) {
	o := database.GetORM()
	if o == nil {
		return
	}

	dataJSON, _ := json.Marshal(map[string]string{"status": status})

	record := &models.WechatTemplateMessage{
		OpenID:        openid,
		TemplateID:    templateID,
		TemplateMsgID: msgID,
		Data:          string(dataJSON),
		Status:        int8(1),
		ErrCode:       errCode,
		ErrMsg:        errMsg,
		SendTime:      time.Now(),
	}
	o.Insert(record)
}

// SendNoticeTemplate 发送通知模板
func (s *TemplateService) SendNoticeTemplate(req *NoticeTemplateRequest) (string, error) {
	data := make(map[string]any)
	data["first"] = map[string]string{"value": req.First, "color": "#173177"}
	data["remark"] = map[string]string{"value": req.Remark, "color": "#173177"}

	for k, v := range req.Data {
		data[k] = map[string]string{"value": v, "color": "#333333"}
	}

	return s.SendTemplateMessage(&SendTemplateRequest{
		ToUser:     req.OpenID,
		TemplateID: req.TemplateID,
		URL:        req.URL,
		Data:       data,
	})
}

// NoticeTemplateRequest 通知模板请求
type NoticeTemplateRequest struct {
	OpenID     string
	TemplateID string
	First      string
	Remark     string
	Data       map[string]string
	URL        string
}

// SendOrderTemplate 发送订单通知模板
func (s *TemplateService) SendOrderTemplate(req *OrderTemplateRequest) (string, error) {
	data := map[string]any{
		"first":    map[string]string{"value": req.First, "color": "#173177"},
		"keyword1": map[string]string{"value": req.OrderID, "color": "#333333"},
		"keyword2": map[string]string{"value": req.OrderStatus, "color": "#333333"},
		"keyword3": map[string]string{"value": req.OrderAmount, "color": "#333333"},
		"keyword4": map[string]string{"value": req.OrderTime, "color": "#333333"},
		"remark":   map[string]string{"value": req.Remark, "color": "#173177"},
	}

	return s.SendTemplateMessage(&SendTemplateRequest{
		ToUser:     req.OpenID,
		TemplateID: req.TemplateID,
		URL:        req.URL,
		Data:       data,
	})
}

// OrderTemplateRequest 订单模板请求
type OrderTemplateRequest struct {
	OpenID      string
	TemplateID  string
	First       string
	OrderID     string
	OrderStatus string
	OrderAmount string
	OrderTime   string
	Remark      string
	URL         string
}

// SendPaymentTemplate 发送支付通知模板
func (s *TemplateService) SendPaymentTemplate(req *PaymentTemplateRequest) (string, error) {
	data := map[string]any{
		"first":    map[string]string{"value": req.First, "color": "#173177"},
		"keyword1": map[string]string{"value": req.OrderID, "color": "#333333"},
		"keyword2": map[string]string{"value": req.PaymentAmount, "color": "#333333"},
		"keyword3": map[string]string{"value": req.PaymentTime, "color": "#333333"},
		"keyword4": map[string]string{"value": req.PaymentMethod, "color": "#333333"},
		"remark":   map[string]string{"value": req.Remark, "color": "#173177"},
	}

	return s.SendTemplateMessage(&SendTemplateRequest{
		ToUser:     req.OpenID,
		TemplateID: req.TemplateID,
		URL:        req.URL,
		Data:       data,
	})
}

// PaymentTemplateRequest 支付模板请求
type PaymentTemplateRequest struct {
	OpenID        string
	TemplateID    string
	First         string
	OrderID       string
	PaymentAmount string
	PaymentTime   string
	PaymentMethod string
	Remark        string
	URL           string
}

// SendShippingTemplate 发送发货通知模板
func (s *TemplateService) SendShippingTemplate(req *ShippingTemplateRequest) (string, error) {
	data := map[string]any{
		"first":    map[string]string{"value": req.First, "color": "#173177"},
		"keyword1": map[string]string{"value": req.OrderID, "color": "#333333"},
		"keyword2": map[string]string{"value": req.ShippingCompany, "color": "#333333"},
		"keyword3": map[string]string{"value": req.TrackingNumber, "color": "#333333"},
		"remark":   map[string]string{"value": req.Remark, "color": "#173177"},
	}

	return s.SendTemplateMessage(&SendTemplateRequest{
		ToUser:     req.OpenID,
		TemplateID: req.TemplateID,
		URL:        req.URL,
		Data:       data,
	})
}

// ShippingTemplateRequest 发货模板请求
type ShippingTemplateRequest struct {
	OpenID          string
	TemplateID      string
	First           string
	OrderID         string
	ShippingCompany string
	TrackingNumber  string
	Remark          string
	URL             string
}

// GetLocalTemplateList 获取本地模板列表（从 Redis）
func (s *TemplateService) GetLocalTemplateList() ([]models.WechatTemplate, error) {
	ids, err := cache.SetMembers(cache.PrefixTemplate + "ids")
	if err != nil {
		return nil, err
	}

	var templates []models.WechatTemplate
	for _, id := range ids {
		var template models.WechatTemplate
		key := cache.PrefixTemplate + id
		if err := cache.GetJSON(key, &template); err != nil {
			log.Get().Warnf("[TEMPLATE] GetLocalTemplateList: skip corrupted | id=%s error=%v", id, err)
			continue
		}
		templates = append(templates, template)
	}

	return templates, nil
}

// SyncTemplates 同步模板到本地
func (s *TemplateService) SyncTemplates() (int, error) {
	templates, err := s.GetTemplateList()
	if err != nil {
		return 0, err
	}

	count := 0
	for _, t := range templates.TemplateList {
		template := &models.WechatTemplate{
			TemplateID:      t.TemplateID,
			Title:           t.Title,
			PrimaryIndustry: t.PrimaryIndustry,
			DeputyIndustry:  t.DeputyIndustry,
			Content:         t.Content,
			Example:         t.Example,
		}
		s.saveTemplateToRedis(template)
		count++
	}

	return count, nil
}

// ============================================================
// 模板消息进阶接口（补齐xlsx中的3个缺失接口）
// ============================================================

// QueryBlockedTemplateMsg 查询拦截的模板消息
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Blocked_message.html
func (s *TemplateService) QueryBlockedTemplateMsg(appid string) (map[string]any, error) {
	if appid == "" {
		appid = wechat_core.GetWechatAPIClient().AppID()
	}
	body := map[string]string{"appid": appid}
	jsonData, _ := json.Marshal(body)
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/wxa/sec/queryblocktmplmsg",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("查询拦截的模板消息失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetIndustry 获取行业信息
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Template_Message_Interface.html#获取设置的行业信息
func (s *TemplateService) GetIndustry() (map[string]any, error) {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPGet(
		"https://api.weixin.qq.com/cgi-bin/template/get_industry",
	)
	if err != nil {
		return nil, fmt.Errorf("获取行业信息失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// SetIndustry 设置所属行业
// 文档: https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Template_Message_Interface.html#设置所属行业
func (s *TemplateService) SetIndustry(industryID1, industryID2 string) (map[string]any, error) {
	body := map[string]string{
		"industry_id1": industryID1,
		"industry_id2": industryID2,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/template/api_set_industry",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("设置所属行业失败: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return result, nil
}

// GetTemplateMessageList 获取模板消息记录
func (s *TemplateService) GetTemplateMessageList(page, pageSize int) ([]models.WechatTemplateMessage, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(&models.WechatTemplateMessage{})
	total, _ := qs.Count()

	var messages []models.WechatTemplateMessage
	_, err := qs.OrderBy("-id").Offset((page - 1) * pageSize).Limit(pageSize).All(&messages)
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}
