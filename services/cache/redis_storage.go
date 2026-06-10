package cache

import (
	"encoding/json"
	"fmt"

	"github.com/gomodule/redigo/redis"
)

// Redis key prefixes for business data storage
const (
	PrefixMenu     = "wechat:menu:"
	PrefixTemplate = "wechat:template:"
	PrefixMedia    = "wechat:media:"
	PrefixQRCode   = "wechat:qrcode:"
	PrefixOAuth    = "wechat:oauth:"
	PrefixServerIP = "wechat:server:ips:"
	PrefixKeyword  = "wechat:keyword:"
	PrefixSession  = "wechat:session:"
	PrefixLocation = "wechat:location:"
	PrefixUser     = "wechat:user:" // 用户信息缓存
)

// ============================================================
// 通用 Redis 操作
// ============================================================

// IncrNextID 自增 ID
func IncrNextID(counterKey string) (int64, error) {
	conn := GetRedisConn()
	if conn == nil {
		return 0, ErrRedisUnavailable
	}
	defer conn.Close()
	return redis.Int64(conn.Do("INCR", counterKey))
}

// SetJSON 存储 JSON 对象
func SetJSON(key string, value interface{}, expireSeconds int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()
	if expireSeconds > 0 {
		_, err = conn.Do("SETEX", key, expireSeconds, string(data))
	} else {
		_, err = conn.Do("SET", key, string(data))
	}
	return err
}

// GetJSON 获取并反序列化 JSON 对象
func GetJSON(key string, target interface{}) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()
	data, err := redis.String(conn.Do("GET", key))
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), target)
}

// SetAdd 向集合添加成员
func SetAdd(setKey, member string) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()
	_, err := conn.Do("SADD", setKey, member)
	return err
}

// SetRemove 从集合移除成员
func SetRemove(setKey, member string) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()
	_, err := conn.Do("SREM", setKey, member)
	return err
}

// SetMembers 获取集合所有成员
func SetMembers(setKey string) ([]string, error) {
	conn := GetRedisConn()
	if conn == nil {
		return nil, ErrRedisUnavailable
	}
	defer conn.Close()
	return redis.Strings(conn.Do("SMEMBERS", setKey))
}

// SetCard 获取集合成员数量
func SetCard(setKey string) (int, error) {
	conn := GetRedisConn()
	if conn == nil {
		return 0, ErrRedisUnavailable
	}
	defer conn.Close()
	return redis.Int(conn.Do("SCARD", setKey))
}

// DeleteKey 删除键
func DeleteKey(key string) error {
	return DeleteCache(key)
}

// SetStr 设置字符串值
func SetStr(key, value string) error {
	return SetCache(key, value, 0)
}

// GetStr 获取字符串值
func GetStr(key string) (string, error) {
	return GetCache(key)
}

// Exists 检查键是否存在
func Exists(key string) (bool, error) {
	conn := GetRedisConn()
	if conn == nil {
		return false, ErrRedisUnavailable
	}
	defer conn.Close()
	return redis.Bool(conn.Do("EXISTS", key))
}

// ============================================================
// OAuth 状态操作（临时数据，TTL=600秒）
// ============================================================

// SaveOAuthState 保存 OAuth 授权状态
func SaveOAuthState(state string, data interface{}) error {
	key := PrefixOAuth + "state:" + state
	return SetJSON(key, data, 600)
}

// GetOAuthState 获取 OAuth 授权状态
func GetOAuthState(state string, target interface{}) error {
	key := PrefixOAuth + "state:" + state
	return GetJSON(key, target)
}

// DeleteOAuthState 删除 OAuth 授权状态
func DeleteOAuthState(state string) error {
	key := PrefixOAuth + "state:" + state
	return DeleteKey(key)
}

// ============================================================
// 微信服务器 IP 操作（TTL=86400秒）
// ============================================================

// SaveServerIPs 保存服务器 IP 列表
func SaveServerIPs(ipType int, ips []string) error {
	key := fmt.Sprintf("%s%d", PrefixServerIP, ipType)
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()

	conn.Do("DEL", key)
	for _, ip := range ips {
		conn.Do("SADD", key, ip)
	}
	conn.Do("EXPIRE", key, 86400)
	return conn.Err()
}

// GetServerIPs 获取服务器 IP 列表
func GetServerIPs(ipType int) ([]string, error) {
	key := fmt.Sprintf("%s%d", PrefixServerIP, ipType)
	return SetMembers(key)
}

