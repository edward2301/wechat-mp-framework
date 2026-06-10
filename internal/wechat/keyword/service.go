// Package keyword 微信关键词回复服务
// 存储架构：PostgreSQL 持久化（Source of Truth）+ Redis 缓存（加速读取）
// 缓存策略：Cache-Aside 模式 —— 查询优先读 Redis，未命中则查 DB 并回写；写操作先写 DB 再删缓存
package keyword

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// KeywordService 关键词回复服务
type KeywordService struct{}

var (
	keywordService     *KeywordService
	keywordServiceOnce sync.Once
)

// GetKeywordService 获取关键词服务实例（线程安全）
func GetKeywordService() *KeywordService {
	keywordServiceOnce.Do(func() {
		keywordService = &KeywordService{}
	})
	return keywordService
}

// getAppID 获取有效的 AppID（优先传参，否则取默认配置）
func getAppID(appid ...string) string {
	if len(appid) > 0 && appid[0] != "" {
		return appid[0]
	}
	return utils.GetConfig("wechat_appid")
}

// ============================================================
// 核心：关键词匹配（查询热路径，Cache-Aside 模式）
// ============================================================

// MatchKeyword 匹配关键词并返回回复
// 优先从 Redis 缓存读取，未命中则查询 PostgreSQL 并回写缓存
func (s *KeywordService) MatchKeyword(content string, appid ...string) *models.KeywordReply {
	content = strings.TrimSpace(content)
	targetAppID := getAppID(appid...)

	// 1. Redis —— 精确匹配缓存
	var reply models.KeywordReply
	if err := cache.GetCachedExactKeyword(targetAppID, content, &reply); err == nil && reply.Status == 1 {
		log.Info("Keyword exact match HIT (from cache): keyword=%s, replyType=%s, id=%d", content, reply.ReplyType, reply.ID)
		return s.recordHit(&reply)
	}

	// 2. PostgreSQL —— 精确匹配查询（缓存未命中）
	o := database.GetORM()
	if o != nil {
		err := o.QueryTable(new(models.KeywordReply)).
			Filter("keyword", content).
			Filter("match_type", models.MatchTypeExact).
			Filter("appid", targetAppID).
			Filter("status", 1).
			One(&reply)
		if err == nil {
			cache.CacheExactKeyword(targetAppID, content, &reply)
			log.Info("Keyword exact match HIT (from DB): keyword=%s, replyType=%s, id=%d", content, reply.ReplyType, reply.ID)
			return s.recordHit(&reply)
		}
	}

	// 3. Redis —— 模糊匹配列表缓存
	var fuzzyList []models.KeywordReply
	if cache.GetCachedFuzzyKeywordList(targetAppID, &fuzzyList) == nil {
		for i := range fuzzyList {
			if fuzzyList[i].Status != 1 {
				continue
			}
			if strings.Contains(content, fuzzyList[i].Keyword) {
				log.Info("Keyword fuzzy match HIT (from cache): content=%s, keyword=%s, replyType=%s, id=%d",
					content, fuzzyList[i].Keyword, fuzzyList[i].ReplyType, fuzzyList[i].ID)
				return s.recordHit(&fuzzyList[i])
			}
		}
	}

	// 4. PostgreSQL —— 模糊匹配查询（缓存未命中）
	if o != nil {
		_, err := o.QueryTable(new(models.KeywordReply)).
			Filter("match_type", models.MatchTypeFuzzy).
			Filter("appid", targetAppID).
			Filter("status", 1).
			All(&fuzzyList)
		if err == nil && len(fuzzyList) > 0 {
			cache.CacheFuzzyKeywordList(targetAppID, fuzzyList)
			for i := range fuzzyList {
				if strings.Contains(content, fuzzyList[i].Keyword) {
					log.Info("Keyword fuzzy match HIT (from DB): content=%s, keyword=%s, replyType=%s, id=%d",
						content, fuzzyList[i].Keyword, fuzzyList[i].ReplyType, fuzzyList[i].ID)
					return s.recordHit(&fuzzyList[i])
				}
			}
		}
	}

	log.Debug("Keyword match NO MATCH: content=%s", content)
	return nil
}

// recordHit 记录一次关键词命中：DB 同步更新命中次数 + 失效所有相关缓存 + 本地计数
// 四条匹配路径（精确缓存/精确DB/模糊缓存/模糊DB）统一调此方法，消除重复逻辑
func (s *KeywordService) recordHit(reply *models.KeywordReply) *models.KeywordReply {
	s.incrementHitCount(reply.ID, reply.Keyword, reply.AppID, reply.MatchType)
	reply.HitCount++
	return reply
}

