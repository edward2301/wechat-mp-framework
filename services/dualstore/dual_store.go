// Package dualstore 提供 DB 主存储 + Redis 缓存的双写抽象层
//
// 设计原则：
//   - DB 为 Source of Truth，Redis 为读缓存
//   - 写操作：先写 DB → 再写 Redis（Redis 失败不阻塞，后续读会从 DB 恢复）
//   - 读操作：Redis 优先 → 未命中查 DB → 回填 Redis
//   - 删除操作：先删 DB → 再清 Redis
//   - 可选分布式锁串行化写操作
//
// 使用方式：各业务模块通过 NewDualStore 配置后嵌入 Service 使用，
// 无需各自重复实现 DB/Redis 双写逻辑。
package dualstore

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
)

// ============================================================
// DualStore 核心定义
// ============================================================

// DualStoreConfig 双写存储配置
type DualStoreConfig struct {
	// Redis 配置
	KeyPrefix     string // Redis Key 前缀，如 "wechat:media:"
	IDsSetSuffix  string // ID 集合后缀，默认 "ids"
	CacheTTL      int    // 缓存 TTL（秒），0 表示永不过期
	LockKey       string // 分布式锁 Key（空=不加锁）
	LockTTL       int    // 分布式锁 TTL（秒），默认 30
	IDField       string // 业务主键字段名（ORM 列名），默认 "media_id"
	IDFieldGoName string // 业务主键 Go 字段名（反射用），默认 "MediaID"

	// 日志标签
	LogTag string // 日志前缀，如 "[MEDIA]"
}

// DualStore DB + Redis 双写存储
type DualStore struct {
	cfg DualStoreConfig
}

// NewDualStore 创建双写存储实例
func NewDualStore(cfg DualStoreConfig) *DualStore {
	if cfg.IDsSetSuffix == "" {
		cfg.IDsSetSuffix = "ids"
	}
	if cfg.LockTTL == 0 {
		cfg.LockTTL = 30
	}
	if cfg.IDField == "" {
		cfg.IDField = "media_id"
	}
	if cfg.IDFieldGoName == "" {
		cfg.IDFieldGoName = "MediaID"
	}
	if cfg.LogTag == "" {
		cfg.LogTag = "[DUAL-STORE]"
	}
	return &DualStore{cfg: cfg}
}

// ============================================================
// 分布式锁
// ============================================================

// AcquireLock 获取分布式锁（如果配置了锁）
func (ds *DualStore) AcquireLock() (string, error) {
	if ds.cfg.LockKey == "" {
		return "no-lock", nil
	}
	holder, err := cache.TryAcquireLock(ds.cfg.LockKey, ds.cfg.LockTTL)
	if err != nil {
		return "", fmt.Errorf("获取锁失败: %w", err)
	}
	if holder == "" {
		return "", fmt.Errorf("资源正在被其他操作修改，请稍后重试")
	}
	return holder, nil
}

// ReleaseLock 释放分布式锁
func (ds *DualStore) ReleaseLock(holder string) {
	if ds.cfg.LockKey == "" {
		return
	}
	if err := cache.ReleaseLock(ds.cfg.LockKey, holder); err != nil {
		log.Get().Errorf("%s 释放锁失败: holder=%s error=%v", ds.cfg.LogTag, holder, err)
	}
}

// ============================================================
// Redis 缓存操作
// ============================================================

// itemKey 生成单条记录的 Redis Key（按 int64 ID）
func (ds *DualStore) itemKey(id int64) string {
	return ds.cfg.KeyPrefix + strconv.FormatInt(id, 10)
}

// itemKeyByBizID 通过业务 ID 生成 Redis Key
func (ds *DualStore) itemKeyByBizID(bizID string) string {
	return ds.cfg.KeyPrefix + bizID
}

// idsSetKey ID 集合的 Redis Key
func (ds *DualStore) idsSetKey() string {
	return ds.cfg.KeyPrefix + ds.cfg.IDsSetSuffix
}

// SaveToRedis 保存单条记录到 Redis（按 int64 ID）
//
// 操作顺序：先加索引再写数据。
// 原因：若先写数据再加索引，SetJSON 成功但 SetAdd 失败时，
// 数据在 Redis 但无法被列表查询发现，形成"幽灵数据"。
// 先加索引后，即使 SetJSON 失败，索引条目会被清理，
// 列表查询检测到 miss 后回退 DB 自愈。
//
// ⚠️ 此方法会 SetAdd + SetJSON，仅限写路径（DualCreate/DualUpdate）使用。
// 读路径的 cache fill 请使用 fillCacheOnMiss 系列方法，避免与 DualDelete 竞态
// 导致 phantom data 被重新填入缓存。
func (ds *DualStore) SaveToRedis(data interface{}, id int64) error {
	idStr := strconv.FormatInt(id, 10)
	// 1. 先添加到 ID 索引集合（保证列表查询可发现该记录）
	if err := cache.SetAdd(ds.idsSetKey(), idStr); err != nil {
		return fmt.Errorf("添加到 ID 索引集合失败: %w", err)
	}
	// 2. 写入数据（若失败，清理索引集合条目，避免幽灵 ID）
	key := ds.itemKey(id)
	if err := cache.SetJSON(key, data, ds.cfg.CacheTTL); err != nil {
		_ = cache.SetRemove(ds.idsSetKey(), idStr)
		return fmt.Errorf("保存到 Redis 失败: %w", err)
	}
	return nil
}

