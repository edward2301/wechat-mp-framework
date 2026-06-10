// Package menu 微信自定义菜单管理服务
//
// 缓存与数据库双写一致性保证策略：
//
// 1. 分布式锁：所有写操作（Create/Update/Delete/Publish/Fetch）通过 Redis 分布式锁串行化
// 2. DB 优先写入：所有变更先写 PostgreSQL（Source of Truth），成功后同步 Redis
// 3. 缓存失效模式：写 DB 后先 DELETE 旧缓存 key，再从 DB 回填（消除并发写窗口）
// 4. PublishMenu 原子性：锁定期间完成 WeChat API → DB → Redis 全链路
// 5. GetWechatMenu 原子性：锁定期间完成 从微信拉取 → 清空本地 → 导入 DB → 同步 Redis
// 6. 读取容错：Redis 未命中自动从 DB 加载并回填（Cache-Aside read-through）
package menu

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/internal/wechat/media"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/wechat_core"
)

// ============================================================
// 常量定义
// ============================================================

const (
	menuLockKey    = "wechat:menu:mutex" // 菜单操作分布式锁键
	menuLockTTL    = 30                  // 锁超时秒数
	menuCacheTTL   = 86400 * 7           // 菜单缓存过期时间（7天）
	maxFirstLevel  = 3                   // 微信一级菜单上限
	maxSecondLevel = 5                   // 微信二级菜单上限
)

// ============================================================
// 服务结构体 & 内部定义
// ============================================================

// MenuService 菜单服务
type MenuService struct{}

// CreateMenuRequest 创建菜单请求
type CreateMenuRequest struct {
	Button []MenuButtonItem `json:"button"`
}

// MenuButtonItem 菜单按钮
type MenuButtonItem struct {
	Name      string            `json:"name,omitempty"`
	Type      string            `json:"type,omitempty"`
	Key       string            `json:"key,omitempty"`
	URL       string            `json:"url,omitempty"`
	AppID     string            `json:"appid,omitempty"`
	PagePath  string            `json:"pagepath,omitempty"`
	MediaID   string            `json:"media_id,omitempty"`
	SubButton *[]MenuButtonItem `json:"sub_button,omitempty"`
}

// MatchRule 微信个性化菜单匹配规则
type MatchRule struct {
	TagID              string `json:"tag_id,omitempty"`
	Sex                string `json:"sex,omitempty"`
	Country            string `json:"country,omitempty"`
	Province           string `json:"province,omitempty"`
	City               string `json:"city,omitempty"`
	ClientPlatformType string `json:"client_platform_type,omitempty"`
	Language           string `json:"language,omitempty"`
}

// CreatePersonalizedMenuResponse 创建个性化菜单响应
type CreatePersonalizedMenuResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	MenuID  int64  `json:"menuid"`
}

// TryMatchResponse 菜单匹配响应
type TryMatchResponse struct {
	ErrCode int                    `json:"errcode"`
	ErrMsg  string                 `json:"errmsg"`
	Menu    map[string]interface{} `json:"menu,omitempty"`
}

var (
	menuService     *MenuService
	menuServiceOnce sync.Once
)

// GetMenuService 获取菜单服务实例（线程安全懒加载）
func GetMenuService() *MenuService {
	menuServiceOnce.Do(func() {
		menuService = &MenuService{}
	})
	return menuService
}

// ============================================================
// 分布式锁封装
// ============================================================

// acquireMenuLock 获取菜单操作分布式锁
func (s *MenuService) acquireMenuLock() (string, error) {
	holder, err := cache.TryAcquireLock(menuLockKey, menuLockTTL)
	if err != nil {
		return "", fmt.Errorf("获取菜单锁失败: %w", err)
	}
	if holder == "" {
		return "", fmt.Errorf("菜单正在被其他操作修改，请稍后重试")
	}
	return holder, nil
}

// releaseMenuLock 释放菜单操作分布式锁
func (s *MenuService) releaseMenuLock(holder string) {
	if err := cache.ReleaseLock(menuLockKey, holder); err != nil {
		log.Get().Errorf("[MENU] 释放菜单锁失败: holder=%s error=%v", holder, err)
	}
}

// ============================================================
// Redis 缓存操作
// ============================================================

// menuKey 生成菜单 Redis 键
func menuKey(id int64) string {
	return cache.PrefixMenu + strconv.FormatInt(id, 10)
}

// menuIDsSetKey 菜单 ID 集合键
func menuIDsSetKey() string {
	return cache.PrefixMenu + "ids"
}

// saveMenuToRedis 将单条菜单保存到 Redis（覆盖写入，带 TTL）
func (s *MenuService) saveMenuToRedis(menu *models.WechatMenu) error {
	key := menuKey(menu.ID)
	if err := cache.SetJSON(key, menu, menuCacheTTL); err != nil {
		return fmt.Errorf("保存菜单到 Redis 失败: %w", err)
	}
	if err := cache.SetAdd(menuIDsSetKey(), strconv.FormatInt(menu.ID, 10)); err != nil {
		return fmt.Errorf("添加菜单 ID 到索引集合失败: %w", err)
	}
	return nil
}

// deleteMenuFromRedis 从 Redis 彻底清除一条菜单（数据 + 索引）
func (s *MenuService) deleteMenuFromRedis(id int64) error {
	idStr := strconv.FormatInt(id, 10)
	key := menuKey(id)

	var multiErr error
	if err := cache.DeleteKey(key); err != nil {
		multiErr = fmt.Errorf("删除菜单缓存失败: %w", err)
	}
	if err := cache.SetRemove(menuIDsSetKey(), idStr); err != nil {
		if multiErr != nil {
			multiErr = fmt.Errorf("%v; 从索引集合移除失败: %w", multiErr, err)
		} else {
			multiErr = fmt.Errorf("从索引集合移除失败: %w", err)
		}
	}
	return multiErr
}

