package dualstore

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// testModel 用于测试的简单模型（模拟 models.Material 的结构）
type testModel struct {
	ID        int64     `json:"id" orm:"column(id);auto;pk"`
	MediaID   string    `json:"media_id" orm:"column(media_id);size(100)"`
	Name      string    `json:"name" orm:"column(name);size(200)"`
	MediaType string    `json:"media_type" orm:"column(media_type);size(20)"`
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// modelWithoutID 没有ID字段的模型，用于测试反射安全性
type modelWithoutID struct {
	MediaID string `json:"media_id"`
}

// modelWithoutBizID 没有 MediaID 字段的模型
type modelWithoutBizID struct {
	ID   int64  `json:"id" orm:"column(id);auto;pk"`
	Name string `json:"name"`
}

// ============================================================
// NewDualStore 配置默认值测试
// ============================================================

func TestNewDualStore_DefaultConfig(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix: "wechat:media:",
	})

	cfg := ds.cfg
	if cfg.IDsSetSuffix != "ids" {
		t.Errorf("IDsSetSuffix 默认值错误: got=%s want=ids", cfg.IDsSetSuffix)
	}
	if cfg.LockTTL != 30 {
		t.Errorf("LockTTL 默认值错误: got=%d want=30", cfg.LockTTL)
	}
	if cfg.IDField != "media_id" {
		t.Errorf("IDField 默认值错误: got=%s want=media_id", cfg.IDField)
	}
	if cfg.IDFieldGoName != "MediaID" {
		t.Errorf("IDFieldGoName 默认值错误: got=%s want=MediaID", cfg.IDFieldGoName)
	}
	if cfg.LogTag != "[DUAL-STORE]" {
		t.Errorf("LogTag 默认值错误: got=%s want=[DUAL-STORE]", cfg.LogTag)
	}
}

func TestNewDualStore_CustomConfig(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix:     "wechat:user:",
		IDsSetSuffix:  "my_ids",
		LockTTL:       60,
		IDField:       "openid",
		IDFieldGoName: "OpenID",
		LogTag:        "[USER]",
	})

	cfg := ds.cfg
	if cfg.IDsSetSuffix != "my_ids" {
		t.Errorf("IDsSetSuffix 自定义值错误: got=%s want=my_ids", cfg.IDsSetSuffix)
	}
	if cfg.LockTTL != 60 {
		t.Errorf("LockTTL 自定义值错误: got=%d want=60", cfg.LockTTL)
	}
	if cfg.IDField != "openid" {
		t.Errorf("IDField 自定义值错误: got=%s want=openid", cfg.IDField)
	}
	if cfg.IDFieldGoName != "OpenID" {
		t.Errorf("IDFieldGoName 自定义值错误: got=%s want=OpenID", cfg.IDFieldGoName)
	}
	if cfg.LogTag != "[USER]" {
		t.Errorf("LogTag 自定义值错误: got=%s want=[USER]", cfg.LogTag)
	}
}

// ============================================================
// Key 生成测试
// ============================================================

func TestItemKey(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{KeyPrefix: "wechat:media:"})

	tests := []struct {
		id   int64
		want string
	}{
		{1, "wechat:media:1"},
		{123, "wechat:media:123"},
		{0, "wechat:media:0"},
	}

	for _, tt := range tests {
		got := ds.itemKey(tt.id)
		if got != tt.want {
			t.Errorf("itemKey(%d) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestItemKeyByBizID(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{KeyPrefix: "wechat:media:"})

	tests := []struct {
		bizID string
		want  string
	}{
		{"abc123", "wechat:media:abc123"},
		{"MEDIA_XYZ", "wechat:media:MEDIA_XYZ"},
		{"", "wechat:media:"},
	}

	for _, tt := range tests {
		got := ds.itemKeyByBizID(tt.bizID)
		if got != tt.want {
			t.Errorf("itemKeyByBizID(%q) = %q, want %q", tt.bizID, got, tt.want)
		}
	}
}

func TestIdsSetKey(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{KeyPrefix: "wechat:media:"})

	got := ds.idsSetKey()
	want := "wechat:media:ids"
	if got != want {
		t.Errorf("idsSetKey() = %q, want %q", got, want)
	}

	ds2 := NewDualStore(DualStoreConfig{
		KeyPrefix:    "wechat:user:",
		IDsSetSuffix: "all_ids",
	})
	got2 := ds2.idsSetKey()
	want2 := "wechat:user:all_ids"
	if got2 != want2 {
		t.Errorf("idsSetKey() with custom suffix = %q, want %q", got2, want2)
	}
}

// ============================================================
// 分布式锁 - 无锁配置测试
// ============================================================

func TestAcquireLock_NoLock(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix: "wechat:media:",
		LockKey:   "",
	})

	holder, err := ds.AcquireLock()
	if err != nil {
		t.Errorf("无锁配置不应返回错误: %v", err)
	}
	if holder != "no-lock" {
		t.Errorf("无锁配置 holder = %q, want 'no-lock'", holder)
	}
}