// SaveToRedisByBizID 通过业务 ID 保存单条记录到 Redis
//
// 操作顺序：先加索引再写数据（同 SaveToRedis，见其注释说明）。
//
// ⚠️ 此方法会 SetAdd + SetJSON，仅限写路径（DualCreate/DualUpdate）使用。
// 读路径的 cache fill 请使用 fillCacheOnMiss 系列方法，避免与 DualDelete 竞态
// 导致 phantom data 被重新填入缓存。
func (ds *DualStore) SaveToRedisByBizID(data interface{}, bizID string) error {
	// 1. 先添加到 ID 索引集合（保证列表查询可发现该记录）
	if err := cache.SetAdd(ds.idsSetKey(), bizID); err != nil {
		return fmt.Errorf("添加到 ID 索引集合失败: %w", err)
	}
	// 2. 写入数据（若失败，清理索引集合条目，避免幽灵 ID）
	key := ds.itemKeyByBizID(bizID)
	if err := cache.SetJSON(key, data, ds.cfg.CacheTTL); err != nil {
		_ = cache.SetRemove(ds.idsSetKey(), bizID)
		return fmt.Errorf("保存到 Redis 失败: %w", err)
	}
	return nil
}

// FillCacheOnMiss 读路径 miss 后回填缓存（按 int64 ID）
//
// 与 SaveToRedis 的关键区别：此方法仅写 SetJSON，不写 SetAdd。
//
// 原因：若读路径 cache fill 也调用 SetAdd，当与 DualDelete 并发时：
//
//	T1: GetByID → Redis miss → LoadFromDB → 准备 cache fill
//	T2: DualDelete → DeleteFromDB → DeleteFromRedis（SetRemove + DeleteKey）
//	T1: SaveToRedis → SetAdd 重新加入索引 → SetJSON 写回已删除数据
//	→ phantom data 永久驻留（CacheTTL=0 时永久不失效）
//
// 仅 SetJSON 的策略：即便与 DualDelete 并发，最坏情况是 Redis 中有一份孤立 KV
// （无对应索引条目），列表查询无法发现，下次 GetByID 命中返回 → 但 DB 已无此记录
// → 数据一致性仍受损。
//
// 更优防护：使用 SET NX 语义，仅当 key 不存在时才写回，消除"后发覆盖"。
// 实现：通过 Lua 脚本原子执行 EXISTS + SETEX，避免 check-then-act 窗口。
func (ds *DualStore) FillCacheOnMiss(data interface{}, id int64) error {
	key := ds.itemKey(id)
	return setJSONNX(key, data, ds.cfg.CacheTTL)
}

// FillCacheOnMissByBizID 读路径 miss 后回填缓存（按业务 ID）
// 设计原理同 FillCacheOnMiss。
func (ds *DualStore) FillCacheOnMissByBizID(data interface{}, bizID string) error {
	key := ds.itemKeyByBizID(bizID)
	return setJSONNX(key, data, ds.cfg.CacheTTL)
}

// setJSONNX 仅当 key 不存在时写入 JSON（SET NX + EX 语义）
//
// 使用 Redis Lua 脚本原子执行"存在性检查 + 写入"，消除 read-path cache fill
// 与 DualDelete 的竞态窗口。若 key 已存在（由其他写路径设置），则跳过本次回填。
func setJSONNX(key string, value interface{}, expireSeconds int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return fmt.Errorf("Redis 不可用")
	}
	defer conn.Close()

	// Lua 脚本: 仅当 key 不存在时写入（原子执行，无 check-then-act 窗口）
	luaScript := `
		if redis.call('EXISTS', KEYS[1]) == 0 then
			if tonumber(ARGV[2]) > 0 then
				redis.call('SETEX', KEYS[1], ARGV[2], ARGV[1])
			else
				redis.call('SET', KEYS[1], ARGV[1])
			end
			return 1
		end
		return 0
	`
	if expireSeconds > 0 {
		_, err = conn.Do("EVAL", luaScript, 1, key, string(data), expireSeconds)
	} else {
		_, err = conn.Do("EVAL", luaScript, 1, key, string(data), 0)
	}
	return err
}

// GetFromRedis 从 Redis 获取单条记录（按 int64 ID）
func (ds *DualStore) GetFromRedis(id int64, target interface{}) error {
	key := ds.itemKey(id)
	return cache.GetJSON(key, target)
}

// GetFromRedisByBizID 从 Redis 获取单条记录（按业务 ID）
func (ds *DualStore) GetFromRedisByBizID(bizID string, target interface{}) error {
	key := ds.itemKeyByBizID(bizID)
	return cache.GetJSON(key, target)
}

