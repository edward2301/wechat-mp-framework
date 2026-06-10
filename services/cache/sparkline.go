package cache

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/pkg/log"
)

// ============================================================
// Sparkline 实时数据采集与广播（Redis 小时计数器 + WebSocket 推送）
// ============================================================
// 用途：Dashboard "运行概况" 区域每行展示最近 24 小时的各基础设施调用趋势
//
// Key 格式: {prefix}:YYYYMMDDHH  例: spark:wxapi:2026052415
// TTL:    90000 秒 (25 小时) — key 过期后自动清理
//
// Prefix 列表:
//   spark:msg     - 微信消息透传计数
//   spark:wxapi   - 微信 API 调用次数（WechatHTTPGet / WechatHTTPPost）
//   spark:redis   - Redis 读写次数（GetCache / SetCache / DeleteCache）
//   spark:db      - 数据库操作次数（GetORM）
//   spark:storage - MinIO 对象存储操作次数（UploadFile / DownloadFile / DeleteFile）
//   spark:mq      - MQ 发布次数（Publish）
//
// OnBroadcast 回调：由外部（mq 模块）注入 WebSocket 广播函数，避免循环依赖
// ============================================================

var sparkPrefixes = []string{
	"spark:msg",
	"spark:wxapi",
	"spark:redis",
	"spark:db",
	"spark:storage",
	"spark:mq",
}

var sparkBroadcastFlag atomic.Int64

// OnBroadcast 广播回调，由 mq 模块在启动时注入
var OnBroadcast func(data map[string]interface{})

// RecordSparkline 记录一次小时级操作计数，触发去抖动广播
func RecordSparkline(prefix string) {
	conn := GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	hourKey := prefix + ":" + time.Now().Format("2006010215")
	if _, err := conn.Do("INCR", hourKey); err != nil {
		log.Error("RecordSparkline INCR failed prefix=%s: %v", prefix, err)
		return
	}
	conn.Do("EXPIRE", hourKey, 90000) // TTL 25 小时

	debouncedBroadcastSparkline()
}

func debouncedBroadcastSparkline() {
	if !sparkBroadcastFlag.CompareAndSwap(0, 1) {
		return
	}
	go broadcastSparkline()
}

func broadcastSparkline() {
	time.Sleep(2 * time.Second)
	defer sparkBroadcastFlag.Store(0)

	conn := GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	now := time.Now()

	// 一次性构建 6 × 24 = 144 个 key
	var allKeys []interface{}
	for _, prefix := range sparkPrefixes {
		for i := 0; i < 24; i++ {
			keyTime := now.Add(-time.Duration(23-i) * time.Hour)
			allKeys = append(allKeys, prefix+":"+keyTime.Format("2006010215"))
		}
	}

	vals, err := redis.Values(conn.Do("MGET", allKeys...))
	if err != nil {
		log.Error("broadcastSparkline MGET failed: %v", err)
		return
	}

	// 防止 MGET 返回值不足时 index out of range panic
	if len(vals) < len(sparkPrefixes)*24 {
		return
	}

	result := make(map[string]interface{}, len(sparkPrefixes))
	for pi, prefix := range sparkPrefixes {
		var values [24]int64
		var maxVal int64
		offset := pi * 24
		for i := 0; i < 24; i++ {
			v := vals[offset+i]
			if v == nil {
				continue
			}
			if n, ok := v.(int64); ok {
				values[i] = n
			} else if b, ok := v.([]byte); ok {
				fmt.Sscanf(string(b), "%d", &values[i])
			}
			if values[i] > maxVal {
				maxVal = values[i]
			}
		}
		if maxVal == 0 {
			maxVal = 1
		}
		result[prefix] = map[string]interface{}{
			"values": values[:],
			"max":    maxVal,
		}
	}

	if OnBroadcast != nil {
		OnBroadcast(result)
	}
}

// GetSparklineData 供 HTTP API 读取最近 24 小时的多类别 sparkline 数据
func GetSparklineData() map[string]interface{} {
	conn := GetRedisConn()
	if conn == nil {
		return emptySparklineData()
	}
	defer conn.Close()

	now := time.Now()

	var allKeys []interface{}
	for _, prefix := range sparkPrefixes {
		for i := 0; i < 24; i++ {
			keyTime := now.Add(-time.Duration(23-i) * time.Hour)
			allKeys = append(allKeys, prefix+":"+keyTime.Format("2006010215"))
		}
	}

	vals, err := redis.Values(conn.Do("MGET", allKeys...))
	if err != nil {
		return emptySparklineData()
	}
	// 降级返回全零数据而非 panic 中断 HTTP 请求
	if len(vals) < len(sparkPrefixes)*24 {
		return emptySparklineData()
	}

	result := make(map[string]interface{}, len(sparkPrefixes))
	for pi, prefix := range sparkPrefixes {
		var values [24]int64
		var maxVal int64
		offset := pi * 24
		for i := 0; i < 24; i++ {
			v := vals[offset+i]
			if v == nil {
				continue
			}
			if n, ok := v.(int64); ok {
				values[i] = n
			} else if b, ok := v.([]byte); ok {
				fmt.Sscanf(string(b), "%d", &values[i])
			}
			if values[i] > maxVal {
				maxVal = values[i]
			}
		}
		if maxVal == 0 {
			maxVal = 1
		}
		result[prefix] = map[string]interface{}{
			"values": values[:],
			"max":    maxVal,
		}
	}
	return result
}

func emptySparklineData() map[string]interface{} {
	result := make(map[string]interface{}, len(sparkPrefixes))
	for _, prefix := range sparkPrefixes {
		result[prefix] = map[string]interface{}{
			"values": make([]int64, 24),
			"max":    int64(1),
		}
	}
	return result
}