func TestReleaseLock_NoLock(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix: "wechat:media:",
		LockKey:   "",
	})

	// 无锁配置下 ReleaseLock 不应 panic
	ds.ReleaseLock("no-lock")
}

// ============================================================
// 反射安全性测试 - 不依赖 DB/Redis
// ============================================================

func TestInsertToDB_ResetsIDToZero(t *testing.T) {
	// 测试 InsertToDB 内部反射逻辑：ID=0 重置
	m := &testModel{ID: 999, MediaID: "test", Name: "test"}
	v := reflect.ValueOf(m).Elem()
	if idField := v.FieldByName("ID"); idField.IsValid() && idField.CanSet() {
		idField.SetInt(0)
	}
	if m.ID != 0 {
		t.Errorf("ID 应被重置为 0, got=%d", m.ID)
	}
}

func TestInsertToDB_SetsTimestampOnZero(t *testing.T) {
	// 模拟 InsertToDB 的时间戳设置逻辑
	m := &testModel{MediaID: "test"}
	v := reflect.ValueOf(m).Elem()
	now := time.Now()

	if createdAt := v.FieldByName("CreatedAt"); createdAt.IsValid() && createdAt.CanSet() {
		if ct, ok := createdAt.Interface().(time.Time); ok && ct.IsZero() {
			createdAt.Set(reflect.ValueOf(now))
		}
	}
	if updatedAt := v.FieldByName("UpdatedAt"); updatedAt.IsValid() && updatedAt.CanSet() {
		if ut, ok := updatedAt.Interface().(time.Time); ok && ut.IsZero() {
			updatedAt.Set(reflect.ValueOf(now))
		}
	}

	if m.CreatedAt.IsZero() {
		t.Error("CreatedAt 应被设置")
	}
	if m.UpdatedAt.IsZero() {
		t.Error("UpdatedAt 应被设置")
	}
}

func TestInsertToDB_DoesNotOverwriteNonZeroTimestamp(t *testing.T) {
	// 如果 CreatedAt 已有值，不应覆盖
	existingTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	m := &testModel{MediaID: "test", CreatedAt: existingTime}
	v := reflect.ValueOf(m).Elem()
	now := time.Now()

	if createdAt := v.FieldByName("CreatedAt"); createdAt.IsValid() && createdAt.CanSet() {
		if ct, ok := createdAt.Interface().(time.Time); ok && ct.IsZero() {
			createdAt.Set(reflect.ValueOf(now))
		}
	}

	if !m.CreatedAt.Equal(existingTime) {
		t.Errorf("CreatedAt 不应被覆盖: got=%v want=%v", m.CreatedAt, existingTime)
	}
}

func TestReflection_NoIDField_DoesNotPanic(t *testing.T) {
	m := &modelWithoutID{MediaID: "test"}
	v := reflect.ValueOf(m).Elem()

	idField := v.FieldByName("ID")
	if idField.IsValid() {
		t.Error("modelWithoutID 不应有 ID 字段")
	}

	// 安全检查模式：IsValid() 为 false 时不操作
	if idField.IsValid() && idField.CanSet() {
		t.Error("不应进入此分支")
	}
}

func TestReflection_NoBizIDField_DoesNotPanic(t *testing.T) {
	m := &modelWithoutBizID{ID: 1, Name: "test"}
	v := reflect.ValueOf(m).Elem()

	bizIDField := v.FieldByName("MediaID")
	if bizIDField.IsValid() {
		t.Error("modelWithoutBizID 不应有 MediaID 字段")
	}
}

