// handler.go - 用户管理控制器
package user

import (
	"fmt"
	"strconv"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/user"
	"wechat-beego-framework/services/cron"
)

// Handler 用户管理控制器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建用户管理处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetUserList 获取用户列表
func (h *Handler) GetUserList() {
	nextOpenID := h.GetString("next_openid")

	svc := user.GetUserService()
	result, err := svc.GetUserList(nextOpenID)
	if err != nil {
		h.Fail(500, "获取用户列表失败: "+err.Error())
		return
	}

	h.Success(result)
}

// GetLocalUserList 获取本地用户列表（支持搜索与筛选）
func (h *Handler) GetLocalUserList() {
	params := h.GetPageParams()
	keyword := h.GetString("keyword", "")
	subscribeStatus, _ := h.GetInt("subscribe_status", -1)
	blacklistStatus, _ := h.GetInt("blacklist_status", -1)
	tagID, _ := h.GetInt("tag_id", 0)

	svc := user.GetUserService()
	filter := user.UserListFilter{
		Keyword:         keyword,
		SubscribeStatus: subscribeStatus,
		BlacklistStatus: blacklistStatus,
		TagID:           tagID,
	}
	users, total, err := svc.GetLocalUserList(params.Page, params.PageSize, filter)
	if err != nil {
		h.Fail(500, "获取本地用户列表失败: "+err.Error())
		return
	}

	h.Success(UserListResponse{
		Page:     params.Page,
		PageSize: params.PageSize,
		Total:    total,
		Data:     users,
	})
}

// GetLocalUser 获取本地用户
func (h *Handler) GetLocalUser() {
	openid := h.GetString(":openid")

	svc := user.GetUserService()
	userData, err := svc.GetLocalUser(openid)
	if err != nil {
		h.Fail(404, "用户不存在")
		return
	}

	h.Success(userData)
}

// GetUserInfo 获取用户信息
func (h *Handler) GetUserInfo() {
	openid := h.GetString(":openid")

	svc := user.GetUserService()
	info, err := svc.GetUserInfo(openid)
	if err != nil {
		h.Fail(500, "获取用户信息失败: "+err.Error())
		return
	}

	h.Success(info)
}

// SyncUserInfo 同步用户信息
func (h *Handler) SyncUserInfo() {
	openid := h.GetString(":openid")

	svc := user.GetUserService()
	localUser, err := svc.SyncUserToLocal(openid)
	if err != nil {
		h.Fail(500, "同步用户信息失败: "+err.Error())
		return
	}

	h.Success(localUser)
}

// UpdateRemark 更新用户备注
func (h *Handler) UpdateRemark() {
	openid := h.GetString(":openid")

	var req UpdateRemarkRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetUserService()
	if err := svc.UpdateRemark(openid, req.Remark); err != nil {
		h.Fail(500, "更新备注失败: "+err.Error())
		return
	}

	h.SuccessMsg("备注更新成功")
}

// GetUserTags 获取用户标签
func (h *Handler) GetUserTags() {
	openid := h.GetString(":openid")

	svc := user.GetUserService()
	tags, err := svc.GetUserTagIDs(openid)
	if err != nil {
		h.Fail(500, "获取用户标签失败: "+err.Error())
		return
	}

	h.Success(tags)
}

// BatchGetUserInfo 批量获取用户信息
func (h *Handler) BatchGetUserInfo() {
	var req BatchGetUserInfoRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetUserService()
	users, err := svc.BatchGetUserInfo(req.OpenIDs)
	if err != nil {
		h.Fail(500, "批量获取用户信息失败: "+err.Error())
		return
	}

	h.Success(users)
}

// SyncAllUsers 同步所有用户（通过定时任务调度器触发，复用分布式锁+锁续期）
func (h *Handler) SyncAllUsers() {

	release, err := cron.GetCronService().AcquireTaskLockWithRenewal("sync-user-info")
	if err != nil {
		h.Fail(409, "全量同步任务正在执行中，请稍后再试")
		return
	}
	defer release()

	count, err := user.GetUserService().SyncAllUsers()
	if err != nil {
		h.Fail(500, "同步用户失败: "+err.Error())
		return
	}

	h.Success(SyncCountResponse{Synced: count})
}