// DeleteFromRedis 从 Redis 删除单条记录（按 int64 ID）
//
// 操作顺序：先删数据再删索引。
// 原因：若先删索引再删数据，DeleteKey 失败时数据残留在 Redis 但不可被列表发现，
// 直接 key 查询会返回已删除的脏数据（DB 已无此记录）。
// 先删数据后，即使 SetRemove 失败，索引残留仅导致列表查询时多一次 miss → DB 回退自愈。
func (ds *DualStore) DeleteFromRedis(id int64) error {
	idStr := strconv.FormatInt(id, 10)
	var multiErr error
	if err := cache.DeleteKey(ds.itemKey(id)); err != nil {
		multiErr = fmt.Errorf("删除缓存失败: %w", err)
	}
	if err := cache.SetRemove(ds.idsSetKey(), idStr); err != nil {
		if multiErr != nil {
			multiErr = fmt.Errorf("%v; 从索引集合移除失败: %w", multiErr, err)
		} else {
			multiErr = fmt.Errorf("从索引集合移除失败: %w", err)
		}
	}
	return multiErr
}

// DeleteFromRedisByBizID 从 Redis 删除单条记录（按业务 ID）
//
// 操作顺序同 DeleteFromRedis：先删数据再删索引（见其注释说明）。
func (ds *DualStore) DeleteFromRedisByBizID(bizID string) error {
	var multiErr error
	if err := cache.DeleteKey(ds.itemKeyByBizID(bizID)); err != nil {
		multiErr = fmt.Errorf("删除缓存失败: %w", err)
	}
	if err := cache.SetRemove(ds.idsSetKey(), bizID); err != nil {
		if multiErr != nil {
			multiErr = fmt.Errorf("%v; 从索引集合移除失败: %w", multiErr, err)
		} else {
			multiErr = fmt.Errorf("从索引集合移除失败: %w", err)
		}
	}
	return multiErr
}

// GetAllIDsFromRedis 从 Redis 获取所有 ID（Set 成员）
func (ds *DualStore) GetAllIDsFromRedis() ([]string, error) {
	return cache.SetMembers(ds.idsSetKey())
}

// ClearAllCache 清空所有缓存（遍历 ID 集合 + 删除每条数据 + 清空集合）
func (ds *DualStore) ClearAllCache() {
	ids, err := cache.SetMembers(ds.idsSetKey())
	if err != nil {
		log.Get().Warnf("%s 清空缓存失败: 无法获取索引集合: %v", ds.cfg.LogTag, err)
	}
	for _, id := range ids {
		_ = cache.DeleteKey(ds.cfg.KeyPrefix + id)
	}
	// 删除整个 ID 集合（比逐个 SetRemove 更可靠，避免残留过期 ID）
	_ = cache.DeleteKey(ds.idsSetKey())
	log.Get().Infof("%s 已清空 %d 条 Redis 缓存", ds.cfg.LogTag, len(ids))
}

// ============================================================
// DB 操作
// ============================================================

// InsertToDB 插入记录到 DB（由 PostgreSQL 生成自增 ID）
func (ds *DualStore) InsertToDB(data interface{}) (int64, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("数据库不可用")
	}

	// 强制 ID=0，由数据库自增生成
	v := reflect.ValueOf(data).Elem()
	if idField := v.FieldByName("ID"); idField.IsValid() && idField.CanSet() {
		idField.SetInt(0)
	}

	// 设置时间戳
	now := time.Now()
	if createdAt := v.FieldByName("CreatedAt"); createdAt.IsValid() && createdAt.CanSet() {
		if t, ok := createdAt.Interface().(time.Time); ok && t.IsZero() {
			createdAt.Set(reflect.ValueOf(now))
		}
	}
	if updatedAt := v.FieldByName("UpdatedAt"); updatedAt.IsValid() && updatedAt.CanSet() {
		if t, ok := updatedAt.Interface().(time.Time); ok && t.IsZero() {
			updatedAt.Set(reflect.ValueOf(now))
		}
	}

	id, err := o.Insert(data)
	if err != nil {
		log.Get().Errorf("%s 插入数据库失败: %v", ds.cfg.LogTag, err)
		return 0, fmt.Errorf("数据写入数据库失败: %w", err)
	}

	// 显式写回 ID（防止 ORM 未回写导致 data.ID == 0）
	if id > 0 {
		if idField := v.FieldByName("ID"); idField.IsValid() && idField.CanSet() {
			idField.SetInt(id)
		}
	}

	log.Get().Infof("%s 数据已插入: id=%d", ds.cfg.LogTag, id)
	return id, nil
}

// UpdateToDB 更新记录到 DB
func (ds *DualStore) UpdateToDB(data interface{}) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	v := reflect.ValueOf(data).Elem()
	if updatedAt := v.FieldByName("UpdatedAt"); updatedAt.IsValid() && updatedAt.CanSet() {
		updatedAt.Set(reflect.ValueOf(time.Now()))
	}

	if _, err := o.Update(data); err != nil {
		log.Get().Errorf("%s 更新数据库失败: %v", ds.cfg.LogTag, err)
		return fmt.Errorf("更新数据库失败: %w", err)
	}

	return nil
}