// incrementHitCount 同步更新 DB 命中次数，并失效所有受影响的缓存
// 同步执行：单个 UPDATE 耗时 < 10ms，不影响微信公众号 5 秒回复时限
func (s *KeywordService) incrementHitCount(id int64, keyword, appid string, matchType int8) {
	o := database.GetORM()
	if o == nil {
		return
	}
	if _, err := o.Raw("UPDATE wechat_keyword_reply SET hit_count = hit_count + 1 WHERE id = ?", id).Exec(); err != nil {
		log.Error("Failed to increment hit count: id=%d, err=%v", id, err)
		return
	}
	// DB 已更新，使所有相关缓存无效：单项缓存 + 列表类缓存
	cache.InvalidateKeywordItemCache(id)
	cache.InvalidateKeywordListCaches(appid)
	// 精确匹配缓存仅在精确匹配场景下失效，避免模糊匹配导致不必要的缓存抖动
	if matchType == models.MatchTypeExact {
		cache.InvalidateExactKeywordCache(appid, keyword)
	}
}

// ============================================================
// 查询操作（Cache-Aside 读）
// ============================================================

// GetKeywordList 获取关键词列表
func (s *KeywordService) GetKeywordList(appid ...string) ([]models.KeywordReply, error) {
	targetAppID := getAppID(appid...)
	var replies []models.KeywordReply

	// 1. 尝试从 Redis 缓存获取
	if cache.GetCachedAllKeywordList(targetAppID, &replies) == nil {
		return replies, nil
	}

	// 2. 缓存未命中，查询 PostgreSQL
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	_, err := o.QueryTable(new(models.KeywordReply)).
		Filter("appid", targetAppID).
		OrderBy("sort_order", "id").
		All(&replies)
	if err != nil {
		return nil, fmt.Errorf("failed to query keywords: %w", err)
	}
	if replies == nil {
		replies = []models.KeywordReply{}
	}

	// 3. 回写缓存
	cache.CacheAllKeywordList(targetAppID, replies)
	return replies, nil
}

// GetKeywordByID 根据 ID 获取关键词
func (s *KeywordService) GetKeywordByID(id int64) (*models.KeywordReply, error) {
	var reply models.KeywordReply

	// 1. 尝试 Redis 缓存
	if cache.GetCachedKeywordItem(id, &reply) == nil {
		return &reply, nil
	}

	// 2. 缓存未命中，查询 PostgreSQL
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	err := o.QueryTable(new(models.KeywordReply)).Filter("id", id).One(&reply)
	if err != nil {
		return nil, fmt.Errorf("keyword not found: id=%d", id)
	}

	// 3. 回写缓存
	cache.CacheKeywordItem(id, &reply)
	return &reply, nil
}

// SearchKeyword 搜索关键词
func (s *KeywordService) SearchKeyword(keyword string, appid ...string) ([]models.KeywordReply, error) {
	// 获取全部关键词后内存过滤（关键词总量小，全量查询 + 内存过滤效率更高）
	allReplies, err := s.GetKeywordList(appid...)
	if err != nil {
		return nil, err
	}

	var result []models.KeywordReply
	for _, reply := range allReplies {
		if strings.Contains(reply.Keyword, keyword) {
			result = append(result, reply)
		}
	}
	if result == nil {
		result = []models.KeywordReply{}
	}
	return result, nil
}

// GetKeywordsByMatchType 按匹配类型获取启用的关键词
func (s *KeywordService) GetKeywordsByMatchType(matchType int8, appid ...string) ([]models.KeywordReply, error) {
	allReplies, err := s.GetKeywordList(appid...)
	if err != nil {
		return nil, err
	}

	var result []models.KeywordReply
	for _, reply := range allReplies {
		if reply.MatchType == matchType && reply.Status == 1 {
			result = append(result, reply)
		}
	}
	if result == nil {
		result = []models.KeywordReply{}
	}
	return result, nil
}

// CheckKeywordExists 检查关键词是否已存在（精确匹配 + 模糊匹配均不可重复）
func (s *KeywordService) CheckKeywordExists(keyword string, appid ...string) (bool, error) {
	targetAppID := getAppID(appid...)

	o := database.GetORM()
	if o == nil {
		return false, fmt.Errorf("database not available")
	}

	count, err := o.QueryTable(new(models.KeywordReply)).
		Filter("keyword", keyword).
		Filter("appid", targetAppID).
		Count()
	if err != nil {
		return false, fmt.Errorf("failed to check keyword existence: %w", err)
	}
	return count > 0, nil
}

// GetKeywordCount 获取关键词总数
func (s *KeywordService) GetKeywordCount(appid ...string) (int, error) {
	targetAppID := getAppID(appid...)

	// 1. 尝试 Redis 缓存
	if count, err := cache.GetCachedKeywordCount(targetAppID); err == nil && count >= 0 {
		return count, nil
	}

	// 2. 查询 PostgreSQL
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	count, err := o.QueryTable(new(models.KeywordReply)).Filter("appid", targetAppID).Count()
	if err != nil {
		return 0, fmt.Errorf("failed to count keywords: %w", err)
	}

	cache.CacheKeywordCount(targetAppID, int(count))
	return int(count), nil
}