// IsServerIP 检查是否为微信服务器 IP
func IsServerIP(ipType int, ip string) (bool, error) {
	key := fmt.Sprintf("%s%d", PrefixServerIP, ipType)
	conn := GetRedisConn()
	if conn == nil {
		return false, ErrRedisUnavailable
	}
	defer conn.Close()
	return redis.Bool(conn.Do("SISMEMBER", key, ip))
}

// ============================================================
// 关键词缓存操作（Cache-Aside 模式：DB 持久化 + Redis 缓存）
// ============================================================

const keywordCacheTTL = 600 // 关键词缓存 TTL（秒），10 分钟

// keywordItemKey 单个关键词缓存键
func keywordItemKey(id int64) string {
	return PrefixKeyword + "item:" + fmt.Sprintf("%d", id)
}

// exactKeywordKey 精确匹配缓存键（按 AppID + 关键词）
func exactKeywordKey(appid, keyword string) string {
	return PrefixKeyword + "exact:" + appid + ":" + keyword
}

// fuzzyKeywordListKey 模糊匹配列表缓存键（按 AppID）
func fuzzyKeywordListKey(appid string) string {
	return PrefixKeyword + "fuzzy:" + appid
}

// allKeywordListKey 全部关键词列表缓存键（按 AppID）
func allKeywordListKey(appid string) string {
	return PrefixKeyword + "all:" + appid
}

// keywordCountKey 关键词计数缓存键（按 AppID）
func keywordCountKey(appid string) string {
	return PrefixKeyword + "count:" + appid
}

// CacheKeywordItem 缓存单个关键词（按 ID）
func CacheKeywordItem(id int64, data interface{}) error {
	return SetJSON(keywordItemKey(id), data, keywordCacheTTL)
}

// GetCachedKeywordItem 获取缓存的单个关键词（按 ID）
func GetCachedKeywordItem(id int64, target interface{}) error {
	return GetJSON(keywordItemKey(id), target)
}

// CacheExactKeyword 缓存精确匹配关键词索引（按 AppID+关键词）
func CacheExactKeyword(appid, keyword string, data interface{}) error {
	return SetJSON(exactKeywordKey(appid, keyword), data, keywordCacheTTL)
}

// GetCachedExactKeyword 获取缓存的精确匹配关键词
func GetCachedExactKeyword(appid, keyword string, target interface{}) error {
	return GetJSON(exactKeywordKey(appid, keyword), target)
}

// CacheFuzzyKeywordList 缓存模糊匹配关键词列表（按 AppID）
func CacheFuzzyKeywordList(appid string, data interface{}) error {
	return SetJSON(fuzzyKeywordListKey(appid), data, keywordCacheTTL)
}

// GetCachedFuzzyKeywordList 获取缓存的模糊匹配关键词列表
func GetCachedFuzzyKeywordList(appid string, target interface{}) error {
	return GetJSON(fuzzyKeywordListKey(appid), target)
}

// CacheAllKeywordList 缓存全部关键词列表（按 AppID）
func CacheAllKeywordList(appid string, data interface{}) error {
	return SetJSON(allKeywordListKey(appid), data, keywordCacheTTL)
}

// GetCachedAllKeywordList 获取缓存的全部关键词列表
func GetCachedAllKeywordList(appid string, target interface{}) error {
	return GetJSON(allKeywordListKey(appid), target)
}

// CacheKeywordCount 缓存关键词计数
func CacheKeywordCount(appid string, count int) error {
	return SetJSON(keywordCountKey(appid), &count, keywordCacheTTL)
}

// GetCachedKeywordCount 获取缓存的关键词计数
func GetCachedKeywordCount(appid string) (int, error) {
	var count int
	err := GetJSON(keywordCountKey(appid), &count)
	return count, err
}

// InvalidateKeywordItemCache 删除单个关键词缓存（按 ID）
func InvalidateKeywordItemCache(id int64) {
	DeleteKey(keywordItemKey(id))
}

// InvalidateExactKeywordCache 删除精确匹配索引缓存
func InvalidateExactKeywordCache(appid, keyword string) {
	DeleteKey(exactKeywordKey(appid, keyword))
}

// InvalidateKeywordListCaches 删除关键词列表类缓存（模糊列表 + 全部列表 + 计数）
func InvalidateKeywordListCaches(appid string) {
	DeleteKey(fuzzyKeywordListKey(appid))
	DeleteKey(allKeywordListKey(appid))
	DeleteKey(keywordCountKey(appid))
}

