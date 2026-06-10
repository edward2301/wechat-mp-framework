// Package statistics DTO和数据类型定义
package statistics

// ============================================================
// 扩展统计请求
// ============================================================

// AdvancedUserStatsRequest 高级用户统计请求（支持多维度筛选）
type AdvancedUserStatsRequest struct {
	StartDate string   `json:"start_date"` // 开始日期
	EndDate   string   `json:"end_date"`   // 结束日期
	Gender    []int8   `json:"gender"`     // 性别筛选：0-未知，1-男，2-女
	Province  []string `json:"province"`   // 省份筛选
	City      []string `json:"city"`       // 城市筛选
	Source    []string `json:"source"`     // 来源筛选
	TagIDs    []int64  `json:"tag_ids"`    // 标签筛选
	IsActive  *bool    `json:"is_active"`  // 是否活跃筛选
	Page      int      `json:"page"`       // 页码
	PageSize  int      `json:"page_size"`  // 每页数量
}

// AdvancedMessageStatsRequest 高级消息统计请求
type AdvancedMessageStatsRequest struct {
	StartDate  string   `json:"start_date"`  // 开始日期
	EndDate    string   `json:"end_date"`    // 结束日期
	MsgTypes   []string `json:"msg_types"`   // 消息类型筛选
	HourRange  []int    `json:"hour_range"`  // 小时范围 [start, end]
	DateGroup  string   `json:"date_group"`  // 分组方式：day/week/month
	Page       int      `json:"page"`        // 页码
	PageSize   int      `json:"page_size"`   // 每页数量
	IncludeBot bool     `json:"include_bot"` // 是否包含机器人回复
}

// AdvancedInterfaceStatsRequest 高级接口统计请求
type AdvancedInterfaceStatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期
	DateGroup string `json:"date_group"` // 分组方式：day/week/month
	Page      int    `json:"page"`       // 页码
	PageSize  int    `json:"page_size"`  // 每页数量
}

// ComparisonRequest 对比分析请求
type ComparisonRequest struct {
	StartDate    string `json:"start_date"`    // 当前周期开始日期
	EndDate      string `json:"end_date"`      // 当前周期结束日期
	CompareType  string `json:"compare_type"`  // 对比类型：week/month/quarter/year
	CompareStart string `json:"compare_start"` // 对比周期开始日期
	CompareEnd   string `json:"compare_end"`   // 对比周期结束日期
}

// RetentionRequest 留存分析请求
type RetentionRequest struct {
	StartDate  string `json:"start_date"`  // 分析起始日期
	EndDate    string `json:"end_date"`    // 分析结束日期
	RetentionN int    `json:"retention_n"` // 留存天数：1/7/30
	CohortType string `json:"cohort_type"` //  cohort类型：daily/weekly
}

// ExportRequest 导出请求
type ExportRequest struct {
	Type       string   `json:"type"`       // 导出类型：user/message/keyword/ai
	StartDate  string   `json:"start_date"` // 开始日期
	EndDate    string   `json:"end_date"`   // 结束日期
	Format     string   `json:"format"`     // 导出格式：csv/excel/json
	Dimensions []string `json:"dimensions"` // 导出维度
}

// ============================================================
// ECharts可视化数据格式
// ============================================================

// ChartXAxis X轴配置
type ChartXAxis struct {
	Type      string     `json:"type"`       // 类型：category/time/value
	Name      string     `json:"name"`       // 轴名称
	Data      []string   `json:"data"`       // 类目数据
	AxisLabel *AxisLabel `json:"axis_label"` // 刻度标签
}

// AxisLabel 刻度标签配置
type AxisLabel struct {
	Rotate    int    `json:"rotate"`    // 旋转角度
	Formatter string `json:"formatter"` // 格式化
}

// ChartYAxis Y轴配置
type ChartYAxis struct {
	Type string      `json:"type"` // 类型：value/log/pow/time
	Name string      `json:"name"` // 轴名称
	Min  interface{} `json:"min"`  // 最小值
	Max  interface{} `json:"max"`  // 最大值
}

