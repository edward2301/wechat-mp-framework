// Package statistics DTO 定义
package statistics

// StatsRequest 统计请求
type StatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期，格式：YYYY-MM-DD
	EndDate   string `json:"end_date"`   // 结束日期，格式：YYYY-MM-DD
}

// UserStatsRequest 用户统计请求
type UserStatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期
}

// MessageStatsRequest 消息统计请求
type MessageStatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期
}

// InterfaceStatsRequest 接口统计请求
type InterfaceStatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期
}

// ArticleStatsRequest 图文统计请求
type ArticleStatsRequest struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期
}

// OverviewStatsResponse 概览统计响应
type OverviewStatsResponse struct {
	UserStats    *UserStatsData    `json:"user_stats"`
	MessageStats *MessageStatsData `json:"message_stats"`
	KeywordStats *KeywordStatsData `json:"keyword_stats"`
}

// UserStatsData 用户统计数据
type UserStatsData struct {
	TotalUsers         int64                   `json:"total_users"`
	ActiveUsers        int64                   `json:"active_users"`
	NewUsers           int64                   `json:"new_users"`
	Unsubscribed       int64                   `json:"unsubscribed"`
	NetGrowth          int64                   `json:"net_growth"`
	ActiveRate         float64                 `json:"active_rate"`
	GenderDistribution map[string]int64        `json:"gender_distribution"`
	RegionDistribution map[string]int64        `json:"region_distribution"`
	DailyStats         []DailyUserStatResponse `json:"daily_stats"`
}

// DailyUserStatResponse 每日用户统计响应
type DailyUserStatResponse struct {
	Date         string `json:"date"`
	NewUsers     int64  `json:"new_users"`
	Unsubscribed int64  `json:"unsubscribed"`
	NetGrowth    int64  `json:"net_growth"`
}

// MessageStatsData 消息统计数据
type MessageStatsData struct {
	TotalMessages      int64                      `json:"total_messages"`
	TodayMessages      int64                      `json:"today_messages"`
	AvgDailyMessages   float64                    `json:"avg_daily_messages"`
	TypeDistribution   map[string]int64           `json:"type_distribution"`
	HourlyDistribution map[int]int64              `json:"hourly_distribution"`
	DailyStats         []DailyMessageStatResponse `json:"daily_stats"`
}

// DailyMessageStatResponse 每日消息统计响应
type DailyMessageStatResponse struct {
	Date       string `json:"date"`
	Count      int64  `json:"count"`
	TextCount  int64  `json:"text_count"`
	ImageCount int64  `json:"image_count"`
	VoiceCount int64  `json:"voice_count"`
	VideoCount int64  `json:"video_count"`
}

// InterfaceStatsData 接口统计数据
type InterfaceStatsData struct {
	TotalCalls       int64                        `json:"total_calls"`
	TodayCalls       int64                        `json:"today_calls"`
	AvgDailyCalls    float64                      `json:"avg_daily_calls"`
	TypeDistribution map[string]int64             `json:"type_distribution"`
	DailyStats       []DailyInterfaceStatResponse `json:"daily_stats"`
}

// DailyInterfaceStatResponse 每日接口统计响应
type DailyInterfaceStatResponse struct {
	Date  string `json:"date"`
	Calls int64  `json:"calls"`
}

// ArticleStatsData 图文统计数据（预留）
type ArticleStatsData struct {
	TotalArticles int64 `json:"total_articles"`
	TotalRead     int64 `json:"total_read"`
	TotalLike     int64 `json:"total_like"`
}

// KeywordStatsData 关键词统计数据
type KeywordStatsData struct {
	TotalRules  int64                    `json:"total_rules"`
	ActiveRules int64                    `json:"active_rules"`
	TotalHits   int64                    `json:"total_hits"`
	TopKeywords []KeywordHitStatResponse `json:"top_keywords"`
}

// KeywordHitStatResponse 关键词命中统计响应
type KeywordHitStatResponse struct {
	Keyword  string `json:"keyword"`
	HitCount int64  `json:"hit_count"`
}

// TrendResponse 趋势数据响应
type TrendResponse struct {
	UserTrend    []DailyUserStatResponse    `json:"user_trend"`
	MessageTrend []DailyMessageStatResponse `json:"message_trend"`
}

// ConfigResponse 配置信息响应
type ConfigResponse struct {
	AppID string `json:"appid"`
}

// ChartMeta 图表元数据
type ChartMeta struct {
	ID   string `json:"id"`   // 图表ID
	Name string `json:"name"` // 图表名称
	Type string `json:"type"` // 图表类型
	Desc string `json:"desc"` // 图表描述
}

// ChartListResponse 图表列表响应
type ChartListResponse struct {
	Charts []ChartMeta `json:"charts"` // 图表元数据
}