// invalidateMenuCache 失效单条菜单缓存（DELETE + 从 DB 回填）
// 比 saveMenuToRedis 更安全：先删除旧数据，再写新数据，消除中间态
func (s *MenuService) invalidateAndRefreshMenuCache(id int64) {
	// 1. 先删除旧缓存
	_ = cache.DeleteKey(menuKey(id))

	// 2. 从 DB 加载最新数据
	dbMenu, err := s.loadMenuFromDB(id)
	if err != nil {
		log.Get().Warnf("[MENU] 回填缓存失败，数据将在下次读取时自动恢复: id=%d error=%v", id, err)
		// 确保索引集合清理干净
		_ = cache.SetRemove(menuIDsSetKey(), strconv.FormatInt(id, 10))
		return
	}

	// 3. 回填到 Redis
	if err := s.saveMenuToRedis(dbMenu); err != nil {
		log.Get().Warnf("[MENU] 回填缓存失败: id=%d error=%v", id, err)
	}
}

// getAllMenusFromRedis 从 Redis 获取所有启用状态的菜单
// Redis 为空时自动从 PostgreSQL 加载并回填
func (s *MenuService) getAllMenusFromRedis() ([]models.WechatMenu, error) {
	ids, err := cache.SetMembers(menuIDsSetKey())
	if err != nil {
		return nil, fmt.Errorf("获取菜单 ID 索引失败: %w", err)
	}

	// 索引为空 → 从数据库全量加载
	if len(ids) == 0 {
		log.Get().Info("[MENU] Redis 菜单索引为空，从数据库全量加载")
		return s.rebuildCacheFromDB()
	}

	// 逐条从 Redis 读取
	var menus []models.WechatMenu
	var missedIDs []string
	for _, idStr := range ids {
		var menu models.WechatMenu
		if err := cache.GetJSON(cache.PrefixMenu+idStr, &menu); err != nil {
			missedIDs = append(missedIDs, idStr)
			continue
		}
		menus = append(menus, menu)
	}

	// 索引存在但数据为空（异常）→ 全量重建
	if len(menus) == 0 && len(ids) > 0 {
		log.Get().Warn("[MENU] Redis 索引存在但数据为空，从数据库全量重建缓存")
		return s.rebuildCacheFromDB()
	}

	// 部分缺失 → 补录
	if len(missedIDs) > 0 {
		log.Get().Infof("[MENU] Redis 部分缓存缺失 %d 条，从 DB 补录", len(missedIDs))
		for _, idStr := range missedIDs {
			id, parseErr := strconv.ParseInt(idStr, 10, 64)
			if parseErr != nil {
				_ = cache.SetRemove(menuIDsSetKey(), idStr)
				continue
			}
			dbMenu, dbErr := s.loadMenuFromDB(id)
			if dbErr != nil {
				_ = cache.SetRemove(menuIDsSetKey(), idStr)
				continue
			}
			_ = s.saveMenuToRedis(dbMenu)
			menus = append(menus, *dbMenu)
		}
	}

	return menus, nil
}

// rebuildCacheFromDB 从数据库全量重建 Redis 菜单缓存
func (s *MenuService) rebuildCacheFromDB() ([]models.WechatMenu, error) {
	menus, err := s.loadAllMenusFromDB()
	if err != nil {
		return nil, err
	}

	// 先清空旧的索引（防止遗留已删除的 ID）
	oldIDs, _ := cache.SetMembers(menuIDsSetKey())
	for _, idStr := range oldIDs {
		_ = cache.DeleteKey(cache.PrefixMenu + idStr)
		_ = cache.SetRemove(menuIDsSetKey(), idStr)
	}

	// 逐条写入
	for i := range menus {
		_ = s.saveMenuToRedis(&menus[i])
	}
	log.Get().Infof("[MENU] 从数据库重建 Redis 缓存完成: %d 条", len(menus))
	return menus, nil
}

// ============================================================
// 数据库操作（Source of Truth）
// ============================================================

// validateMenuData 校验菜单数据有效性
func (s *MenuService) validateMenuData(menu *models.WechatMenu) error {
	if menu.MenuName == "" {
		return fmt.Errorf("菜单名称不能为空")
	}

	// 名称长度校验
	if menu.ParentID == 0 {
		nameLen := len([]rune(menu.MenuName))
		if nameLen > 4 {
			return fmt.Errorf("一级菜单名称过长（%d字符），微信限制最多4个汉字", nameLen)
		}
	} else {
		nameLen := len([]rune(menu.MenuName))
		if nameLen > 8 {
			return fmt.Errorf("二级菜单名称过长（%d字符），微信限制最多8个汉字", nameLen)
		}
	}

	// 类型合法性校验
	validTypes := map[string]bool{
		"click": true, "view": true, "miniprogram": true,
		"media_id": true, "view_limited": true,
		"scancode_push": true, "scancode_waitmsg": true,
		"pic_sysphoto": true, "pic_photo_or_album": true,
		"pic_weixin": true, "location_select": true,
		"": true, // 父菜单可为空
	}
	if menu.MenuType != "" && !validTypes[menu.MenuType] {
		return fmt.Errorf("无效的菜单类型: %s", menu.MenuType)
	}

	// 类型必填字段校验
	switch menu.MenuType {
	case "click", "scancode_push", "scancode_waitmsg", "pic_sysphoto",
		"pic_photo_or_album", "pic_weixin", "location_select":
		if menu.MenuKey == "" {
			return fmt.Errorf("菜单类型「%s」必须设置 KEY 值", menu.MenuType)
		}
		if len(menu.MenuKey) > 128 {
			return fmt.Errorf("菜单 KEY 值超过 128 字节限制（当前 %d 字节）", len(menu.MenuKey))
		}
	case "view":
		if menu.MenuURL == "" {
			return fmt.Errorf("菜单类型「view」必须设置 URL")
		}
	case "miniprogram":
		if menu.MenuURL == "" || menu.AppID == "" {
			return fmt.Errorf("菜单类型「miniprogram」必须设置 URL 和 AppID")
		}
	case "media_id", "view_limited":
		if menu.MediaID == "" {
			return fmt.Errorf("菜单类型「%s」必须设置 MediaID", menu.MenuType)
		}
	}

	if menu.Status != 0 && menu.Status != 1 {
		return fmt.Errorf("菜单状态值无效: %d（必须为 0 或 1）", menu.Status)
	}
	return nil
}