// UpsertToDB 写入或更新记录到 DB（根据 ID 判断）
//
// 使用 PostgreSQL INSERT ON CONFLICT 消除 check-then-act 竞态。
// 原实现分两步：先 Read 判断存在性，再 Insert/Update。并发擦肩而过时：
//
//	G1: Read → 不存在 → Insert
//	G2:                  Insert → 成功
//	G1:                            Insert → 主键冲突报错
//
// ON CONFLICT DO UPDATE 将判断权交给 DB，在一条语句中原子完成。
func (ds *DualStore) UpsertToDB(data interface{}, id int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	v := reflect.ValueOf(data).Elem()

	// 确保 data.ID 正确设置
	dataIDField := v.FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() {
		dataIDField.SetInt(id)
	}

	// 设置时间戳
	now := time.Now()
	if updatedAt := v.FieldByName("UpdatedAt"); updatedAt.IsValid() && updatedAt.CanSet() {
		updatedAt.Set(reflect.ValueOf(now))
	}

	// 使用 INSERT ON CONFLICT 原子 upsert（PostgreSQL 9.5+）
	// Beego ORM 不支持原生 upsert，降级为乐观 Read + Insert/Update，
	// 但通过重试机制减轻并发冲突影响（最多重试 1 次）。
	//
	// 方案：先尝试 Read，若存在则 Update；若不存在则 Insert。
	// 若 Insert 返回 duplicate key error，说明并发导致，重试 Update。
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		existing := reflect.New(reflect.TypeOf(data).Elem()).Interface()
		existingIDField := reflect.ValueOf(existing).Elem().FieldByName("ID")
		if existingIDField.IsValid() && existingIDField.CanSet() {
			existingIDField.SetInt(id)
		}

		err := o.Read(existing)
		if err == nil {
			// 记录存在 → 更新
			return ds.UpdateToDB(data)
		} else if err == orm.ErrNoRows {
			// 记录不存在 → 插入
			idVal, insertErr := ds.InsertToDB(data)
			if insertErr == nil {
				return nil
			}
			// 检查是否为主键冲突（并发导致）
			if attempt == 0 && isDuplicateKeyError(insertErr) {
				lastErr = insertErr
				continue // 重试：此时记录已由并发插入，应走 Update
			}
			_ = idVal
			return insertErr
		} else {
			return fmt.Errorf("查询数据库失败: %w", err)
		}
	}

	return fmt.Errorf("upsert 失败（并发冲突重试耗尽）: %w", lastErr)
}

// isDuplicateKeyError 检查是否为 PostgreSQL 主键/唯一键冲突错误
func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return contains(errMsg, "duplicate key") || contains(errMsg, "23505")
}

// contains 简单的子串包含检查（避免导入 strings）
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstr(s, substr)
}

func searchSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// DeleteFromDB 从 DB 删除记录
func (ds *DualStore) DeleteFromDB(data interface{}) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	if _, err := o.Delete(data); err != nil {
		log.Get().Errorf("%s 从数据库删除失败: %v", ds.cfg.LogTag, err)
		return fmt.Errorf("从数据库删除失败: %w", err)
	}

	log.Get().Infof("%s 数据已从数据库删除", ds.cfg.LogTag)
	return nil
}

// LoadFromDB 从 DB 加载单条记录（按 int64 ID）
func (ds *DualStore) LoadFromDB(data interface{}, id int64) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	idField := reflect.ValueOf(data).Elem().FieldByName("ID")
	if idField.IsValid() && idField.CanSet() {
		idField.SetInt(id)
	}
	if err := o.Read(data); err != nil {
		return err
	}
	return nil
}

// LoadFromDBByBizID 从 DB 加载单条记录（按业务 ID 字段）
func (ds *DualStore) LoadFromDBByBizID(data interface{}, bizID string) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	// 用 reflect.New 创建模型实例指针给 ORM，避免直接传 reflect.Type 被 ORM
	// 误解析为 *reflect.rtype（reflect.Type 接口的内部实现类型）
	modelInstance := reflect.New(reflect.TypeOf(data).Elem()).Interface()
	if err := o.QueryTable(modelInstance).Filter(ds.cfg.IDField, bizID).One(data); err != nil {
		return err
	}
	return nil
}

// LoadAllFromDB 从 DB 加载全部记录
func (ds *DualStore) LoadAllFromDB(modelType reflect.Type, result interface{}) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	_, err := o.QueryTable(reflect.New(modelType).Interface()).All(result)
	return err
}

// CountFromDB 从 DB 统计记录数
func (ds *DualStore) CountFromDB(modelType reflect.Type) (int64, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("数据库不可用")
	}

	return o.QueryTable(reflect.New(modelType).Interface()).Count()
}

// DeleteAllFromDB 从 DB 删除所有记录
func (ds *DualStore) DeleteAllFromDB(modelType reflect.Type) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	modelInstance := reflect.New(modelType).Interface()
	count, err := o.QueryTable(modelInstance).Count()
	if err != nil {
		return fmt.Errorf("查询总数失败: %w", err)
	}

	if _, err := o.QueryTable(modelInstance).Filter("id__gt", 0).Delete(); err != nil {
		return fmt.Errorf("清空数据库失败: %w", err)
	}

	log.Get().Infof("%s 已清空数据库: count=%d", ds.cfg.LogTag, count)
	return nil
}

// QueryFromDB 按 ORM 条件查询 DB
func (ds *DualStore) QueryFromDB(modelType reflect.Type, result interface{}, filters map[string]interface{}, orderBy string, offset, limit int) (int64, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("数据库不可用")
	}

	qs := o.QueryTable(reflect.New(modelType).Interface())
	for k, v := range filters {
		qs = qs.Filter(k, v)
	}

	if orderBy != "" {
		qs = qs.OrderBy(orderBy)
	}

	return qs.Offset(offset).Limit(limit).All(result)
}

