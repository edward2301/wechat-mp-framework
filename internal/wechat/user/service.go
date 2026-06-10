// Package user 微信用户管理服务
// 用户数据全部存储在 PostgreSQL + ORM 中（替代原 Redis 实现）。
package user

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	dto "wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/wechat_core"
)

// 常量定义
const (
	MaxBatchSize      = 50  // 前端批量打标签最大数量（微信 API 限制 50，此处按前端最大数量设置）
	maxUserPages      = 500 // 全量同步用户安全上限（500页，每页最多1万，最多500万）
	maxBlacklistPages = 200 // 黑名单同步安全上限（200页，每页最多1万，最多200万）
	SystemTagMaxID    = 100 // 微信系统标签 ID 范围：id < 100 为系统预置标签
	syncWorkerCount   = 10  // 全量同步并发 worker 数量（平衡 API 调用频率与效率）
	syncBatchSize     = 100 // 每批获取的用户数（微信 BatchGetUserInfo 限制 100）
)

// SyncBlacklistResult 黑名单同步结果
type SyncBlacklistResult struct {
	Updated     int `json:"updated"`      // 实际变更数（新增拉黑 + 取消拉黑）
	TotalWechat int `json:"total_wechat"` // 微信侧黑名单总量
	TotalLocal  int `json:"total_local"`  // 本地黑名单总量
}

// ============================================================
// Service 单例
// ============================================================

var (
	userService     *UserService
	userServiceOnce sync.Once
	tagService      *TagService
	tagServiceOnce  sync.Once
)

// GetUserService 获取用户服务实例
func GetUserService() *UserService {
	userServiceOnce.Do(func() {
		userService = &UserService{}
	})
	return userService
}

// GetTagService 获取标签服务实例
func GetTagService() *TagService {
	tagServiceOnce.Do(func() {
		tagService = &TagService{}
	})
	return tagService
}

// ============================================================
// 数据结构
// ============================================================

// UserData 用户 OpenID 列表（微信 API 响应）
type UserData struct {
	OpenID []string `json:"openid"`
}

// UserListResp 微信用户列表 API 响应
type UserListResp struct {
	Total      int      `json:"total"`
	Count      int      `json:"count"`
	Data       UserData `json:"data"`
	NextOpenID string   `json:"next_openid"`
}

// UserInfoResp 微信用户信息 API 响应
type UserInfoResp struct {
	Subscribe      int    `json:"subscribe"`
	OpenID         string `json:"openid"`
	UnionID        string `json:"unionid"`
	Language       string `json:"language"`
	SubscribeTime  int64  `json:"subscribe_time"`
	Remark         string `json:"remark"`
	TagIDList      []int  `json:"tagid_list"`
	SubscribeScene string `json:"subscribe_scene"`
	QrScene        int    `json:"qr_scene"`
	QrSceneStr     string `json:"qr_scene_str"`
	// 以下字段自 2021-12-27 起微信不再返回，仅保留用于反序列化兼容
	Nickname   string `json:"nickname"`
	Sex        int    `json:"sex"`
	Province   string `json:"province"`
	City       string `json:"city"`
	Country    string `json:"country"`
	HeadImgURL string `json:"headimgurl"`
}

// BatchUserInfoResp 批量获取用户信息 API 响应
type BatchUserInfoResp struct {
	UserInfoList []UserInfoResp `json:"user_info_list"`
}

// BlacklistData 黑名单 data 字段嵌套结构
type BlacklistData struct {
	OpenIDs []string `json:"openid"`
}

// BlacklistPage 黑名单分页
type BlacklistPage struct {
	Count      int           `json:"count"`
	Data       BlacklistData `json:"data"`
	NextOpenID string        `json:"next_openid"`
}

// TagInfo 标签信息
type TagInfo struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// TagUserDetail 标签用户详情
type TagUserDetail struct {
	OpenID          string `json:"openid"`
	SubscribeStatus int    `json:"subscribe_status"`
	SubscribeTime   int64  `json:"subscribe_time"`
	Remark          string `json:"remark"`
	TaggedAt        int64  `json:"tagged_at"`
}

// isSystemTag 判断是否为微信系统标签
func isSystemTag(tagID int) bool {
	return tagID < SystemTagMaxID
}

// ============================================================
// UserService
// ============================================================

// UserService 微信用户服务
type UserService struct{}

// GetUserList 从微信 API 获取用户 OpenID 列表
func (s *UserService) GetUserList(nextOpenID string) (*UserListResp, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/user/get?next_openid=%s", nextOpenID)
	if nextOpenID == "" {
		url = "https://api.weixin.qq.com/cgi-bin/user/get"
	}

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPGet(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user list from wechat: %w", err)
	}

	var result UserListResp
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// UserListFilter 用户列表查询筛选条件
type UserListFilter struct {
	Keyword         string // OpenID/Remark 模糊匹配
	SubscribeStatus int    // -1=全部, 0=未关注, 1=已关注
	BlacklistStatus int    // -1=全部, 0=未拉黑, 1=已拉黑
	TagID           int    // 0=全部, >0=按标签筛选
}

// GetLocalUserList 从数据库获取用户列表（分页）
// 支持关键词搜索（OpenID + Remark）、关注状态、黑名单状态、标签筛选
func (s *UserService) GetLocalUserList(page, pageSize int, filter UserListFilter) ([]models.WechatUserInfo, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(new(models.WechatUserInfo))
	cond := orm.NewCondition()

	// 关键词过滤（按 OpenID / Remark 模糊匹配）
	if filter.Keyword != "" {
		keywordCond := orm.NewCondition()
		keywordCond = keywordCond.Or("openid__icontains", filter.Keyword).
			Or("remark__icontains", filter.Keyword)
		cond = cond.AndCond(keywordCond)
	}

	// 按关注状态筛选
	if filter.SubscribeStatus >= 0 {
		cond = cond.And("subscribe_status", filter.SubscribeStatus)
	}

	// 按黑名单状态筛选
	if filter.BlacklistStatus >= 0 {
		cond = cond.And("blacklist_status", filter.BlacklistStatus)
	}

	// 按标签筛选（通过关联表查询用户 ID 列表）
	if filter.TagID > 0 {
		var relations []models.WechatUserTagRelation
		if _, err := o.QueryTable(new(models.WechatUserTagRelation)).
			Filter("tag_id", filter.TagID).
			Limit(-1).
			All(&relations); err != nil {
			return nil, 0, fmt.Errorf("failed to query tag relations: %w", err)
		}
		if len(relations) == 0 {
			return []models.WechatUserInfo{}, 0, nil
		}
		userIDs := make([]int64, 0, len(relations))
		for _, r := range relations {
			userIDs = append(userIDs, r.UserID)
		}
		cond = cond.And("id__in", userIDs)
	}

	qs = qs.SetCond(cond)

	total, err := qs.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// 分页
	offset := (page - 1) * pageSize
	var users []models.WechatUserInfo
	if _, err := qs.OrderBy("-subscribe_time").Offset(offset).Limit(pageSize).All(&users); err != nil {
		return nil, 0, fmt.Errorf("failed to query users: %w", err)
	}

	if users == nil {
		users = []models.WechatUserInfo{}
	}

	// 批量填充每个用户的 TagIDList（一次查询替代 N 次单用户查询）
	s.batchFillTagIDList(users)

	return users, total, nil
}

// fillTagIDList 从关联表查询用户的标签 ID 列表
func (s *UserService) fillTagIDList(user *models.WechatUserInfo) {
	o := database.GetORM()
	if o == nil {
		user.TagIDList = []int{}
		return
	}

	var relations []models.WechatUserTagRelation
	if _, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id", user.ID).All(&relations); err != nil {
		user.TagIDList = []int{}
		return
	}

	tagIDs := make([]int, 0, len(relations))
	for _, r := range relations {
		tagIDs = append(tagIDs, int(r.TagID))
	}
	user.TagIDList = tagIDs
}