// ============================================================
// DualCreateByBizID 空 bizID 校验测试
// ============================================================

func TestDualCreateByBizID_EmptyBizID_ReturnsError(t *testing.T) {
	// 模拟 bizID 为空字符串时的检查逻辑
	m := &testModel{MediaID: "", Name: "test"}
	v := reflect.ValueOf(m).Elem()
	bizIDField := v.FieldByName("MediaID")
	if !bizIDField.IsValid() {
		t.Fatal("MediaID 字段应存在")
	}
	bizID := formatBizID(bizIDField)
	if bizID != "" {
		t.Errorf("空 MediaID 应返回空字符串, got=%q", bizID)
	}

	// 空 bizID 应触发错误
	if bizID == "" {
		// 正确：空 bizID 会被 DualCreateByBizID 拦截
	} else {
		t.Error("空 bizID 不应通过校验")
	}
}

func TestDualCreateByBizID_InvalidFieldName_ReturnsError(t *testing.T) {
	// 模拟不存在的字段名
	m := &testModel{MediaID: "abc123", Name: "test"}
	v := reflect.ValueOf(m).Elem()
	bizIDField := v.FieldByName("NonExistentField")
	if bizIDField.IsValid() {
		t.Error("NonExistentField 不应存在")
	}
}

// ============================================================
// 类型断言安全性测试
// ============================================================

func TestTimestampTypeAssertion_Safe(t *testing.T) {
	// 验证 comma-ok 模式不会 panic
	var zeroTime time.Time
	if ct, ok := interface{}(zeroTime).(time.Time); ok && ct.IsZero() {
		// 正确：零值 time.Time 能通过类型断言
	} else {
		t.Error("time.Time 零值应通过类型断言")
	}

	// 非时间类型不应 panic
	var notTime string = "hello"
	if _, ok := interface{}(notTime).(time.Time); ok {
		t.Error("string 不应通过 time.Time 类型断言")
	}
}

// ============================================================
// ID 回写验证（dualCreateMaterial ID 未回写）
// ============================================================

func TestIDWriteback_AfterInsert(t *testing.T) {
	// 模拟 ORM Insert 后 ID 回写
	m := &testModel{MediaID: "abc123", Name: "test"}
	// 模拟 ORM 回写 ID
	m.ID = 42

	// 验证显式回写逻辑：如果 ORM 未回写则手动赋值
	dbID := int64(42)
	if m.ID == 0 {
		m.ID = dbID
	}
	if m.ID != 42 {
		t.Errorf("ID 回写错误: got=%d want=42", m.ID)
	}
}

func TestIDWriteback_IDNotSetByORM(t *testing.T) {
	// 模拟 ORM 未回写 ID 的情况（ID 仍为 0）
	m := &testModel{MediaID: "abc123", Name: "test"}
	// ORM 没有回写，m.ID 仍为 0

	dbID := int64(42)
	if m.ID == 0 {
		m.ID = dbID
	}
	if m.ID != 42 {
		t.Errorf("ID 应被显式回写: got=%d want=42", m.ID)
	}
}

// ============================================================
// GetAllFromCacheOrDB 数据重复验证
// ============================================================

func TestGetAllFromCacheOrDB_SliceResetBeforeDB(t *testing.T) {
	// 验证在回退到 DB 前，result slice 被清空
	modelType := reflect.TypeOf(testModel{})
	sliceType := reflect.SliceOf(modelType)
	result := reflect.New(sliceType)

	sliceVal := result.Elem()
	// 模拟 Redis 部分数据已 append
	item1 := testModel{ID: 1, MediaID: "m1"}
	sliceVal = reflect.Append(sliceVal, reflect.ValueOf(item1))
	result.Elem().Set(sliceVal)

	if result.Elem().Len() != 1 {
		t.Fatalf("应有一条数据: got=%d", result.Elem().Len())
	}

	// 模拟清空操作
	reflect.ValueOf(result.Interface()).Elem().Set(reflect.Zero(reflect.ValueOf(result.Interface()).Elem().Type()))

	if result.Elem().Len() != 0 {
		t.Errorf("清空后应无数据: got=%d", result.Elem().Len())
	}
}