// ============================================================
// 写操作（先写 DB 再删缓存，保证双写一致性）
// ============================================================

// CreateKeyword 创建关键词
// 流程：写入 PostgreSQL → 删除相关 Redis 缓存
func (s *KeywordService) CreateKeyword(kw *models.KeywordReply) (int64, error) {
	if kw.AppID == "" {
		kw.AppID = utils.GetConfig("wechat_appid")
	}

	now := time.Now()
	if kw.CreatedAt.IsZero() {
		kw.CreatedAt = now
	}
	kw.UpdatedAt = now
	if kw.HitCount == 0 {
		kw.HitCount = 0
	}

	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	// 1. 写入 PostgreSQL
	id, err := o.Insert(kw)
	if err != nil {
		return 0, fmt.Errorf("failed to create keyword: %w", err)
	}

	// 2. 删除相关缓存（让下次读取重新从 DB 加载）
	cache.InvalidateAllKeywordCaches(id, kw.Keyword, kw.MatchType, kw.AppID)

	log.Info("Keyword created: id=%d, keyword=%s, matchType=%d, appid=%s", id, kw.Keyword, kw.MatchType, kw.AppID)
	return id, nil
}

// UpdateKeyword 更新关键词
// 流程：读取旧值 → 更新 PostgreSQL → 删除旧的 + 新的缓存（处理 Keyword 变更）
func (s *KeywordService) UpdateKeyword(kw *models.KeywordReply) error {
	kw.UpdatedAt = time.Now()

	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	// 1. 先读取旧记录，了解旧 keyword / matchType / appid（用于删除旧缓存）
	oldKeyword := &models.KeywordReply{ID: kw.ID}
	if err := o.Read(oldKeyword); err != nil {
		return fmt.Errorf("keyword not found: id=%d", kw.ID)
	}

	// 2. 更新 PostgreSQL（仅更新非零值字段）
	cols := s.buildUpdateColumns(kw)
	if len(cols) == 0 {
		return nil
	}

	cols = append(cols, "updated_at")
	kw.UpdatedAt = time.Now()

	if _, err := o.Update(kw, cols...); err != nil {
		return fmt.Errorf("failed to update keyword: %w", err)
	}

	// 3. 删除旧关键词对应的缓存
	cache.InvalidateAllKeywordCaches(kw.ID, oldKeyword.Keyword, oldKeyword.MatchType, oldKeyword.AppID)
	// 4. 如果 keyword / matchType / appid 有变更，还需删除新关键词对应的缓存
	if oldKeyword.Keyword != kw.Keyword || oldKeyword.MatchType != kw.MatchType || oldKeyword.AppID != kw.AppID {
		cache.InvalidateAllKeywordCaches(kw.ID, kw.Keyword, kw.MatchType, kw.AppID)
	}

	log.Info("Keyword updated: id=%d, keyword=%s→%s", kw.ID, oldKeyword.Keyword, kw.Keyword)
	return nil
}

// buildUpdateColumns 构建更新字段列表（仅填充非零值/非空字段）
func (s *KeywordService) buildUpdateColumns(kw *models.KeywordReply) []string {
	var cols []string

	if kw.Keyword != "" {
		cols = append(cols, "keyword")
	}
	if kw.MatchType != 0 {
		cols = append(cols, "match_type")
	}
	if kw.ReplyType != "" {
		cols = append(cols, "reply_type")
		// 回复类型变更时同步更新所有回复字段
		cols = append(cols, "content", "media_id", "title", "description", "pic_url", "url")
	} else {
		// 仅更新用户显式填写的字段，避免误清空
		if kw.Content != "" {
			cols = append(cols, "content")
		}
		if kw.MediaID != "" {
			cols = append(cols, "media_id")
		}
		if kw.Title != "" {
			cols = append(cols, "title")
		}
		if kw.Description != "" {
			cols = append(cols, "description")
		}
		if kw.PicURL != "" {
			cols = append(cols, "pic_url")
		}
		if kw.URL != "" {
			cols = append(cols, "url")
		}
	}
	if kw.SortOrder != 0 {
		cols = append(cols, "sort_order")
	}
	// 仅 Status=1（显式启用）时更新；禁用请使用 ToggleKeywordStatus
	if kw.Status == 1 {
		cols = append(cols, "status")
	}
	if kw.AppID != "" {
		cols = append(cols, "appid")
	}
	return cols
}

