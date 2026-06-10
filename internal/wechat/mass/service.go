// Package mass 群发消息服务
package mass

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/wechat_core"
)

// MassSendService 群发消息服务
type MassSendService struct{}

// MassSendRequest 群发请求
type MassSendRequest struct {
	MsgType      string `json:"msg_type"`       // 消息类型：text/news/image/voice/video
	Content      string `json:"content"`        // 文本内容（text类型必填）
	MediaID      string `json:"media_id"`       // 素材ID（图文/图片/语音/视频类型必填）
	Title        string `json:"title"`          // 标题（图文消息选填）
	Description  string `json:"description"`    // 描述（图文消息选填）
	ThumbMediaID string `json:"thumb_media_id"` // 缩略图ID（视频消息必填）
	TagID        int64  `json:"tag_id"`         // 标签ID（0表示全部用户）
	SendToAll    bool   `json:"send_to_all"`    // 是否发送给全部用户
}

// PreviewRequest 预览请求
type PreviewRequest struct {
	MsgType      string `json:"msg_type"`       // 消息类型
	Content      string `json:"content"`        // 文本内容
	MediaID      string `json:"media_id"`       // 素材ID
	OpenID       string `json:"openid"`         // 接收人OpenID
	Title        string `json:"title"`          // 标题
	Description  string `json:"description"`    // 描述
	ThumbMediaID string `json:"thumb_media_id"` // 缩略图ID
}

// SpeedRequest 设置群发速度请求
type SpeedRequest struct {
	Speed int `json:"speed"` // 速度：0-即时，1-高速，2-正常，3-慢速
}

var massService *MassSendService
var massServiceOnce sync.Once

// GetMassSendService 获取群发服务实例
func GetMassSendService() *MassSendService {
	massServiceOnce.Do(func() {
		massService = &MassSendService{}
	})
	return massService
}

// CreateMassSend 创建群发任务
// 微信群发接口限制：
// 1. 订阅号每天只能群发1条消息，服务号每月4条
// 2. 预览接口无限制
// 3. 删除群发消息接口只能删除已发送的消息
func (s *MassSendService) CreateMassSend(req *MassSendRequest) (*models.MassSendRecord, error) {
	// 验证消息类型和内容
	if err := s.validateRequest(req); err != nil {
		return nil, err
	}

	// 创建本地记录
	record := &models.MassSendRecord{
		MsgType:      req.MsgType,
		Content:      req.Content,
		MediaID:      req.MediaID,
		Title:        req.Title,
		Description:  req.Description,
		ThumbMediaID: req.ThumbMediaID,
		FilterTagID:  req.TagID,
		SendToAll:    req.SendToAll,
		Status:       models.MassSendStatusPending,
		AppID:        utils.GetConfig("wechat_appid"),
	}

	if req.SendToAll {
		record.FilterTagName = "全部用户"
	}

	o := orm.NewOrm()
	id, err := o.Insert(record)
	if err != nil {
		return nil, fmt.Errorf("创建群发记录失败: %w", err)
	}
	record.ID = id

	// 调用微信接口发送
	if err := s.sendToWechat(record); err != nil {
		record.Status = models.MassSendStatusFailed
		record.ErrorMsg = err.Error()
		o.Update(record, "status", "error_msg")
		return record, err
	}

	return record, nil
}

// PreviewMassSend 预览群发消息
func (s *MassSendService) PreviewMassSend(req *PreviewRequest) error {
	if req.OpenID == "" {
		return fmt.Errorf("接收人OpenID不能为空")
	}

	if err := s.validatePreviewRequest(req); err != nil {
		return err
	}

	// 构建微信预览请求
	previewReq := s.buildPreviewRequest(req)

	// 序列化为JSON
	jsonData, err := json.Marshal(previewReq)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	// 调用微信预览接口
	apiClient := wechat_core.GetWechatAPIClient()
	var result struct {
		Errcode int    `json:"errcode"`
		Errmsg  string `json:"errmsg"`
	}

	resp, err := apiClient.WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/mass/preview",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("预览请求失败: %w", err)
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Errcode != 0 {
		return dto.NewWechatAPIError(result.Errcode, result.Errmsg, "预览群发消息")
	}

	log.Info("群发预览发送成功，接收人: %s", req.OpenID)
	return nil
}