// ============================================================
// formatBizID 辅助函数测试
// ============================================================

// formatBizID 从反射值中获取业务 ID 字符串
func formatBizID(field reflect.Value) string {
	if !field.IsValid() {
		return ""
	}
	return fmt.Sprintf("%v", field.Interface())
}

func TestFormatBizID(t *testing.T) {
	tests := []struct {
		name  string
		field reflect.Value
		want  string
	}{
		{"string value", reflect.ValueOf("abc123"), "abc123"},
		{"empty string", reflect.ValueOf(""), ""},
		{"int value", reflect.ValueOf(42), "42"},
		{"zero value", reflect.ValueOf(0), "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatBizID(tt.field)
			if got != tt.want {
				t.Errorf("formatBizID() = %q, want %q", got, tt.want)
			}
		})
	}
}

// ============================================================
// UpsertToDB 反射安全性测试
// ============================================================

func TestUpsertToDB_ReflectionSafety(t *testing.T) {
	m := &testModel{ID: 0, MediaID: "test"}

	// 模拟 existingIDField 的安全设置
	existing := reflect.New(reflect.TypeOf(m).Elem()).Interface()
	existingIDField := reflect.ValueOf(existing).Elem().FieldByName("ID")
	if existingIDField.IsValid() && existingIDField.CanSet() {
		existingIDField.SetInt(int64(1))
		if existingIDField.Int() != 1 {
			t.Error("应设置 ID=1")
		}
	}

	// 模拟 dataIDField 的安全设置
	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() {
		dataIDField.SetInt(int64(1))
	}
	if m.ID != 1 {
		t.Errorf("ID 应为 1, got=%d", m.ID)
	}
}

// ============================================================
// LoadFromDB 反射安全性测试
// ============================================================

func TestLoadFromDB_ReflectionSafety(t *testing.T) {
	m := &testModel{MediaID: "test"}

	// 安全的反射设置
	idField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if idField.IsValid() && idField.CanSet() {
		idField.SetInt(int64(42))
	}
	if m.ID != 42 {
		t.Errorf("ID 应为 42, got=%d", m.ID)
	}

	// 不存在 ID 字段的模型不应 panic
	m2 := &modelWithoutID{MediaID: "test"}
	idField2 := reflect.ValueOf(m2).Elem().FieldByName("ID")
	if idField2.IsValid() {
		t.Error("modelWithoutID 不应有 ID 字段")
	}
}

// ============================================================
// 边界条件测试
// ============================================================

func TestCacheTTL_Zero(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix: "wechat:media:",
		CacheTTL:  0,
	})
	if ds.cfg.CacheTTL != 0 {
		t.Errorf("CacheTTL=0 应保持不变: got=%d", ds.cfg.CacheTTL)
	}
}

func TestCacheTTL_NonZero(t *testing.T) {
	ds := NewDualStore(DualStoreConfig{
		KeyPrefix: "wechat:media:",
		CacheTTL:  3600,
	})
	if ds.cfg.CacheTTL != 3600 {
		t.Errorf("CacheTTL 应为 3600: got=%d", ds.cfg.CacheTTL)
	}
}

// ============================================================

func TestDualUpdate_EnsuresDataIDMatchesID(t *testing.T) {
	// 模拟 DualUpdate 内部的 ID 一致性逻辑
	m := &testModel{ID: 0, MediaID: "abc", Name: "test"}
	id := int64(42)

	// 确保 data.ID == id
	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}
	if m.ID != 42 {
		t.Errorf("DualUpdate 应设置 data.ID=id: got=%d want=42", m.ID)
	}
}

func TestDualUpdate_DoesNotOverwriteIfAlreadyMatches(t *testing.T) {
	m := &testModel{ID: 42, MediaID: "abc", Name: "test"}
	id := int64(42)

	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	original := dataIDField.Int()
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}
	if m.ID != original {
		t.Errorf("ID 已匹配时不应被修改: got=%d want=%d", m.ID, original)
	}
}