// insertMenuToDB 插入菜单到 PostgreSQL，由 BIGSERIAL 自动生成主键 ID
func (s *MenuService) insertMenuToDB(menu *models.WechatMenu) (int64, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("数据库不可用")
	}

	if err := s.validateMenuData(menu); err != nil {
		return 0, err
	}

	now := time.Now()
	if menu.CreatedAt.IsZero() {
		menu.CreatedAt = now
	}
	menu.UpdatedAt = now

	// 强制 ID=0，由 PostgreSQL BIGSERIAL 生成
	menu.ID = 0

	if _, err := o.Insert(menu); err != nil {
		log.Get().Errorf("[MENU-DB] 插入菜单失败: name=%s error=%v", menu.MenuName, err)
		return 0, fmt.Errorf("菜单数据写入数据库失败: %w", err)
	}

	log.Get().Infof("[MENU-DB] 菜单已插入: id=%d name=%s type=%s parent_id=%d",
		menu.ID, menu.MenuName, menu.MenuType, menu.ParentID)
	return menu.ID, nil
}

// saveMenuToDB 保存/更新菜单到 PostgreSQL（UPSERT 语义）
func (s *MenuService) saveMenuToDB(menu *models.WechatMenu) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	if err := s.validateMenuData(menu); err != nil {
		return err
	}

	now := time.Now()
	if menu.CreatedAt.IsZero() {
		menu.CreatedAt = now
	}
	menu.UpdatedAt = now

	// 先查询是否已存在
	existing := &models.WechatMenu{ID: menu.ID}
	err := o.Read(existing)
	if err == orm.ErrNoRows {
		if _, insertErr := o.Insert(menu); insertErr != nil {
			log.Get().Errorf("[MENU-DB] 插入菜单失败: id=%d name=%s error=%v", menu.ID, menu.MenuName, insertErr)
			return fmt.Errorf("菜单数据写入数据库失败: %w", insertErr)
		}
		log.Get().Infof("[MENU-DB] 菜单已写入（新增）: id=%d name=%s", menu.ID, menu.MenuName)
		return nil
	} else if err != nil {
		return fmt.Errorf("查询菜单失败: %w", err)
	}

	if _, updateErr := o.Update(menu); updateErr != nil {
		log.Get().Errorf("[MENU-DB] 更新菜单失败: id=%d name=%s error=%v", menu.ID, menu.MenuName, updateErr)
		return fmt.Errorf("菜单数据更新数据库失败: %w", updateErr)
	}
	log.Get().Infof("[MENU-DB] 菜单已写入（更新）: id=%d name=%s", menu.ID, menu.MenuName)
	return nil
}

// loadMenuFromDB 从 PostgreSQL 加载单条菜单
func (s *MenuService) loadMenuFromDB(id int64) (*models.WechatMenu, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}

	menu := &models.WechatMenu{ID: id}
	if err := o.Read(menu); err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("菜单不存在 (id=%d)", id)
		}
		return nil, fmt.Errorf("从数据库加载菜单失败: %w", err)
	}
	return menu, nil
}

// loadAllMenusFromDB 从 PostgreSQL 加载所有启用状态的菜单
func (s *MenuService) loadAllMenusFromDB() ([]models.WechatMenu, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}

	var menus []models.WechatMenu
	if _, err := o.QueryTable(new(models.WechatMenu)).Filter("status", 1).All(&menus); err != nil {
		return nil, fmt.Errorf("从数据库加载菜单失败: %w", err)
	}
	return menus, nil
}

// deleteMenuFromDB 从 PostgreSQL 删除单条菜单（含级联删除子菜单）
func (s *MenuService) deleteMenuFromDB(id int64) error {
	// 事务：级联删除子菜单 + 删除主菜单，保证原子性
	return database.WithTransaction(func(txOrm orm.TxOrmer) error {
		// 级联删除子菜单
		if _, err := txOrm.QueryTable(new(models.WechatMenu)).Filter("parent_id", id).Delete(); err != nil {
			log.Get().Warnf("[MENU-DB] 级联删除子菜单失败: parent_id=%d error=%v", id, err)
		}

		if _, err := txOrm.Delete(&models.WechatMenu{ID: id}); err != nil {
			log.Get().Errorf("[MENU-DB] 删除菜单失败: id=%d error=%v", id, err)
			return fmt.Errorf("从数据库删除菜单失败: %w", err)
		}
		log.Get().Infof("[MENU-DB] 菜单已删除: id=%d", id)
		return nil
	})
}

// deleteAllMenusFromDB 从 PostgreSQL 删除所有菜单
func (s *MenuService) deleteAllMenusFromDB() error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	count, err := o.QueryTable(new(models.WechatMenu)).Count()
	if err != nil {
		return fmt.Errorf("查询菜单总数失败: %w", err)
	}

	if _, err := o.QueryTable(new(models.WechatMenu)).Filter("id__gt", 0).Delete(); err != nil {
		return fmt.Errorf("清空数据库菜单失败: %w", err)
	}
	log.Get().Infof("[MENU-DB] 已清空所有菜单: count=%d", count)
	return nil
}

// batchUpdatePublishedStatus 批量更新菜单发布状态到 DB
func (s *MenuService) batchUpdatePublishedStatus(ids []int64, isPublished int8) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	for _, id := range ids {
		if _, err := o.QueryTable(new(models.WechatMenu)).Filter("id", id).Update(orm.Params{
			"is_published": isPublished,
			"updated_at":   time.Now(),
		}); err != nil {
			log.Get().Warnf("[MENU-DB] 更新发布状态失败: id=%d status=%d error=%v", id, isPublished, err)
		}
	}
	return nil
}

// clearAllMenusCache 清空所有 Redis 菜单缓存（数据 + 索引）
func (s *MenuService) clearAllMenusCache() {
	ids, err := cache.SetMembers(menuIDsSetKey())
	if err != nil {
		log.Get().Warnf("[MENU] 清空缓存失败: 无法获取索引集合: %v", err)
	}
	for _, idStr := range ids {
		_ = cache.DeleteKey(cache.PrefixMenu + idStr)
		_ = cache.SetRemove(menuIDsSetKey(), idStr)
	}
	log.Get().Infof("[MENU] 已清空 %d 条 Redis 菜单缓存", len(ids))
}

// ============================================================
// 公共查询接口（不加锁，高性能读）
// ============================================================

