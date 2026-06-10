package location

import (
	"strconv"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/location"
)

// Handler 地理位置管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建地理位置处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetLatestLocation 获取用户最新地理位置（Redis）
// GET /wechat/location/:openid
func (h *Handler) GetLatestLocation() {
	openid := h.GetString(":openid")
	if openid == "" {
		h.Fail(400, "openid不能为空")
		return
	}

	svc := location.GetLocationService()
	loc, err := svc.GetLatestLocation(openid)
	if err != nil {
		h.LogRequest("GetLatestLocation").WithField("openid", openid).WithError(err).LogError("获取用户最新位置失败")
		h.Fail(500, "获取位置失败，请稍后重试")
		return
	}

	if loc == nil {
		h.Success(nil)
		return
	}

	h.Success(loc)
}

// GetLocationHistory 获取位置历史记录（从 PostgreSQL 分页查询）
// GET /wechat/location/history?openid=xxx&page=1&page_size=20
func (h *Handler) GetLocationHistory() {
	openid := h.GetString("openid", "")
	pageParams := h.GetPageParams()

	svc := location.GetLocationService()
	records, total, err := svc.GetHistory(openid, pageParams.Page, pageParams.PageSize)
	if err != nil {
		h.LogRequest("GetLocationHistory").
			WithField("openid", openid).
			WithField("page", pageParams.Page).
			WithError(err).
			LogError("获取位置历史失败")
		h.Fail(500, "获取位置历史失败，请稍后重试")
		return
	}

	h.SuccessPage(records, total, pageParams.Page, pageParams.PageSize)
}

// NearbySearch 附近位置搜索（从 PostgreSQL 查询）
// GET /wechat/location/nearby?lat=23.12&lng=113.32&radius=1000
func (h *Handler) NearbySearch() {
	latStr := h.GetString("lat")
	lngStr := h.GetString("lng")
	if latStr == "" || lngStr == "" {
		h.Fail(400, "缺少纬度参数lat或经度参数lng")
		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lng, err2 := strconv.ParseFloat(lngStr, 64)
	if err1 != nil || err2 != nil {
		h.Fail(400, "lat和lng必须是有效的数字")
		return
	}

	radius, _ := h.GetInt("radius", 1000)

	svc := location.GetLocationService()
	records, err := svc.NearbySearch(lat, lng, radius)
	if err != nil {
		h.LogRequest("NearbySearch").
			WithField("lat", lat).WithField("lng", lng).WithField("radius", radius).
			WithError(err).LogError("附近位置搜索失败")
		h.Fail(500, "附近位置搜索失败，请稍后重试")
		return
	}

	h.Success(records)
}

// GetLocationStats 获取位置统计
// GET /wechat/location/stats
func (h *Handler) GetLocationStats() {
	svc := location.GetLocationService()
	total, err := svc.GetLocationCount()
	if err != nil {
		h.LogRequest("GetLocationStats").WithError(err).LogError("获取位置统计失败")
		h.Fail(500, "获取位置统计失败，请稍后重试")
		return
	}
	h.Success(map[string]interface{}{
		"total_locations": total,
	})
}

// CleanupLocation 清理过期位置记录
// DELETE /wechat/location/cleanup?days=30
func (h *Handler) CleanupLocation() {
	daysStr := h.GetString("days", "30")
	days := 30
	if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
		days = d
	}
	svc := location.GetLocationService()
	deleted, err := svc.CleanupOldLocations(days)
	if err != nil {
		h.LogRequest("CleanupLocation").WithField("days", days).WithError(err).LogError("清理位置记录失败")
		h.Fail(500, "清理位置记录失败，请稍后重试")
		return
	}
	h.Success(map[string]interface{}{
		"deleted": deleted,
		"days":    days,
	})
}

// LocationHandler 向后兼容别名
type LocationHandler = Handler