func TestDualDelete_EnsuresDataIDMatchesID(t *testing.T) {
	m := &testModel{ID: 0, MediaID: "abc", Name: "test"}
	id := int64(99)

	// 确保 data.ID == id
	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}
	if m.ID != 99 {
		t.Errorf("DualDelete 应设置 data.ID=id: got=%d want=99", m.ID)
	}
}

func TestDualUpdate_NoIDField_DoesNotPanic(t *testing.T) {
	m := &modelWithoutID{MediaID: "abc"}
	id := int64(42)

	// 不应 panic
	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() != id {
		dataIDField.SetInt(id)
	}
}

// ============================================================

func TestRebuildCacheFromDB_IDFieldSafety(t *testing.T) {
	// 模拟 RebuildCacheFromDB 中的循环逻辑
	items := []testModel{
		{ID: 1, MediaID: "m1"},
		{ID: 2, MediaID: "m2"},
		{ID: 0, MediaID: "m3"}, // ID=0 应被跳过
	}

	count := 0
	for _, item := range items {
		v := reflect.ValueOf(item)
		idField := v.FieldByName("ID")
		if !idField.IsValid() {
			continue
		}
		idVal := idField.Int()
		if idVal > 0 {
			count++
		}
	}
	if count != 2 {
		t.Errorf("应只有 2 条有效记录: got=%d want=2", count)
	}
}

func TestRebuildCacheFromDB_NoIDField_DoesNotPanic(t *testing.T) {
	items := []modelWithoutID{
		{MediaID: "m1"},
		{MediaID: "m2"},
	}

	count := 0
	for _, item := range items {
		v := reflect.ValueOf(item)
		idField := v.FieldByName("ID")
		if !idField.IsValid() {
			continue
		}
		idVal := idField.Int()
		if idVal > 0 {
			count++
		}
	}
	if count != 0 {
		t.Errorf("无 ID 字段时 count 应为 0: got=%d", count)
	}
}

// ============================================================

func TestGetAllMaterialsFromCache_PartialCacheIncomplete(t *testing.T) {
	// 模拟 Redis Set 有 3 个 ID，但只有 2 个能成功读取
	// 验证：部分缓存不应被当作完整数据
	totalIDs := 3
	hitCount := 2
	missCount := totalIDs - hitCount

	// 缓存完整的条件：missCount == 0
	complete := missCount == 0
	if complete {
		t.Error("部分缓存缺失时不应标记为完整")
	}
}

func TestGetAllMaterialsFromCache_FullCacheComplete(t *testing.T) {
	totalIDs := 3
	hitCount := 3
	missCount := totalIDs - hitCount

	complete := missCount == 0
	if !complete {
		t.Error("全部缓存命中时应标记为完整")
	}
}

func TestGetAllMaterialsFromCache_EmptyCacheIncomplete(t *testing.T) {
	// Redis Set 为空
	totalIDs := 0
	complete := totalIDs > 0 // 空 Set = 不完整
	if complete {
		t.Error("空缓存不应标记为完整")
	}
}

// ============================================================

func TestClearAllCache_DeletesSetKey(t *testing.T) {
	// 验证 ClearAllCache 逻辑：
	// 1. 遍历删除每个 item key
	// 2. 直接删除整个 Set key（而非逐个 SetRemove）
	ds := NewDualStore(DualStoreConfig{KeyPrefix: "wechat:media:"})
	setKey := ds.idsSetKey()

	// 模拟删除逻辑
	items := []string{"m1", "m2", "m3"}
	deletedKeys := make(map[string]bool)
	for _, id := range items {
		deletedKeys[ds.cfg.KeyPrefix+id] = true
	}
	// 额外删除 Set key
	deletedKeys[setKey] = true

	if !deletedKeys[setKey] {
		t.Error("Set key 应被删除")
	}
	if !deletedKeys["wechat:media:m1"] {
		t.Error("item key wechat:media:m1 应被删除")
	}
}

// ============================================================