// GetMenuByID 根据 ID 获取菜单（Redis 优先 → DB 兜底并回填）
func (s *MenuService) GetMenuByID(id int64) (*models.WechatMenu, error) {
	var menu models.WechatMenu
	key := cache.PrefixMenu + strconv.FormatInt(id, 10)

	// 1. Redis 命中
	if err := cache.GetJSON(key, &menu); err == nil {
		return &menu, nil
	}

	// 2. DB 加载
	dbMenu, err := s.loadMenuFromDB(id)
	if err != nil {
		return nil, err
	}

	// 3. 回填 Redis
	if syncErr := s.saveMenuToRedis(dbMenu); syncErr != nil {
		log.Get().Warnf("[MENU] GetMenuByID 回填 Redis 失败: id=%d error=%v", id, syncErr)
	}
	return dbMenu, nil
}

// GetMenuList 获取所有启用状态的菜单列表
func (s *MenuService) GetMenuList() ([]models.WechatMenu, error) {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return nil, err
	}
	var result []models.WechatMenu
	for _, m := range allMenus {
		if m.Status == 1 {
			result = append(result, m)
		}
	}
	return result, nil
}

// GetMenuTree 获取菜单树结构
func (s *MenuService) GetMenuTree() ([]map[string]interface{}, error) {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return nil, err
	}

	var topLevelMenus []models.WechatMenu
	for _, m := range allMenus {
		if m.ParentID == 0 && m.Status == 1 {
			topLevelMenus = append(topLevelMenus, m)
		}
	}

	mediaSvc := media.GetMediaService()
	getMediaName := func(mediaID string) string {
		if mediaID == "" {
			return ""
		}
		if mat, err := mediaSvc.GetLocalMaterialByMediaID(mediaID); err == nil && mat != nil {
			return mat.Name
		}
		return ""
	}

	tree := make([]map[string]interface{}, 0, len(topLevelMenus))
	for _, m := range topLevelMenus {
		node := map[string]interface{}{
			"id":           m.ID,
			"menu_name":    m.MenuName,
			"menu_type":    m.MenuType,
			"menu_key":     m.MenuKey,
			"menu_url":     m.MenuURL,
			"appid":        m.AppID,
			"pagepath":     m.PagePath,
			"media_id":     m.MediaID,
			"media_name":   getMediaName(m.MediaID),
			"sort_order":   m.SortOrder,
			"status":       m.Status,
			"parent_id":    m.ParentID,
			"is_published": m.IsPublished,
		}

		if m.MenuType == "" {
			var children []models.WechatMenu
			for _, c := range allMenus {
				if c.ParentID == m.ID && c.Status == 1 {
					children = append(children, c)
				}
			}
			if len(children) > 0 {
				childList := make([]map[string]interface{}, 0, len(children))
				for _, c := range children {
					childList = append(childList, map[string]interface{}{
						"id":         c.ID,
						"menu_name":  c.MenuName,
						"menu_type":  c.MenuType,
						"menu_key":   c.MenuKey,
						"menu_url":   c.MenuURL,
						"appid":      c.AppID,
						"pagepath":   c.PagePath,
						"media_id":   c.MediaID,
						"media_name": getMediaName(c.MediaID),
						"sort_order": c.SortOrder,
						"status":     c.Status,
						"parent_id":  c.ParentID,
					})
				}
				node["children"] = childList
			}
		}
		tree = append(tree, node)
	}
	return tree, nil
}

// GetSubMenuCount 获取指定父菜单下启用状态的子菜单数量
func (s *MenuService) GetSubMenuCount(parentID int64) (int, error) {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, m := range allMenus {
		if m.ParentID == parentID && m.Status == 1 {
			count++
		}
	}
	return count, nil
}

// GetFirstLevelMenuCount 获取一级菜单数量（含禁用菜单）
func (s *MenuService) GetFirstLevelMenuCount() (int, error) {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, m := range allMenus {
		if m.ParentID == 0 {
			count++
		}
	}
	return count, nil
}

// GetMenuTypes 获取菜单类型列表
func (s *MenuService) GetMenuTypes() []map[string]string {
	return []map[string]string{
		{"type": "click", "name": "点击事件", "key": "menu_key"},
		{"type": "view", "name": "跳转网页", "key": "menu_url"},
		{"type": "miniprogram", "name": "小程序", "key": "menu_url,appid,pagepath"},
		{"type": "media_id", "name": "素材", "key": "media_id"},
		{"type": "view_limited", "name": "图文消息", "key": "media_id"},
		{"type": "scancode_push", "name": "扫码推事件", "key": "menu_key"},
		{"type": "scancode_waitmsg", "name": "扫码推事件且弹出消息", "key": "menu_key"},
		{"type": "pic_sysphoto", "name": "弹出系统拍照", "key": "menu_key"},
		{"type": "pic_photo_or_album", "name": "弹出拍照或相册", "key": "menu_key"},
		{"type": "pic_weixin", "name": "微信相册", "key": "menu_key"},
		{"type": "location_select", "name": "地理位置选择", "key": "menu_key"},
	}
}

// ============================================================
// 写操作 —— 全部加分布式锁
// ============================================================

// CreateLocalMenu 创建本地菜单（DB → Redis 双写，加锁）
func (s *MenuService) CreateLocalMenu(menu *models.WechatMenu) (int64, error) {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return 0, err
	}
	defer s.releaseMenuLock(holder)

	// 1. 先写 DB
	dbID, err := s.insertMenuToDB(menu)
	if err != nil {
		return 0, err
	}

	// 2. 同步到 Redis
	if err := s.saveMenuToRedis(menu); err != nil {
		log.Get().Errorf("[MENU] CreateLocalMenu: Redis 同步失败（DB 已成功）: id=%d name=%s error=%v",
			dbID, menu.MenuName, err)
		// Redis 失败不阻塞，后续读取会从 DB 恢复
	}

	return dbID, nil
}

// UpdateMenu 更新本地菜单（DB 优先 → Redis 失效回填）
func (s *MenuService) UpdateMenu(menu *models.WechatMenu) error {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return err
	}
	defer s.releaseMenuLock(holder)

	// 1. DB 更新
	if err := s.saveMenuToDB(menu); err != nil {
		return fmt.Errorf("更新菜单数据库失败: %w", err)
	}

	// 2. 失效旧缓存 + 从 DB 回填，消除并发写窗口
	s.invalidateAndRefreshMenuCache(menu.ID)

	return nil
}