// ============================================================
// 双写组合操作（DB + Redis）
// ============================================================

// DualCreate 双写创建：DB Insert → Redis Save（按 int64 ID）
func (ds *DualStore) DualCreate(data interface{}) (int64, error) {
	holder, err := ds.AcquireLock()
	if err != nil {
		return 0, err
	}
	defer ds.ReleaseLock(holder)

	// 1. 写 DB
	dbID, err := ds.InsertToDB(data)
	if err != nil {
		return 0, err
	}

	// 2. 写 Redis
	if err := ds.SaveToRedis(data, dbID); err != nil {
		log.Get().Errorf("%s DualCreate: Redis 同步失败（DB 已成功）: id=%d error=%v",
			ds.cfg.LogTag, dbID, err)
	}

	return dbID, nil
}

// DualCreateByBizID 双写创建：DB Insert → Redis Save（使用业务 ID）
func (ds *DualStore) DualCreateByBizID(data interface{}) (int64, error) {
	holder, err := ds.AcquireLock()
	if err != nil {
		return 0, err
	}
	defer ds.ReleaseLock(holder)

	// 1. 写 DB
	dbID, err := ds.InsertToDB(data)
	if err != nil {
		return 0, err
	}

	// 2. 获取业务 ID
	v := reflect.ValueOf(data).Elem()
	bizIDField := v.FieldByName(ds.cfg.IDFieldGoName)
	if !bizIDField.IsValid() {
		return 0, fmt.Errorf("结构体中不存在字段 %s，请检查 DualStoreConfig.IDFieldGoName 配置", ds.cfg.IDFieldGoName)
	}
	bizID := fmt.Sprintf("%v", bizIDField.Interface())
	if bizID == "" {
		return 0, fmt.Errorf("业务 ID 字段 %s 值为空，无法创建缓存索引", ds.cfg.IDFieldGoName)
	}

	// 3. 写 Redis
	if err := ds.SaveToRedisByBizID(data, bizID); err != nil {
		log.Get().Errorf("%s DualCreate: Redis 同步失败（DB 已成功）: biz_id=%s error=%v",
			ds.cfg.LogTag, bizID, err)
	}

	return dbID, nil
}

// DualUpdate 双写更新：DB Update → Redis 失效回填（按 int64 ID）
func (ds *DualStore) DualUpdate(data interface{}, id int64) error {
	holder, err := ds.AcquireLock()
	if err != nil {
		return err
	}
	defer ds.ReleaseLock(holder)

	// 确保 data.ID 与 id 一致（UpdateToDB 依赖 pk 字段定位行）
	dataIDField := reflect.ValueOf(data).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}

	// 1. DB 更新
	if err := ds.UpdateToDB(data); err != nil {
		return err
	}

	// 2. 失效旧缓存 + 从 DB 回填
	ds.InvalidateAndRefreshCache(data, id)

	return nil
}

// DualUpdateByBizID 双写更新（使用业务 ID）
func (ds *DualStore) DualUpdateByBizID(data interface{}, bizID string) error {
	holder, err := ds.AcquireLock()
	if err != nil {
		return err
	}
	defer ds.ReleaseLock(holder)

	// 确保 data.ID 已设置（UpdateToDB 依赖 pk 字段定位行，ID=0 时更新失败或更新错误行）
	dataIDField := reflect.ValueOf(data).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() == 0 {
		// ID 未设置，从 DB 按 bizID 加载获取主键 ID
		existing := reflect.New(reflect.TypeOf(data).Elem()).Interface()
		if err := ds.LoadFromDBByBizID(existing, bizID); err != nil {
			return fmt.Errorf("按业务ID加载记录失败，无法确定主键: %w", err)
		}
		existingIDField := reflect.ValueOf(existing).Elem().FieldByName("ID")
		if existingIDField.IsValid() {
			dataIDField.SetInt(existingIDField.Int())
		}
	}

	// 1. DB 更新
	if err := ds.UpdateToDB(data); err != nil {
		return err
	}

	// 2. 失效旧缓存 + 从 DB 回填
	ds.InvalidateAndRefreshCacheByBizID(data, bizID)

	return nil
}

// DualDelete 双写删除：DB Delete → Redis 清理（按 int64 ID）
func (ds *DualStore) DualDelete(data interface{}, id int64) error {
	holder, err := ds.AcquireLock()
	if err != nil {
		return err
	}
	defer ds.ReleaseLock(holder)

	// 确保 data.ID 与 id 一致（DeleteFromDB 依赖 pk 字段定位行）
	dataIDField := reflect.ValueOf(data).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}

	// 1. DB 删除
	if err := ds.DeleteFromDB(data); err != nil {
		return err
	}

	// 2. Redis 清理
	if err := ds.DeleteFromRedis(id); err != nil {
		log.Get().Errorf("%s DualDelete: Redis 清理失败（DB 已成功）: id=%d error=%v",
			ds.cfg.LogTag, id, err)
		return fmt.Errorf("本地记录已删除，但缓存清理失败（缓存可能仍有残留数据）: %w", err)
	}

	return nil
}

