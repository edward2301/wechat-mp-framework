// menu 模块 - DTO 定义
package menu

// ============================================================
// 菜单管理 DTO
// ============================================================

// CreateMenuRequest 创建菜单请求
type CreateMenuRequest struct {
	MenuName   string `json:"menu_name" valid:"Required"`
	MenuType   string `json:"menu_type"`
	MenuKey    string `json:"menu_key"`
	MenuURL    string `json:"menu_url"`
	AppID      string `json:"appid"`
	PagePath   string `json:"pagepath"`
	MediaID    string `json:"media_id"`
	PicMediaID string `json:"pic_media_id"`
	ParentID   int64  `json:"parent_id"`
	SortOrder  int    `json:"sort_order"`
	Status     int8   `json:"status"`
}

// UpdateMenuRequest 更新菜单请求
type UpdateMenuRequest struct {
	MenuName   string `json:"menu_name"`
	MenuType   string `json:"menu_type"`
	MenuKey    string `json:"menu_key"`
	MenuURL    string `json:"menu_url"`
	AppID      string `json:"appid"`
	PagePath   string `json:"pagepath"`
	MediaID    string `json:"media_id"`
	PicMediaID string `json:"pic_media_id"`
	SortOrder  int    `json:"sort_order"`
	Status     int8   `json:"status"`
	ClearType  bool   `json:"clear_type"`
}

// PublishMenuRequest 发布菜单请求
type PublishMenuRequest struct {
	MenuIDs []int64 `json:"menu_ids"`
}

// UpdateMenuTypeRequest 更新菜单类型请求
type UpdateMenuTypeRequest struct {
	MenuType string `json:"menu_type" valid:"Required"`
}

// BatchCreateMenuRequest 批量创建菜单请求
type BatchCreateMenuRequest struct {
	Buttons []BatchMenuButton `json:"buttons" valid:"Required"`
}

// BatchMenuButton 批量菜单按钮
type BatchMenuButton struct {
	Name       string            `json:"name" valid:"Required"`
	Type       string            `json:"type"`
	Key        string            `json:"key"`
	URL        string            `json:"url"`
	AppID      string            `json:"appid"`
	PagePath   string            `json:"pagepath"`
	MediaID    string            `json:"media_id"`
	MenuType   string            `json:"menu_type"`
	MenuName   string            `json:"menu_name"`
	MenuKey    string            `json:"menu_key"`
	MenuURL    string            `json:"menu_url"`
	ParentID   int64             `json:"parent_id"`
	SortOrder  int               `json:"sort_order"`
	Status     int8              `json:"status"`
	SubButtons []BatchMenuButton `json:"sub_buttons"`
}

// DeleteMenuRequest 删除菜单请求
type DeleteMenuRequest struct {
	MenuID int64 `json:"menu_id"`
}

// ============================================================
// 个性化菜单 DTO
// ============================================================

// PersonalizedMenuButton 个性化菜单按钮
type PersonalizedMenuButton struct {
	Name      string                   `json:"name" valid:"Required"`
	Type      string                   `json:"type"`
	Key       string                   `json:"key"`
	URL       string                   `json:"url"`
	AppID     string                   `json:"appid"`
	PagePath  string                   `json:"pagepath"`
	MediaID   string                   `json:"media_id"`
	SubButton []PersonalizedMenuButton `json:"sub_button,omitempty"`
}

// CreatePersonalizedMenuRequest 创建个性化菜单请求
type CreatePersonalizedMenuRequest struct {
	Buttons  []PersonalizedMenuButton `json:"buttons" valid:"Required"`
	TagID    string                   `json:"tag_id"`   // 标签ID（简化：按标签匹配）
	Sex      string                   `json:"sex"`      // 性别
	Country  string                   `json:"country"`  // 国家
	Province string                   `json:"province"` // 省份
	City     string                   `json:"city"`     // 城市
	Platform string                   `json:"platform"` // 客户端平台
	Language string                   `json:"language"` // 语言
}

// CreatePersonalizedMenuResponse 创建个性化菜单响应
type CreatePersonalizedMenuResponse struct {
	MenuID int64 `json:"menuid"`
}

// TryMatchPersonalizedMenuRequest 尝试匹配个性化菜单请求
type TryMatchPersonalizedMenuRequest struct {
	OpenID string `json:"openid" valid:"Required"`
}

// DeletePersonalizedMenuRequest 删除个性化菜单请求
type DeletePersonalizedMenuRequest struct {
	MenuID int64 `json:"menuid" valid:"Required"`
}

// ============================================================
// 菜单管理响应 DTO
// ============================================================

// CreateMenuResponse 创建菜单响应
type CreateMenuResponse struct {
	ID   int64  `json:"id"`
	Warn string `json:"warn,omitempty"`
}

// UpdateMenuTypeResponse 更新菜单类型响应（无变化/无需修改）
type UpdateMenuTypeResponse struct {
	Message  string `json:"message"`
	MenuID   int    `json:"menu_id"`
	MenuType string `json:"menu_type"`
}

// UpdateMenuTypeSuccessResponse 更新菜单类型成功响应
type UpdateMenuTypeSuccessResponse struct {
	Message     string `json:"message"`
	MenuID      int    `json:"menu_id"`
	MenuName    string `json:"menu_name"`
	OldMenuType string `json:"old_menu_type"`
	NewMenuType string `json:"new_menu_type"`
}

// MenuTypesResponse 菜单类型列表响应
type MenuTypesResponse struct {
	AccountType string              `json:"account_type"`
	IsAdvanced  bool                `json:"is_advanced"`
	MenuTypes   []map[string]string `json:"menu_types"`
}

// BatchCreateMenuResponse 批量创建菜单响应
type BatchCreateMenuResponse struct {
	IDs  []int64 `json:"ids"`
	Warn string  `json:"warn,omitempty"`
}
