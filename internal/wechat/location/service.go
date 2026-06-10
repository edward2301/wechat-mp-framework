// Package location 微信用户地理位置服务
package location

import (
	"fmt"
	"math"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// ============================================================
// 微信用户地理位置管理服务
// 双写策略：
//   - Redis:  覆盖式保存最新位置（TTL 90天），用于快速查询
//   - PostgreSQL: 追加保存历史记录（持久化），用于历史查询和统计
// 原因：服务号无法持续获取用户位置，但历史记录对运营分析有参考价值，
//       近期位置用于到店、附近推荐等业务场景。
// ============================================================

// 常量
const (
	// LocationType 地理位置来源类型
	LocationTypeReported = 1 // 用户主动上报
	LocationTypeMenu     = 2 // 点击菜单上报
	LocationTypeEvent    = 3 // 事件推送

	// RedisLocationTTL Redis 中位置数据的过期时间（90 天）
	// 防止内存无限增长，同时保留足够时长的最新位置用于业务查询
	RedisLocationTTL = 90 * 24 * time.Hour
)

var locationService *LocationService

// GetLocationService 获取位置服务实例
func GetLocationService() *LocationService {
	if locationService == nil {
		locationService = &LocationService{}
	}
	return locationService
}

// LocationService 位置服务
type LocationService struct{}

// SaveLocation 保存用户地理位置（双写策略）
// 1. Redis 覆盖式保存最新位置（带 TTL）
// 2. PostgreSQL 追加保存历史记录
func (s *LocationService) SaveLocation(openid string, latitude, longitude, precision float64, locationType int) (*models.UserLocation, error) {
	now := time.Now()

	location := &models.UserLocation{
		OpenID:       openid,
		Latitude:     latitude,
		Longitude:    longitude,
		Precision:    precision,
		LocationType: locationType,
		ReportTime:   now.Unix(),
	}

	// 1. 写入 Redis（覆盖式，带 TTL 防止内存无限增长）
	if err := cache.SaveLatestLocation(openid, location); err != nil {
		return nil, fmt.Errorf("failed to save latest location to redis: %w", err)
	}

	// 2. 写入 PostgreSQL 持久化历史
	if ormer := database.GetORM(); ormer != nil {
		if _, err := ormer.Insert(location); err != nil {
			// 写入 Redis 成功但 DB 失败：记录日志但不返回错误
			// 因为最新位置已可用，历史记录丢失可接受
			return location, fmt.Errorf("failed to persist location history to db (location saved to redis): %w", err)
		}
	}

	return location, nil
}

// SaveLocationFromEvent 保存事件推送中的地理位置
func (s *LocationService) SaveLocationFromEvent(openid string, latitude, longitude, precision float64) (*models.UserLocation, error) {
	return s.SaveLocation(openid, latitude, longitude, precision, LocationTypeEvent)
}

// SaveLocationFromMessage 保存消息中的地理位置（双写策略）
func (s *LocationService) SaveLocationFromMessage(openid string, locationX, locationY, scale float64, label string) (*models.UserLocation, error) {
	now := time.Now()

	location := &models.UserLocation{
		OpenID:       openid,
		Latitude:     locationX,
		Longitude:    locationY,
		Precision:    0, // 微信位置消息不提供精度信息，置零
		LocationType: LocationTypeReported,
		Scale:        scale,
		Label:        label,
		ReportTime:   now.Unix(),
	}

	// 1. 写入 Redis（覆盖式，带 TTL 防止内存无限增长）
	if err := cache.SaveLatestLocation(openid, location); err != nil {
		return nil, fmt.Errorf("failed to save latest location to redis: %w", err)
	}

	// 2. 写入 PostgreSQL 持久化历史
	if ormer := database.GetORM(); ormer != nil {
		if _, err := ormer.Insert(location); err != nil {
			return location, fmt.Errorf("failed to persist location history to db (location saved to redis): %w", err)
		}
	}

	return location, nil
}

// GetLatestLocation 获取用户最新位置（从 Redis）
func (s *LocationService) GetLatestLocation(openid string) (*models.UserLocation, error) {
	var location models.UserLocation
	if err := cache.GetLatestLocation(openid, &location); err != nil {
		// 区分"数据不存在"和"Redis 故障"
		if cache.IsKeyNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get location: %w", err)
	}
	return &location, nil
}

// GetLocationCount 获取位置记录总数（Redis SCAN）
// 使用 SCAN 命令遍历匹配 wechat:location:* 的 key
func (s *LocationService) GetLocationCount() (int64, error) {
	count, err := cache.CountKeys(cache.PrefixLocation + "*")
	if err != nil {
		return 0, fmt.Errorf("failed to count locations: %w", err)
	}
	return count, nil
}

// CleanupOldLocations 清理过期位置记录
// 对设置了 TTL 的 key 无需手动清理（自动过期）。
// 此方法用于手动触发清理，对已过期但未释放的 key 做二次清理。
func (s *LocationService) CleanupOldLocations(days int) (int64, error) {
	if days <= 0 {
		days = 30
	}
	cutoff := time.Now().AddDate(0, 0, -days).Unix()

	deleted, err := cache.DeleteOldLocationKeys(cache.PrefixLocation+"*", cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup locations: %w", err)
	}
	return deleted, nil
}

// GetHistory 获取位置历史记录（从 PostgreSQL 分页查询）
// 支持按 OpenID 筛选
func (s *LocationService) GetHistory(openid string, page, pageSize int) ([]*models.UserLocation, int64, error) {
	ormer := database.GetORM()
	if ormer == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	cond := orm.NewCondition()
	if openid != "" {
		cond = cond.And("openid", openid)
	}

	// 查询总数
	total, err := ormer.QueryTable(new(models.UserLocation)).SetCond(cond).Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count location history: %w", err)
	}

	// 分页查询
	var records []*models.UserLocation
	offset := (page - 1) * pageSize
	_, err = ormer.QueryTable(new(models.UserLocation)).
		SetCond(cond).
		OrderBy("-report_time").
		Offset(offset).
		Limit(pageSize).
		All(&records)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query location history: %w", err)
	}

	if records == nil {
		records = []*models.UserLocation{}
	}

	return records, total, nil
}

