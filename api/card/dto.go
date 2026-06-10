package card

// ============================================================
// 卡券管理 DTO
// ============================================================

// CreateCardRequest 创建卡券请求
type CreateCardRequest struct {
	CardType string                 `json:"card_type" valid:"Required"`
	CardInfo map[string]interface{} `json:"card_info" valid:"Required"`
}

// CreateCardResponse 创建卡券响应
type CreateCardResponse struct {
	CardID string `json:"card_id"`
}

// GetCardRequest 获取卡券请求
type GetCardRequest struct {
	CardID string `json:"card_id"`
}

// DeleteCardRequest 删除卡券请求
type DeleteCardRequest struct {
	CardID int64 `json:"card_id"`
}

// ConsumeCardCodeRequest 核销卡券请求
type ConsumeCardCodeRequest struct {
	Code   string `json:"code" valid:"Required"`
	CardID string `json:"card_id"`
}

// GetUserCardListRequest 获取用户卡券列表请求
type GetUserCardListRequest struct {
	OpenID string `json:"openid" valid:"Required"`
	CardID string `json:"card_id"`
}

// GetUserCardListResponse 获取用户卡券列表响应
type GetUserCardListResponse struct {
	CardList []UserCardItem `json:"card_list"`
}

// UserCardItem 用户卡券项
type UserCardItem struct {
	Code   string `json:"code"`
	CardID string `json:"card_id"`
}

// ConsumeCardCodeResponse 核销卡券响应
type ConsumeCardCodeResponse struct {
	OpenID string `json:"openid"`
}