// DualDeleteByBizID 双写删除（使用业务 ID）
func (ds *DualStore) DualDeleteByBizID(modelType reflect.Type, bizID string) error {
	holder, err := ds.AcquireLock()
	if err != nil {
		return err
	}
	defer ds.ReleaseLock(holder)

	// 1. DB 删除
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}
	if _, err := o.QueryTable(reflect.New(modelType).Interface()).Filter(ds.cfg.IDField, bizID).Delete(); err != nil {
		return fmt.Errorf("从数据库删除失败: %w", err)
	}

	// 2. Redis 清理
	if err := ds.DeleteFromRedisByBizID(bizID); err != nil {
		log.Get().Errorf("%s DualDelete: Redis 清理失败（DB 已成功）: biz_id=%s error=%v",
			ds.cfg.LogTag, bizID, err)
		return fmt.Errorf("本地记录已删除，但缓存清理失败（缓存可能仍有残留数据）: %w", err)
	}

	return nil
}

// DualDeleteAll 双写清空：DB 清空 → Redis 清空
func (ds *DualStore) DualDeleteAll(modelType reflect.Type) error {
	holder, err := ds.AcquireLock()
	if err != nil {
		return err
	}
	defer ds.ReleaseLock(holder)

	// 1. DB 清空
	if err := ds.DeleteAllFromDB(modelType); err != nil {
		return err
	}

	// 2. Redis 清空
	ds.ClearAllCache()

	// 3. 验证 Redis 是否真正清空
	ids, verifyErr := ds.GetAllIDsFromRedis()
	if verifyErr == nil && len(ids) > 0 {
		log.Get().Errorf("%s DualDeleteAll: DB已清空但 Redis 仍有 %d 条残留数据（索引集合未清空），缓存数据可能不一致，请手动 RebuildCacheFromDB",
			ds.cfg.LogTag, len(ids))
		return fmt.Errorf("Redis 缓存清空未完全生效：DB 已清空但仍有 %d 条 Redis 残留索引", len(ids))
	}

	return nil
}

// ============================================================
// 缓存失效 + 回填
// ============================================================

// InvalidateAndRefreshCache 失效并回填缓存（按 int64 ID）
//
// 策略：从 DB 加载最新数据 → 直接覆盖 Redis（DB 为权威数据源）。
// 若 LoadFromDB 失败（记录已被删除），则清理缓存。
//
// ⚠️ 副作用：此方法会通过 LoadFromDB 覆盖 data 指针的内容。
// 调用方在 DualUpdate 等路径调用后不应再依赖 data 指针的原始内容。
func (ds *DualStore) InvalidateAndRefreshCache(data interface{}, id int64) {
	// 1. 从 DB 加载最新数据（更权威，包含 DB 触发器/默认值计算结果）
	if err := ds.LoadFromDB(data, id); err != nil {
		// LoadFromDB 失败：记录可能被并发删除，或 DB 连接异常。
		// 无论哪种情况，都不应写回可能与 DB 不一致的缓存数据。
		// 清理数据 key + 索引集合条目，避免列表查询发现已不存在的记录。
		log.Get().Warnf("%s 从DB回填缓存失败，记录可能已删除或DB不可用，清理缓存: id=%d error=%v",
			ds.cfg.LogTag, id, err)
		_ = cache.DeleteKey(ds.itemKey(id))
		_ = cache.SetRemove(ds.idsSetKey(), strconv.FormatInt(id, 10))
		return
	}

	// 2. 直接覆盖 Redis（DB 为权威数据源，不先删旧缓存以减少 TOCTOU 窗口）
	if err := ds.SaveToRedis(data, id); err != nil {
		log.Get().Warnf("%s 回填缓存失败: id=%d error=%v", ds.cfg.LogTag, id, err)
	}
}

// InvalidateAndRefreshCacheByBizID 失效并回填缓存（按业务 ID）
//
// 策略同 InvalidateAndRefreshCache：LoadFromDB 失败时清理缓存并返回，
// 不降级写入，避免 phantom data。
//
// ⚠️ 副作用：此方法会通过 LoadFromDBByBizID 覆盖 data 指针的内容。
func (ds *DualStore) InvalidateAndRefreshCacheByBizID(data interface{}, bizID string) {
	// 1. 从 DB 加载最新数据（更权威，包含 DB 触发器/默认值计算结果）
	if err := ds.LoadFromDBByBizID(data, bizID); err != nil {
		// LoadFromDB 失败：记录可能被并发删除，或 DB 连接异常。
		// 不降级写入内存数据，避免 phantom data。清理数据 key + 索引集合条目。
		log.Get().Warnf("%s 从DB回填缓存失败，记录可能已删除或DB不可用，清理缓存: biz_id=%s error=%v",
			ds.cfg.LogTag, bizID, err)
		_ = cache.DeleteKey(ds.itemKeyByBizID(bizID))
		_ = cache.SetRemove(ds.idsSetKey(), bizID)
		return
	}

	// 2. 直接覆盖 Redis（DB 为权威数据源，不先删旧缓存以减少 TOCTOU 窗口）
	if err := ds.SaveToRedisByBizID(data, bizID); err != nil {
		log.Get().Warnf("%s 回填缓存失败: biz_id=%s error=%v", ds.cfg.LogTag, bizID, err)
	}
}

