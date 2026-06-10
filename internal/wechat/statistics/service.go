// Package statistics 数据统计服务
package statistics

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/internal/wechat/keyword"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/database"
)

// StatisticsService 数据统计服务
type StatisticsService struct{}

// 统计数据结构
type (
	// UserStats 用户统计数据
	UserStats struct {
		TotalUsers         int64            `json:"total_users"`         // 总用户数
		ActiveUsers        int64            `json:"active_users"`        // 活跃用户数
		NewUsers           int64            `json:"new_users"`           // 新增用户
		Unsubscribed       int64            `json:"unsubscribed"`        // 取消关注
		NetGrowth          int64            `json:"net_growth"`          // 净增长
		ActiveRate         float64          `json:"active_rate"`         // 活跃率
		GenderDistribution map[string]int64 `json:"gender_distribution"` // 性别分布
		RegionDistribution map[string]int64 `json:"region_distribution"` // 地区分布
		DailyStats         []DailyUserStat  `json:"daily_stats"`         // 每日统计
	}

	// DailyUserStat 每日用户统计
	DailyUserStat struct {
		Date         string `json:"date"`         // 日期
		NewUsers     int64  `json:"new_users"`    // 新增用户
		Unsubscribed int64  `json:"unsubscribed"` // 取消关注
		NetGrowth    int64  `json:"net_growth"`   // 净增长
	}

	// MessageStats 消息统计数据
	MessageStats struct {
		TotalMessages      int64              `json:"total_messages"`      // 总消息数
		TodayMessages      int64              `json:"today_messages"`      // 今日消息
		AvgDailyMessages   float64            `json:"avg_daily_messages"`  // 日均消息
		TypeDistribution   map[string]int64   `json:"type_distribution"`   // 消息类型分布
		HourlyDistribution map[int]int64      `json:"hourly_distribution"` // 小时分布
		DailyStats         []DailyMessageStat `json:"daily_stats"`         // 每日统计
	}

	// DailyMessageStat 每日消息统计
	DailyMessageStat struct {
		Date       string `json:"date"`        // 日期
		Count      int64  `json:"count"`       // 消息数量
		TextCount  int64  `json:"text_count"`  // 文本消息
		ImageCount int64  `json:"image_count"` // 图片消息
		VoiceCount int64  `json:"voice_count"` // 语音消息
		VideoCount int64  `json:"video_count"` // 视频消息
	}

	// InterfaceStats 接口统计数据
	InterfaceStats struct {
		TotalCalls       int64                `json:"total_calls"`       // 总调用次数
		TodayCalls       int64                `json:"today_calls"`       // 今日调用
		AvgDailyCalls    float64              `json:"avg_daily_calls"`   // 日均调用
		TypeDistribution map[string]int64     `json:"type_distribution"` // 接口类型分布
		DailyStats       []DailyInterfaceStat `json:"daily_stats"`       // 每日统计
	}

	// DailyInterfaceStat 每日接口统计
	DailyInterfaceStat struct {
		Date  string `json:"date"`  // 日期
		Calls int64  `json:"calls"` // 调用次数
	}

	// ArticleStats 图文统计数据（预留）
	ArticleStats struct {
		TotalArticles int64 `json:"total_articles"` // 总文章数
		TotalRead     int64 `json:"total_read"`     // 总阅读量
		TotalLike     int64 `json:"total_like"`     // 总点赞量
	}

	// OverviewStats 概览统计数据
	OverviewStats struct {
		UserStats    *UserStats    `json:"user_stats"`
		MessageStats *MessageStats `json:"message_stats"`
		KeywordStats *KeywordStats `json:"keyword_stats"`
	}

	// KeywordStats 关键词统计数据
	KeywordStats struct {
		TotalRules  int64            `json:"total_rules"`  // 总规则数
		ActiveRules int64            `json:"active_rules"` // 启用规则
		TotalHits   int64            `json:"total_hits"`   // 总命中次数
		TopKeywords []KeywordHitStat `json:"top_keywords"` // 高频关键词
	}

	// KeywordHitStat 关键词命中统计
	KeywordHitStat struct {
		Keyword  string `json:"keyword"`   // 关键词
		HitCount int64  `json:"hit_count"` // 命中次数
	}
)