// DeleteMenu 删除本地菜单（DB 优先 → 级联删除 → Redis 清理）
func (s *MenuService) DeleteMenu(id int64) error {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return err
	}
	defer s.releaseMenuLock(holder)

	// 1. 校验菜单存在
	menu, err := s.GetMenuByID(id)
	if err != nil {
		return fmt.Errorf("菜单不存在")
	}

	// 2. 一级菜单检查子菜单（用户交互约束，实际代码也做级联兜底）
	if menu.ParentID == 0 {
		subCount, _ := s.GetSubMenuCount(id)
		if subCount > 0 {
			return fmt.Errorf("该菜单下有 %d 个子菜单，请先删除子菜单", subCount)
		}
	}

	// 3. 收集所有将被删除的菜单 ID（含级联子菜单），用于后续 Redis 清理
	idsToDelete := s.collectAllDescendantIDs(id)
	idsToDelete = append([]int64{id}, idsToDelete...)

	// 4. DB 删除（含级联子菜单）
	if err := s.deleteMenuFromDB(id); err != nil {
		return err
	}

	// 5. Redis 清理：清除所有受影响的菜单（父 + 子）的缓存及索引
	for _, delID := range idsToDelete {
		if err := s.deleteMenuFromRedis(delID); err != nil {
			log.Get().Errorf("[MENU] DeleteMenu: Redis 清理失败（DB 已成功）: id=%d error=%v", delID, err)
		}
	}

	return nil
}

// collectAllDescendantIDs 递归收集所有子孙菜单 ID
func (s *MenuService) collectAllDescendantIDs(parentID int64) []int64 {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return nil
	}
	var ids []int64
	for _, m := range allMenus {
		if m.ParentID == parentID {
			ids = append(ids, m.ID)
			ids = append(ids, s.collectAllDescendantIDs(m.ID)...)
		}
	}
	return ids
}

// DeleteAllMenus 删除所有本地菜单（DB 优先 → Redis 彻底清空）
func (s *MenuService) DeleteAllMenus() error {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return err
	}
	defer s.releaseMenuLock(holder)

	// 1. DB 清空
	if err := s.deleteAllMenusFromDB(); err != nil {
		return fmt.Errorf("清空数据库菜单失败: %w", err)
	}

	// 2. Redis 彻底清空
	s.clearAllMenusCache()

	return nil
}

// ============================================================
// 发布到微信 —— 核心同步逻辑（加锁全链路）
// ============================================================

// PublishMenu 发布菜单到微信服务器
// 全链路原子操作：获取本地菜单 → 调用微信 API → 更新 DB 发布状态 → 失效 Redis 回填
func (s *MenuService) PublishMenu(menuIDs []int64) (bool, error) {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return false, err
	}
	defer s.releaseMenuLock(holder)

	accountTypeMgr := wechat.GetAccountTypeManager()
	log.Get().Infof("[MENU] PublishMenu 开始: account_type=%s advanced=%v menuIDs=%v",
		accountTypeMgr.GetAccountType(), accountTypeMgr.IsAdvancedMenuEnabled(), menuIDs)

	// 1. 获取要发布的一级菜单列表
	buttons, err := s.getPublishableButtons(menuIDs)
	if err != nil {
		return false, err
	}

	// 2. 无菜单时的处理
	if len(buttons) == 0 {
		// 指定了 menuIDs 但无有效菜单（全部禁用/不存在）→ 报错，不操作微信
		if len(menuIDs) > 0 {
			return false, fmt.Errorf("指定的菜单均不可发布：菜单不存在或已禁用")
		}
		// menuIDs 为空（发布全部）且本地无启用菜单 → 删除微信服务器菜单
		log.Get().Info("[MENU] PublishMenu: 本地无菜单，清空微信服务器菜单")
		if err := s.DeleteWechatMenu(); err != nil {
			log.Get().Errorf("[MENU] PublishMenu: 清空微信菜单失败: %v", err)
			return false, fmt.Errorf("清空微信菜单失败: %w", err)
		}
		log.Get().Info("[MENU] PublishMenu: 微信菜单已清空")
		return true, nil
	}

	// 3. 校验
	if len(buttons) > maxFirstLevel {
		return false, fmt.Errorf("一级菜单数量 %d 超出限制，最多 %d 个", len(buttons), maxFirstLevel)
	}
	for _, btn := range buttons {
		if btn.MenuType != "" {
			subCount, _ := s.GetSubMenuCount(btn.ID)
			if subCount > 0 {
				return false, fmt.Errorf("菜单「%s」同时设置了类型和子菜单，请先修改", btn.MenuName)
			}
		}
		subCount, _ := s.GetSubMenuCount(btn.ID)
		if subCount > maxSecondLevel {
			return false, fmt.Errorf("菜单「%s」子菜单 %d 个超出限制，最多 %d 个", btn.MenuName, subCount, maxSecondLevel)
		}
	}

	// 4. 调用微信 API
	if err := s.createMenuOnWechat(buttons); err != nil {
		return false, err
	}

	// 5. 发布成功 → 更新 DB 发布状态
	var publishedIDs []int64
	for _, btn := range buttons {
		publishedIDs = append(publishedIDs, btn.ID)
		// 递归收集子菜单 ID
		subIDs := s.collectSubMenuIDs(btn.ID)
		publishedIDs = append(publishedIDs, subIDs...)
	}
	if err := s.batchUpdatePublishedStatus(publishedIDs, 1); err != nil {
		log.Get().Warnf("[MENU] PublishMenu: 更新 DB 发布状态失败: %v", err)
	}

	// 6. 失效受影响的 Redis 缓存，逐个从 DB 回填
	for _, id := range publishedIDs {
		s.invalidateAndRefreshMenuCache(id)
	}

	log.Get().Infof("[MENU] PublishMenu 成功: published %d menus", len(publishedIDs))
	return true, nil
}