// batchFillTagIDList 批量填充用户标签列表（一次查询替代 N 次 fillTagIDList 调用）
func (s *UserService) batchFillTagIDList(users []models.WechatUserInfo) {
	if len(users) == 0 {
		return
	}

	o := database.GetORM()
	if o == nil {
		for i := range users {
			users[i].TagIDList = []int{}
		}
		return
	}

	// 收集所有 user_id
	userIDs := make([]int64, len(users))
	userIndex := make(map[int64]int, len(users))
	for i := range users {
		userIDs[i] = users[i].ID
		userIndex[users[i].ID] = i
		users[i].TagIDList = []int{} // 预置空值
	}

	// 一次查询所有标签关系
	var relations []models.WechatUserTagRelation
	if _, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id__in", userIDs).All(&relations); err != nil {
		log.Warn("[USER] batchFillTagIDList: failed to query relations: %v", err)
		return
	}

	// 按 user_id 分组填充
	userTagMap := make(map[int64][]int)
	for _, r := range relations {
		userTagMap[r.UserID] = append(userTagMap[r.UserID], int(r.TagID))
	}

	for uid, tagIDs := range userTagMap {
		if idx, ok := userIndex[uid]; ok {
			users[idx].TagIDList = tagIDs
		}
	}
}

// GetLocalUser 从缓存/数据库获取单个用户（Cache-Aside 模式）
func (s *UserService) GetLocalUser(openid string) (*models.WechatUserInfo, error) {
	// 1. 先查 Redis 缓存
	var user models.WechatUserInfo
	if err := cache.GetCachedWechatUser(openid, &user); err == nil {
		// 缓存命中，tagid_list 需要从缓存数据中直接获取（已持久化在缓存 JSON 中）
		return &user, nil
	}

	// 2. 缓存未命中，查 DB
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("user not found: %s", openid)
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	// 3. 填充标签并回写缓存（异步，不阻塞主流程）
	s.fillTagIDList(&user)
	userCopy := user // 拷贝一份，避免返回给调用方后与 goroutine 共享指针产生 data race
	go func() {
		if err := cache.CacheWechatUser(openid, &userCopy); err != nil {
			log.Warn("[USER] GetLocalUser: cache write failed for %s: %v", openid, err)
		}
	}()

	return &user, nil
}

// GetUserInfo 从微信 API 实时获取用户信息
// 注意：/cgi-bin/user/info 为 GET 接口，openid 必须作为 URL query 参数传递
// 文档: https://developers.weixin.qq.com/doc/offiaccount/User_Management/Get_users_basic_information_UnionID.html
func (s *UserService) GetUserInfo(openid string) (*UserInfoResp, error) {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPGet(
		fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/user/info?openid=%s&lang=zh_CN", openid),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get wechat user info: %w", err)
	}

	var info UserInfoResp
	if err := json.Unmarshal(resp, &info); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &info, nil
}

// SyncUserToLocal 同步单个用户到数据库（覆盖写入）
// 调微信 API 获取用户详情后写入本地。微信接口暂不可用时返回给前端处理，不做状态篡改。
func (s *UserService) SyncUserToLocal(openid string) (*models.WechatUserInfo, error) {
	info, err := s.GetUserInfo(openid)
	if err != nil {
		return nil, err
	}

	if err := s.saveUserToLocal(info); err != nil {
		return nil, err
	}

	return s.GetLocalUser(openid)
}

// UpdateRemark 更新用户备注（先调微信 API 再更新本地 DB）
func (s *UserService) UpdateRemark(openid, remark string) error {
	// 1. 先调微信 API
	reqBody := map[string]string{
		"openid": openid,
		"remark": remark,
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/user/info/updateremark",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("failed to update remark on wechat: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "更新用户备注")
	}

	// 2. 同步更新本地 DB
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).Update(orm.Params{
		"remark":     remark,
		"updated_at": time.Now(),
	}); err != nil {
		return fmt.Errorf("failed to update remark locally: %w", err)
	}

	// 失效 Redis 缓存，下一次 GetLocalUser 将自动回写最新数据
	go cache.InvalidateWechatUserCache(openid)

	log.Info("[USER] UpdateRemark: success | openid=%s remark=%s", openid, remark)
	return nil
}