var statisticsService *StatisticsService
var statisticsServiceOnce sync.Once

// GetStatisticsService 获取统计服务实例
func GetStatisticsService() *StatisticsService {
	statisticsServiceOnce.Do(func() {
		statisticsService = &StatisticsService{}
	})
	return statisticsService
}

// GetOverview 获取数据概览
func (s *StatisticsService) GetOverview(startDate, endDate string) (*OverviewStats, error) {
	userStats, err := s.GetUserStats(startDate, endDate)
	if err != nil {
		return nil, err
	}

	messageStats, err := s.GetMessageStats(startDate, endDate)
	if err != nil {
		return nil, err
	}

	keywordStats, err := s.GetKeywordStats()
	if err != nil {
		return nil, err
	}

	return &OverviewStats{
		UserStats:    userStats,
		MessageStats: messageStats,
		KeywordStats: keywordStats,
	}, nil
}

// GetUserStats 获取用户统计数据（基于 PostgreSQL）
func (s *StatisticsService) GetUserStats(startDate, endDate string) (*UserStats, error) {
	stats := &UserStats{
		GenderDistribution: make(map[string]int64),
		RegionDistribution: make(map[string]int64),
		DailyStats:         []DailyUserStat{},
	}

	start, end := s.parseDateRange(startDate, endDate)

	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	// 总用户数（已关注）
	total, err := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()
	if err == nil {
		stats.TotalUsers = total
	}

	// 活跃用户数：时间范围内有消息交互的独立用户
	var activeUsers int64
	if err := o.Raw("SELECT COUNT(DISTINCT from_username) FROM wechat_message WHERE created_at >= ? AND created_at <= ?",
		start, end).QueryRow(&activeUsers); err == nil {
		stats.ActiveUsers = activeUsers
	}

	// 活跃率
	if stats.TotalUsers > 0 {
		stats.ActiveRate = float64(stats.ActiveUsers) / float64(stats.TotalUsers) * 100
	}

	// 时间范围内新增用户（按 subscribe_time 过滤）
	newCount, err := o.QueryTable(new(models.WechatUserInfo)).
		Filter("subscribe_status", 1).
		Filter("subscribe_time__gte", start.Unix()).
		Filter("subscribe_time__lte", end.Unix()).
		Count()
	if err == nil {
		stats.NewUsers = newCount
	}

	// 取消关注数（时间范围内取消关注的用户数）
	unsubCount, err := o.QueryTable(new(models.WechatUserInfo)).
		Filter("subscribe_status", 0).
		Filter("unsubscribe_time__gte", start.Unix()).
		Filter("unsubscribe_time__lte", end.Unix()).
		Count()
	if err == nil {
		stats.Unsubscribed = unsubCount
	}

	// 净增长
	stats.NetGrowth = stats.NewUsers - stats.Unsubscribed

	// 性别分布（未存储，留空）
	// 微信自 2021-12-27 起不再返回昵称/性别/地区等字段，相关统计不再可用

	// 地区分布（未存储，留空）

	// 每日统计（从 wechat_user_stat_daily 查询）
	stats.DailyStats = s.getDailyUserStats(start, end)

	return stats, nil
}

