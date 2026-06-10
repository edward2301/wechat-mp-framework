package publisher

import "time"

// ============================================================
// 发布者常量
// ============================================================

const (
	// PoolMonitorIntervalSec 池监控间隔（秒）
	PoolMonitorIntervalSec = 30
)

// PoolMonitorInterval 池监控间隔
var PoolMonitorInterval = PoolMonitorIntervalSec * time.Second