// GetUserTagIDs 获取用户标签 ID 列表（从微信 API）
// 与 TagService.GetTags()（获取本地标签列表）区分，避免命名混淆
func (s *UserService) GetUserTagIDs(openid string) ([]int, error) {
	reqBody := map[string]string{"openid": openid}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/getidlist",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user tags: %w", err)
	}

	var result struct {
		ErrCode   int    `json:"errcode"`
		ErrMsg    string `json:"errmsg"`
		TagIDList []int  `json:"tagid_list"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "获取或创建微信标签")
	}

	return result.TagIDList, nil
}

// BatchGetUserInfo 从微信 API 批量获取用户信息
func (s *UserService) BatchGetUserInfo(openids []string) ([]UserInfoResp, error) {
	type batchItem struct {
		OpenID string `json:"openid"`
		Lang   string `json:"lang"`
	}
	items := make([]batchItem, len(openids))
	for i, oid := range openids {
		items[i] = batchItem{OpenID: oid, Lang: "zh_CN"}
	}

	reqBody := map[string]interface{}{
		"user_list": items,
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/user/info/batchget",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get user info: %w", err)
	}

	var batchResp BatchUserInfoResp
	if err := json.Unmarshal(resp, &batchResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return batchResp.UserInfoList, nil
}

// SyncAllUsers 同步所有用户到本地（从微信拉取），同步完成后标记已取关的用户
func (s *UserService) SyncAllUsers() (int, error) {
	total := 0
	nextOpenID := ""
	activeOpenIDs := make(map[string]bool)
	pages := 0
	batchSize := syncBatchSize
	startTime := time.Now()

	// 阶段1：串行收集所有 OpenID（分页依赖于 nextOpenID，无法并发）
	var allOpenIDs []string
	for {
		pages++
		if pages > maxUserPages {
			log.Error("[USER] SyncAllUsers: exceeded max pages (%d), aborting", maxUserPages)
			return total, fmt.Errorf("exceeded max pages %d", maxUserPages)
		}

		userList, err := s.GetUserList(nextOpenID)
		if err != nil {
			return total, err
		}

		if len(userList.Data.OpenID) == 0 {
			break
		}
		for _, oid := range userList.Data.OpenID {
			activeOpenIDs[oid] = true
		}

		allOpenIDs = append(allOpenIDs, userList.Data.OpenID...)

		if userList.NextOpenID == "" || userList.NextOpenID == nextOpenID {
			break
		}
		nextOpenID = userList.NextOpenID
	}

	log.Info("[USER] SyncAllUsers: collected %d openids in %d pages, elapsed=%v", len(allOpenIDs), pages, time.Since(startTime))

	// 阶段2：并发获取用户详情并保存
	if len(allOpenIDs) == 0 {
		return 0, nil
	}

	// 使用 WaitGroup + channel 控制并发
	batchCh := make(chan []string, len(allOpenIDs)/batchSize+1)
	var wg sync.WaitGroup
	var mu sync.Mutex
	errCount := 0

	// 启动 worker 池
	for w := 0; w < syncWorkerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for batch := range batchCh {
				userInfos, err := s.BatchGetUserInfo(batch)
				if err != nil {
					log.Warn("[USER] SyncAllUsers: worker %d BatchGetUserInfo failed: %v", workerID, err)
					mu.Lock()
					errCount++
					mu.Unlock()
					continue
				}

				for _, info := range userInfos {
					if err := s.saveUserToLocal(&info); err != nil {
						log.Warn("[USER] SyncAllUsers: Save user failed: openid=%s error=%v", info.OpenID, err)
						continue
					}
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(w)
	}

	// 分批投递任务
	for i := 0; i < len(allOpenIDs); i += batchSize {
		end := i + batchSize
		if end > len(allOpenIDs) {
			end = len(allOpenIDs)
		}
		batchCh <- allOpenIDs[i:end]
	}
	close(batchCh)
	wg.Wait()

	log.Info("[USER] SyncAllUsers: fetched & saved %d users with %d workers, elapsed=%v, errors=%d",
		total, syncWorkerCount, time.Since(startTime), errCount)

	// 阶段3：标记已取关的用户
	unsubCount := s.markUnsubscribedUsers(activeOpenIDs)

	// 阶段4：同步黑名单状态
	blacklistResult := s.SyncBlacklistToLocal()

	log.Info("[USER] SyncAllUsers: completed, synced=%d unsubscribed=%d blacklist_updated=%d blacklist_wechat=%d blacklist_local=%d total_elapsed=%v",
		total, unsubCount, blacklistResult.Updated, blacklistResult.TotalWechat, blacklistResult.TotalLocal, time.Since(startTime))
	return total, nil
}

// SyncIncremental 增量同步用户：仅处理新增用户和取关用户，大幅减少 API 调用
// 与 SyncAllUsers（全量）不同：不重新拉取已有用户的详情（事件驱动已覆盖）
// 适合手动触发和日常增量更新
// 返回: 新增数, 取关数, 错误
func (s *UserService) SyncIncremental() (int, int, error) {
	// 1. 获取微信侧所有 OpenID（1 次 API 调用）
	nextOpenID := ""
	activeOpenIDs := make(map[string]bool)
	pages := 0

	for {
		pages++
		if pages > maxUserPages {
			return 0, 0, fmt.Errorf("exceeded max pages %d", maxUserPages)
		}

		userList, err := s.GetUserList(nextOpenID)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to get user list: %w", err)
		}

		if len(userList.Data.OpenID) == 0 {
			break
		}
		for _, oid := range userList.Data.OpenID {
			activeOpenIDs[oid] = true
		}

		if userList.NextOpenID == "" || userList.NextOpenID == nextOpenID {
			break
		}
		nextOpenID = userList.NextOpenID
	}

	// 2. 查询本地已有的 OpenID（仅查 openid 字段，高效）
	o := database.GetORM()
	if o == nil {
		return 0, 0, fmt.Errorf("database not available")
	}

	var localOpenIDList orm.ParamsList
	if _, err := o.QueryTable(new(models.WechatUserInfo)).ValuesFlat(&localOpenIDList, "openid"); err != nil {
		return 0, 0, fmt.Errorf("failed to query local openids: %w", err)
	}

	localOpenIDs := make(map[string]bool, len(localOpenIDList))
	for _, oid := range localOpenIDList {
		if str, ok := oid.(string); ok {
			localOpenIDs[str] = true
		}
	}

	// 3. 找出新增用户（在微信列表中但不在本地数据库）
	var newOpenIDs []string
	for oid := range activeOpenIDs {
		if !localOpenIDs[oid] {
			newOpenIDs = append(newOpenIDs, oid)
		}
	}

	// 4. 分批获取新增用户的详细信息
	newCount := 0
	batchSize := 100
	for i := 0; i < len(newOpenIDs); i += batchSize {
		end := i + batchSize
		if end > len(newOpenIDs) {
			end = len(newOpenIDs)
		}
		batch := newOpenIDs[i:end]

		userInfos, err := s.BatchGetUserInfo(batch)
		if err != nil {
			log.Warn("[USER] SyncIncremental: BatchGetUserInfo failed for batch [%d,%d): %v", i, end, err)
			continue
		}

		for _, info := range userInfos {
			if err := s.saveUserToLocal(&info); err != nil {
				log.Warn("[USER] SyncIncremental: save failed for openid=%s error=%v", info.OpenID, err)
				continue
			}
			newCount++
		}
	}

	// 5. 标记已取关的用户（DB 中有但微信列表中已不存在）
	unsubCount := s.markUnsubscribedUsers(activeOpenIDs)

	apiCalls := 1 + (len(newOpenIDs)+batchSize-1)/batchSize // 1 次 get + N 次 batchget
	log.Info("[USER] SyncIncremental completed: new=%d unsubscribed=%d api_calls=%d",
		newCount, unsubCount, apiCalls)
	return newCount, unsubCount, nil
}

// markUnsubscribedUsers 将不在本次活跃列表中的用户标记为取关
func (s *UserService) markUnsubscribedUsers(activeOpenIDs map[string]bool) int {
	o := database.GetORM()
	if o == nil {
		return 0
	}

	// 查询所有已关注用户
	var subscribedUsers []models.WechatUserInfo
	if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).All(&subscribedUsers); err != nil {
		log.Error("[USER] markUnsubscribedUsers: failed to query subscribed users: %v", err)
		return 0
	}

	count := 0
	nowUnix := time.Now().Unix()
	todayStr := utils.LocalTodayStr()
	var invalidateOpenIDs []string

	for _, user := range subscribedUsers {
		if activeOpenIDs[user.OpenID] {
			continue
		}
		// 事务：更新取关状态 + 清理标签关系，保证每个用户的原子性
		if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
			if _, err := txOrm.QueryTable(new(models.WechatUserInfo)).Filter("id", user.ID).Update(orm.Params{
				"subscribe_status": 0,
				"unsubscribe_time": nowUnix,
				"updated_at":       time.Now(),
			}); err != nil {
				return fmt.Errorf("failed to update %s: %w", user.OpenID, err)
			}
			if _, err := txOrm.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id", user.ID).Delete(); err != nil {
				log.Warn("[USER] markUnsubscribedUsers: failed to clean tag relations for %s: %v", user.OpenID, err)
			}
			return nil
		}); err != nil {
			log.Warn("[USER] markUnsubscribedUsers: %v", err)
			continue
		}

		// 收集失效用户 OpenID，稍后统一批量失效（避免 per-user goroutine 堆积）
		invalidateOpenIDs = append(invalidateOpenIDs, user.OpenID)

		count++
	}

	// 追踪每日取关数
	if count > 0 {
		s.upsertDailyStat(todayStr, 0, int64(count))
	}

	// 批量失效缓存（避免 per-user goroutine 堆积）
	go cache.BatchInvalidateWechatUserCache(invalidateOpenIDs)

	return count
}

// saveUserToLocal 保存用户信息到数据库，并同步写入 Redis 缓存
func (s *UserService) saveUserToLocal(info *UserInfoResp) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	unsubscribeTime := int64(0)
	if info.Subscribe == 0 {
		unsubscribeTime = time.Now().Unix()
	}

	var existing models.WechatUserInfo
	err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", info.OpenID).One(&existing)
	isNewUser := err == orm.ErrNoRows

	var user *models.WechatUserInfo
	if isNewUser {
		u, saveErr := s.saveNewUser(info, unsubscribeTime, o)
		if saveErr != nil {
			return saveErr
		}
		user = u
	} else {
		if err := s.updateExistingUser(&existing, info, unsubscribeTime, o); err != nil {
			return err
		}
		user = &existing
	}

	// 写入 Redis 缓存（同步写，必须在标签同步之前；失败视为未保存成功）
	if user != nil {
		if err := cache.CacheWechatUser(info.OpenID, user); err != nil {
			return fmt.Errorf("cache write failed for %s: %w", info.OpenID, err)
		}
	}

	// 同步标签关系（异步，不阻塞主流程。BatchGetUserInfo 不返回 tagid_list，需单独获取）
	openidCopy := info.OpenID
	tagIDListCopy := info.TagIDList
	go func() {
		tagIDs := tagIDListCopy
		if len(tagIDs) == 0 {
			var fetchErr error
			tagIDs, fetchErr = s.GetUserTagIDs(openidCopy)
			if fetchErr != nil {
				log.Warn("[USER] saveUserToLocal: async failed to get user tags | openid=%s error=%v", openidCopy, fetchErr)
				return
			}
		}
		if len(tagIDs) > 0 {
			if syncErr := s.syncUserTagRelations(openidCopy, tagIDs); syncErr != nil {
				log.Warn("[USER] saveUserToLocal: async failed to sync tag relations | openid=%s error=%v", openidCopy, syncErr)
			}
		}
	}()

	// 更新统计（仅新增用户或状态变化时）
	todayStr := utils.LocalTodayStr()
	if isNewUser && info.Subscribe == 1 {
		s.upsertDailyStat(todayStr, 1, 0)
	}
	if info.Subscribe == 0 {
		s.upsertDailyStat(todayStr, 0, 1)
	}

	return nil
}

// saveNewUser 插入新用户记录，返回保存后的用户对象
func (s *UserService) saveNewUser(info *UserInfoResp, unsubscribeTime int64, o orm.Ormer) (*models.WechatUserInfo, error) {
	user := &models.WechatUserInfo{
		OpenID:          info.OpenID,
		UnionID:         info.UnionID,
		AppID:           wechat_core.GetWechatAPIClient().AppID(),
		SubscribeStatus: int8(info.Subscribe),
		SubscribeTime:   info.SubscribeTime,
		UnsubscribeTime: unsubscribeTime,
		Remark:          info.Remark,
		Source:          info.SubscribeScene,
		QrScene:         int64(info.QrScene),
		QrSceneStr:      info.QrSceneStr,
		Language:        info.Language,
	}
	if _, err := o.Insert(user); err != nil {
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}
	return user, nil
}

// updateExistingUser 更新已有用户记录（保留原有的黑名单状态）
func (s *UserService) updateExistingUser(existing *models.WechatUserInfo, info *UserInfoResp, unsubscribeTime int64, o orm.Ormer) error {
	// 保护退订状态不被过期 API 数据覆盖
	// 场景：退订事件处理器的 stub（subscribe_status=0）先写入，随后 syncUserOnSubscribe
	// 的 API 返回过期的 subscribe=1（API 调用在退订前完成）。
	// 通过时间比较区分"过期数据"和"重新关注"：
	//   - info.SubscribeTime < existing.UnsubscribeTime → 过期数据，保持 0
	//   - info.SubscribeTime > existing.UnsubscribeTime → 重新关注，正常更新为 1
	subscribeStatus := info.Subscribe
	effectiveUnsubscribeTime := unsubscribeTime
	if info.Subscribe == 1 && existing.SubscribeStatus == 0 && existing.UnsubscribeTime > 0 {
		if info.SubscribeTime < existing.UnsubscribeTime {
			log.Info("[USER] updateExistingUser: preserve subscribe_status=0 for %s (stale API data, subscribe_time=%d < unsubscribe_time=%d)",
				info.OpenID, info.SubscribeTime, existing.UnsubscribeTime)
			subscribeStatus = 0
			// 保留已有的取关时间戳，避免被 unsubscribeTime（此时为 0）覆盖
			effectiveUnsubscribeTime = existing.UnsubscribeTime
		}
	}

	if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("id", existing.ID).Update(orm.Params{
		"unionid":          info.UnionID,
		"appid":            wechat_core.GetWechatAPIClient().AppID(),
		"subscribe_status": subscribeStatus,
		"subscribe_time":   info.SubscribeTime,
		"unsubscribe_time": effectiveUnsubscribeTime,
		"remark":           info.Remark,
		"blacklist_status": existing.BlacklistStatus,
		"source":           info.SubscribeScene,
		"qr_scene":         info.QrScene,
		"qr_scene_str":     info.QrSceneStr,
		"language":         info.Language,
		"updated_at":       time.Now(),
	}); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// 同步更新 in-memory 字段，供调用方读缓存使用
	existing.UnionID = info.UnionID
	existing.AppID = wechat_core.GetWechatAPIClient().AppID()
	existing.SubscribeStatus = int8(subscribeStatus)
	existing.SubscribeTime = info.SubscribeTime
	existing.UnsubscribeTime = effectiveUnsubscribeTime
	existing.Remark = info.Remark
	existing.Source = info.SubscribeScene
	existing.QrScene = int64(info.QrScene)
	existing.QrSceneStr = info.QrSceneStr
	existing.Language = info.Language
	return nil
}

// SyncUserOnSubscribe 处理用户关注事件：优先从微信 API 获取完整信息，失败则回退保存基本字段
// 这是增量同步的核心入口，每次关注事件仅消耗 1 次微信 API 调用
func (s *UserService) SyncUserOnSubscribe(openid string) error {
	info, err := s.GetUserInfo(openid)
	if err != nil {
		log.Warn("[USER] SyncUserOnSubscribe: GetUserInfo failed for openid=%s error=%v, saving fallback", openid, err)
		return s.saveSubscribeFallback(openid)
	}
	return s.saveUserToLocal(info)
}

// saveSubscribeFallback 当微信 API 不可用时，保存基本关注信息
func (s *UserService) saveSubscribeFallback(openid string) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}
	now := time.Now()
	nowUnix := now.Unix()
	todayStr := utils.LocalTodayStr()

	var existing models.WechatUserInfo
	err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&existing)
	if err == nil {
		// 已有退订 stub（subscribe_status=0）时，回退写入不应覆盖退订状态
		// 场景：updateUserUnsubscribeStatus 先创建了 stub，随后 GetUserInfo 失败走到此回退路径
		if existing.SubscribeStatus == 0 {
			log.Info("[USER] saveSubscribeFallback: preserve subscribe_status=0 for %s (stub exists from unsubscribe event)", openid)
			return nil
		}
		_, err = o.QueryTable(new(models.WechatUserInfo)).Filter("id", existing.ID).Update(orm.Params{
			"subscribe_status": 1,
			"subscribe_time":   nowUnix,
			"updated_at":       now,
		})
		if err == nil {
			go cache.InvalidateWechatUserCache(openid)
		}
		return err
	} else if err == orm.ErrNoRows {
		_, err = o.Insert(&models.WechatUserInfo{
			OpenID:          openid,
			SubscribeStatus: 1,
			SubscribeTime:   nowUnix,
		})
		if err == nil {
			s.upsertDailyStat(todayStr, 1, 0)
		}
		return err
	}
	return err
}

// syncUserTagRelations 同步用户的标签关系（事务保护：先删后插，任一失败回滚）
func (s *UserService) syncUserTagRelations(openid string, tagIDList []int) error {
	o := database.GetORM()
	if o == nil {
		return nil
	}

	// 获取用户 ID
	var user models.WechatUserInfo
	if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
		return err
	}

	// 事务保护：先删后插，中间失败自动回滚，避免丢失标签关系
	txOrm, err := o.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	if _, err := txOrm.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id", user.ID).Delete(); err != nil {
		_ = txOrm.Rollback()
		return fmt.Errorf("failed to delete old tag relations: %w", err)
	}

	now := time.Now()
	for _, tagID := range tagIDList {
		rel := &models.WechatUserTagRelation{
			UserID:    user.ID,
			TagID:     int64(tagID),
			CreatedAt: now,
		}
		if _, err := txOrm.Insert(rel); err != nil {
			_ = txOrm.Rollback()
			log.Warn("[USER] syncUserTagRelations: failed to insert relation | user_id=%d tag_id=%d error=%v", user.ID, tagID, err)
			return fmt.Errorf("failed to insert tag relation: %w", err)
		}
	}

	if err := txOrm.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// upsertDailyStat 更新每日统计（插入或更新）
// 委托共享函数 UpsertDailyStat 实现，避免与 mq 模块重复
func (s *UserService) upsertDailyStat(date string, newCount, unsubCount int64) {
	UpsertDailyStat(date, newCount, unsubCount)
}

// ============================================================
// 黑名单操作
// ============================================================

// GetUserBlacklist 从微信 API 获取黑名单列表
func (s *UserService) GetUserBlacklist(nextOpenID string) (*BlacklistPage, error) {
	reqBody := map[string]string{"next_openid": nextOpenID}
	if nextOpenID == "" {
		reqBody = map[string]string{}
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/members/getblacklist",
		jsonData,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get blacklist: %w", err)
	}

	var page BlacklistPage
	if err := json.Unmarshal(resp, &page); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &page, nil
}

// getUserBlacklistPage 获取单页黑名单（供同步用，外部不需要调用）
func (s *UserService) getUserBlacklistPage(nextOpenID string) (*BlacklistPage, error) {
	return s.GetUserBlacklist(nextOpenID)
}

// SyncBlacklistToLocal 从微信拉取全量黑名单并同步到数据库
func (s *UserService) SyncBlacklistToLocal() SyncBlacklistResult {
	o := database.GetORM()
	if o == nil {
		return SyncBlacklistResult{}
	}

	// 1. 从微信循环拉取全量黑名单
	wechatBlacklist := make(map[string]bool)
	nextOpenID := ""
	pages := 0
	for {
		pages++
		if pages > maxBlacklistPages {
			log.Error("[USER] SyncBlacklistToLocal: exceeded max pages: %d", maxBlacklistPages)
			return SyncBlacklistResult{}
		}

		page, err := s.getUserBlacklistPage(nextOpenID)
		if err != nil {
			log.Warn("[USER] SyncBlacklistToLocal: error fetching page: %v", err)
			return SyncBlacklistResult{}
		}

		if page.Count == 0 || len(page.Data.OpenIDs) == 0 {
			break
		}

		for _, oid := range page.Data.OpenIDs {
			wechatBlacklist[oid] = true
		}

		if page.NextOpenID == "" || page.NextOpenID == nextOpenID {
			break
		}
		nextOpenID = page.NextOpenID
	}

	// 2. 获取本地当前黑名单用户
	var localBlacklistUsers []models.WechatUserInfo
	totalLocal := 0
	if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("blacklist_status", 1).All(&localBlacklistUsers); err != nil {
		log.Warn("[USER] SyncBlacklistToLocal: failed to get local blacklist: %v", err)
		localBlacklistUsers = []models.WechatUserInfo{}
	}
	totalLocal = len(localBlacklistUsers)

	localBlacklistSet := make(map[string]bool)
	for _, u := range localBlacklistUsers {
		localBlacklistSet[u.OpenID] = true
	}

	// 3. 计算差异并批量更新
	updated := 0
	var affectedOpenIDs []string

	// 新增拉黑：微信有、本地无
	for oid := range wechatBlacklist {
		if !localBlacklistSet[oid] {
			if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", oid).Update(orm.Params{
				"blacklist_status": 1,
				"updated_at":       time.Now(),
			}); err != nil {
				log.Warn("[USER] SyncBlacklistToLocal: failed to add %s: %v", oid, err)
				continue
			}
			affectedOpenIDs = append(affectedOpenIDs, oid)
			updated++
		}
	}

	// 取消拉黑：本地有、微信无
	for oid := range localBlacklistSet {
		if !wechatBlacklist[oid] {
			if _, err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", oid).Update(orm.Params{
				"blacklist_status": 0,
				"updated_at":       time.Now(),
			}); err != nil {
				log.Warn("[USER] SyncBlacklistToLocal: failed to remove %s: %v", oid, err)
				continue
			}
			affectedOpenIDs = append(affectedOpenIDs, oid)
			updated++
		}
	}

	// 失效受影响用户的 Redis 缓存
	go cache.BatchInvalidateWechatUserCache(affectedOpenIDs)

	totalWechat := len(wechatBlacklist)
	log.Info("[USER] SyncBlacklistToLocal: completed, %d users updated (wechat=%d local=%d)", updated, totalWechat, totalLocal)
	return SyncBlacklistResult{
		Updated:     updated,
		TotalWechat: totalWechat,
		TotalLocal:  totalLocal,
	}
}

// GetBlacklistUsersFromLocal 从数据库获取黑名单用户列表（分页）
func (s *UserService) GetBlacklistUsersFromLocal(page, pageSize int, keyword string) ([]models.WechatUserInfo, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(new(models.WechatUserInfo)).Filter("blacklist_status", 1)

	// 关键词过滤
	if keyword != "" {
		qs = qs.Filter("openid__icontains", keyword)
	}

	total, err := qs.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count blacklist: %w", err)
	}

	offset := (page - 1) * pageSize
	var users []models.WechatUserInfo
	if _, err := qs.OrderBy("-subscribe_time").Offset(offset).Limit(pageSize).All(&users); err != nil {
		return nil, 0, fmt.Errorf("failed to query blacklist: %w", err)
	}

	if users == nil {
		users = []models.WechatUserInfo{}
	}

	// 批量填充每个用户的标签信息（一次查询替代 N 次单用户查询）
	s.batchFillTagIDList(users)

	return users, total, nil
}

// BatchBlacklist 批量拉黑用户
func (s *UserService) BatchBlacklist(openids []string) error {
	if len(openids) == 0 {
		return fmt.Errorf("openids is empty")
	}

	reqBody := map[string][]string{"openid_list": openids}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/members/batchblacklist",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("failed to batch blacklist: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "批量拉黑用户")
	}

	// 事务：批量更新本地 DB 状态，保证多条更新的原子性
	if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		for _, oid := range openids {
			if _, err := txOrm.QueryTable(new(models.WechatUserInfo)).Filter("openid", oid).Update(orm.Params{
				"blacklist_status": 1,
				"updated_at":       time.Now(),
			}); err != nil {
				return fmt.Errorf("failed to update local status for %s: %w", oid, err)
			}
		}
		return nil
	}); err != nil {
		log.Warn("[USER] BatchBlacklist: transaction failed: %v", err)
		return err
	}

	return nil
}

// BatchUnblacklist 批量取消拉黑用户
func (s *UserService) BatchUnblacklist(openids []string) error {
	if len(openids) == 0 {
		return fmt.Errorf("openids is empty")
	}

	reqBody := map[string][]string{"openid_list": openids}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/members/batchunblacklist",
		jsonData,
	)
	if err != nil {
		return fmt.Errorf("failed to batch unblacklist: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "批量取消拉黑")
	}

	// 事务：批量更新本地 DB 状态，保证多条更新的原子性
	if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		for _, oid := range openids {
			if _, err := txOrm.QueryTable(new(models.WechatUserInfo)).Filter("openid", oid).Update(orm.Params{
				"blacklist_status": 0,
				"updated_at":       time.Now(),
			}); err != nil {
				return fmt.Errorf("failed to update local status for %s: %w", oid, err)
			}
		}
		return nil
	}); err != nil {
		log.Warn("[USER] BatchUnblacklist: transaction failed: %v", err)
		return err
	}

	return nil
}

// ToggleBlacklistStatus 切换黑名单状态（0↔1）
func (s *UserService) ToggleBlacklistStatus(openid string) (int8, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	var user models.WechatUserInfo
	if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
		return 0, fmt.Errorf("user not found: %w", err)
	}

	newStatus := int8(1)
	if user.BlacklistStatus == 1 {
		newStatus = 0
	}

	// 先调用微信 API
	if newStatus == 1 {
		if err := s.BatchBlacklist([]string{openid}); err != nil {
			return 0, fmt.Errorf("wechat batchblacklist failed: %w", err)
		}
	} else {
		if err := s.BatchUnblacklist([]string{openid}); err != nil {
			return 0, fmt.Errorf("wechat batchunblacklist failed: %w", err)
		}
	}

	return newStatus, nil
}

// ============================================================
// 标签操作（同步双写：先微信后本地）
// ============================================================

// TagService 标签服务
type TagService struct{}

// GetTags 获取标签列表（从本地数据库）
func (s *TagService) GetTags() ([]TagInfo, error) {
	localTags, err := s.GetLocalTags()
	if err != nil {
		return nil, err
	}

	result := make([]TagInfo, len(localTags))
	for i, tag := range localTags {
		result[i] = TagInfo{
			ID:    int(tag.TagID),
			Name:  tag.Name,
			Count: tag.Count,
		}
	}

	return result, nil
}

// GetLocalTags 获取本地标签列表
func (s *TagService) GetLocalTags() ([]models.WechatUserTag, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var tags []models.WechatUserTag
	if _, err := o.QueryTable(new(models.WechatUserTag)).All(&tags); err != nil {
		return nil, fmt.Errorf("failed to query tags: %w", err)
	}

	// DB 为空 → 从微信拉取全量标签
	if len(tags) == 0 {
		syncCount, syncErr := s.SyncTagsFromWechat()
		if syncErr != nil {
			log.Warn("[TAG] GetLocalTags: DB empty and WeChat sync failed | error=%v", syncErr)
			return []models.WechatUserTag{}, nil
		}
		log.Info("[TAG] GetLocalTags: DB was empty, synced %d tags from WeChat", syncCount)
		if _, err := o.QueryTable(new(models.WechatUserTag)).All(&tags); err != nil {
			return []models.WechatUserTag{}, nil
		}
	}

	// 过滤系统标签（id < 100），防止历史脏数据
	filtered := make([]models.WechatUserTag, 0, len(tags))
	for _, tag := range tags {
		if isSystemTag(int(tag.TagID)) {
			continue
		}
		filtered = append(filtered, tag)
	}

	return filtered, nil
}

// CreateTag 创建标签（同步双写：先微信后本地）
func (s *TagService) CreateTag(name string) (*TagInfo, error) {
	// 1. 参数校验
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("tag name is required")
	}
	if len([]rune(name)) > 30 {
		return nil, fmt.Errorf("tag name exceeds 30 characters")
	}

	// 2. 先调用微信API创建
	reqBody := map[string]interface{}{
		"tag": map[string]string{"name": name},
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/create",
		jsonData,
	)
	if err != nil {
		// 微信错误码友好提示
		if apiErr, ok := err.(*wechat_core.WechatAPIError); ok {
			switch apiErr.ErrCode {
			case 45157:
				return nil, fmt.Errorf("标签 \"%s\" 已存在，请使用其他名称", name)
			case 40032:
				return nil, fmt.Errorf("标签数量已达上限（最多 %d 个），无法继续创建", 100)
			}
		}
		// 微信API不可用时降级：仅创建本地标签
		log.Warn("[TAG] CreateTag: wechat API failed, creating local tag only | error=%v", err)
		return s.createLocalTag(name)
	}

	var result struct {
		Tag TagInfo `json:"tag"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// 3. 同步写入 DB
	if err := s.saveTagToDB(int64(result.Tag.ID), result.Tag.Name, result.Tag.Count); err != nil {
		log.Warn("[TAG] CreateTag: failed to save to DB | tag_id=%d error=%v", result.Tag.ID, err)
	}

	log.Info("[TAG] CreateTag: success | tag_id=%d name=%s", result.Tag.ID, result.Tag.Name)
	return &result.Tag, nil
}

