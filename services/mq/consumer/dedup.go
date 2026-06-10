package consumer

import (
	"fmt"
	"time"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
)

// ============================================================
// 消息去重（幂等保障）
// ============================================================

const dedupTTL = 24 * time.Hour // 去重记录保留时长
const dedupKeyPrefix = "mq:dedup"

// isDuplicateDelivery 通过 Redis 检查 MsgID 是否已处理（幂等防护）
func isDuplicateDelivery(msgID string) bool {
	return isDuplicateGeneric("msg", msgID, dedupTTL)
}

// isDuplicateGeneric 通用去重检查（支持自定义 tag 和 id）
// tag: 业务标签，如 "msg"、"pay"、"refund"
// id:   去重标识，如 MsgID、transaction_id
func isDuplicateGeneric(tag, id string, ttl time.Duration) bool {
	if id == "" {
		return false
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return false // Redis 不可用时放行
	}
	defer conn.Close()

	key := fmt.Sprintf("%s:%s:%s", dedupKeyPrefix, tag, id)
	reply, err := conn.Do("SET", key, "1", "NX", "EX", int64(ttl.Seconds()))
	if err != nil {
		log.Warn("MQ Consumer: dedup check failed for %s:%s: %v, allowing", tag, id, err)
		return false
	}
	return reply == nil
}