// InvalidateAllKeywordCaches 删除关键词所有相关缓存
func InvalidateAllKeywordCaches(id int64, keyword string, matchType int8, appid string) {
	InvalidateKeywordItemCache(id)
	if matchType == 1 {
		InvalidateExactKeywordCache(appid, keyword)
	}
	InvalidateKeywordListCaches(appid)
}

// ============================================================
// 向后兼容（保留旧函数签名，供升级过渡）
// ============================================================

// SaveKeyword 保存关键词到 Redis（已废弃，请使用 DB + 缓存模式）
// Deprecated: 此函数仅为向后兼容保留，新代码应使用 CacheKeywordItem
func SaveKeyword(replyKey string, data interface{}) error {
	return SetJSON(replyKey, data, keywordCacheTTL)
}

// GetKeyword 获取关键词（已废弃，请使用 DB + 缓存模式）
// Deprecated: 此函数仅为向后兼容保留
func GetKeyword(replyKey string, target interface{}) error {
	return GetJSON(replyKey, target)
}

// DeleteKeywordByKey 删除关键词（已废弃，请使用 DB + 缓存模式）
// Deprecated: 此函数仅为向后兼容保留
func DeleteKeywordByKey(replyKey string) error {
	return DeleteKey(replyKey)
}

// GetFuzzyKeywordJSONs 获取所有模糊匹配关键词原始 JSON（已废弃）
// Deprecated: 此函数仅为向后兼容保留
func GetFuzzyKeywordJSONs() ([]string, error) {
	members, err := SetMembers(PrefixKeyword + "fuzzy:ids")
	if err != nil {
		return nil, err
	}

	conn := GetRedisConn()
	if conn == nil {
		return nil, ErrRedisUnavailable
	}
	defer conn.Close()

	var result []string
	for _, id := range members {
		key := PrefixKeyword + "fuzzy:" + id
		data, err := redis.String(conn.Do("GET", key))
		if err != nil {
			continue
		}
		result = append(result, data)
	}
	return result, nil
}

// IncrementKeywordHitCount 增加关键词命中次数（已废弃，由 Service 层直接操作 DB）
// Deprecated: 此函数仅为向后兼容保留
func IncrementKeywordHitCount(exactKeyword string) error {
	conn := GetRedisConn()
	if conn == nil {
		return ErrRedisUnavailable
	}
	defer conn.Close()

	return conn.Send("HINCRBY", PrefixKeyword+"hitcount", exactKeyword, 1)
}

// ============================================================
// 对话会话操作（活跃会话）
// ============================================================

// SaveSession 保存会话到 Redis
func SaveSession(sessionID string, data interface{}) error {
	key := PrefixSession + sessionID
	return SetJSON(key, data, 0)
}

// GetSession 获取会话
func GetSession(sessionID string, target interface{}) error {
	key := PrefixSession + sessionID
	return GetJSON(key, target)
}

// DeleteSession 删除会话
func DeleteSession(sessionID string) error {
	key := PrefixSession + sessionID
	SetRemove(PrefixSession+"active:list", sessionID)
	return DeleteKey(key)
}

// SetUserActiveSession 设置用户活跃会话 ID
func SetUserActiveSession(openid, sessionID string) error {
	key := PrefixSession + "active:user:" + openid
	return SetStr(key, sessionID)
}

// GetUserActiveSession 获取用户活跃会话 ID
func GetUserActiveSession(openid string) (string, error) {
	key := PrefixSession + "active:user:" + openid
	return GetStr(key)
}

// DeleteUserActiveSession 删除用户活跃会话映射
func DeleteUserActiveSession(openid string) error {
	key := PrefixSession + "active:user:" + openid
	return DeleteKey(key)
}

// AddActiveSession 添加活跃会话到集合
func AddActiveSession(sessionID string) error {
	return SetAdd(PrefixSession+"active:list", sessionID)
}

// RemoveActiveSession 从集合移除活跃会话
func RemoveActiveSession(sessionID string) error {
	return SetRemove(PrefixSession+"active:list", sessionID)
}

// GetActiveSessionIDs 获取所有活跃会话 ID
func GetActiveSessionIDs() ([]string, error) {
	return SetMembers(PrefixSession + "active:list")
}

// ============================================================
// 用户位置操作（仅最新位置）
// ============================================================