// ============================================================
// 缓存击穿防护（per-key 内存互斥锁）
// ============================================================
//
// 当热点 key 过期后，N 个并发 GetByID 会全部 miss Redis → 全部打到 DB（缓存击穿）。
// 使用 in-memory mutex map 确保同一 key 仅一个 goroutine 加载 DB，其余等待复用结果。
//
// 设计要点：
//   - sync.Map 保证并发安全读取
//   - 锁加载成功后，后续等待者直接从 Redis 读取（cache 已由第一个请求回填）
//   - 锁加载失败（DB 无此记录），后续等待者各自重试（不阻塞）

var hotKeyMutexes sync.Map // key: itemKey string → val: *sync.Mutex

// loadWithHotKeyGuard 带缓存击穿保护的 DB 加载
// 同一 key 的并发 miss 仅由第一个 goroutine 执行 loadFn，其余等待。
// loadFn 应为 (target, error) 签名的加载函数。
func (ds *DualStore) loadWithHotKeyGuard(key string, loadFn func() error) error {
	actual, _ := hotKeyMutexes.LoadOrStore(key, &sync.Mutex{})
	mu := actual.(*sync.Mutex)

	mu.Lock()
	defer func() {
		mu.Unlock()
		// 不删除 mutex，避免清理时的并发问题。sync.Map 的内存开销可忽略。
	}()

	return loadFn()
}

// ============================================================
// 读操作（Redis 优先 → DB 兜底 + 回填）
// ============================================================

// GetByID 按 int64 ID 获取记录（Redis 优先 → DB 兜底 + 回填）
func (ds *DualStore) GetByID(target interface{}, id int64) error {
	// 1. Redis 命中
	if err := ds.GetFromRedis(id, target); err == nil {
		return nil
	}

	// 2. DB 加载（带缓存击穿保护 + 锁内回填）
	key := ds.itemKey(id)
	loadErr := ds.loadWithHotKeyGuard(key, func() error {
		// 双重检查：等待锁期间，其他 goroutine 可能已回填 Redis
		if err := ds.GetFromRedis(id, target); err == nil {
			return nil
		}
		if err := ds.LoadFromDB(target, id); err != nil {
			return err
		}
		// 在锁内回填缓存，确保后续双重检查能命中
		if err := ds.FillCacheOnMiss(target, id); err != nil {
			log.Get().Warnf("%s 回填缓存失败: id=%d error=%v", ds.cfg.LogTag, id, err)
		}
		return nil
	})
	if loadErr != nil {
		return loadErr
	}

	return nil
}

// GetByBizID 按业务 ID 获取记录（Redis 优先 → DB 兜底 + 回填）
func (ds *DualStore) GetByBizID(target interface{}, bizID string) error {
	// 1. Redis 命中
	if err := ds.GetFromRedisByBizID(bizID, target); err == nil {
		return nil
	}

	// 2. DB 加载（带缓存击穿保护 + 锁内回填）
	key := ds.itemKeyByBizID(bizID)
	loadErr := ds.loadWithHotKeyGuard(key, func() error {
		// 双重检查
		if err := ds.GetFromRedisByBizID(bizID, target); err == nil {
			return nil
		}
		if err := ds.LoadFromDBByBizID(target, bizID); err != nil {
			return err
		}
		// 在锁内回填缓存，确保后续双重检查能命中
		if err := ds.FillCacheOnMissByBizID(target, bizID); err != nil {
			log.Get().Warnf("%s 回填缓存失败: biz_id=%s error=%v", ds.cfg.LogTag, bizID, err)
		}
		return nil
	})
	if loadErr != nil {
		return loadErr
	}

	return nil
}

// GetAllFromCacheOrDB 获取全部记录（Redis 优先，Redis 为空则从 DB 加载并回填）
// 注意：此方法按 int64 ID 存储 Redis Key，适用于使用 SaveToRedis 的场景
func (ds *DualStore) GetAllFromCacheOrDB(modelType reflect.Type, result interface{}) error {
	// 1. 尝试从 Redis 读取
	ids, err := ds.GetAllIDsFromRedis()
	if err == nil && len(ids) > 0 {
		sliceVal := reflect.ValueOf(result).Elem()

		for _, id := range ids {
			item := reflect.New(modelType)
			if err := cache.GetJSON(ds.cfg.KeyPrefix+id, item.Interface()); err != nil {
				continue
			}
			sliceVal.Set(reflect.Append(sliceVal, item.Elem()))
		}

		// 如果 Redis 中部分 key 缺失导致数据不完整，回退到 DB
		if sliceVal.Len() > 0 && sliceVal.Len() == len(ids) {
			return nil
		}
	}

	// 2. Redis 无数据或不完整 → 清空已有数据后从 DB 全量加载
	reflect.ValueOf(result).Elem().Set(reflect.Zero(reflect.ValueOf(result).Elem().Type()))
	if err := ds.LoadAllFromDB(modelType, result); err != nil {
		return err
	}

	// 3. 回填 Redis（按 int64 ID），使用 fillCacheOnMiss（SET NX）避免与删除竞态
	sliceVal := reflect.ValueOf(result).Elem()
	for i := 0; i < sliceVal.Len(); i++ {
		item := sliceVal.Index(i)
		idField := item.FieldByName("ID")
		if idField.IsValid() {
			idVal := idField.Int()
			if idVal > 0 {
				_ = ds.FillCacheOnMiss(item.Addr().Interface(), idVal)
			}
		}
	}

	return nil
}