// createLocalTag 仅创建本地标签（微信API不可用时的降级方案）
// 使用重试机制规避并发时 tag_id 唯一约束冲突（TOCTOU 竞态条件）
func (s *TagService) createLocalTag(name string) (*TagInfo, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	const maxRetries = 3
	var tag *models.WechatUserTag
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		// 生成一个负数的本地 tag_id 以避免与微信标签 ID 冲突
		// 每次重试重新读取，避免并发写入导致唯一约束冲突
		var minTag models.WechatUserTag
		err := o.QueryTable(new(models.WechatUserTag)).OrderBy("tag_id").Limit(1).One(&minTag)
		localTagID := int64(-1)
		if err == nil && minTag.TagID < 0 {
			localTagID = minTag.TagID - 1
		}

		tag = &models.WechatUserTag{
			TagID: localTagID,
			Name:  name,
		}
		if _, err := o.Insert(tag); err != nil {
			lastErr = err
			continue // 重试（极大概率是并发导致的唯一约束冲突）
		}

		log.Info("[TAG] CreateLocalTag: success | tag_id=%d name=%s", tag.TagID, tag.Name)
		return &TagInfo{
			ID:   int(tag.TagID),
			Name: tag.Name,
		}, nil
	}

	return nil, fmt.Errorf("failed to save local tag after %d retries: %w", maxRetries, lastErr)
}