// GetMessageStats 获取消息统计数据（优化：使用SQL聚合代替全表加载）
func (s *StatisticsService) GetMessageStats(startDate, endDate string) (*MessageStats, error) {
	o := orm.NewOrm()
	stats := &MessageStats{
		TypeDistribution:   make(map[string]int64),
		HourlyDistribution: make(map[int]int64),
		DailyStats:         []DailyMessageStat{},
	}

	// 解析日期
	start, end := s.parseDateRange(startDate, endDate)

	// 总消息数
	total, _ := o.QueryTable(&models.WechatMessage{}).Count()
	stats.TotalMessages = total

	// 今日消息数
	today := utils.LocalToday()
	todayCount, _ := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", today).
		Count()
	stats.TodayMessages = todayCount

	// 时间范围内的消息
	qs := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", start).
		Filter("created_at__lte", end)

	timeRangeCount, _ := qs.Count()
	if timeRangeCount > 0 {
		days := end.Sub(start).Hours() / 24
		if days < 1 {
			days = 1
		}
		stats.AvgDailyMessages = float64(timeRangeCount) / days
	}

	// 消息类型分布（使用SQL聚合）
	type msgTypeStat struct {
		MsgType string
		Count   int64
	}
	var msgTypeStats []msgTypeStat
	o.Raw("SELECT COALESCE(NULLIF(msg_type, ''), 'unknown') as msg_type, COUNT(*) as count FROM wechat_message GROUP BY msg_type").QueryRows(&msgTypeStats)

	for _, ms := range msgTypeStats {
		stats.TypeDistribution[ms.MsgType] = ms.Count
	}

	// 小时分布（使用SQL聚合）
	type hourlyStat struct {
		Hour  int
		Count int64
	}
	var hourlyStats []hourlyStat
	o.Raw("SELECT HOUR(created_at) as hour, COUNT(*) as count FROM wechat_message GROUP BY HOUR(created_at)").QueryRows(&hourlyStats)

	for _, hs := range hourlyStats {
		stats.HourlyDistribution[hs.Hour] = hs.Count
	}

	// 每日统计
	stats.DailyStats = s.getDailyMessageStats(start, end)

	return stats, nil
}

// GetInterfaceStats 获取接口统计数据
// 由于没有独立的接口调用记录表，这里基于消息处理记录进行统计
func (s *StatisticsService) GetInterfaceStats(startDate, endDate string) (*InterfaceStats, error) {
	o := orm.NewOrm()
	stats := &InterfaceStats{
		TypeDistribution: make(map[string]int64),
		DailyStats:       []DailyInterfaceStat{},
	}

	// 解析日期
	start, end := s.parseDateRange(startDate, endDate)

	// 总调用数（基于消息总数）
	total, _ := o.QueryTable(&models.WechatMessage{}).Count()
	stats.TotalCalls = total

	// 今日调用
	today := utils.LocalToday()
	todayCount, _ := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", today).
		Count()
	stats.TodayCalls = todayCount

	// 时间范围内的调用
	qs := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", start).
		Filter("created_at__lte", end)

	timeRangeCount, _ := qs.Count()
	if timeRangeCount > 0 {
		days := end.Sub(start).Hours() / 24
		if days < 1 {
			days = 1
		}
		stats.AvgDailyCalls = float64(timeRangeCount) / days
	}

	// 消息类型分布作为接口类型分布
	var messages []models.WechatMessage
	qs.All(&messages)

	typeMap := make(map[string]int64)
	for _, msg := range messages {
		msgType := msg.MsgType
		if msgType == "" {
			msgType = "unknown"
		}
		typeMap[msgType]++
	}
	stats.TypeDistribution = typeMap

	// 每日统计
	stats.DailyStats = s.getDailyInterfaceStats(start, end)

	return stats, nil
}

// GetArticleStats 获取图文统计数据
// 图文分析需要微信图文数据接口支持，当前版本预留
func (s *StatisticsService) GetArticleStats(startDate, endDate string) (*ArticleStats, error) {
	stats := &ArticleStats{
		TotalArticles: 0,
		TotalRead:     0,
		TotalLike:     0,
	}
	return stats, nil
}

// GetKeywordStats 获取关键词统计数据（从 Redis）
func (s *StatisticsService) GetKeywordStats() (*KeywordStats, error) {
	svc := keyword.GetKeywordService()
	keywords, err := svc.GetKeywordList()
	if err != nil {
		return nil, err
	}

	stats := &KeywordStats{
		TopKeywords: []KeywordHitStat{},
		TotalRules:  int64(len(keywords)),
	}

	totalHits := int64(0)
	for _, kw := range keywords {
		if kw.Status == 1 {
			stats.ActiveRules++
		}
		totalHits += kw.HitCount
		stats.TopKeywords = append(stats.TopKeywords, KeywordHitStat{
			Keyword:  kw.Keyword,
			HitCount: kw.HitCount,
		})
	}
	stats.TotalHits = totalHits

	// 按命中次数排序，取前10
	s.sortKeywordsByHits(stats.TopKeywords)
	if len(stats.TopKeywords) > 10 {
		stats.TopKeywords = stats.TopKeywords[:10]
	}

	return stats, nil
}