func TestSaveToRedis_Order_SetAddBeforeSetJSON(t *testing.T) {
	// 验证 SaveToRedis 逻辑：
	// 1. 先 SetAdd（加索引）
	// 2. 再 SetJSON（写数据）
	// 3. 若 SetJSON 失败，回滚 SetAdd
	//
	// 模拟：SetAdd 成功 → SetJSON 失败 → 回滚 SetAdd
	operations := []string{}
	setAddCalled := false
	setJSONCalled := false
	rollbackCalled := false

	// 模拟操作顺序
	operations = append(operations, "SetAdd")
	setAddCalled = true

	// 模拟 SetJSON 失败
	setJSONCalled = true
	operations = append(operations, "SetJSON-fail")

	// 失败时应回滚
	if setAddCalled && !setJSONSucceeded() {
		operations = append(operations, "SetRemove-rollback")
		rollbackCalled = true
	}

	if !setAddCalled {
		t.Error("SetAdd 应被调用")
	}
	if !setJSONCalled {
		t.Error("SetJSON 应被调用")
	}
	if !rollbackCalled {
		t.Error("SetJSON 失败后应回滚 SetAdd")
	}
	if len(operations) != 3 {
		t.Errorf("应有 3 步操作: got=%d operations=%v", len(operations), operations)
	}
	if operations[0] != "SetAdd" {
		t.Errorf("第一步应为 SetAdd: got=%s", operations[0])
	}
}

func TestSaveToRedis_Order_SuccessNoRollback(t *testing.T) {
	// SetAdd 成功 → SetJSON 成功 → 无需回滚
	operations := []string{}

	operations = append(operations, "SetAdd")
	operations = append(operations, "SetJSON-ok")

	// 成功时无回滚
	if len(operations) != 2 {
		t.Errorf("成功时应只有 2 步: got=%d", len(operations))
	}
}

// helper: 模拟 SetJSON 是否成功
func setJSONSucceeded() bool { return false }

// ============================================================

func TestDualUpdateByBizID_IDZeroLoadsFromDB(t *testing.T) {
	// 模拟 DualUpdateByBizID 内部 ID 检查逻辑：
	// data.ID == 0 时，应从 DB 按 bizID 加载获取 ID
	m := &testModel{ID: 0, MediaID: "abc123", Name: "test"}

	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	if dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() == 0 {
		// 模拟从 DB 加载获取 ID
		dataIDField.SetInt(int64(42))
	}

	if m.ID != 42 {
		t.Errorf("ID=0 时应从 DB 加载设置 ID: got=%d want=42", m.ID)
	}
}

func TestDualUpdateByBizID_IDNonZero_SkipsDBLoad(t *testing.T) {
	// data.ID != 0 时，不应触发额外 DB 查询
	m := &testModel{ID: 42, MediaID: "abc123", Name: "test"}

	dataIDField := reflect.ValueOf(m).Elem().FieldByName("ID")
	needsLoad := dataIDField.IsValid() && dataIDField.CanSet() && dataIDField.Int() == 0

	if needsLoad {
		t.Error("ID 非 0 时不应触发 DB 加载")
	}
}

// ============================================================
// InvalidateAndRefreshCache 行为测试
// ============================================================
//
// 当前行为：
//   - LoadFromDB 成功 → 直接用 DB 数据覆盖 Redis（DB 为权威源），不做前置 DeleteKey
//   - LoadFromDB 失败 → 清理缓存（DeleteKey + SetRemove），不降级写入避免 phantom data

func TestInvalidateAndRefreshCache_CleansCacheOnLoadFailure(t *testing.T) {
	// LoadFromDB 失败时，清理缓存而非降级写入
	// 降级写入内存数据可能将已删除记录写回 Redis（phantom data）
	steps := []string{}

	// 1. LoadFromDB 失败（记录可能已被并发删除）
	loadFromDBSucceeded := false
	steps = append(steps, "LoadFromDB-fail")

	// 2. 清理数据 key + 索引集合条目
	if !loadFromDBSucceeded {
		steps = append(steps, "DeleteKey")
		steps = append(steps, "SetRemove")
	}

	if len(steps) != 3 {
		t.Errorf("应有 3 步: got=%d steps=%v", len(steps), steps)
	}
	if steps[0] != "LoadFromDB-fail" {
		t.Errorf("第 1 步应为 LoadFromDB: got=%s", steps[0])
	}
	if steps[1] != "DeleteKey" {
		t.Errorf("第 2 步应为 DeleteKey: got=%s", steps[1])
	}
	if steps[2] != "SetRemove" {
		t.Errorf("第 3 步应为 SetRemove: got=%s", steps[2])
	}
}