// getPublishableButtons 获取可发布的一级菜单按钮列表
func (s *MenuService) getPublishableButtons(menuIDs []int64) ([]models.WechatMenu, error) {
	if len(menuIDs) == 0 {
		// 发布全部：获取所有启用状态的一级菜单
		allMenus, err := s.getAllMenusFromRedis()
		if err != nil {
			return nil, err
		}
		var result []models.WechatMenu
		for _, m := range allMenus {
			if m.ParentID == 0 && m.Status == 1 {
				result = append(result, m)
			}
		}
		return result, nil
	}

	// 发布指定菜单
	var result []models.WechatMenu
	for _, id := range menuIDs {
		menu, err := s.GetMenuByID(id)
		if err != nil {
			return nil, fmt.Errorf("菜单 id=%d 不存在", id)
		}
		if menu.Status != 1 {
			continue
		}
		result = append(result, *menu)
	}
	return result, nil
}

// collectSubMenuIDs 递归收集所有子菜单 ID
func (s *MenuService) collectSubMenuIDs(parentID int64) []int64 {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return nil
	}
	var ids []int64
	for _, m := range allMenus {
		if m.ParentID == parentID {
			ids = append(ids, m.ID)
			ids = append(ids, s.collectSubMenuIDs(m.ID)...)
		}
	}
	return ids
}

// createMenuOnWechat 构建菜单 JSON 并发起微信 API 调用
func (s *MenuService) createMenuOnWechat(buttons []models.WechatMenu) error {
	menuReq := CreateMenuRequest{
		Button: make([]MenuButtonItem, 0, len(buttons)),
	}

	for _, btn := range buttons {
		menuBtn := MenuButtonItem{Name: btn.MenuName}
		subButtons := s.GetSubButtonsFromMenu(btn.ID)

		if len(subButtons) > 0 {
			// 有子菜单的父菜单，type 必须为空
			menuBtn.SubButton = &subButtons
		} else {
			builtBtn, err := s.buildMenuButtonItem(&btn)
			if err != nil {
				return err
			}
			if builtBtn == nil {
				log.Get().Warnf("[MENU] createMenuOnWechat: 跳过无效菜单 id=%d name=%s type=%s",
					btn.ID, btn.MenuName, btn.MenuType)
				continue
			}
			menuBtn = *builtBtn
		}
		menuReq.Button = append(menuReq.Button, menuBtn)
	}

	if len(menuReq.Button) == 0 {
		return fmt.Errorf("无有效菜单可发布")
	}

	jsonData, err := json.Marshal(menuReq)
	if err != nil {
		return fmt.Errorf("序列化菜单数据失败: %w", err)
	}

	// 调试：打印请求 JSON（脱敏后仅保留结构）
	log.Get().Infof("[MENU] WechatAPI create menu payload (first 500 chars): %s",
		truncateString(string(jsonData), 500))

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/create",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("创建菜单 API 调用失败: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析微信响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		log.Get().Errorf("[MENU] WechatAPI create menu error: code=%d msg=%s", result.ErrCode, result.ErrMsg)
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "创建微信菜单")
	}

	return nil
}

// GetSubButtonsFromMenu 获取父菜单下的所有子菜单按钮
func (s *MenuService) GetSubButtonsFromMenu(parentID int64) []MenuButtonItem {
	allMenus, err := s.getAllMenusFromRedis()
	if err != nil {
		return nil
	}

	var menus []models.WechatMenu
	for _, m := range allMenus {
		if m.ParentID == parentID && m.Status == 1 {
			menus = append(menus, m)
		}
	}
	if len(menus) == 0 {
		return nil
	}

	buttons := make([]MenuButtonItem, 0, len(menus))
	for _, m := range menus {
		if len(buttons) >= 5 {
			log.Get().Warnf("[MENU] 子菜单已达 5 个上限: parent=%d skip=%d", parentID, m.ID)
			break
		}
		if m.MenuType == "" {
			log.Get().Warnf("[MENU] 子菜单类型为空，跳过: id=%d name=%s", m.ID, m.MenuName)
			continue
		}
		btn, err := s.buildMenuButtonItem(&m)
		if err != nil {
			log.Get().Warnf("[MENU] 构建子菜单失败: %v", err)
			continue
		}
		if btn == nil {
			continue
		}
		buttons = append(buttons, *btn)
	}
	return buttons
}

// buildMenuButtonItem 将模型转换为微信菜单按钮 JSON 结构
// 返回值: (按钮, nil) 正常、(nil, nil) 跳过、(nil, error) 致命错误
func (s *MenuService) buildMenuButtonItem(menu *models.WechatMenu) (*MenuButtonItem, error) {
	btn := MenuButtonItem{Name: menu.MenuName}

	switch menu.MenuType {
	case "click":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 click 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "click"
		btn.Key = menu.MenuKey
	case "view":
		if menu.MenuURL == "" {
			return nil, nil
		}
		btn.Type = "view"
		btn.URL = menu.MenuURL
	case "miniprogram":
		if menu.MenuURL == "" || menu.AppID == "" {
			return nil, nil
		}
		btn.Type = "miniprogram"
		btn.URL = menu.MenuURL
		btn.AppID = menu.AppID
		btn.PagePath = menu.PagePath
	case "media_id":
		if menu.MediaID == "" {
			return nil, nil
		}
		btn.Type = "media_id"
		btn.MediaID = menu.MediaID
	case "view_limited":
		if menu.MediaID == "" {
			return nil, nil
		}
		btn.Type = "view_limited"
		btn.MediaID = menu.MediaID
	case "scancode_push":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 scancode_push 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "scancode_push"
		btn.Key = menu.MenuKey
	case "scancode_waitmsg":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 scancode_waitmsg 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "scancode_waitmsg"
		btn.Key = menu.MenuKey
	case "pic_sysphoto":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 pic_sysphoto 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "pic_sysphoto"
		btn.Key = menu.MenuKey
	case "pic_photo_or_album":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 pic_photo_or_album 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "pic_photo_or_album"
		btn.Key = menu.MenuKey
	case "pic_weixin":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 pic_weixin 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "pic_weixin"
		btn.Key = menu.MenuKey
	case "location_select":
		if menu.MenuKey == "" {
			return nil, fmt.Errorf("菜单「%s」类型为 location_select 但未设置 KEY", menu.MenuName)
		}
		if len(menu.MenuKey) > 128 {
			return nil, fmt.Errorf("菜单「%s」KEY 超过 128 字节", menu.MenuName)
		}
		btn.Type = "location_select"
		btn.Key = menu.MenuKey
	default:
		return nil, nil
	}
	return &btn, nil
}