// SyncIncrementalUsers 增量同步用户（手动触发）：仅处理新增和取关用户，减少 API 调用
func (h *Handler) SyncIncrementalUsers() {
	newCount, unsubCount, err := user.GetUserService().SyncIncremental()
	if err != nil {
		h.Fail(500, "增量同步用户失败: "+err.Error())
		return
	}

	h.Success(IncrementalSyncResponse{
		NewCount:   newCount,
		UnsubCount: unsubCount,
		APICalls:   1 + (newCount+99)/100,
	})
}

// GetUserBlacklist 获取黑名单
func (h *Handler) GetUserBlacklist() {
	nextOpenID := h.GetString("next_openid")

	svc := user.GetUserService()
	blacklistPage, err := svc.GetUserBlacklist(nextOpenID)
	if err != nil {
		h.Fail(500, "获取黑名单失败: "+err.Error())
		return
	}

	h.Success(UserBlacklistResponse{OpenIDs: blacklistPage.Data.OpenIDs})
}

// GetBlacklistUsers 获取本地黑名单用户列表（分页）
func (h *Handler) GetBlacklistUsers() {
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)

	svc := user.GetUserService()
	users, total, err := svc.GetBlacklistUsersFromLocal(page, pageSize, "")
	if err != nil {
		h.Fail(500, "获取黑名单用户列表失败: "+err.Error())
		return
	}

	h.Success(UserListResponse{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Data:     users,
	})
}

// SyncBlacklist 手动触发黑名单同步
func (h *Handler) SyncBlacklist() {

	svc := user.GetUserService()
	result := svc.SyncBlacklistToLocal()

	h.Success(SyncCountResponse{
		Synced:      result.Updated,
		TotalWechat: result.TotalWechat,
		TotalLocal:  result.TotalLocal,
	})
}

// BatchBlacklist 拉黑用户
func (h *Handler) BatchBlacklist() {

	var req BatchBlacklistRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetUserService()
	if err := svc.BatchBlacklist(req.OpenIDs); err != nil {
		h.Fail(500, "拉黑用户失败: "+err.Error())
		return
	}

	h.SuccessMsg("用户已拉黑")
}

// BatchUnblacklist 取消拉黑
func (h *Handler) BatchUnblacklist() {

	var req BatchBlacklistRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetUserService()
	if err := svc.BatchUnblacklist(req.OpenIDs); err != nil {
		h.Fail(500, "取消拉黑失败: "+err.Error())
		return
	}

	h.SuccessMsg("用户已取消拉黑")
}

// GetTags 获取标签列表
func (h *Handler) GetTags() {

	svc := user.GetTagService()
	tags, err := svc.GetTags()
	if err != nil {
		h.Fail(500, "获取标签列表失败: "+err.Error())
		return
	}

	h.Success(tags)
}

// SyncTags 同步标签到本地
func (h *Handler) SyncTags() {

	svc := user.GetTagService()
	count, err := svc.SyncTagsFromWechat()
	if err != nil {
		h.Fail(500, "同步标签失败: "+err.Error())
		return
	}

	h.Success(SyncCountResponse{Synced: count})
}

// GetLocalTags 获取本地标签列表
func (h *Handler) GetLocalTags() {

	svc := user.GetTagService()
	tags, err := svc.GetLocalTags()
	if err != nil {
		h.Fail(500, "获取标签失败: "+err.Error())
		return
	}

	h.Success(tags)
}

// CreateTag 创建标签
func (h *Handler) CreateTag() {

	var req TagCreateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetTagService()
	tag, err := svc.CreateTag(req.Name)
	if err != nil {
		h.Fail(500, "创建标签失败: "+err.Error())
		return
	}

	h.Success(CreateTagResponse{
		ID:      tag.ID,
		Name:    tag.Name,
		Count:   tag.Count,
		Message: "标签已创建",
	})
}