// saveTagToDB 保存标签到数据库
func (s *TagService) saveTagToDB(tagID int64, name string, count int) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	var existing models.WechatUserTag
	err := o.QueryTable(new(models.WechatUserTag)).Filter("tag_id", tagID).One(&existing)
	if err == orm.ErrNoRows {
		// 新增
		tag := &models.WechatUserTag{
			TagID: tagID,
			Name:  name,
			Count: count,
		}
		_, err = o.Insert(tag)
	} else if err == nil {
		// 更新
		_, err = o.QueryTable(new(models.WechatUserTag)).Filter("id", existing.ID).Update(orm.Params{
			"name":       name,
			"count":      count,
			"updated_at": time.Now(),
		})
	}
	return err
}

// DeleteTag 删除标签（同步双写：先微信后本地）
func (s *TagService) DeleteTag(tagID int) error {
	// 0. 系统标签不可删除
	if isSystemTag(tagID) {
		return fmt.Errorf("系统预置标签不可删除")
	}

	// 1. 先调用微信API删除
	reqBody := map[string]interface{}{
		"tag": map[string]int{"id": tagID},
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/delete",
		jsonData,
	)
	if err != nil {
		if apiErr, ok := err.(*wechat_core.WechatAPIError); ok {
			switch apiErr.ErrCode {
			case 45159:
				return fmt.Errorf("标签 %d 不存在或已被删除", tagID)
			}
		}
		return fmt.Errorf("failed to delete tag on wechat: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "删除微信标签")
	}

	// 2. 从 DB 删除
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}
	if _, err := o.QueryTable(new(models.WechatUserTag)).Filter("tag_id", tagID).Delete(); err != nil {
		log.Warn("[TAG] DeleteTag: failed to delete from DB | tag_id=%d error=%v", tagID, err)
	}
	// 同时删除关联关系
	if _, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("tag_id", tagID).Delete(); err != nil {
		log.Warn("[TAG] DeleteTag: failed to delete relations | tag_id=%d error=%v", tagID, err)
	}

	log.Info("[TAG] DeleteTag: success | tag_id=%d", tagID)
	return nil
}