// ============================================================
// 从微信服务器拉取菜单 —— 全链路原子操作（加锁）
// ============================================================

// GetWechatMenu 从微信服务器获取菜单数据，同步到本地 DB + Redis
// 加锁保证：清空本地 → 拉取微信 → 写入 DB → 写入 Redis 的原子性
func (s *MenuService) GetWechatMenu() (map[string]interface{}, error) {
	holder, err := s.acquireMenuLock()
	if err != nil {
		return nil, err
	}
	defer s.releaseMenuLock(holder)

	// 1. 调用微信 API 获取菜单
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPGet(
		"https://api.weixin.qq.com/cgi-bin/menu/get",
	)
	if err != nil {
		// 46003 表示菜单不存在，返回空
		var wechatErr dto.WechatAPIErrCodeGetter
		if errors.As(err, &wechatErr) && wechatErr.GetErrCode() == 46003 {
			log.Get().Info("[MENU] GetWechatMenu: 微信菜单不存在 (errcode=46003)")
			return map[string]interface{}{"menu": nil}, nil
		}
		return nil, fmt.Errorf("获取微信菜单失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析微信菜单响应失败: %w", err)
	}

	// 2. 解析按钮
	menuData, ok := result["menu"].(map[string]interface{})
	if !ok || menuData == nil {
		log.Get().Info("[MENU] GetWechatMenu: 微信服务器无菜单数据，同步清空本地菜单")
		_ = s.deleteAllMenusFromDB()
		s.clearAllMenusCache()
		return result, nil
	}

	rawButtons, ok := menuData["button"]
	if !ok {
		// 微信菜单存在但无 button 字段 → 视为空菜单
		log.Get().Info("[MENU] GetWechatMenu: 微信菜单无 button 字段，同步清空本地菜单")
		_ = s.deleteAllMenusFromDB()
		s.clearAllMenusCache()
		return result, nil
	}

	buttons, ok := rawButtons.([]interface{})
	if !ok {
		log.Get().Warnf("[MENU] GetWechatMenu: 微信菜单按钮格式异常")
		return result, nil
	}

	// 3. 转换为 map 列表
	btnMaps := make([]map[string]interface{}, 0, len(buttons))
	for _, b := range buttons {
		if bm, ok := b.(map[string]interface{}); ok {
			btnMaps = append(btnMaps, bm)
		}
	}

	if len(btnMaps) == 0 {
		// 微信菜单无有效按钮 → 同步清空本地
		log.Get().Info("[MENU] GetWechatMenu: 微信菜单无有效按钮，同步清空本地菜单")
		_ = s.deleteAllMenusFromDB()
		s.clearAllMenusCache()
		return result, nil
	}

	// 4. 清空本地菜单（DB + Redis）
	if err := s.deleteAllMenusFromDB(); err != nil {
		return nil, fmt.Errorf("清空本地数据库菜单失败: %w", err)
	}
	s.clearAllMenusCache()

	// 5. 导入微信菜单到本地
	if err := s.importWechatMenuButtons(btnMaps, 0); err != nil {
		return nil, fmt.Errorf("导入微信菜单失败: %w", err)
	}

	log.Get().Infof("[MENU] GetWechatMenu: 从微信同步了 %d 个一级菜单", len(btnMaps))
	return result, nil
}

// importWechatMenuButtons 从微信菜单 JSON 递归导入到 DB + Redis
func (s *MenuService) importWechatMenuButtons(buttons []map[string]interface{}, parentID int64) error {
	for i, btn := range buttons {
		name, _ := btn["name"].(string)
		if name == "" {
			continue
		}
		menuType, _ := btn["type"].(string)
		key, _ := btn["key"].(string)
		url, _ := btn["url"].(string)
		appID, _ := btn["appid"].(string)
		pagePath, _ := btn["pagepath"].(string)
		mediaID, _ := btn["media_id"].(string)

		menu := &models.WechatMenu{
			MenuName:  name,
			MenuType:  menuType,
			MenuKey:   key,
			MenuURL:   url,
			AppID:     appID,
			PagePath:  pagePath,
			MediaID:   mediaID,
			ParentID:  parentID,
			SortOrder: i + 1,
			Status:    1,
		}

		// 写 DB
		dbID, err := s.insertMenuToDB(menu)
		if err != nil {
			return fmt.Errorf("写入菜单「%s」失败: %w", name, err)
		}

		// 写 Redis
		if err := s.saveMenuToRedis(menu); err != nil {
			log.Get().Warnf("[MENU] importWechatMenuButtons: Redis 同步失败（DB 已成功）: id=%d name=%s error=%v",
				dbID, name, err)
		}

		// 递归处理子菜单
		if rawSub, ok := btn["sub_button"]; ok {
			if subList, ok := rawSub.([]interface{}); ok {
				subMaps := make([]map[string]interface{}, 0, len(subList))
				for _, sb := range subList {
					if sm, ok := sb.(map[string]interface{}); ok {
						subMaps = append(subMaps, sm)
					}
				}
				if len(subMaps) > 0 {
					if err := s.importWechatMenuButtons(subMaps, dbID); err != nil {
						log.Get().Warnf("[MENU] 导入子菜单失败: parent=%s error=%v", name, err)
					}
				}
			}
		}
	}
	return nil
}

// DeleteWechatMenu 删除微信服务器上的所有菜单
func (s *MenuService) DeleteWechatMenu() error {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/delete",
		nil,
	)
	if err != nil {
		return fmt.Errorf("删除微信菜单 API 调用失败: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析微信响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "删除微信菜单")
	}
	return nil
}

// ============================================================
// 个性化菜单
// ============================================================

// CreatePersonalizedMenu 创建个性化菜单（调用微信 addconditional 接口）
func (s *MenuService) CreatePersonalizedMenu(buttons []MenuButtonItem, matchRule *MatchRule) (int64, error) {
	if len(buttons) == 0 {
		return 0, fmt.Errorf("菜单按钮不能为空")
	}
	if matchRule == nil {
		return 0, fmt.Errorf("匹配规则不能为空")
	}

	req := struct {
		Button    []MenuButtonItem `json:"button"`
		MatchRule *MatchRule       `json:"matchrule"`
	}{
		Button:    buttons,
		MatchRule: matchRule,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("序列化个性化菜单失败: %w", err)
	}

	log.Get().Infof("[MENU] CreatePersonalizedMenu request: %s", truncateString(string(jsonData), 500))

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/addconditional",
		jsonData,
	)
	if err != nil {
		return 0, fmt.Errorf("创建个性化菜单 API 失败: %w", err)
	}

	var result CreatePersonalizedMenuResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return 0, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "创建个性化菜单")
	}

	log.Get().Infof("[MENU] CreatePersonalizedMenu 成功: menuid=%d", result.MenuID)
	return result.MenuID, nil
}