// UpdateTag 更新标签
func (h *Handler) UpdateTag() {
	idStr := h.GetString(":id")
	id, _ := strconv.Atoi(idStr)

	var req TagUpdateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := user.GetTagService()
	if err := svc.UpdateTag(id, req.Name); err != nil {
		h.Fail(500, "更新标签失败: "+err.Error())
		return
	}

	h.SuccessMsg("标签已更新")
}

// DeleteTag 删除标签
func (h *Handler) DeleteTag() {
	idStr := h.GetString(":id")
	id, _ := strconv.Atoi(idStr)
	force := h.GetString("force") == "true"

	svc := user.GetTagService()

	if !force {
		canDelete, userCount, _ := svc.CheckTagBeforeDelete(id)
		if !canDelete && userCount > 0 {
			h.Fail(400, fmt.Sprintf("该标签下有 %d 个用户，请先移除用户或使用 force=true 参数强制删除", userCount))
			return
		}
	}

	if err := svc.DeleteTag(id); err != nil {
		h.Fail(500, "删除标签失败: "+err.Error())
		return
	}

	h.SuccessMsg("标签已删除")
}

// GetTagUsers 获取标签下用户
func (h *Handler) GetTagUsers() {
	idStr := h.GetString(":id")
	id, _ := strconv.Atoi(idStr)
	offset, _ := strconv.Atoi(h.GetString("offset"))
	limit, _ := strconv.Atoi(h.GetString("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	svc := user.GetTagService()
	details, total, err := svc.GetTagUsersFromLocal(id, offset, limit)
	if err != nil {
		h.Fail(404, "标签不存在")
		return
	}

	h.Success(TagUsersResponse{
		Users:  details,
		Total:  total,
		Offset: offset,
		Limit:  limit,
	})
}

// BatchTagUsers 批量打标签
func (h *Handler) BatchTagUsers() {
	var req BatchTagRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	svc := user.GetTagService()
	if err := svc.BatchTagUsers(req.OpenIDs, req.TagID); err != nil {
		h.Fail(500, "打标签失败: "+err.Error())
		return
	}

	h.SuccessMsg("标签打成功")
}

// BatchUntagUsers 批量取消标签
func (h *Handler) BatchUntagUsers() {
	var req BatchTagRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	svc := user.GetTagService()
	if err := svc.BatchUntagUsers(req.OpenIDs, req.TagID); err != nil {
		h.Fail(500, "取消标签失败: "+err.Error())
		return
	}

	h.SuccessMsg("标签已取消")
}

// GetTagUserCount 获取标签下用户数量
func (h *Handler) GetTagUserCount() {
	idStr := h.GetString(":id")
	id, _ := strconv.Atoi(idStr)

	if id == 0 {
		h.Fail(400, "tag id is required")
		return
	}

	svc := user.GetTagService()
	count, err := svc.GetTagUserCount(id)
	if err != nil {
		if err.Error() == "tag not found" {
			h.Fail(404, "标签不存在")
			return
		}
		h.Fail(500, "获取标签用户数量失败: "+err.Error())
		return
	}

	h.Success(TagUserCountResponse{
		TagID: id,
		Count: count,
	})
}

// ReconcileTags 对账标签（同步微信与本地标签差异）
// POST /wechat/tags/reconcile
func (h *Handler) ReconcileTags() {
	svc := user.GetTagService()
	tagAdded, tagRemoved, relAdded, relRemoved, err := svc.ReconcileTagData()
	if err != nil {
		h.Fail(500, "对账标签失败: "+err.Error())
		return
	}

	h.Success(ReconcileTagsResponse{
		TagsAdded:   tagAdded,
		TagsRemoved: tagRemoved,
		RelsAdded:   relAdded,
		RelsRemoved: relRemoved,
	})
}