// UpdateTag 更新标签名称（同步双写：先微信后本地）
func (s *TagService) UpdateTag(tagID int, name string) error {
	// 0. 系统标签不可修改
	if isSystemTag(tagID) {
		return fmt.Errorf("系统预置标签不可修改")
	}

	// 1. 参数校验
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("tag name is required")
	}
	if len([]rune(name)) > 30 {
		return fmt.Errorf("tag name exceeds 30 characters")
	}

	// 2. 先调用微信API更新
	reqBody := map[string]interface{}{
		"tag": map[string]interface{}{"id": tagID, "name": name},
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/update",
		jsonData,
	)
	if err != nil {
		if apiErr, ok := err.(*wechat_core.WechatAPIError); ok {
			switch apiErr.ErrCode {
			case 45159:
				return fmt.Errorf("标签 %d 不存在，无法更新", tagID)
			case 45157:
				return fmt.Errorf("标签 \"%s\" 已存在，请使用其他名称", name)
			}
		}
		return fmt.Errorf("failed to update tag on wechat: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "更新微信标签")
	}

	// 3. 同步更新 DB
	if err := s.saveTagToDB(int64(tagID), name, 0); err != nil {
		log.Warn("[TAG] UpdateTag: failed to save to DB | tag_id=%d error=%v", tagID, err)
	}

	log.Info("[TAG] UpdateTag: success | tag_id=%d name=%s", tagID, name)
	return nil
}