// ChartSeries 数据系列
type ChartSeries struct {
	Name      string        `json:"name"`       // 系列名称
	Type      string        `json:"type"`       // 类型：line/bar/pie/scatter/heatmap/funnel
	Data      interface{}   `json:"data"`       // 数据
	Stack     string        `json:"stack"`      // 堆叠名称
	AreaStyle bool          `json:"area_style"` // 面积样式
	Smooth    bool          `json:"smooth"`     // 平滑曲线
	Radius    []interface{} `json:"radius"`     // 饼图半径
	Center    []string      `json:"center"`     // 饼图圆心
}

// ChartLegend 图例配置
type ChartLegend struct {
	Data []string `json:"data"` // 图例数据
}

// ChartData 图表数据容器
type ChartData struct {
	Title    string         `json:"title"`    // 图表标题
	Subtitle string         `json:"subtitle"` // 副标题
	XAxis    *ChartXAxis    `json:"xaxis"`    // X轴配置
	YAxis    []*ChartYAxis  `json:"yaxis"`    // Y轴配置（支持多系列）
	Series   []*ChartSeries `json:"series"`   // 数据系列
	Legend   *ChartLegend   `json:"legend"`   // 图例配置
}

// ============================================================
// 热力图数据
// ============================================================

// HeatmapData 热力图数据
type HeatmapData struct {
	XAxisData []string        `json:"xaxis_data"` // X轴数据（小时）
	YAxisData []string        `json:"yaxis_data"` // Y轴数据（日期）
	Data      [][]interface{} `json:"data"`       // 热力值 [[x, y, value], ...]
	Max       int64           `json:"max"`        // 最大值
	Min       int64           `json:"min"`        // 最小值
}

// ============================================================
// 漏斗图数据
// ============================================================

// FunnelChartData 漏斗图数据
type FunnelChartData struct {
	Stages []FunnelStage `json:"stages"` // 漏斗阶段
}

// FunnelStage 漏斗阶段
type FunnelStage struct {
	Name  string  `json:"name"`  // 阶段名称
	Value int64   `json:"value"` // 数值
	Rate  float64 `json:"rate"`  // 转化率
}

// ============================================================
// 对比分析数据
// ============================================================

// ComparisonData 对比分析数据
type ComparisonData struct {
	CurrentPeriod *PeriodStats `json:"current_period"` // 当前周期
	ComparePeriod *PeriodStats `json:"compare_period"` // 对比周期
	Growth        *GrowthStats `json:"growth"`         // 增长数据
}

// PeriodStats 周期统计数据
type PeriodStats struct {
	StartDate  string  `json:"start_date"`  // 周期开始
	EndDate    string  `json:"end_date"`    // 周期结束
	TotalUsers int64   `json:"total_users"` // 总用户
	NewUsers   int64   `json:"new_users"`   // 新增用户
	Messages   int64   `json:"messages"`    // 消息数
	ActiveRate float64 `json:"active_rate"` // 活跃率
}

// GrowthStats 增长数据
type GrowthStats struct {
	UserGrowth    float64 `json:"user_growth"`    // 用户增长率
	MessageGrowth float64 `json:"message_growth"` // 消息增长率
	ActiveGrowth  float64 `json:"active_growth"`  // 活跃增长率
}

// ============================================================
// 留存分析数据
// ============================================================

// RetentionData 留存分析数据
type RetentionData struct {
	Cohorts []RetentionCohort `json:"cohorts"` //  cohort队列
	Summary *RetentionSummary `json:"summary"` // 汇总数据
}

// RetentionCohort 留存cohort
type RetentionCohort struct {
	Date      string    `json:"date"`      //  cohort日期
	NewUsers  int64     `json:"new_users"` // 新增用户
	Retention []float64 `json:"retention"` // 留存率数组
}

// RetentionSummary 留存汇总
type RetentionSummary struct {
	Day1Retention  float64 `json:"day1_retention"`  // 次日留存
	Day7Retention  float64 `json:"day7_retention"`  // 7日留存
	Day30Retention float64 `json:"day30_retention"` // 30日留存
}

// ============================================================
// 高级统计响应
// ============================================================

// AdvancedUserStatsData 高级用户统计数据
type AdvancedUserStatsData struct {
	Summary      *UserSummaryStats `json:"summary"`      // 汇总
	Pagination   *PaginationData   `json:"pagination"`   // 分页
	Distribution *UserDistribution `json:"distribution"` // 分布
	Trend        []DailyUserStat   `json:"trend"`        // 趋势
}