// GetDailyTrend 获取每日趋势数据
func (s *StatisticsService) GetDailyTrend(startDate, endDate string) (map[string][]interface{}, error) {
	start, end := s.parseDateRange(startDate, endDate)

	userStats := s.getDailyUserStats(start, end)
	messageStats := s.getDailyMessageStats(start, end)

	// 合并数据
	trend := make(map[string][]interface{})
	userTrend := make([]interface{}, len(userStats))
	for i, us := range userStats {
		userTrend[i] = us
	}
	trend["users"] = userTrend

	msgTrend := make([]interface{}, len(messageStats))
	for i, ms := range messageStats {
		msgTrend[i] = ms
	}
	trend["messages"] = msgTrend

	return trend, nil
}

// Helper methods

// parseDateRange 解析日期范围
func (s *StatisticsService) parseDateRange(startDate, endDate string) (time.Time, time.Time) {
	now := time.Now()
	var start, end time.Time

	if startDate != "" {
		t, err := time.Parse("2006-01-02", startDate)
		if err == nil {
			start = t
		}
	} else {
		start = now.AddDate(0, 0, -30) // 默认30天
	}

	if endDate != "" {
		t, err := time.Parse("2006-01-02", endDate)
		if err == nil {
			end = t.Add(24*time.Hour - time.Second) // 当天结束
		}
	} else {
		end = now
	}

	return start, end
}

// getDailyUserStats 从 wechat_user_stat_daily 表获取每日用户统计
func (s *StatisticsService) getDailyUserStats(start, end time.Time) []DailyUserStat {
	o := database.GetORM()
	if o == nil {
		return []DailyUserStat{}
	}

	// 从数据库查询时间范围内的每日统计
	var dbStats []models.WechatUserStatDaily
	_, err := o.QueryTable(new(models.WechatUserStatDaily)).
		Filter("date__gte", start.Format("2006-01-02")).
		Filter("date__lte", end.Format("2006-01-02")).
		All(&dbStats)
	if err != nil {
		return []DailyUserStat{}
	}

	// 构建日期映射
	statMap := make(map[string]models.WechatUserStatDaily)
	for _, s := range dbStats {
		statMap[s.Date] = s
	}

	// 遍历日期范围填充数据（确保无遗漏）
	var stats []DailyUserStat
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		if s, exists := statMap[dayStr]; exists {
			stats = append(stats, DailyUserStat{
				Date:         dayStr,
				NewUsers:     s.NewCount,
				Unsubscribed: s.UnsubCount,
				NetGrowth:    s.NewCount - s.UnsubCount,
			})
		} else {
			stats = append(stats, DailyUserStat{
				Date: dayStr,
			})
		}
	}

	if stats == nil {
		stats = []DailyUserStat{}
	}
	return stats
}

// getDailyUserStatsWithFilter 获取每日用户统计（支持筛选条件）
func (s *StatisticsService) getDailyUserStatsWithFilter(start, end time.Time, cond *orm.Condition) []DailyUserStat {
	return s.getDailyUserStats(start, end)
}

