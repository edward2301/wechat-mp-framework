// Package utils 提供配置和通用工具函数
package utils

import "time"

// LocalToday 返回今天服务器本地时区的零点（用于 DB 查询的起止时间）
func LocalToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// LocalTodayStr 返回今天的日期字符串（格式 2006-01-02，本地时区），用于 Redis 每日统计 key
func LocalTodayStr() string {
	return time.Now().Format("2006-01-02")
}
