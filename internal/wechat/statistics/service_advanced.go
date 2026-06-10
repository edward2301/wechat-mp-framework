// Package statistics 数据统计服务
package statistics

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// ============================================================
// 缓存配置
// ============================================================

const (
	cachePrefixStats = "wechat:stats:"
	cacheExpireStats = 5 * time.Minute // 统计数据缓存5分钟
)

// ============================================================
// 高级统计方法
// ============================================================

// GetAdvancedUserStats 获取高级用户统计数据（基于 PostgreSQL）
func (s *StatisticsService) GetAdvancedUserStats(req *AdvancedUserStatsRequest) (*AdvancedUserStatsData, error) {
	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	data := &AdvancedUserStatsData{
		Summary: &UserSummaryStats{},
		Pagination: &PaginationData{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Distribution: &UserDistribution{
			ByGender:   make(map[string]int64),
			ByProvince: make(map[string]int64),
			BySource:   make(map[string]int64),
			ByTag:      make(map[int64]int64),
		},
		Trend: []DailyUserStat{},
	}

	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	o := database.GetORM()
	if o == nil {
		return data, fmt.Errorf("database not available")
	}

	// 总关注用户数
	total, err := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()
	if err != nil {
		total = 0
	}
	data.Pagination.Total = total
	data.Pagination.TotalPages = int(math.Ceil(float64(total) / float64(req.PageSize)))

	// 汇总统计
	data.Summary.TotalUsers = total

	// 活跃用户：时间范围内有消息交互的独立用户
	var activeUsers int64
	o.Raw("SELECT COUNT(DISTINCT from_username) FROM wechat_message WHERE created_at >= ? AND created_at <= ?",
		start, end).QueryRow(&activeUsers)
	data.Summary.ActiveUsers = activeUsers
	if total > 0 {
		data.Summary.ActiveRate = float64(activeUsers) / float64(total) * 100
	}

	// 时间范围内新增用户（按 subscribe_time 过滤）
	newUserCount, err := o.QueryTable(new(models.WechatUserInfo)).
		Filter("subscribe_status", 1).
		Filter("subscribe_time__gte", start.Unix()).
		Filter("subscribe_time__lte", end.Unix()).
		Count()
	if err == nil {
		data.Summary.NewUsers = newUserCount
	}
	data.Summary.Unsubscribed = 0
	data.Summary.NetGrowth = data.Summary.NewUsers

	// 分布统计（仅来源和标签可用，性别/省份不再存储）
	s.buildUserDistribution(data.Distribution)

	// 趋势数据
	data.Trend = s.getDailyUserStats(start, end)

	return data, nil
}

// applyUserFilters 应用用户筛选（Redis 不支持精确筛选，保留接口兼容）
func (s *StatisticsService) applyUserFilters(req *AdvancedUserStatsRequest) {
	_ = req // no-op: Redis 不支持 gender/province/city/source 筛选
}

// GetAdvancedMessageStats 获取高级消息统计数据
func (s *StatisticsService) GetAdvancedMessageStats(req *AdvancedMessageStatsRequest) (*AdvancedMessageStatsData, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	o := orm.NewOrm()
	data := &AdvancedMessageStatsData{
		Summary: &MessageSummaryStats{},
		Pagination: &PaginationData{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		TypeDist:      make(map[string]int64),
		HourlyHeatmap: &HeatmapData{},
		Trend:         []DailyMessageStat{},
	}

	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	// 构建查询条件
	qs := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", start).
		Filter("created_at__lte", end)

	if len(req.MsgTypes) > 0 {
		qs = qs.Filter("msg_type__in", req.MsgTypes)
	}

	// 总数
	total, _ := qs.Count()
	data.Pagination.Total = total
	data.Pagination.TotalPages = int(math.Ceil(float64(total) / float64(req.PageSize)))

	// 分页获取消息
	var messages []models.WechatMessage
	offset := (req.Page - 1) * req.PageSize
	qs.OrderBy("-created_at").Limit(req.PageSize, offset).All(&messages)

	// 汇总统计
	data.Summary.TotalMessages = total
	today := utils.LocalToday()
	todayCount, _ := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", today).Count()
	data.Summary.TodayMessages = todayCount

	days := end.Sub(start).Hours() / 24
	if days < 1 {
		days = 1
	}
	data.Summary.AvgDailyMessages = float64(total) / days

	// 类型分布（使用SQL GROUP BY 统计全部数据，不依赖分页结果）
	type typeDistStat struct {
		MsgType string
		Count   int64
	}
	var typeStats []typeDistStat
	o.Raw(`SELECT COALESCE(NULLIF(msg_type, ''), 'unknown') as msg_type, COUNT(*) as count 
           FROM wechat_message 
           WHERE created_at >= ? AND created_at <= ?
           GROUP BY msg_type`, start, end).QueryRows(&typeStats)
	for _, ts := range typeStats {
		data.TypeDist[ts.MsgType] = ts.Count
	}

	// 热力图数据
	data.HourlyHeatmap = s.buildHourlyHeatmap(start, end)

	// 趋势数据
	data.Trend = s.getDailyMessageStats(start, end)

	return data, nil
}

// GetAdvancedInterfaceStats 获取高级接口统计数据
func (s *StatisticsService) GetAdvancedInterfaceStats(req *AdvancedInterfaceStatsRequest) (*AdvancedInterfaceStatsData, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	o := orm.NewOrm()
	data := &AdvancedInterfaceStatsData{
		Summary: &InterfaceSummaryStats{},
		Pagination: &PaginationData{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		TypeDist: make(map[string]int64),
		Trend: []DailyInterfaceStat{},
	}

	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	// 构建查询
	qs := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", start).
		Filter("created_at__lte", end)

	// 总数
	total, _ := qs.Count()
	data.Pagination.Total = total
	data.Pagination.TotalPages = int(math.Ceil(float64(total) / float64(req.PageSize)))

	// 汇总
	data.Summary.TotalCalls = total
	today := utils.LocalToday()
	todayCount, _ := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", today).Count()
	data.Summary.TodayCalls = todayCount

	days := end.Sub(start).Hours() / 24
	if days < 1 {
		days = 1
	}
	data.Summary.AvgDailyCalls = float64(total) / days

	// 类型分布（使用SQL GROUP BY 代替全表加载）
	type typeDistStat struct {
		MsgType string
		Count   int64
	}
	var typeStats []typeDistStat
	o.Raw(`SELECT COALESCE(NULLIF(msg_type, ''), 'unknown') as msg_type, COUNT(*) as count 
           FROM wechat_message 
           WHERE created_at >= ? AND created_at <= ?
           GROUP BY msg_type`, start, end).QueryRows(&typeStats)
	for _, ts := range typeStats {
		data.TypeDist[ts.MsgType] = ts.Count
	}

	// 趋势
	data.Trend = s.getDailyInterfaceStats(start, end)

	return data, nil
}

// ============================================================
// 对比分析
// ============================================================

// GetComparisonData 获取对比分析数据
func (s *StatisticsService) GetComparisonData(req *ComparisonRequest) (*ComparisonData, error) {
	data := &ComparisonData{
		CurrentPeriod: &PeriodStats{},
		ComparePeriod: &PeriodStats{},
		Growth:        &GrowthStats{},
	}

	// 校验对比类型
	if req.CompareType != "" && !s.ValidateDateGroup(req.CompareType) && req.CompareType != "quarter" && req.CompareType != "year" {
		return data, fmt.Errorf("无效的对比类型，支持: week/month/quarter/year")
	}

	// 解析当前周期
	start, end := s.parseDateRange(req.StartDate, req.EndDate)
	days := int(end.Sub(start).Hours()/24) + 1

	if req.CompareType != "" && req.CompareStart == "" {
		// 自动计算对比周期（前一个相同长度周期）
		req.CompareEnd = req.StartDate
		compStartTime := start.AddDate(0, 0, -days)
		req.CompareStart = compStartTime.Format("2006-01-02")
	}

	// 当前周期统计
	s.fillPeriodStats(data.CurrentPeriod, start, end)

	// 对比周期统计
	compStart, compEnd := s.parseDateRange(req.CompareStart, req.CompareEnd)
	s.fillPeriodStats(data.ComparePeriod, compStart, compEnd)

	// 计算增长率
	s.calculateGrowth(data.Growth, data.CurrentPeriod, data.ComparePeriod)

	return data, nil
}

// fillPeriodStats 填充周期统计数据（基于 PostgreSQL）
func (s *StatisticsService) fillPeriodStats(stats *PeriodStats, start, end time.Time) {
	stats.StartDate = start.Format("2006-01-02")
	stats.EndDate = end.Format("2006-01-02")

	o := database.GetORM()
	if o == nil {
		return
	}

	// 用户统计
	total, err := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()
	if err == nil {
		stats.TotalUsers = total
	}

	newCount, err := o.QueryTable(new(models.WechatUserInfo)).
		Filter("subscribe_status", 1).
		Filter("subscribe_time__gte", start.Unix()).
		Filter("subscribe_time__lte", end.Unix()).
		Count()
	if err == nil {
		stats.NewUsers = newCount
	}

	// 活跃率：时间范围内有消息交互的用户占比
	var activeUsers int64
	o.Raw("SELECT COUNT(DISTINCT from_username) FROM wechat_message WHERE created_at >= ? AND created_at <= ?",
		start, end).QueryRow(&activeUsers)
	if stats.TotalUsers > 0 {
		stats.ActiveRate = float64(activeUsers) / float64(stats.TotalUsers) * 100
	}

	// 消息统计（消息表仍走 PostgreSQL）
	messages, _ := o.QueryTable(&models.WechatMessage{}).
		Filter("created_at__gte", start).
		Filter("created_at__lte", end).Count()
	stats.Messages = messages
}

// calculateGrowth 计算增长率
func (s *StatisticsService) calculateGrowth(growth *GrowthStats, current, compare *PeriodStats) {
	if compare.TotalUsers > 0 {
		growth.UserGrowth = float64(current.NewUsers-compare.NewUsers) / float64(compare.NewUsers) * 100
	}
	if compare.Messages > 0 {
		growth.MessageGrowth = float64(current.Messages-compare.Messages) / float64(compare.Messages) * 100
	}
	if compare.ActiveRate > 0 {
		growth.ActiveGrowth = (current.ActiveRate - compare.ActiveRate) / compare.ActiveRate * 100
	}
}

// ============================================================
// 留存分析
// ============================================================

// GetRetentionData 获取留存分析数据（基于 PostgreSQL 的每日统计表）
func (s *StatisticsService) GetRetentionData(req *RetentionRequest) (*RetentionData, error) {
	data := &RetentionData{
		Cohorts: []RetentionCohort{},
		Summary: &RetentionSummary{},
	}

	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	if req.RetentionN <= 0 {
		req.RetentionN = 7
	}

	o := database.GetORM()
	if o == nil {
		return data, nil
	}

	// 从 wechat_user_stat_daily 表获取每日新增
	var dailyStats []models.WechatUserStatDaily
	o.QueryTable(new(models.WechatUserStatDaily)).
		Filter("date__gte", start.Format("2006-01-02")).
		Filter("date__lte", end.Format("2006-01-02")).
		All(&dailyStats)

	dailyNewMap := make(map[string]int64)
	for _, ds := range dailyStats {
		dailyNewMap[ds.Date] = ds.NewCount
	}

	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		newUsers := dailyNewMap[dayStr]

		cohort := RetentionCohort{
			Date:      dayStr,
			NewUsers:  newUsers,
			Retention: make([]float64, req.RetentionN),
		}
		data.Cohorts = append(data.Cohorts, cohort)
	}

	// 汇总（简化：无 last_visit_time 精确统计）
	data.Summary.Day1Retention = 0
	data.Summary.Day7Retention = 0
	data.Summary.Day30Retention = 0

	return data, nil
}

// ============================================================
// ECharts可视化数据
// ============================================================

// GetChartData 获取ECharts图表数据
func (s *StatisticsService) GetChartData(req *ChartDataRequest) (*ChartData, error) {
	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	switch req.ChartType {
	case "user_trend":
		return s.buildUserTrendChart(start, end)
	case "message_trend":
		return s.buildMessageTrendChart(start, end)
	case "funnel":
		return s.buildFunnelChart(start, end)
	case "heatmap":
		return s.buildMessageHeatmapChart(start, end)
	case "pie_gender":
		return s.buildGenderPieChart()
	case "pie_source":
		return s.buildSourcePieChart()
	case "pie_msg_type":
		return s.buildMsgTypePieChart(start, end)
	default:
		return s.buildUserTrendChart(start, end)
	}
}

// buildUserTrendChart 构建用户趋势图
func (s *StatisticsService) buildUserTrendChart(start, end time.Time) (*ChartData, error) {
	trend := s.getDailyUserStats(start, end)

	xData := make([]string, len(trend))
	newUsers := make([]int64, len(trend))
	unsubs := make([]int64, len(trend))
	netGrowth := make([]int64, len(trend))

	for i, t := range trend {
		xData[i] = t.Date
		newUsers[i] = t.NewUsers
		unsubs[i] = t.Unsubscribed
		netGrowth[i] = t.NetGrowth
	}

	return &ChartData{
		Title: "用户趋势",
		XAxis: &ChartXAxis{Type: "category", Name: "日期", Data: xData},
		YAxis: []*ChartYAxis{{Type: "value", Name: "用户数"}},
		Series: []*ChartSeries{
			{Name: "新增用户", Type: "bar", Data: newUsers},
			{Name: "取消关注", Type: "bar", Data: unsubs},
			{Name: "净增长", Type: "line", Data: netGrowth, Smooth: true},
		},
		Legend: &ChartLegend{Data: []string{"新增用户", "取消关注", "净增长"}},
	}, nil
}

// buildMessageTrendChart 构建消息趋势图
func (s *StatisticsService) buildMessageTrendChart(start, end time.Time) (*ChartData, error) {
	trend := s.getDailyMessageStats(start, end)

	xData := make([]string, len(trend))
	msgCounts := make([]int64, len(trend))

	for i, t := range trend {
		xData[i] = t.Date
		msgCounts[i] = t.Count
	}

	return &ChartData{
		Title: "消息趋势",
		XAxis: &ChartXAxis{Type: "category", Name: "日期", Data: xData},
		YAxis: []*ChartYAxis{{Type: "value", Name: "消息数"}},
		Series: []*ChartSeries{
			{Name: "消息数量", Type: "line", Data: msgCounts, Smooth: true, AreaStyle: true},
		},
		Legend: &ChartLegend{Data: []string{"消息数量"}},
	}, nil
}

// buildFunnelChart 构建漏斗图（基于 PostgreSQL）
func (s *StatisticsService) buildFunnelChart(start, end time.Time) (*ChartData, error) {
	o := database.GetORM()
	if o == nil {
		return &ChartData{}, nil
	}

	totalUsers, _ := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()

	// 获取时间范围内有消息交互的用户数
	var activeUsers int64
	o.Raw("SELECT COUNT(DISTINCT from_username) FROM wechat_message WHERE created_at >= ? AND created_at <= ?",
		start, end).QueryRow(&activeUsers)

	// 获取时间范围内消息数 >= 5 的高互动用户数
	var highFreqUsers int64
	o.Raw("SELECT COUNT(*) FROM (SELECT from_username FROM wechat_message WHERE created_at >= ? AND created_at <= ? GROUP BY from_username HAVING COUNT(*) >= 5) t",
		start, end).QueryRow(&highFreqUsers)

	stages := []FunnelStage{
		{Name: "总用户", Value: totalUsers, Rate: 100},
		{Name: "活跃用户", Value: activeUsers, Rate: calculatePercent(activeUsers, totalUsers)},
		{Name: "高互动用户", Value: highFreqUsers, Rate: calculatePercent(highFreqUsers, totalUsers)},
	}

	return &ChartData{
		Title: "用户漏斗",
		Series: []*ChartSeries{
			{
				Name: "用户漏斗",
				Type: "funnel",
				Data: stages,
			},
		},
	}, nil
}

// buildMessageHeatmapChart 构建消息热力图
func (s *StatisticsService) buildMessageHeatmapChart(start, end time.Time) (*ChartData, error) {
	heatmap := s.buildHourlyHeatmap(start, end)

	return &ChartData{
		Title: "消息热力图",
		XAxis: &ChartXAxis{Type: "category", Name: "小时", Data: heatmap.XAxisData},
		YAxis: []*ChartYAxis{{Type: "category", Name: "日期"}},
		Series: []*ChartSeries{
			{
				Name: "消息数",
				Type: "heatmap",
				Data: heatmap.Data,
			},
		},
	}, nil
}

// buildGenderPieChart 构建性别饼图
func (s *StatisticsService) buildGenderPieChart() (*ChartData, error) {
	distribution := s.buildUserDistributionData()
	data := mapToPieData(distribution.ByGender)

	return &ChartData{
		Title: "用户性别分布",
		Series: []*ChartSeries{
			{
				Name:   "性别分布",
				Type:   "pie",
				Radius: []interface{}{"40%", "70%"},
				Center: []string{"50%", "50%"},
				Data:   data,
			},
		},
	}, nil
}

// buildSourcePieChart 构建来源饼图
func (s *StatisticsService) buildSourcePieChart() (*ChartData, error) {
	distribution := s.buildUserDistributionData()
	data := mapToPieData(distribution.BySource)

	return &ChartData{
		Title: "用户来源分布",
		Series: []*ChartSeries{
			{
				Name:   "来源分布",
				Type:   "pie",
				Radius: []interface{}{"40%", "70%"},
				Center: []string{"50%", "50%"},
				Data:   data,
			},
		},
	}, nil
}

// buildMsgTypePieChart 构建消息类型饼图（优化：使用SQL聚合）
func (s *StatisticsService) buildMsgTypePieChart(start, end time.Time) (*ChartData, error) {
	o := orm.NewOrm()

	type typeDistStat struct {
		MsgType string
		Count   int64
	}
	var typeStats []typeDistStat
	o.Raw(`SELECT COALESCE(NULLIF(msg_type, ''), 'unknown') as msg_type, COUNT(*) as count 
           FROM wechat_message 
           WHERE created_at >= ? AND created_at <= ?
           GROUP BY msg_type`, start, end).QueryRows(&typeStats)

	typeDist := make(map[string]int64)
	for _, ts := range typeStats {
		typeDist[ts.MsgType] = ts.Count
	}

	return &ChartData{
		Title: "消息类型分布",
		Series: []*ChartSeries{
			{
				Name:   "类型分布",
				Type:   "pie",
				Radius: []interface{}{"40%", "70%"},
				Center: []string{"50%", "50%"},
				Data:   mapToPieData(typeDist),
			},
		},
	}, nil
}

// ============================================================
// 热力图构建（优化：使用单次SQL查询代替N×24次查询）
// ============================================================

// buildHourlyHeatmap 构建小时热力图
func (s *StatisticsService) buildHourlyHeatmap(start, end time.Time) *HeatmapData {
	o := orm.NewOrm()
	heatmap := &HeatmapData{
		XAxisData: make([]string, 24),
		YAxisData: make([]string, 0),
		Data:      make([][]interface{}, 0),
	}

	// X轴：24小时
	for i := 0; i < 24; i++ {
		heatmap.XAxisData[i] = fmt.Sprintf("%02d:00", i)
	}

	// 使用单次SQL查询获取所有数据
	type hourStat struct {
		Hour  int
		Day   string
		Count int64
	}
	var hourStats []hourStat

	// PostgreSQL 兼容的日期时间函数
	sql := `SELECT EXTRACT(HOUR FROM created_at)::int as hour,
            to_char(created_at, 'YYYY-MM-DD') as day,
            COUNT(*) as count
            FROM wechat_message
            WHERE created_at >= ? AND created_at <= ?
            GROUP BY EXTRACT(HOUR FROM created_at), to_char(created_at, 'YYYY-MM-DD')
            ORDER BY day, hour`

	_, err := o.Raw(sql, start, end).QueryRows(&hourStats)
	if err != nil {
		// 如果SQL查询失败，回退到逐日查询
		return s.buildHourlyHeatmapFallback(start, end)
	}

	// 构建日期映射
	dateIdxMap := make(map[string]int)
	maxVal := int64(0)
	minVal := int64(^uint64(0) >> 1)

	for _, hs := range hourStats {
		// 记录日期
		if _, exists := dateIdxMap[hs.Day]; !exists {
			dateIdxMap[hs.Day] = len(heatmap.YAxisData)
			heatmap.YAxisData = append(heatmap.YAxisData, hs.Day)
		}

		yIdx := dateIdxMap[hs.Day]
		heatmap.Data = append(heatmap.Data, []interface{}{hs.Hour, yIdx, hs.Count})

		if hs.Count > maxVal {
			maxVal = hs.Count
		}
		if hs.Count < minVal {
			minVal = hs.Count
		}
	}

	if minVal == int64(^uint64(0)>>1) {
		minVal = 0
	}

	heatmap.Max = maxVal
	heatmap.Min = minVal
	return heatmap
}

// buildHourlyHeatmapFallback 回退方案：按日统计（每天一次查询）
func (s *StatisticsService) buildHourlyHeatmapFallback(start, end time.Time) *HeatmapData {
	o := orm.NewOrm()
	heatmap := &HeatmapData{
		XAxisData: make([]string, 24),
		YAxisData: make([]string, 0),
		Data:      make([][]interface{}, 0),
	}

	for i := 0; i < 24; i++ {
		heatmap.XAxisData[i] = fmt.Sprintf("%02d:00", i)
	}

	maxVal := int64(0)
	minVal := int64(^uint64(0) >> 1)
	dateMap := make(map[string]bool)

	// 按日查询代替逐小时查询
	type dailyHourStat struct {
		Hour  int
		Count int64
	}

	for d := start; d.Before(end) || d.Equal(end); d = d.AddDate(0, 0, 1) {
		dayStr := d.Format("2006-01-02")
		dayStart := d.Truncate(24 * time.Hour)
		dayEnd := dayStart.Add(24*time.Hour - time.Second)

		if !dateMap[dayStr] {
			dateMap[dayStr] = true
			heatmap.YAxisData = append(heatmap.YAxisData, dayStr)
		}

		// 按小时分组查询
		var dailyStats []dailyHourStat
		sql := `SELECT HOUR(created_at) as hour, COUNT(*) as count 
                FROM wechat_message 
                WHERE created_at >= ? AND created_at <= ?
                GROUP BY HOUR(created_at)`
		o.Raw(sql, dayStart, dayEnd).QueryRows(&dailyStats)

		// 创建小时计数映射
		hourCountMap := make(map[int]int64)
		for _, ds := range dailyStats {
			hourCountMap[ds.Hour] = ds.Count
		}

		// 填充24小时数据
		yIdx := len(heatmap.YAxisData) - 1
		for h := 0; h < 24; h++ {
			count := hourCountMap[h]
			heatmap.Data = append(heatmap.Data, []interface{}{h, yIdx, count})

			if count > maxVal {
				maxVal = count
			}
			if count < minVal {
				minVal = count
			}
		}
	}

	if minVal == int64(^uint64(0)>>1) {
		minVal = 0
	}

	heatmap.Max = maxVal
	heatmap.Min = minVal
	return heatmap
}

// ============================================================
// 分布统计辅助（优化：使用SQL GROUP BY 代替全表加载）
// ============================================================

// buildUserDistributionWithFilter 构建用户分布（保留接口兼容）
func (s *StatisticsService) buildUserDistributionWithFilter(dist *UserDistribution, cond *orm.Condition) {
	s.buildUserDistribution(dist)
}

// buildUserDistribution 构建用户分布（基于 PostgreSQL）
func (s *StatisticsService) buildUserDistribution(dist *UserDistribution) {
	o := database.GetORM()
	if o == nil {
		return
	}

	// 性别分布（未存储，留空）
	// 微信自 2021-12-27 起不再返回昵称/性别/地区等字段

	// 省份分布（未存储，留空）

	// 来源分布（从 wechat_user_info 表查询）
	type sourceStat struct {
		Source string
		Count  int64
	}
	var sourceStats []sourceStat
	o.Raw("SELECT COALESCE(NULLIF(source, ''), 'unknown') as source, COUNT(*) as count FROM wechat_user_info WHERE subscribe_status = 1 GROUP BY source").
		QueryRows(&sourceStats)
	for _, ss := range sourceStats {
		dist.BySource[ss.Source] = ss.Count
	}
}

// buildUserDistributionData 构建用户分布数据（基于 PostgreSQL）
func (s *StatisticsService) buildUserDistributionData() *UserDistribution {
	dist := &UserDistribution{
		ByGender:   make(map[string]int64),
		ByProvince: make(map[string]int64),
		BySource:   make(map[string]int64),
		ByTag:      make(map[int64]int64),
	}

	o := database.GetORM()
	if o == nil {
		return dist
	}

	// 性别分布（未存储，留空）

	// 省份分布（未存储，留空）

	// 来源分布（从 wechat_user_info 查询）
	type sourceStat struct {
		Source string
		Count  int64
	}
	var sourceStats []sourceStat
	o.Raw("SELECT COALESCE(NULLIF(source, ''), 'unknown') as source, COUNT(*) as count FROM wechat_user_info WHERE subscribe_status = 1 GROUP BY source").
		QueryRows(&sourceStats)
	for _, ss := range sourceStats {
		dist.BySource[ss.Source] = ss.Count
	}

	return dist
}

// GetUserDistributionStats 获取用户分布统计数据（使用SQL聚合）
func (s *StatisticsService) GetUserDistributionStats() (*UserDistribution, error) {
	return s.buildUserDistributionData(), nil
}

// BuildHourlyHeatmap 构建小时热力图
func (s *StatisticsService) BuildHourlyHeatmap(start, end time.Time) *HeatmapData {
	return s.buildHourlyHeatmap(start, end)
}

// GetFunnelData 获取漏斗图数据（基于 PostgreSQL）
func (s *StatisticsService) GetFunnelData(req *StatsRequest) (*FunnelChartData, error) {
	start, end := s.parseDateRange(req.StartDate, req.EndDate)

	o := database.GetORM()
	if o == nil {
		return &FunnelChartData{}, nil
	}

	totalUsers, _ := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()

	// 获取时间范围内有消息交互的用户数
	var activeUsers int64
	o.Raw("SELECT COUNT(DISTINCT from_username) FROM wechat_message WHERE created_at >= ? AND created_at <= ?",
		start, end).QueryRow(&activeUsers)

	// 获取时间范围内消息数 >= 5 的高互动用户数
	var highFreqUsers int64
	o.Raw("SELECT COUNT(*) FROM (SELECT from_username FROM wechat_message WHERE created_at >= ? AND created_at <= ? GROUP BY from_username HAVING COUNT(*) >= 5) t",
		start, end).QueryRow(&highFreqUsers)

	stages := []FunnelStage{
		{Name: "总用户", Value: totalUsers, Rate: 100},
		{Name: "活跃用户", Value: activeUsers, Rate: calculatePercent(activeUsers, totalUsers)},
		{Name: "高互动用户", Value: highFreqUsers, Rate: calculatePercent(highFreqUsers, totalUsers)},
	}

	return &FunnelChartData{Stages: stages}, nil
}

// ============================================================
// 缓存操作
// ============================================================

// getCachedStats 获取缓存的统计数据
func (s *StatisticsService) getCachedStats(key string) (interface{}, error) {
	cacheKey := cachePrefixStats + key
	data, err := cache.GetCache(cacheKey)
	if err != nil || data == "" {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// setCachedStats 设置统计数据缓存
func (s *StatisticsService) setCachedStats(key string, data interface{}, expire ...time.Duration) error {
	cacheKey := cachePrefixStats + key
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	expireTime := cacheExpireStats
	if len(expire) > 0 {
		expireTime = expire[0]
	}

	return cache.SetCache(cacheKey, string(jsonData), expireTime)
}

// invalidateStatsCache 清除统计缓存
func (s *StatisticsService) invalidateStatsCache(pattern ...string) {
	keyPattern := cachePrefixStats
	if len(pattern) > 0 {
		keyPattern += pattern[0]
	}
	// 简单实现：删除主缓存键
	cache.DeleteCache(keyPattern)
	log.Info("Statistics cache invalidated: %s", keyPattern)
}

// ============================================================
// 实时统计
// ============================================================

// GetRealtimeStats 获取实时统计数据（基于 PostgreSQL）
func (s *StatisticsService) GetRealtimeStats() (*RealtimeStats, error) {
	stats := &RealtimeStats{
		Timestamp:      time.Now().Unix(),
		HourlyMessages: make(map[int]int64),
	}

	// 今日新增用户（从 wechat_user_stat_daily 表查询）
	today := utils.LocalTodayStr()
	o := database.GetORM()
	if o != nil {
		var dailyStat models.WechatUserStatDaily
		if err := o.QueryTable(new(models.WechatUserStatDaily)).Filter("date", today).One(&dailyStat); err == nil {
			stats.TodayNewUsers = dailyStat.NewCount
		}

		// 今日消息数（消息表仍走 PostgreSQL）
		todayTrunc := utils.LocalToday()
		messages, _ := o.QueryTable(&models.WechatMessage{}).
			Filter("created_at__gte", todayTrunc).Count()
		stats.TodayMessages = messages

		// 每小时消息数（消息表仍走 PostgreSQL）
		for h := 0; h < 24; h++ {
			hourStart := todayTrunc.Add(time.Duration(h) * time.Hour)
			hourEnd := hourStart.Add(time.Hour - time.Second)
			if time.Now().Before(hourEnd) {
				count, _ := o.QueryTable(&models.WechatMessage{}).
					Filter("created_at__gte", hourStart).
					Filter("created_at__lte", hourEnd).Count()
				stats.HourlyMessages[h] = count
			}
		}

		// 在线用户估算（简化：返回已关注用户数）
		subscribed, _ := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()
		stats.OnlineUsers = subscribed
	}

	return stats, nil
}

// ============================================================
// 导出数据
// ============================================================

// ExportStatsData 导出统计数据
func (s *StatisticsService) ExportStatsData(req *ExportRequest) (*ExportResponse, error) {
	// 生成导出文件名
	timestamp := time.Now().Unix()
	fileName := fmt.Sprintf("stats_%s_%s_%s_%d.csv", req.Type, req.StartDate, req.EndDate, timestamp)

	// 构建导出URL（实际项目中应先生成文件再返回下载链接）
	downloadURL := fmt.Sprintf("/api/export/%s", fileName)

	return &ExportResponse{
		DownloadURL: downloadURL,
		ExpiresAt:   time.Now().Add(1 * time.Hour).Unix(),
		FileName:    fileName,
	}, nil
}

// ============================================================
// 获取图表列表
// ============================================================

// GetChartList 获取可用图表列表
func (s *StatisticsService) GetChartList() []ChartMeta {
	return []ChartMeta{
		{ID: "user_trend", Name: "用户趋势", Type: "line", Desc: "展示用户新增、流失、净增长趋势"},
		{ID: "message_trend", Name: "消息趋势", Type: "line", Desc: "展示消息数量时间变化"},
		{ID: "funnel", Name: "用户漏斗", Type: "funnel", Desc: "展示用户转化漏斗"},
		{ID: "heatmap", Name: "消息热力图", Type: "heatmap", Desc: "展示消息时间分布"},
		{ID: "pie_gender", Name: "性别分布", Type: "pie", Desc: "用户性别占比"},
		{ID: "pie_source", Name: "来源分布", Type: "pie", Desc: "用户来源渠道占比"},
		{ID: "pie_msg_type", Name: "消息类型", Type: "pie", Desc: "各类型消息占比"},
	}
}

// ============================================================
// 数据排序辅助
// ============================================================

// Pair 键值对
type Pair struct {
	Key   string
	Value int64
}

// sortMapByValue map排序（已废弃，使用 sortInt64MapByValue 代替）
// 注意：此函数保留用于兼容，但不应传入 map[string]interface{}
func sortMapByValue(m map[string]interface{}) []Pair {
	p := make([]Pair, 0, len(m))
	for k, v := range m {
		if num, ok := v.(int64); ok {
			p = append(p, Pair{Key: k, Value: num})
		}
	}
	sort.Slice(p, func(i, j int) bool {
		return p[i].Value > p[j].Value
	})
	return p
}

// sortInt64MapByValue int64 map排序
func sortInt64MapByValue(m map[string]int64) []Pair {
	p := make([]Pair, 0, len(m))
	for k, v := range m {
		p = append(p, Pair{Key: k, Value: v})
	}
	sort.Slice(p, func(i, j int) bool {
		return p[i].Value > p[j].Value
	})
	return p
}

// ============================================================
// 验证扩展
// ============================================================

// ValidateChartType 验证图表类型
func (s *StatisticsService) ValidateChartType(chartType string) bool {
	validTypes := []string{
		"user_trend", "message_trend", "funnel", "heatmap",
		"pie_gender", "pie_source", "pie_msg_type",
	}
	for _, t := range validTypes {
		if t == chartType {
			return true
		}
	}
	return false
}

// ValidateDateGroup 验证日期分组方式
func (s *StatisticsService) ValidateDateGroup(group string) bool {
	validGroups := []string{"day", "week", "month"}
	for _, g := range validGroups {
		if g == group {
			return true
		}
	}
	return false
}

// ============================================================
// 辅助方法
// ============================================================

// formatNumber 格式化数字
func formatNumber(n int64) string {
	if n >= 100000000 {
		return fmt.Sprintf("%.1f亿", float64(n)/100000000)
	}
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return strconv.FormatInt(n, 10)
}

// calculatePercent 计算百分比
func calculatePercent(current, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(current) / float64(total) * 100
}

// mapToPieData 将 map[string]int64 转换为 ECharts 饼图兼容的 [{name, value}] 格式
func mapToPieData(m map[string]int64) interface{} {
	var data []map[string]interface{}
	for k, v := range m {
		data = append(data, map[string]interface{}{
			"name":  k,
			"value": v,
		})
	}
	if data == nil {
		return []map[string]interface{}{}
	}
	return data
}