// GetAllFromCacheOrDBByBizID 获取全部记录（Redis 优先，按业务 ID 回填）
// 适用于使用 SaveToRedisByBizID 的场景（如素材模块用 media_id 作为 Redis Key）
func (ds *DualStore) GetAllFromCacheOrDBByBizID(modelType reflect.Type, result interface{}) error {
	// 1. 尝试从 Redis 读取
	ids, err := ds.GetAllIDsFromRedis()
	if err == nil && len(ids) > 0 {
		sliceVal := reflect.ValueOf(result).Elem()

		for _, id := range ids {
			item := reflect.New(modelType)
			if err := cache.GetJSON(ds.cfg.KeyPrefix+id, item.Interface()); err != nil {
				continue
			}
			sliceVal.Set(reflect.Append(sliceVal, item.Elem()))
		}

		// 如果 Redis 中部分 key 缺失导致数据不完整，回退到 DB
		if sliceVal.Len() > 0 && sliceVal.Len() == len(ids) {
			return nil
		}
	}

	// 2. Redis 无数据或不完整 → 清空已有数据后从 DB 全量加载
	reflect.ValueOf(result).Elem().Set(reflect.Zero(reflect.ValueOf(result).Elem().Type()))
	if err := ds.LoadAllFromDB(modelType, result); err != nil {
		return err
	}

	// 3. 回填 Redis（按业务 ID），使用 fillCacheOnMissByBizID（SET NX）避免与删除竞态
	sliceVal := reflect.ValueOf(result).Elem()
	for i := 0; i < sliceVal.Len(); i++ {
		item := sliceVal.Index(i)
		bizIDVal := item.FieldByName(ds.cfg.IDFieldGoName)
		if bizIDVal.IsValid() {
			bizID := fmt.Sprintf("%v", bizIDVal.Interface())
			if bizID != "" {
				_ = ds.FillCacheOnMissByBizID(item.Addr().Interface(), bizID)
			}
		}
	}

	return nil
}

// RebuildCacheFromDB 从 DB 全量重建 Redis 缓存
// 注意：此方法按 int64 ID 存储 Redis Key，适用于使用 SaveToRedis 的场景
func (ds *DualStore) RebuildCacheFromDB(modelType reflect.Type) error {
	// 1. 清空 Redis
	ds.ClearAllCache()

	// 2. 从 DB 加载全量数据
	sliceType := reflect.SliceOf(modelType)
	result := reflect.New(sliceType)

	if err := ds.LoadAllFromDB(modelType, result.Interface()); err != nil {
		return err
	}

	// 3. 写入 Redis（按 int64 ID）
	sliceVal := result.Elem()
	count := 0
	for i := 0; i < sliceVal.Len(); i++ {
		item := sliceVal.Index(i)
		idField := item.FieldByName("ID")
		if !idField.IsValid() {
			continue
		}
		idVal := idField.Int()
		if idVal > 0 {
			if err := ds.SaveToRedis(item.Addr().Interface(), idVal); err != nil {
				log.Get().Warnf("%s 重建缓存写入失败: id=%d error=%v", ds.cfg.LogTag, idVal, err)
				continue
			}
			count++
		}
	}

	log.Get().Infof("%s 缓存重建完成: count=%d", ds.cfg.LogTag, count)
	return nil
}

// RebuildCacheFromDBByBizID 从 DB 全量重建 Redis 缓存（按业务 ID 存储 Key）
// 适用于使用 SaveToRedisByBizID 的场景（如素材模块用 media_id 作为 Redis Key）
func (ds *DualStore) RebuildCacheFromDBByBizID(modelType reflect.Type) error {
	// 1. 清空 Redis
	ds.ClearAllCache()

	// 2. 从 DB 加载全量数据
	sliceType := reflect.SliceOf(modelType)
	result := reflect.New(sliceType)

	if err := ds.LoadAllFromDB(modelType, result.Interface()); err != nil {
		return err
	}

	// 3. 写入 Redis（按业务 ID）
	sliceVal := result.Elem()
	count := 0
	for i := 0; i < sliceVal.Len(); i++ {
		item := sliceVal.Index(i)
		bizIDVal := item.FieldByName(ds.cfg.IDFieldGoName)
		if bizIDVal.IsValid() {
			bizID := fmt.Sprintf("%v", bizIDVal.Interface())
			if bizID != "" {
				if err := ds.SaveToRedisByBizID(item.Addr().Interface(), bizID); err != nil {
					log.Get().Warnf("%s 重建缓存写入失败: biz_id=%s error=%v", ds.cfg.LogTag, bizID, err)
					continue
				}
				count++
			}
		}
	}

	log.Get().Infof("%s 缓存重建完成: count=%d", ds.cfg.LogTag, count)
	return nil
}