// GetTagUsers 获取标签下用户列表（从微信API）
func (s *TagService) GetTagUsers(tagID int, nextOpenID string) ([]string, string, error) {
	reqBody := map[string]interface{}{
		"tagid":       tagID,
		"next_openid": nextOpenID,
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/user/tag/get",
		jsonData,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get tag users: %w", err)
	}

	var result struct {
		Count      int      `json:"count"`
		Data       UserData `json:"data"`
		NextOpenID string   `json:"next_openid"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, "", fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Data.OpenID, result.NextOpenID, nil
}

// BatchTagUsers 批量打标签（同步双写：先校验本地用户存在性，再调用微信 API 后写 DB）
func (s *TagService) BatchTagUsers(openids []string, tagID int) error {
	if len(openids) == 0 {
		return fmt.Errorf("openids is empty")
	}
	if len(openids) > MaxBatchSize {
		return fmt.Errorf("openids exceeds limit of %d per request", MaxBatchSize)
	}

	// 1. 校验本地用户存在性（避免无效 openid 浪费微信 API 调用）
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	var invalidOpenIDs []string
	validOpenIDs := make([]string, 0, len(openids))
	for _, openid := range openids {
		var user models.WechatUserInfo
		if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
			invalidOpenIDs = append(invalidOpenIDs, openid)
			continue
		}
		validOpenIDs = append(validOpenIDs, openid)
	}

	if len(invalidOpenIDs) > 0 {
		log.Warn("[TAG] BatchTagUsers: skipping invalid openids | count=%d openids=%v", len(invalidOpenIDs), invalidOpenIDs)
	}

	if len(validOpenIDs) == 0 {
		return fmt.Errorf("所有 openid 在本地数据库中均不存在，无法打标签")
	}

	// 2. 调用微信 API 打标签
	reqBody := map[string]interface{}{
		"openid_list": validOpenIDs,
		"tagid":       tagID,
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/members/batchtagging",
		jsonData,
	)
	if err != nil {
		if apiErr, ok := err.(*wechat_core.WechatAPIError); ok {
			switch apiErr.ErrCode {
			case 45159:
				return fmt.Errorf("标签 %d 不存在，请先创建标签", tagID)
			case 40003:
				return fmt.Errorf("存在无效的 openid，请检查用户是否已关注公众号")
			case -1:
				return fmt.Errorf("标签 %d 不支持此操作（可能是系统预设标签，请使用自定义标签）", tagID)
			}
		}
		return fmt.Errorf("failed to batch tag users: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		switch result.ErrCode {
		case 45159:
			return fmt.Errorf("标签 %d 不存在，请先创建标签", tagID)
		case 40003:
			return fmt.Errorf("存在无效的 openid，请检查用户是否已关注公众号")
		case -1:
			return fmt.Errorf("标签 %d 不支持此操作（可能是系统预设标签，请使用自定义标签）", tagID)
		}
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "批量打标签")
	}

	// 3. 同步写入 DB 关系（事务保护，只写校验通过的 openid）
	now := time.Now()
	txOrm, txErr := o.Begin()
	if txErr != nil {
		return fmt.Errorf("failed to begin transaction: %w", txErr)
	}
	for _, openid := range validOpenIDs {
		var user models.WechatUserInfo
		if err := txOrm.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
			_ = txOrm.Rollback()
			return fmt.Errorf("failed to find user %s: %w", openid, err)
		}
		rel := &models.WechatUserTagRelation{
			UserID:    user.ID,
			TagID:     int64(tagID),
			CreatedAt: now,
		}
		if _, err := txOrm.Insert(rel); err != nil {
			_ = txOrm.Rollback()
			log.Warn("[TAG] BatchTagUsers: failed to insert relation | user_id=%d tag_id=%d error=%v", user.ID, tagID, err)
			return fmt.Errorf("failed to insert tag relation: %w", err)
		}
	}
	if err := txOrm.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// 更新标签计数
	s.updateTagUserCount(int64(tagID))

	log.Info("[TAG] BatchTagUsers: success | tag_id=%d total=%d invalid=%d", tagID, len(openids), len(invalidOpenIDs))
	return nil
}

// BatchUntagUsers 批量取消标签（同步双写：先微信后本地）
func (s *TagService) BatchUntagUsers(openids []string, tagID int) error {
	if len(openids) == 0 {
		return fmt.Errorf("openids is empty")
	}
	if len(openids) > MaxBatchSize {
		return fmt.Errorf("openids exceeds limit of %d per request", MaxBatchSize)
	}

	// 1. 调用微信API取消标签
	reqBody := map[string]interface{}{
		"openid_list": openids,
		"tagid":       tagID,
	}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/members/batchuntagging",
		jsonData,
	)
	// 本地 DB 清理（无论微信 API 是否成功，都尝试清理本地标签关系）
	cleanLocalRelations := func() {
		o := database.GetORM()
		if o == nil {
			return
		}
		for _, openid := range openids {
			var user models.WechatUserInfo
			if err := o.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
				continue
			}
			if _, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("user_id", user.ID).Filter("tag_id", tagID).Delete(); err != nil {
				log.Warn("[TAG] BatchUntagUsers: failed to delete relation | user_id=%d tag_id=%d error=%v", user.ID, tagID, err)
			}
		}
		s.updateTagUserCount(int64(tagID))
	}

	if err != nil {
		if apiErr, ok := err.(*wechat_core.WechatAPIError); ok {
			switch apiErr.ErrCode {
			case 45159:
				return fmt.Errorf("标签 %d 不存在", tagID)
			case 40003:
				// 用户已取消关注时，openid 对微信 API 变为无效。
				// 仍清理本地残留的标签关系并返回成功，避免脏数据。
				log.Warn("[TAG] BatchUntagUsers: invalid openid (user may have unfollowed), cleaning local relations | tag_id=%d", tagID)
				cleanLocalRelations()
				log.Info("[TAG] BatchUntagUsers: success (local only) | tag_id=%d count=%d", tagID, len(openids))
				return nil
			}
		}
		return fmt.Errorf("failed to batch untag users: %w", err)
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		// 40003 在 JSON 响应层也做同样处理
		if result.ErrCode == 40003 {
			log.Warn("[TAG] BatchUntagUsers: invalid openid (user may have unfollowed), cleaning local relations | tag_id=%d", tagID)
			cleanLocalRelations()
			log.Info("[TAG] BatchUntagUsers: success (local only) | tag_id=%d count=%d", tagID, len(openids))
			return nil
		}
		return dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "批量取消标签")
	}

	// 2. 同步删除 DB 关系
	cleanLocalRelations()

	log.Info("[TAG] BatchUntagUsers: success | tag_id=%d count=%d", tagID, len(openids))
	return nil
}

// updateTagUserCount 从关联表更新标签的用户计数
func (s *TagService) updateTagUserCount(tagID int64) {
	o := database.GetORM()
	if o == nil {
		return
	}

	count, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("tag_id", tagID).Count()
	if err != nil {
		log.Warn("[TAG] updateTagUserCount: failed to count | tag_id=%d error=%v", tagID, err)
		return
	}

	if _, err := o.QueryTable(new(models.WechatUserTag)).Filter("tag_id", tagID).Update(orm.Params{
		"count":      count,
		"updated_at": time.Now(),
	}); err != nil {
		log.Warn("[TAG] updateTagUserCount: failed to update | tag_id=%d error=%v", tagID, err)
	}
}

// ============================================================
// 定时全量同步（微信 → 本地）
// ============================================================

// getWechatTagsFromAPI 直接调用微信 API /cgi-bin/tags/get，返回实时标签列表（不含系统标签）
func (s *TagService) getWechatTagsFromAPI() ([]TagInfo, error) {
	resp, err := wechat_core.GetWechatAPIClient().WechatHTTPPost(
		"https://api.weixin.qq.com/cgi-bin/tags/get",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags from wechat: %w", err)
	}

	var result struct {
		Tags []TagInfo `json:"tags"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// 过滤系统标签（id < 100），它们不可管理
	filtered := make([]TagInfo, 0, len(result.Tags))
	for _, tag := range result.Tags {
		if isSystemTag(tag.ID) {
			continue
		}
		filtered = append(filtered, tag)
	}

	return filtered, nil
}

// SyncTagsFromWechat 从微信拉取标签到数据库（全量同步）
func (s *TagService) SyncTagsFromWechat() (int, error) {
	wxTags, err := s.getWechatTagsFromAPI()
	if err != nil {
		return 0, err
	}

	count := 0
	for _, tag := range wxTags {
		if err := s.saveTagToDB(int64(tag.ID), tag.Name, tag.Count); err != nil {
			log.Warn("[TAG] SyncTagsFromWechat: failed to save tag | tag_id=%d error=%v", tag.ID, err)
			continue
		}
		count++
	}

	log.Info("[TAG] SyncTagsFromWechat: completed | synced=%d", count)
	return count, nil
}

// SyncTagRelationsFromWechat 从微信拉取标签用户关系到数据库
func (s *TagService) SyncTagRelationsFromWechat(tagID int) (int, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	allOpenids := []string{}
	nextOpenID := ""

	for {
		openids, newNext, err := s.GetTagUsers(tagID, nextOpenID)
		if err != nil {
			return 0, fmt.Errorf("failed to get tag users from wechat: %w", err)
		}

		allOpenids = append(allOpenids, openids...)
		if newNext == "" {
			break
		}
		nextOpenID = newNext
	}

	if len(allOpenids) == 0 {
		return 0, nil
	}

	// 事务：先删除旧的标签关系，再插入新的标签关系，保证原子性
	count := 0
	if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		if _, err := txOrm.QueryTable(new(models.WechatUserTagRelation)).Filter("tag_id", tagID).Delete(); err != nil {
			return fmt.Errorf("failed to delete old relations | tag_id=%d: %w", tagID, err)
		}

		now := time.Now()
		for _, openid := range allOpenids {
			var user models.WechatUserInfo
			if err := txOrm.QueryTable(new(models.WechatUserInfo)).Filter("openid", openid).One(&user); err != nil {
				continue
			}
			rel := &models.WechatUserTagRelation{
				UserID:    user.ID,
				TagID:     int64(tagID),
				CreatedAt: now,
			}
			if _, err := txOrm.Insert(rel); err != nil {
				return fmt.Errorf("failed to insert relation for openid=%s: %w", openid, err)
			}
			count++
		}
		return nil
	}); err != nil {
		log.Warn("[TAG] SyncTagRelationsFromWechat: transaction failed | tag_id=%d error=%v", tagID, err)
		return 0, err
	}

	// 更新标签计数
	s.updateTagUserCount(int64(tagID))

	log.Info("[TAG] SyncTagRelationsFromWechat: completed | tag_id=%d synced=%d", tagID, count)
	return count, nil
}