// SaveLatestLocation 保存用户最新位置（TTL=90天，防止内存无限增长）
func SaveLatestLocation(openid string, data interface{}, extraTTL ...int) error {
	key := PrefixLocation + openid
	ttl := 90 * 24 * 3600 // 默认90天
	if len(extraTTL) > 0 && extraTTL[0] > 0 {
		ttl = extraTTL[0]
	}
	return SetJSON(key, data, ttl)
}

// GetLatestLocation 获取用户最新位置
func GetLatestLocation(openid string, target interface{}) error {
	key := PrefixLocation + openid
	return GetJSON(key, target)
}

// DeleteLocation 删除用户位置
func DeleteLocation(openid string) error {
	key := PrefixLocation + openid
	return DeleteKey(key)
}

// IsKeyNotFound 判断错误是否为 Redis key 不存在
func IsKeyNotFound(err error) bool {
	return err == redis.ErrNil
}

// CountKeys 使用 SCAN 统计匹配 pattern 的 key 数量
func CountKeys(pattern string) (int64, error) {
	conn := GetRedisConn()
	if conn == nil {
		return 0, ErrRedisUnavailable
	}
	defer conn.Close()

	var cursor int64
	var count int64
	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", pattern, "COUNT", 10000))
		if err != nil {
			return count, err
		}
		if len(values) != 2 {
			break
		}
		cursor, _ = redis.Int64(values[0], nil)
		keys, _ := redis.Strings(values[1], nil)
		count += int64(len(keys))
		if cursor == 0 {
			break
		}
	}
	return count, nil
}

// DeleteOldLocationKeys 清理过期的位置 key
// 遍历所有 wechat:location:* key，读取 JSON 中的 report_time 字段，
// 如果 report_time < cutoff，则删除该 key。
func DeleteOldLocationKeys(pattern string, cutoff int64) (int64, error) {
	conn := GetRedisConn()
	if conn == nil {
		return 0, ErrRedisUnavailable
	}
	defer conn.Close()

	var cursor int64
	var deleted int64
	for {
		values, err := redis.Values(conn.Do("SCAN", cursor, "MATCH", pattern, "COUNT", 5000))
		if err != nil {
			return deleted, err
		}
		if len(values) != 2 {
			break
		}
		cursor, _ = redis.Int64(values[0], nil)
		keys, _ := redis.Strings(values[1], nil)

		for _, key := range keys {
			// 快速检查：先看 key 是否有 TTL（有 TTL 且 >0 意味着自动过期机制正常）
			ttl, err := redis.Int64(conn.Do("TTL", key))
			if err != nil || ttl == -2 {
				// key 不存在或被删除了
				continue
			}
			if ttl > 0 {
				// 已有 TTL，由自动过期处理，跳过
				continue
			}
			// TTL = -1：永不过期，需要手动检查 report_time
			data, err := redis.String(conn.Do("GET", key))
			if err != nil {
				continue
			}
			// 用最小化结构解析 report_time
			raw := struct {
				ReportTime int64 `json:"report_time"`
			}{}
			if err := json.Unmarshal([]byte(data), &raw); err != nil {
				continue
			}
			if raw.ReportTime > 0 && raw.ReportTime < cutoff {
				conn.Do("DEL", key)
				deleted++
			}
		}

		if cursor == 0 {
			break
		}
	}
	return deleted, nil
}

// ============================================================
// 用户信息缓存操作（Cache-Aside 模式：DB 持久化 + Redis 缓存）
// ============================================================

const userCacheTTL = 1800 // 用户信息缓存 TTL（秒），30 分钟

// userInfoKey 单用户缓存键（按 OpenID）
func userInfoKey(openid string) string {
	return PrefixUser + "info:" + openid
}

// CacheWechatUser 缓存单个用户信息
func CacheWechatUser(openid string, data interface{}) error {
	return SetJSON(userInfoKey(openid), data, userCacheTTL)
}

// GetCachedWechatUser 获取缓存的用户信息
func GetCachedWechatUser(openid string, target interface{}) error {
	return GetJSON(userInfoKey(openid), target)
}

// InvalidateWechatUserCache 删除单个用户缓存
func InvalidateWechatUserCache(openid string) {
	DeleteKey(userInfoKey(openid))
}

// BatchInvalidateWechatUserCache 批量删除用户缓存
func BatchInvalidateWechatUserCache(openIDs []string) {
	for _, oid := range openIDs {
		InvalidateWechatUserCache(oid)
	}
}
