// user 模块 - DTO 定义
package user

// 更新用户备注请求
type UpdateRemarkRequest struct {
	Remark string `json:"remark" valid:"Required"`
}

// 批量获取用户信息请求
type BatchGetUserInfoRequest struct {
	OpenIDs []string `json:"openids" valid:"Required"`
}

// 批量拉黑/取消拉黑请求
type BatchBlacklistRequest struct {
	OpenIDs []string `json:"openids" valid:"Required"`
}

// 标签创建请求
type TagCreateRequest struct {
	Name string `json:"name" valid:"Required"`
}

// 标签更新请求
type TagUpdateRequest struct {
	Name string `json:"name" valid:"Required"`
}

// 批量打标签/取消标签请求
type BatchTagRequest struct {
	OpenIDs []string `json:"openids" valid:"Required"`
	TagID   int      `json:"tagid" valid:"Required;Min(1)"`
}

// 响应类型

// UserListResponse 用户列表响应
type UserListResponse struct {
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Total    int64       `json:"total"`
	Data     interface{} `json:"data"`
}

// IncrementalSyncResponse 增量同步响应
type IncrementalSyncResponse struct {
	NewCount   int `json:"new_count"`   // 新增用户数
	UnsubCount int `json:"unsub_count"` // 取关用户数
	APICalls   int `json:"api_calls"`   // 本次消耗的 API 调用次数
}

// SyncCountResponse 同步数量响应
type SyncCountResponse struct {
	Synced      int `json:"synced"`       // 实际变更数
	TotalWechat int `json:"total_wechat"` // 微信侧黑名单总量
	TotalLocal  int `json:"total_local"`  // 本地黑名单总量
}

// UserBlacklistResponse 用户黑名单响应
type UserBlacklistResponse struct {
	OpenIDs []string `json:"openids"`
}

// CreateTagResponse 创建标签响应
type CreateTagResponse struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Message string `json:"message"`
}

// TagUsersResponse 标签用户列表响应
type TagUsersResponse struct {
	Users  interface{} `json:"users"`
	Total  int64       `json:"total"`
	Offset int         `json:"offset"`
	Limit  int         `json:"limit"`
}

// TagUserCountResponse 标签用户数量响应
type TagUserCountResponse struct {
	TagID int   `json:"tag_id"`
	Count int64 `json:"count"`
}

// ReconcileTagsResponse 标签对账响应
type ReconcileTagsResponse struct {
	TagsAdded   int `json:"tags_added"`
	TagsRemoved int `json:"tags_removed"`
	RelsAdded   int `json:"rels_added"`
	RelsRemoved int `json:"rels_removed"`
}