// NearbySearch 搜索附近的用户位置（从 PostgreSQL 查询）
// 使用 bounding box 近似计算，返回每个用户的最新位置
func (s *LocationService) NearbySearch(lat, lng float64, radiusMeters int) ([]*models.UserLocation, error) {
	ormer := database.GetORM()
	if ormer == nil {
		return nil, fmt.Errorf("database not available")
	}

	if radiusMeters <= 0 || radiusMeters > 50000 {
		radiusMeters = 1000 // 默认 1 公里
	}

	// 计算 bounding box
	latDelta := float64(radiusMeters) / 111320.0
	lngDelta := float64(radiusMeters) / (111320.0 * math.Cos(lat*math.Pi/180.0))

	minLat := lat - latDelta
	maxLat := lat + latDelta
	minLng := lng - lngDelta
	maxLng := lng + lngDelta

	// 子查询：每个 openid 取最新一条位置
	sql := `SELECT t.* FROM wechat_user_location t
		INNER JOIN (
			SELECT openid, MAX(report_time) AS max_time
			FROM wechat_user_location
			WHERE latitude BETWEEN ? AND ?
			  AND longitude BETWEEN ? AND ?
			GROUP BY openid
		) t2 ON t.openid = t2.openid AND t.report_time = t2.max_time
		ORDER BY t.report_time DESC
		LIMIT 50`

	var records []*models.UserLocation
	_, err := ormer.Raw(sql, minLat, maxLat, minLng, maxLng).QueryRows(&records)
	if err != nil {
		return nil, fmt.Errorf("failed to search nearby locations: %w", err)
	}

	if records == nil {
		records = []*models.UserLocation{}
	}

	return records, nil
}