// DeleteMassSend 删除群发消息（只能删除已发送的消息）
func (s *MassSendService) DeleteMassSend(msgID string) error {
	if msgID == "" {
		return fmt.Errorf("消息ID不能为空")
	}

	apiClient := wechat_core.GetWechatAPIClient()

	// 构建删除请求
	deleteReq := map[string]string{
		"msg_id": msgID,
	}

	// 序列化为JSON
	jsonData, err := json.Marshal(deleteReq)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	var result struct {
		Errcode int    `json:"errcode"`
		Errmsg  string `json:"errmsg"`
	}

	resp, err := apiClient.WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/mass/delete",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("删除请求失败: %w", err)
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Errcode != 0 {
		return dto.NewWechatAPIError(result.Errcode, result.Errmsg, "删除群发消息")
	}

	// 更新本地记录状态
	o := orm.NewOrm()
	var record models.MassSendRecord
	if err := o.QueryTable(&record).Filter("msg_id", msgID).One(&record); err == nil {
		record.Status = models.MassSendStatusCanceled
		o.Update(&record, "status")
	}

	log.Info("群发消息删除成功，msgID: %s", msgID)
	return nil
}

// GetMassSendList 获取群发列表
func (s *MassSendService) GetMassSendList(page, pageSize int) ([]models.MassSendRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	appid := utils.GetConfig("wechat_appid")

	o := orm.NewOrm()
	qs := o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid)

	// 获取总数
	total, err := qs.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("获取总数失败: %w", err)
	}

	// 分页查询
	var records []models.MassSendRecord
	_, err = qs.OrderBy("-created_at").Offset(offset).Limit(pageSize).All(&records)
	if err != nil {
		return nil, 0, fmt.Errorf("查询列表失败: %w", err)
	}

	return records, total, nil
}

// GetMassSendByID 获取群发详情
func (s *MassSendService) GetMassSendByID(id int64) (*models.MassSendRecord, error) {
	o := orm.NewOrm()
	var record models.MassSendRecord
	if err := o.QueryTable(&record).Filter("id", id).One(&record); err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("群发记录不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	return &record, nil
}

// SetMassSendSpeed 设置群发速度
// 微信接口限制：每个账号每月只能修改4次群发速度
func (s *MassSendService) SetMassSendSpeed(speed int) error {
	if speed < 0 || speed > 3 {
		return fmt.Errorf("无效的速度值，范围0-3")
	}

	apiClient := wechat_core.GetWechatAPIClient()

	speedReq := map[string]int{
		"speed": speed,
	}

	// 序列化为JSON
	jsonData, err := json.Marshal(speedReq)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	var result struct {
		Errcode int    `json:"errcode"`
		Errmsg  string `json:"errmsg"`
	}

	resp, err := apiClient.WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/mass/speed/set",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("设置速度请求失败: %w", err)
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Errcode != 0 {
		return dto.NewWechatAPIError(result.Errcode, result.Errmsg, "设置群发速度")
	}

	log.Info("群发速度设置成功，速度级别: %d", speed)
	return nil
}

// GetMassSendSpeed 获取当前群发速度
func (s *MassSendService) GetMassSendSpeed() (int, error) {
	apiClient := wechat_core.GetWechatAPIClient()

	var result struct {
		Errcode     int    `json:"errcode"`
		Errmsg      string `json:"errmsg"`
		Speed       int    `json:"speed"`
		SpeedTime   int64  `json:"speed_time"`
		RemainCount int    `json:"remain_count"`
	}

	resp, err := apiClient.WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/mass/speed/get",
		nil,
	)
	if err != nil {
		return 0, fmt.Errorf("获取速度请求失败: %w", err)
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Errcode != 0 {
		return 0, dto.NewWechatAPIError(result.Errcode, result.Errmsg, "获取群发速度")
	}

	return result.Speed, nil
}

// GetMassSendStatistics 获取群发统计信息
func (s *MassSendService) GetMassSendStatistics() (map[string]interface{}, error) {
	appid := utils.GetConfig("wechat_appid")
	o := orm.NewOrm()

	totalCount, _ := o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid).Count()

	sentCount, _ := o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid).Filter("status", models.MassSendStatusSent).Count()

	failedCount, _ := o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid).Filter("status", models.MassSendStatusFailed).Count()

	pendingCount, _ := o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid).Filter("status", models.MassSendStatusPending).Count()

	// 计算总发送人数
	var records []models.MassSendRecord
	o.QueryTable(&models.MassSendRecord{}).Filter("appid", appid).Filter("status", models.MassSendStatusSent).All(&records)

	var totalSendCount int64
	for _, r := range records {
		totalSendCount += r.SendCount
	}

	return map[string]interface{}{
		"total_count":      totalCount,
		"sent_count":       sentCount,
		"failed_count":     failedCount,
		"pending_count":    pendingCount,
		"total_send_count": totalSendCount,
	}, nil
}