// getDailyMessageStats 获取每日消息统计（优化：使用SQL GROUP BY代替循环查询）
func (s *StatisticsService) getDailyMessageStats(start, end time.Time) []DailyMessageStat {
	o := orm.NewOrm()
	var stats []DailyMessageStat

	// 使用单次SQL查询获取按日期和类型分组的消息统计
	type dailyMsgStatResult struct {
		Date    string
		MsgType string
		Count   int64
	}

	var results []dailyMsgStatResult
	sql := `SELECT DATE(created_at) as date, 
            COALESCE(NULLIF(msg_type, ''), 'unknown') as msg_type, 
            COUNT(*) as count 
            FROM wechat_message 
            WHERE created_at >= ? AND created_at <= ?
            GROUP BY DATE(created_at), msg_type
            ORDER BY date`

	o.Raw(sql, start, end).QueryRows(&results)

	// 按日期聚合
	dailyMap := make(map[string]*DailyMessageStat)
	for _, r := range results {
		if _, exists := dailyMap[r.Date]; !exists {
			dailyMap[r.Date] = &DailyMessageStat{Date: r.Date}
		}
		dailyMap[r.Date].Count += r.Count

		switch r.MsgType {
		case "text":
			dailyMap[r.Date].TextCount = r.Count
		case "image":
			dailyMap[r.Date].ImageCount = r.Count
		case "voice":
			dailyMap[r.Date].VoiceCount = r.Count
		case "video":
			dailyMap[r.Date].VideoCount = r.Count
		}
	}

	// 遍历日期范围生成结果
	for d := start; d.Before(end) || d.Equal(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		if dm, exists := dailyMap[dayStr]; exists {
			stats = append(stats, *dm)
		} else {
			stats = append(stats, DailyMessageStat{
				Date: dayStr,
			})
		}
	}

	return stats
}

// getDailyInterfaceStats 获取每日接口统计（优化：使用SQL GROUP BY代替循环查询）
func (s *StatisticsService) getDailyInterfaceStats(start, end time.Time) []DailyInterfaceStat {
	o := orm.NewOrm()
	var stats []DailyInterfaceStat

	// 使用单次SQL查询代替N次循环查询
	type dailyCallResult struct {
		Date  string
		Calls int64
	}

	var results []dailyCallResult
	sql := `SELECT DATE(created_at) as date, COUNT(*) as calls 
            FROM wechat_message 
            WHERE created_at >= ? AND created_at <= ?
            GROUP BY DATE(created_at)
            ORDER BY date`

	o.Raw(sql, start, end).QueryRows(&results)

	// 构建结果映射
	resultMap := make(map[string]int64)
	for _, r := range results {
		resultMap[r.Date] = r.Calls
	}

	// 遍历日期范围生成结果
	for d := start; d.Before(end) || d.Equal(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		calls := resultMap[dayStr]

		stats = append(stats, DailyInterfaceStat{
			Date:  dayStr,
			Calls: calls,
		})
	}

	return stats
}

// sortKeywordsByHits 按命中次数排序
func (s *StatisticsService) sortKeywordsByHits(keywords []KeywordHitStat) {
	for i := 0; i < len(keywords)-1; i++ {
		for j := i + 1; j < len(keywords); j++ {
			if keywords[j].HitCount > keywords[i].HitCount {
				keywords[i], keywords[j] = keywords[j], keywords[i]
			}
		}
	}
}

// GetWechatConfig 获取微信公众号配置信息
func (s *StatisticsService) GetWechatConfig() map[string]string {
	return map[string]string{
		"appid": utils.GetConfig("wechat_appid"),
	}
}

// ValidateDateRange 验证日期范围
func (s *StatisticsService) ValidateDateRange(startDate, endDate string) error {
	if startDate == "" || endDate == "" {
		return nil // 使用默认值
	}

	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return fmt.Errorf("开始日期格式错误，应为 YYYY-MM-DD")
	}

	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return fmt.Errorf("结束日期格式错误，应为 YYYY-MM-DD")
	}

	if start.After(end) {
		return fmt.Errorf("开始日期不能晚于结束日期")
	}

	// 限制查询范围不超过1年
	if end.Sub(start) > 365*24*time.Hour {
		return fmt.Errorf("查询时间范围不能超过1年")
	}

	return nil
}

// sanitizeKeyword 清理关键词用于SQL查询
func (s *StatisticsService) sanitizeKeyword(keyword string) string {
	return strings.ReplaceAll(keyword, "%", "\\%")
}