// ReconcileTagData 对比微信 API 与本地 DB 的标签数据，清理孤儿记录并补充缺失标签
func (s *TagService) ReconcileTagData() (tagAdded, tagRemoved, relAdded, relRemoved int, err error) {
	o := database.GetORM()
	if o == nil {
		err = fmt.Errorf("database not available")
		return
	}

	// 1. 直接从微信 API 获取实时标签列表（而非本地缓存）
	wxTags, err := s.getWechatTagsFromAPI()
	if err != nil {
		err = fmt.Errorf("failed to get wechat tags: %w", err)
		return
	}

	wxTagMap := make(map[int]bool)
	for _, t := range wxTags {
		wxTagMap[t.ID] = true
	}

	// 2. 获取 DB 标签列表
	localTags, err := s.GetLocalTags()
	if err != nil {
		err = fmt.Errorf("failed to get local tags: %w", err)
		return
	}

	// 3. 检测 DB 有而微信没有的标签（微信已删除）
	for _, tag := range localTags {
		if !wxTagMap[int(tag.TagID)] {
			if _, delErr := o.QueryTable(new(models.WechatUserTag)).Filter("id", tag.ID).Delete(); delErr == nil {
				tagRemoved++
				log.Info("[TAG] ReconcileTagData: removed orphan tag | tag_id=%d name=%s", tag.TagID, tag.Name)
			}
		}
	}

	// 4. 同步微信新增的标签到 DB
	for _, wxTag := range wxTags {
		exists := false
		for _, localTag := range localTags {
			if localTag.TagID == int64(wxTag.ID) {
				exists = true
				break
			}
		}
		if !exists {
			if saveErr := s.saveTagToDB(int64(wxTag.ID), wxTag.Name, wxTag.Count); saveErr == nil {
				tagAdded++
				log.Info("[TAG] ReconcileTagData: added new tag | tag_id=%d name=%s", wxTag.ID, wxTag.Name)
			}
		}
	}

	// 5. 同步所有标签的用户关联关系（异步逐个标签拉取）
	for _, wxTag := range wxTags {
		synced, syncErr := s.SyncTagRelationsFromWechat(wxTag.ID)
		if syncErr != nil {
			log.Warn("[TAG] ReconcileTagData: failed to sync relations for tag | tag_id=%d error=%v", wxTag.ID, syncErr)
			continue
		}
		if synced > 0 {
			relAdded += synced
		}
	}

	log.Info("[TAG] ReconcileTagData: completed | tag_added=%d tag_removed=%d rel_synced=%d", tagAdded, tagRemoved, relAdded)
	return
}

// GetTagUserCount 获取标签下的用户数量（从关联表查询）
func (s *TagService) GetTagUserCount(tagID int) (int64, error) {
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	count, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("tag_id", tagID).Count()
	if err != nil {
		return 0, fmt.Errorf("failed to count tag users: %w", err)
	}
	return count, nil
}

// CheckTagBeforeDelete 检查标签是否可以被安全删除
func (s *TagService) CheckTagBeforeDelete(tagID int) (bool, int64, string) {
	var tag models.WechatUserTag
	o := database.GetORM()
	if o == nil {
		return false, 0, "database not available"
	}

	if err := o.QueryTable(new(models.WechatUserTag)).Filter("tag_id", tagID).One(&tag); err != nil {
		return false, 0, "tag not found"
	}

	count, err := s.GetTagUserCount(tagID)
	if err != nil {
		return false, 0, "failed to get user count"
	}

	if count > 0 {
		return false, count, fmt.Sprintf("tag has %d users, use force=true to delete with users", count)
	}

	return true, 0, ""
}

// GetTagUsersFromLocal 从数据库获取标签用户详情
func (s *TagService) GetTagUsersFromLocal(tagID int, offset, limit int) ([]TagUserDetail, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	// 检查标签是否存在
	count, err := o.QueryTable(new(models.WechatUserTag)).Filter("tag_id", tagID).Count()
	if err != nil || count == 0 {
		// DB 为空 → 从微信拉取用户关系
		syncCount, syncErr := s.SyncTagRelationsFromWechat(tagID)
		if syncErr != nil {
			log.Warn("[TAG] GetTagUsersFromLocal: tag %d not found and WeChat sync failed | error=%v", tagID, syncErr)
			return []TagUserDetail{}, 0, nil
		}
		if syncCount > 0 {
			log.Info("[TAG] GetTagUsersFromLocal: tag %d synced %d users from WeChat", tagID, syncCount)
		}
	}

	// 从关联表查询用户列表
	type RelationWithUser struct {
		models.WechatUserTagRelation
		User models.WechatUserInfo `orm:"rel(fk);column(user_id)"`
	}

	// 使用 raw SQL 或 ORM 查询来获取标签用户详情
	// 由于 Beego ORM 的关联查询较复杂，使用查询构建器
	var users []TagUserDetail

	// 查询总记录数
	total, err := o.QueryTable(new(models.WechatUserTagRelation)).Filter("tag_id", tagID).Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tag users: %w", err)
	}

	// 查询分页数据（JOIN 查询）
	// 注意：Beego ORM Raw().QueryRows() 按 ORM 命名规则匹配列名，
	// OpenID → open_i_d，SubscribeTime → subscribe_time，TaggedAt → tagged_at
	sql := `SELECT t.openid AS open_i_d, t.subscribe_status, t.subscribe_time, t.remark, r.created_at AS tagged_at
			FROM wechat_user_tag_relations r
			INNER JOIN wechat_user_info t ON t.id = r.user_id
			WHERE r.tag_id = ?
			ORDER BY r.created_at DESC
			LIMIT ? OFFSET ?`

	if _, err := o.Raw(sql, tagID, limit, offset).QueryRows(&users); err != nil {
		return nil, 0, fmt.Errorf("failed to query tag users: %w", err)
	}

	if users == nil {
		users = []TagUserDetail{}
	}
	return users, total, nil
}
