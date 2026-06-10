// oauth 模块 - DTO 定义
package oauth

// OAuthFlowRequest 完整授权流程请求
type OAuthFlowRequest struct {
	Code string `json:"code" valid:"Required"`
}

// ============================================================
// 授权响应 DTO
// ============================================================

// GenerateAuthURLResponse 生成授权URL响应
type GenerateAuthURLResponse struct {
	URL     string `json:"url"`
	State   string `json:"state"`
	FullURL string `json:"full_url"`
}

// GetAccessTokenResponse 获取access_token响应
type GetAccessTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
}

// RefreshTokenResponse 刷新access_token响应
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
}

// CheckTokenResponse 检验access_token响应
type CheckTokenResponse struct {
	Valid bool `json:"valid"`
}

// ListOAuthStatesResponse 授权状态列表响应
type ListOAuthStatesResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// CleanupStatesResponse 清理授权状态响应
type CleanupStatesResponse struct {
	DeletedCount int64 `json:"deleted_count"`
}

// PCLoginURLResponse PC端扫码登录URL响应
type PCLoginURLResponse struct {
	URL string `json:"url"`
}
