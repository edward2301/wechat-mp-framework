// Package card 微信卡券服务
package card

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/wechat_core"

	"github.com/beego/beego/v2/client/orm"
)

// ============================================================
// 微信卡券管理服务
// 支持创建、查询、删除卡券，以及卡券核销
// ============================================================

// CardType 卡券类型常量
const (
	CardTypeGroupon       = "GROUPON"        // 团购券
	CardTypeDiscount      = "DISCOUNT"       // 折扣券
	CardTypeGift          = "GIFT"           // 礼品券
	CardTypeCash          = "CASH"           // 代金券
	CardTypeGeneralCoupon = "GENERAL_COUPON" // 通用券
)

// CardStatus 卡券状态常量
const (
	CardStatusNotVerify  = "CARD_STATUS_NOT_VERIFY"  // 待审核
	CardStatusVerifyFail = "CARD_STATUS_VERIFY_FAIL" // 审核失败
	CardStatusVerifyOK   = "CARD_STATUS_VERIFY_OK"   // 审核通过
	CardStatusDelete     = "CARD_STATUS_DELETE"      // 已删除
	CardStatusDispatch   = "CARD_STATUS_DISPATCH"    // 投放中
)

// CreateCardRequest 创建卡券请求
type CreateCardRequest struct {
	CardType string                 `json:"card_type"`
	CardInfo map[string]interface{} `json:"card_info"`
}

// WechatCardResponse 微信卡券创建响应
type WechatCardResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	CardID  string `json:"card_id"`
}

// WechatCardDetailResponse 微信卡券详情响应
type WechatCardDetailResponse struct {
	ErrCode int                    `json:"errcode"`
	ErrMsg  string                 `json:"errmsg"`
	Card    map[string]interface{} `json:"card"`
}

// WechatCardConsumeResponse 微信卡券核销响应
type WechatCardConsumeResponse struct {
	ErrCode int                    `json:"errcode"`
	ErrMsg  string                 `json:"errmsg"`
	OpenID  string                 `json:"openid"`
	Card    map[string]interface{} `json:"card"`
}

// WechatUserCardListResponse 用户卡券列表响应
type WechatUserCardListResponse struct {
	ErrCode  int    `json:"errcode"`
	ErrMsg   string `json:"errmsg"`
	CardList []struct {
		Code   string `json:"code"`
		CardID string `json:"card_id"`
	} `json:"card_list"`
}

var cardService *CardService

// GetCardService 获取卡券服务实例
func GetCardService() *CardService {
	if cardService == nil {
		cardService = &CardService{}
	}
	return cardService
}

// CardService 卡券服务
type CardService struct{}

// CreateCard 创建卡券
// cardType: 卡券类型（GROUPON/DISCOUNT/GIFT/CASH/GENERAL_COUPON）
// cardInfo: 卡券信息，包含 base_info 及卡券类型特有字段
func (s *CardService) CreateCard(req *CreateCardRequest) (string, error) {
	if req.CardType == "" {
		return "", fmt.Errorf("card_type is required")
	}
	if len(req.CardInfo) == 0 {
		return "", fmt.Errorf("card_info is required")
	}

	// 构建微信请求体
	body := map[string]interface{}{
		"card": map[string]interface{}{
			"card_type":  req.CardType,
			req.CardType: req.CardInfo,
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// 调用微信 API
	client := wechat_core.GetWechatAPIClient()
	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/create", jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to create card: %w", err)
	}

	var wechatResp WechatCardResponse
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return "", dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "创建卡券")
	}

	cardID := wechatResp.CardID

	// 保存到本地数据库
	cardInfoJSON, _ := json.Marshal(req.CardInfo)
	card := &models.WechatCard{
		CardID:   cardID,
		CardType: req.CardType,
		CardInfo: string(cardInfoJSON),
		Status:   CardStatusNotVerify,
	}

	o := orm.NewOrm()
	_, err = o.Insert(card)
	if err != nil {
		log.Get().Warnf("[CARD] CreateCard: save to local failed | card_id=%s error=%v", cardID, err)
	} else {
		log.Get().Infof("[CARD] CreateCard: save to local success | card_id=%s", cardID)
	}

	return cardID, nil
}

// GetCard 获取卡券详情
func (s *CardService) GetCard(cardID string) (map[string]interface{}, error) {
	if cardID == "" {
		return nil, fmt.Errorf("card_id is required")
	}

	reqBody := map[string]string{
		"card_id": cardID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	client := wechat_core.GetWechatAPIClient()
	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/get", jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to get card: %w", err)
	}

	var wechatResp WechatCardDetailResponse
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "获取卡券")
	}

	return wechatResp.Card, nil
}

// DeleteCard 删除卡券
func (s *CardService) DeleteCard(cardID string) error {
	if cardID == "" {
		return fmt.Errorf("card_id is required")
	}

	reqBody := map[string]string{
		"card_id": cardID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	client := wechat_core.GetWechatAPIClient()
	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/delete", jsonData)
	if err != nil {
		return fmt.Errorf("failed to delete card: %w", err)
	}

	var wechatResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "删除卡券")
	}

	// 更新本地状态
	o := orm.NewOrm()
	card := &models.WechatCard{CardID: cardID}
	if err := o.Read(card, "CardID"); err == nil {
		card.Status = CardStatusDelete
		o.Update(card, "Status")
	}

	return nil
}

// ConsumeCardCode 核销卡券
func (s *CardService) ConsumeCardCode(code, cardID string) (string, error) {
	if code == "" {
		return "", fmt.Errorf("code is required")
	}

	reqBody := map[string]string{
		"code":    code,
		"card_id": cardID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	client := wechat_core.GetWechatAPIClient()
	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/code/consume", jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to consume card code: %w", err)
	}

	var wechatResp WechatCardConsumeResponse
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return "", dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "核销卡券")
	}

	return wechatResp.OpenID, nil
}

// GetUserCardList 获取用户卡券列表
func (s *CardService) GetUserCardList(openid, cardID string) ([]struct {
	Code   string `json:"code"`
	CardID string `json:"card_id"`
}, error) {
	if openid == "" {
		return nil, fmt.Errorf("openid is required")
	}

	reqBody := map[string]string{
		"openid":  openid,
		"card_id": cardID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	client := wechat_core.GetWechatAPIClient()
	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/card/user/getcardlist", jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to get user card list: %w", err)
	}

	var wechatResp WechatUserCardListResponse
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "获取用户卡券列表")
	}

	return wechatResp.CardList, nil
}