// GetMassSendByMsgID 根据微信消息ID获取记录
func (s *MassSendService) GetMassSendByMsgID(msgID string) (*models.MassSendRecord, error) {
	o := orm.NewOrm()
	var record models.MassSendRecord
	if err := o.QueryTable(&record).Filter("msg_id", msgID).One(&record); err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("群发记录不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	return &record, nil
}

// UpdateMassSendStatus 更新群发状态
func (s *MassSendService) UpdateMassSendStatus(id int64, status int8, msgID, msgDataID string, sendCount, filterCount, errorCount int64) error {
	o := orm.NewOrm()
	var record models.MassSendRecord
	record.ID = id

	if err := o.Read(&record); err != nil {
		return fmt.Errorf("读取记录失败: %w", err)
	}

	record.Status = status
	if msgID != "" {
		record.MsgID = msgID
	}
	if msgDataID != "" {
		record.MsgDataID = msgDataID
	}
	record.SendCount = sendCount
	record.FilterCount = filterCount
	record.ErrorCount = errorCount
	record.SentAt = time.Now()

	_, err := o.Update(&record, "status", "msg_id", "msg_data_id", "send_count", "filter_count", "error_count", "sent_at")
	return err
}

// ============================================================
// 私有方法
// ============================================================

// validateRequest 验证群发请求
func (s *MassSendService) validateRequest(req *MassSendRequest) error {
	if req.MsgType == "" {
		return fmt.Errorf("消息类型不能为空")
	}

	validTypes := map[string]bool{
		models.MassSendMsgTypeText:  true,
		models.MassSendMsgTypeImage: true,
		models.MassSendMsgTypeVoice: true,
		models.MassSendMsgTypeVideo: true,
		models.MassSendMsgTypeNews:  true,
	}

	if !validTypes[req.MsgType] {
		return fmt.Errorf("无效的消息类型: %s", req.MsgType)
	}

	switch req.MsgType {
	case models.MassSendMsgTypeText:
		if req.Content == "" {
			return fmt.Errorf("文本消息内容不能为空")
		}
	case models.MassSendMsgTypeNews, models.MassSendMsgTypeImage, models.MassSendMsgTypeVoice:
		if req.MediaID == "" {
			return fmt.Errorf("素材ID不能为空")
		}
	case models.MassSendMsgTypeVideo:
		if req.MediaID == "" {
			return fmt.Errorf("素材ID不能为空")
		}
		if req.ThumbMediaID == "" {
			return fmt.Errorf("视频消息缩略图ID不能为空")
		}
	}

	return nil
}

// validatePreviewRequest 验证预览请求
func (s *MassSendService) validatePreviewRequest(req *PreviewRequest) error {
	if req.OpenID == "" {
		return fmt.Errorf("接收人OpenID不能为空")
	}

	if req.MsgType == "" {
		return fmt.Errorf("消息类型不能为空")
	}

	validTypes := map[string]bool{
		models.MassSendMsgTypeText:  true,
		models.MassSendMsgTypeImage: true,
		models.MassSendMsgTypeVoice: true,
		models.MassSendMsgTypeVideo: true,
		models.MassSendMsgTypeNews:  true,
	}

	if !validTypes[req.MsgType] {
		return fmt.Errorf("无效的消息类型: %s", req.MsgType)
	}

	switch req.MsgType {
	case models.MassSendMsgTypeText:
		if req.Content == "" {
			return fmt.Errorf("文本消息内容不能为空")
		}
	case models.MassSendMsgTypeNews, models.MassSendMsgTypeImage, models.MassSendMsgTypeVoice, models.MassSendMsgTypeVideo:
		if req.MediaID == "" {
			return fmt.Errorf("素材ID不能为空")
		}
	}

	return nil
}

// sendToWechat 调用微信群发接口
func (s *MassSendService) sendToWechat(record *models.MassSendRecord) error {
	apiClient := wechat_core.GetWechatAPIClient()

	// 构建发送请求
	sendReq := s.buildSendRequest(record)

	// 序列化为JSON
	jsonData, err := json.Marshal(sendReq)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	var result struct {
		Errcode   int    `json:"errcode"`
		Errmsg    string `json:"errmsg"`
		MsgID     int64  `json:"msg_id"`
		MsgDataID string `json:"msg_data_id"`
		MsgTime   int64  `json:"msg_time"`
	}

	resp, err := apiClient.WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/message/mass/sendall",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("群发请求失败: %w", err)
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Errcode != 0 {
		return dto.NewWechatAPIError(result.Errcode, result.Errmsg, "发送群发消息")
	}

	// 更新记录
	record.Status = models.MassSendStatusSending
	record.MsgID = fmt.Sprintf("%d", result.MsgID)
	record.MsgDataID = result.MsgDataID
	record.SentAt = time.Unix(result.MsgTime, 0)

	o := orm.NewOrm()
	if _, err := o.Update(record, "status", "msg_id", "msg_data_id", "sent_at"); err != nil {
		log.Warn("更新群发记录失败: %v", err)
	}

	log.Info("群发消息创建成功，msgID: %s", record.MsgID)
	return nil
}

// buildSendRequest 构建群发请求体
func (s *MassSendService) buildSendRequest(record *models.MassSendRecord) map[string]interface{} {
	req := map[string]interface{}{
		"filter": map[string]interface{}{
			"is_to_all": record.SendToAll,
		},
		"msgtype": record.MsgType,
	}

	switch record.MsgType {
	case models.MassSendMsgTypeText:
		req["text"] = map[string]string{
			"content": record.Content,
		}
	case models.MassSendMsgTypeImage:
		req["image"] = map[string]string{
			"media_id": record.MediaID,
		}
	case models.MassSendMsgTypeVoice:
		req["voice"] = map[string]string{
			"media_id": record.MediaID,
		}
	case models.MassSendMsgTypeVideo:
		// 需要先上传视频素材
		req["video"] = map[string]string{
			"media_id":       record.MediaID,
			"thumb_media_id": record.ThumbMediaID,
		}
	case models.MassSendMsgTypeNews:
		req["mpnews"] = map[string]string{
			"media_id": record.MediaID,
		}
	}

	// 如果不是发给全部用户，需要指定标签
	if !record.SendToAll && record.FilterTagID > 0 {
		req["filter"] = map[string]interface{}{
			"is_to_all": false,
			"tag_id":    record.FilterTagID,
		}
	}

	return req
}

// buildPreviewRequest 构建预览请求体
func (s *MassSendService) buildPreviewRequest(req *PreviewRequest) map[string]interface{} {
	result := map[string]interface{}{
		"touser":  req.OpenID,
		"msgtype": req.MsgType,
	}

	switch req.MsgType {
	case models.MassSendMsgTypeText:
		result["text"] = map[string]string{
			"content": req.Content,
		}
	case models.MassSendMsgTypeImage:
		result["image"] = map[string]string{
			"media_id": req.MediaID,
		}
	case models.MassSendMsgTypeVoice:
		result["voice"] = map[string]string{
			"media_id": req.MediaID,
		}
	case models.MassSendMsgTypeVideo:
		result["video"] = map[string]string{
			"media_id":       req.MediaID,
			"thumb_media_id": req.ThumbMediaID,
		}
	case models.MassSendMsgTypeNews:
		result["mpnews"] = map[string]string{
			"media_id": req.MediaID,
		}
	}

	return result
}