// TryMatchPersonalizedMenu 尝试匹配用户的个性化菜单
func (s *MenuService) TryMatchPersonalizedMenu(openid string) (map[string]interface{}, error) {
	if openid == "" {
		return nil, fmt.Errorf("openid 不能为空")
	}

	req := map[string]string{"user_id": openid}
	jsonData, _ := json.Marshal(req)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/trymatch",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("匹配个性化菜单 API 失败: %w", err)
	}

	var result TryMatchResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "匹配个性化菜单")
	}

	return result.Menu, nil
}

// DeletePersonalizedMenu 删除个性化菜单
func (s *MenuService) DeletePersonalizedMenu(menuid int64) error {
	req := map[string]int64{"menuid": menuid}
	jsonData, _ := json.Marshal(req)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/delconditional",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("删除个性化菜单 API 失败: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "删除个性化菜单")
	}

	log.Get().Infof("[MENU] DeletePersonalizedMenu 成功: menuid=%d", menuid)
	return nil
}

// ============================================================
// 废弃方法（保持兼容）—— 不推荐使用
// ============================================================

// CreateMenu 已废弃，请直接使用 PublishMenu + CreateLocalMenu 组合
func (s *MenuService) CreateMenu(buttons []models.WechatMenu) (bool, error) {
	// 防御性校验
	if len(buttons) > maxFirstLevel {
		return false, fmt.Errorf("一级菜单数量 %d 超出限制，微信最多支持 %d 个一级菜单", len(buttons), maxFirstLevel)
	}

	menuReq := CreateMenuRequest{
		Button: make([]MenuButtonItem, 0, len(buttons)),
	}

	for _, btn := range buttons {
		menuBtn := MenuButtonItem{Name: btn.MenuName}
		subButtons := s.GetSubButtonsFromMenu(btn.ID)

		if len(subButtons) > 0 {
			menuBtn.SubButton = &subButtons
		} else {
			builtBtn, err := s.buildMenuButtonItem(&btn)
			if err != nil {
				return false, err
			}
			if builtBtn == nil {
				log.Get().Warnf("[MENU] CreateMenu: 跳过无效菜单 id=%d name=%s type=%s",
					btn.ID, btn.MenuName, btn.MenuType)
				continue
			}
			menuBtn = *builtBtn
		}
		menuReq.Button = append(menuReq.Button, menuBtn)
	}

	if len(menuReq.Button) == 0 {
		return false, fmt.Errorf("所有菜单均无法发布：一级菜单必须设置类型或拥有子菜单")
	}

	jsonData, err := json.Marshal(menuReq)
	if err != nil {
		return false, fmt.Errorf("序列化菜单数据失败: %w", err)
	}

	log.Get().Infof("[MENU] CreateMenu request: %s", truncateString(string(jsonData), 500))

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/menu/create",
		jsonData,
	)
	if err != nil {
		return false, fmt.Errorf("创建菜单 API 调用失败: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, fmt.Errorf("解析微信响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		if result.ErrCode == 40024 {
			log.Get().Errorf("[MENU] CreateMenu error 40024: %s", string(resp))
			return false, fmt.Errorf("创建菜单失败：可能原因——1) access_token无效 2) 公众号不支持自定义菜单 3) 请确认接口权限")
		}
		return false, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "创建菜单")
	}

	return true, nil
}

// ============================================================
// BuildMenuFromTree —— 从树形结构构建菜单（兼容旧接口，不推荐）
// ============================================================

// BuildMenuFromTree 从树形结构构建菜单请求
func (s *MenuService) BuildMenuFromTree(tree []map[string]interface{}) []models.WechatMenuRequest {
	var buttons []models.WechatMenuRequest

	for _, node := range tree {
		menuName, _ := node["menu_name"].(string)
		menuType, _ := node["menu_type"].(string)
		sortOrder, _ := node["sort_order"].(int)
		id, _ := node["id"].(int64)

		btn := models.WechatMenuRequest{
			MenuName:  menuName,
			MenuType:  menuType,
			SortOrder: sortOrder,
		}

		switch btn.MenuType {
		case "click":
			if key, ok := node["menu_key"].(string); ok {
				btn.MenuKey = key
			}
		case "view":
			if url, ok := node["menu_url"].(string); ok {
				btn.MenuURL = url
			}
		case "miniprogram":
			if url, ok := node["menu_url"].(string); ok {
				btn.MenuURL = url
			}
			if appid, ok := node["appid"].(string); ok {
				btn.AppID = appid
			}
			if pagePath, ok := node["pagepath"].(string); ok {
				btn.PagePath = pagePath
			}
		}

		if children, ok := node["children"].([]interface{}); ok && len(children) > 0 {
			for _, rawChild := range children {
				child, ok := rawChild.(map[string]interface{})
				if !ok {
					continue
				}
				childName, _ := child["menu_name"].(string)
				childType, _ := child["menu_type"].(string)

				subBtn := models.WechatMenuRequest{
					MenuName: childName,
					MenuType: childType,
					ParentID: id,
				}
				switch subBtn.MenuType {
				case "click":
					if key, ok := child["menu_key"].(string); ok {
						subBtn.MenuKey = key
					}
				case "view":
					if url, ok := child["menu_url"].(string); ok {
						subBtn.MenuURL = url
					}
				}
				buttons = append(buttons, subBtn)
			}
		}
		buttons = append(buttons, btn)
	}
	return buttons
}

// ============================================================
// 工具函数
// ============================================================

// truncateString 截断字符串用于日志输出
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func init() {
	// 注册日志模块标识，辅助问题排查
	log.Get().Infof("[MENU] 菜单服务模块已加载 | PID=%d", os.Getpid())
}