// DeleteKeyword 删除关键词
// 流程：先读取记录 → 删除 PostgreSQL → 删除缓存
func (s *KeywordService) DeleteKeyword(id int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	// 1. 先读取记录用于删除缓存
	kw := &models.KeywordReply{ID: id}
	if err := o.Read(kw); err != nil {
		return fmt.Errorf("keyword not found: id=%d", id)
	}

	// 2. 从 PostgreSQL 删除
	if _, err := o.Delete(&models.KeywordReply{ID: id}); err != nil {
		return fmt.Errorf("failed to delete keyword: %w", err)
	}

	// 3. 删除所有相关缓存
	cache.InvalidateAllKeywordCaches(kw.ID, kw.Keyword, kw.MatchType, kw.AppID)

	log.Info("Keyword deleted: id=%d, keyword=%s, appid=%s", id, kw.Keyword, kw.AppID)
	return nil
}

// ToggleKeywordStatus 切换关键词启用/禁用状态（原子操作，避免并发竞态）
func (s *KeywordService) ToggleKeywordStatus(id int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	// 原子 SQL：一条语句完成读-改-写，避免 read-check-write 竞态
	res, err := o.Raw("UPDATE wechat_keyword_reply SET status = CASE WHEN status = 1 THEN 0 ELSE 1 END WHERE id = ?", id).Exec()
	if err != nil {
		return fmt.Errorf("failed to toggle status: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("keyword not found: id=%d", id)
	}

	// 删除缓存（先查记录拿到 keyword / appid 用于精确删除）
	kw := &models.KeywordReply{ID: id}
	if readErr := o.Read(kw); readErr == nil {
		cache.InvalidateAllKeywordCaches(id, kw.Keyword, kw.MatchType, kw.AppID)
		log.Info("Keyword status toggled: id=%d, keyword=%s", id, kw.Keyword)
	}

	return nil
}

// ============================================================
// 初始化
// ============================================================

// InitDefaultKeywords 初始化默认关键词
// 仅在数据库为空时插入默认数据
func (s *KeywordService) InitDefaultKeywords() error {
	appid := utils.GetConfig("wechat_appid")

	// 检查是否已有数据（直接查 DB）
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	count, err := o.QueryTable(new(models.KeywordReply)).Filter("appid", appid).Count()
	if err != nil {
		return fmt.Errorf("failed to check existing keywords: %w", err)
	}
	if count > 0 {
		return nil
	}

	defaultKeywords := []models.KeywordReply{
		{Keyword: "帮助", MatchType: models.MatchTypeExact, ReplyType: "text", Content: "欢迎使用！回复以下关键词获取服务：\n1 - 查看功能介绍\n2 - 联系客服\n3 - 关于我们", SortOrder: 100},
		{Keyword: "1", MatchType: models.MatchTypeExact, ReplyType: "news", Title: "功能介绍", Description: "点击查看我们提供的全部功能", SortOrder: 90},
		{Keyword: "2", MatchType: models.MatchTypeExact, ReplyType: "text", Content: "客服微信：service_wechat\n工作时间：周一至周五 9:00-18:00", SortOrder: 80},
		{Keyword: "3", MatchType: models.MatchTypeExact, ReplyType: "text", Content: "我们致力于提供优质服务！", SortOrder: 70},
		{Keyword: "你好", MatchType: models.MatchTypeFuzzy, ReplyType: "text", Content: "您好！有什么可以帮助您的吗？", SortOrder: 60},
		{Keyword: "谢谢", MatchType: models.MatchTypeExact, ReplyType: "text", Content: "不客气！如有其他问题随时联系我~", SortOrder: 50},
	}

	created := 0
	for i := range defaultKeywords {
		defaultKeywords[i].AppID = appid
		defaultKeywords[i].Status = 1
		_, err := s.CreateKeyword(&defaultKeywords[i])
		if err != nil {
			log.Warn("Failed to init default keyword %s: %v", defaultKeywords[i].Keyword, err)
		} else {
			created++
		}
	}

	log.Info("Initialized %d default keywords (DB + cache)", created)
	return nil
}

// ============================================================
// 辅助类型
// ============================================================

// NewsArticle 图文回复
type NewsArticle struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PicURL      string `json:"pic_url"`
	URL         string `json:"url"`
}

// NewsArticleData 图文数据
type NewsArticleData struct {
	Articles []NewsArticle `json:"articles"`
}

// ToJSON 转换为 JSON
func (d *NewsArticleData) ToJSON() string {
	data, _ := json.Marshal(d)
	return string(data)
}

// MatchWithKeyword 匹配关键词（便捷方法）
func (s *KeywordService) MatchWithKeyword(content string, appid ...string) (*models.KeywordReply, bool) {
	keywordReply := s.MatchKeyword(content, appid...)
	if keywordReply != nil {
		return keywordReply, true
	}
	return nil, false
}