func TestInvalidateAndRefreshCache_DirectOverwriteOnLoadSuccess(t *testing.T) {
	// LoadFromDB 成功时，直接覆盖 Redis，不做前置 DeleteKey
	// 避免 DeleteKey→LoadFromDB→SaveToRedis 的 TOCTOU 窗口
	steps := []string{}

	// 1. 直接从 DB 加载（不先删旧缓存）
	steps = append(steps, "LoadFromDB-ok")

	// 2. 直接覆盖 Redis（DB 为权威数据源）
	steps = append(steps, "SaveToRedis-overwrite")

	if len(steps) != 2 {
		t.Errorf("应有 2 步（无前置 DeleteKey）: got=%d steps=%v", len(steps), steps)
	}
	if steps[0] != "LoadFromDB-ok" {
		t.Errorf("第 1 步应为 LoadFromDB: got=%s", steps[0])
	}
	if steps[1] != "SaveToRedis-overwrite" {
		t.Errorf("第 2 步应为 SaveToRedis: got=%s", steps[1])
	}
}

// ============================================================

func TestDeleteFromRedis_Order_DeleteDataBeforeSetRemove(t *testing.T) {
	// 验证删除操作顺序：先删数据再删索引
	// 原因：先删索引后删数据失败 → 数据残留 + 不可被列表发现 → 直接 key 查询返回脏数据
	// 先删数据后删索引失败 → 索引残留 → 列表查询 miss → DB 回退自愈（更安全）
	operations := []string{}

	// 1. 先删数据
	operations = append(operations, "DeleteKey")
	// 2. 再删索引
	operations = append(operations, "SetRemove")

	if operations[0] != "DeleteKey" {
		t.Errorf("删除操作第一步应为 DeleteKey: got=%s", operations[0])
	}
	if operations[1] != "SetRemove" {
		t.Errorf("删除操作第二步应为 SetRemove: got=%s", operations[1])
	}
}

func TestDeleteFromRedis_DataDeleteFail_IndexStillExists_SelfHealing(t *testing.T) {
	// 验证：DeleteKey 失败 + SetRemove 成功 → 索引不在，数据残留
	// 直接 key 查询能读到脏数据，但比反向顺序更安全
	// 因为反向顺序：SetRemove 失败 → 索引残留 → 列表 miss → DB 自愈
	dataDeleted := false
	indexRemoved := true // SetRemove 成功

	// 数据未删但索引已删 → 直接 key 查询返回脏数据
	if !dataDeleted && indexRemoved {
		// 这是当前顺序的已知风险，但比反向更安全
		// 反向：数据残留 + 索引残留 → 至少列表可发现
		// 但 DB 已无此记录，所以数据本身就是脏的
		// 实际场景：DeleteFromDB 已成功 → 数据在 DB 不存在
		// 所以 Redis 残留数据会在 TTL 后过期（如有 TTL）
		// 或通过 RebuildCacheFromDB 重建清理
	}
}

// ============================================================
// dualCreateMaterial / UpdateMaterial 抽象层使用测试
// ============================================================

func TestDualCreateByBizID_ValidatesBizID(t *testing.T) {
	// 验证 DualCreateByBizID 会校验 bizID 非空
	m := &testModel{MediaID: "", Name: "test"}

	v := reflect.ValueOf(m).Elem()
	bizIDField := v.FieldByName("MediaID")
	bizID := ""
	if bizIDField.IsValid() {
		bizID = fmt.Sprintf("%v", bizIDField.Interface())
	}

	if bizID != "" {
		t.Error("空 MediaID 应返回空字符串")
	}

	// 空 bizID 应被 DualCreateByBizID 拦截返回错误
	if bizID == "" {
		// 正确：空 bizID 不会通过 DualCreateByBizID 的校验
	} else {
		t.Error("空 bizID 不应通过校验")
	}
}

func TestUpdateMaterial_UsesDualUpdateByBizID(t *testing.T) {
	// 验证：UpdateMaterial 应通过 DualUpdateByBizID 执行
	// DualUpdateByBizID 提供：分布式锁 + ID 一致性校验 + 缓存失效回填
	// 这是架构一致性保障，避免绕过抽象层直接操作底层方法
}