// UserSummaryStats 用户汇总统计
type UserSummaryStats struct {
	TotalUsers   int64   `json:"total_users"`
	ActiveUsers  int64   `json:"active_users"`
	NewUsers     int64   `json:"new_users"`
	Unsubscribed int64   `json:"unsubscribed"`
	NetGrowth    int64   `json:"net_growth"`
	ActiveRate   float64 `json:"active_rate"`
}

// UserDistribution 用户分布
type UserDistribution struct {
	ByGender   map[string]int64 `json:"by_gender"`   // 按性别
	ByProvince map[string]int64 `json:"by_province"` // 按省份
	BySource   map[string]int64 `json:"by_source"`   // 按来源
	ByTag      map[int64]int64  `json:"by_tag"`      // 按标签
}

// AdvancedMessageStatsData 高级消息统计数据
type AdvancedMessageStatsData struct {
	Summary       *MessageSummaryStats `json:"summary"`        // 汇总
	Pagination    *PaginationData      `json:"pagination"`     // 分页
	TypeDist      map[string]int64     `json:"type_dist"`      // 类型分布
	HourlyHeatmap *HeatmapData         `json:"hourly_heatmap"` // 小时热力图
	Trend         []DailyMessageStat   `json:"trend"`          // 趋势
}

// MessageSummaryStats 消息汇总统计
type MessageSummaryStats struct {
	TotalMessages    int64   `json:"total_messages"`
	TodayMessages    int64   `json:"today_messages"`
	AvgDailyMessages float64 `json:"avg_daily_messages"`
	PeakHour         int     `json:"peak_hour"` // 高峰小时
	PeakDay          string  `json:"peak_day"`  // 高峰日期
}

// AdvancedInterfaceStatsData 高级接口统计数据
type AdvancedInterfaceStatsData struct {
	Summary    *InterfaceSummaryStats `json:"summary"`    // 汇总
	Pagination *PaginationData        `json:"pagination"` // 分页
	TypeDist   map[string]int64       `json:"type_dist"`  // 类型分布
	Trend      []DailyInterfaceStat   `json:"trend"`      // 趋势
}

// InterfaceSummaryStats 接口汇总统计
type InterfaceSummaryStats struct {
	TotalCalls    int64   `json:"total_calls"`
	TodayCalls    int64   `json:"today_calls"`
	AvgDailyCalls float64 `json:"avg_daily_calls"`
	PeakHour      int     `json:"peak_hour"` // 高峰小时
}

// ============================================================
// 分页数据
// ============================================================

// PaginationData 分页数据
type PaginationData struct {
	Total      int64 `json:"total"`       // 总数
	Page       int   `json:"page"`        // 当前页
	PageSize   int   `json:"page_size"`   // 每页数量
	TotalPages int   `json:"total_pages"` // 总页数
}

// ============================================================
// 图表相关
// ============================================================

// ChartMeta 图表元数据
type ChartMeta struct {
	ID   string `json:"id"`   // 图表ID
	Name string `json:"name"` // 图表名称
	Type string `json:"type"` // 图表类型
	Desc string `json:"desc"` // 图表描述
}

// ExportResponse 导出响应
type ExportResponse struct {
	DownloadURL string `json:"download_url"` // 下载URL
	ExpiresAt   int64  `json:"expires_at"`   // 过期时间
	FileName    string `json:"file_name"`    // 文件名
}

// RealtimeStats 实时统计数据
type RealtimeStats struct {
	Timestamp      int64         `json:"timestamp"`       // 时间戳
	OnlineUsers    int64         `json:"online_users"`    // 在线用户数
	TodayNewUsers  int64         `json:"today_new_users"` // 今日新增
	TodayMessages  int64         `json:"today_messages"`  // 今日消息
	HourlyMessages map[int]int64 `json:"hourly_messages"` // 每小时消息数
}

// ============================================================
// 内部使用类型
// ============================================================

// StatsRequest 统计请求（简化版，供内部使用）
type StatsRequest struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

// ChartDataRequest 获取图表数据请求
type ChartDataRequest struct {
	ChartType string `json:"chart_type"` // 图表类型：user_trend/message_trend/funnel/heatmap
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}
