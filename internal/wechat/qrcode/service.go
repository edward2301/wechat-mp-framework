// Package qrcode 微信带参数二维码服务
package qrcode

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"
	"github.com/gomodule/redigo/redis"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/wechat_core"
)

// openIDRegex OpenID 格式校验
// 微信官方文档明确表示 OpenID 格式不做保证，不同开放平台账号的 OpenID 格式可能不同。
// 此处仅做基本非空和非法字符检测，不限制长度和字符集。
var openIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-@\.]{8,}$`)

// Redis key suffixes for QRCode module
const (
	suffixIDTicket       = "id:"              // wechat:qrcode:id:{id} → ticket (O(1) 反向索引)
	suffixTicketData     = "ticket:"          // wechat:qrcode:ticket:{ticket} → JSON
	suffixTickets        = "tickets"          // wechat:qrcode:tickets → SET 所有临时二维码 ticket
	suffixScanLog        = "scanlog:"         // wechat:qrcode:scanlog:{qrcode_id} → ZSet (score=时间戳, member=JSON)
	suffixUsedCount      = "used:"            // wechat:qrcode:used:{qrcode_id} → int (原子扫码计数)
	suffixStatsTempScans = "stats:temp_scans" // wechat:qrcode:stats:temp_scans → int (临时二维码全局扫码次数)
)

// ============================================================
// 微信带参数二维码管理服务
// 存储策略：临时二维码 → Redis（有 TTL 自动过期），永久二维码 → 仅 PostgreSQL
// ============================================================

// QRCodeType 二维码类型常量
const (
	QRCodeTypeTemp      = 1 // 临时二维码
	QRCodeTypePermanent = 2 // 永久二维码
)

// MaxPermanentQRCode 微信永久二维码数量上限
const MaxPermanentQRCode = 100000

// ActionName 场景类型常量
const (
	ActionNameQRScene         = "QR_SCENE"           // 临时二维码
	ActionNameQRLimitScene    = "QR_LIMIT_SCENE"     // 永久二维码-数字
	ActionNameQRLimitStrScene = "QR_LIMIT_STR_SCENE" // 永久二维码-字符串
)

// QRCodeResponse 微信API返回的二维码响应
type QRCodeResponse struct {
	Ticket        string `json:"ticket"`
	ExpireSeconds int    `json:"expire_seconds"`
	URL           string `json:"url"`
	ErrCode       int    `json:"errcode"`
	ErrMsg        string `json:"errmsg"`
}

// QRCodeResult 二维码创建结果
type QRCodeResult struct {
	Ticket        string         `json:"ticket"`
	URL           string         `json:"url"`
	ExpireSeconds int            `json:"expire_seconds"`
	ExpiresAt     int64          `json:"expires_at"`
	QRCode        *models.QRCode `json:"qr_code"`
}

var (
	qrcodeService     *QRCodeService
	qrcodeServiceOnce sync.Once
)

// init 在包初始化时注册 QRCode 回调到 wechat_core，
// 使事件处理器能在同步路径中校验二维码有效性并记录扫码行为（避免循环依赖）
func init() {
	wechat_core.RegisterQRCodeValidator(func(ticket string) (*models.QRCode, error) {
		return GetQRCodeService().GetQRCodeByTicket(ticket)
	})
	wechat_core.RegisterQRCodeScanHandler(func(qrCode *models.QRCode, openID string, eventType string) {
		svc := GetQRCodeService()
		_ = svc.MarkQRAsUsed(qrCode)
		_ = svc.RecordScanLogWithQR(qrCode, openID, eventType)
	})
}

// GetQRCodeService 获取二维码服务实例（线程安全）
func GetQRCodeService() *QRCodeService {
	qrcodeServiceOnce.Do(func() {
		qrcodeService = &QRCodeService{}
		// 临时二维码 ID 由 PostgreSQL SEQUENCE 持久化生成（不依赖 Redis），
		// 因此不再需要扫描 Redis 恢复 counter。仅恢复 stats:temp_scans 全局扫码计数器。
		qrcodeService.recoverTempScansStats()
	})
	return qrcodeService
}

// recoverTempScansStats 恢复 stats:temp_scans 全局扫码计数器（Redis 重启/FLUSHALL 丢失场景）
// 扫描现有临时二维码中的 used 计数器并求和。临时二维码 ID 由 PostgreSQL SEQUENCE 持久化生成，无需恢复。
func (s *QRCodeService) recoverTempScansStats() {
	conn := cache.GetRedisConn()
	if conn == nil {
		return
	}
	defer conn.Close()

	statsTempScansKey := cache.PrefixQRCode + suffixStatsTempScans
	if _, err := redis.Int64(conn.Do("GET", statsTempScansKey)); err == nil {
		return // stats 存在，无需恢复
	}

	setKey := cache.PrefixQRCode + suffixTickets
	ticketDataPrefix := cache.PrefixQRCode + suffixTicketData

	const maxScanned = 10000
	var scanned, totalUsedCount int64
	cursor := "0"
	for {
		reply, err := redis.Values(conn.Do("SSCAN", setKey, cursor, "COUNT", 200))
		if err != nil {
			return
		}
		if len(reply) != 2 {
			return
		}
		cursor, _ = redis.String(reply[0], nil)
		members, _ := redis.Strings(reply[1], nil)
		for _, ticket := range members {
			var qrCode models.QRCode
			jsonBytes, err := redis.Bytes(conn.Do("GET", ticketDataPrefix+ticket))
			if err != nil {
				continue
			}
			if json.Unmarshal(jsonBytes, &qrCode) == nil && qrCode.ID > 0 {
				usedKey := cache.PrefixQRCode + suffixUsedCount + strconv.FormatInt(qrCode.ID, 10)
				if v, err := redis.Int64(conn.Do("GET", usedKey)); err == nil {
					totalUsedCount += v
				}
			}
			scanned++
			if scanned >= maxScanned {
				break
			}
		}
		if cursor == "0" || scanned >= maxScanned {
			break
		}
	}

	if totalUsedCount > 0 {
		conn.Do("SET", statsTempScansKey, totalUsedCount)
		log.Info("QRCode: recovered stats:temp_scans to %d (scanned %d tickets)", totalUsedCount, scanned)
	}
}

// QRCodeService 二维码服务
type QRCodeService struct{}

// CreateTemporaryQRCode 创建临时二维码
func (s *QRCodeService) CreateTemporaryQRCode(sceneID int64, expireSeconds int, remark string) (*QRCodeResult, error) {
	// 参数验证
	if sceneID <= 0 {
		return nil, fmt.Errorf("scene_id must be positive")
	}
	if expireSeconds <= 0 || expireSeconds > 2592000 {
		return nil, fmt.Errorf("expire_seconds must be between 1 and 2592000")
	}

	// 构建请求
	actionInfo := map[string]interface{}{
		"scene": map[string]interface{}{
			"scene_id": sceneID,
		},
	}

	reqBody := map[string]interface{}{
		"expire_seconds": expireSeconds,
		"action_name":    ActionNameQRScene,
		"action_info":    actionInfo,
	}

	return s.createAndSaveQRCode(sceneID, "", ActionNameQRScene, QRCodeTypeTemp, expireSeconds, remark, reqBody)
}

// CreatePermanentQRCode 创建永久二维码(数字场景)
func (s *QRCodeService) CreatePermanentQRCode(sceneID int64, remark string) (*QRCodeResult, error) {
	// 参数验证
	if sceneID <= 0 || sceneID > 100000 {
		return nil, fmt.Errorf("scene_id must be between 1 and 100000")
	}

	// 构建请求
	actionInfo := map[string]interface{}{
		"scene": map[string]interface{}{
			"scene_id": sceneID,
		},
	}

	reqBody := map[string]interface{}{
		"action_name": ActionNameQRLimitScene,
		"action_info": actionInfo,
	}

	return s.createAndSaveQRCode(sceneID, "", ActionNameQRLimitScene, QRCodeTypePermanent, 0, remark, reqBody)
}

// CreatePermanentStrQRCode 创建永久二维码(字符串场景)
func (s *QRCodeService) CreatePermanentStrQRCode(sceneStr string, remark string) (*QRCodeResult, error) {
	// 参数验证
	if sceneStr == "" {
		return nil, fmt.Errorf("scene_str cannot be empty")
	}
	if len(sceneStr) > 64 {
		return nil, fmt.Errorf("scene_str must be at most 64 characters")
	}

	// 构建请求
	actionInfo := map[string]interface{}{
		"scene": map[string]interface{}{
			"scene_str": sceneStr,
		},
	}

	reqBody := map[string]interface{}{
		"action_name": ActionNameQRLimitStrScene,
		"action_info": actionInfo,
	}

	return s.createAndSaveQRCode(0, sceneStr, ActionNameQRLimitStrScene, QRCodeTypePermanent, 0, remark, reqBody)
}

// createAndSaveQRCode 创建并保存二维码
// 临时二维码 → Redis + PostgreSQL（Redis 有 TTL，仅用 PG 序列生成 ID）
// 永久二维码 → PostgreSQL + Redis 缓存（持久化 key，无 TTL）
func (s *QRCodeService) createAndSaveQRCode(sceneID int64, sceneStr, actionName string, qrType int, expireSeconds int, remark string, reqBody map[string]interface{}) (*QRCodeResult, error) {
	// 获取 Redis 连接用于分布式锁
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	// 分布式锁：防止同一 scene_id / scene_str + qrType 并发创建竞态
	// scene_id=123 和 scene_str="123" 为不同资源，用前缀区分
	// 同一 scene_id 同时创建临时码和永久码应使用不同锁
	var lockKey string
	if sceneID > 0 {
		lockKey = cache.PrefixQRCode + fmt.Sprintf("lock:scene:id:%d:%d", sceneID, qrType)
	} else if sceneStr != "" {
		lockKey = cache.PrefixQRCode + fmt.Sprintf("lock:scene:str:%s:%d", sceneStr, qrType)
	}
	if lockKey != "" {
		// SET NX EX：原子获取锁，10 秒过期防止死锁
		locked, err := redis.String(conn.Do("SET", lockKey, "1", "NX", "EX", 10))
		if err != nil || locked != "OK" {
			return nil, fmt.Errorf("another request is creating QR code for this scene, please retry")
		}
		defer func() {
			conn.Do("DEL", lockKey)
		}()
	}

	// 永久二维码：检查是否达到 10 万上限（从 DB 查询）
	if qrType == QRCodeTypePermanent {
		o := database.GetORM()
		if o != nil {
			count, err := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent).Count()
			if err == nil && count >= MaxPermanentQRCode {
				return nil, fmt.Errorf("permanent QR code limit (%d) exceeded", MaxPermanentQRCode)
			}
		}

		// 检查 scene_id / scene_str 是否已存在（查 DB，永久二维码不再存 Redis）
		if o != nil {
			if sceneID > 0 {
				var existing models.QRCode
				err := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent).Filter("scene_id", sceneID).One(&existing)
				if err == nil {
					s.resolveUsedCount(&existing)
					return &QRCodeResult{
						Ticket:        existing.Ticket,
						URL:           existing.URL,
						ExpireSeconds: existing.ExpireSeconds,
						ExpiresAt:     0,
						QRCode:        &existing,
					}, nil
				}
			} else if sceneStr != "" {
				var existing models.QRCode
				err := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent).Filter("scene_str", sceneStr).One(&existing)
				if err == nil {
					s.resolveUsedCount(&existing)
					return &QRCodeResult{
						Ticket:        existing.Ticket,
						URL:           existing.URL,
						ExpireSeconds: existing.ExpireSeconds,
						ExpiresAt:     0,
						QRCode:        &existing,
					}, nil
				}
			}
		}
	}

	// 调用微信API
	client := wechat_core.GetWechatAPIClient()

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	respBody, err := client.WechatHTTPPost("https://api.weixin.qq.com/cgi-bin/qrcode/create", jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to create qrcode: %w", err)
	}

	var wechatResp QRCodeResponse
	if err := json.Unmarshal(respBody, &wechatResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if wechatResp.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(wechatResp.ErrCode, wechatResp.ErrMsg, "创建二维码")
	}

	now := time.Now()

	// 临时二维码通过 PostgreSQL SEQUENCE 生成自增 ID（持久化，Redis 丢失不重复），
	// 永久二维码由 DB BIGSERIAL 生成。
	// 序列 wechat_temp_qrcode_id_seq 从 10,000,000 起步，与 BIGSERIAL（从 1 起步）隔离。
	var id int64
	if qrType == QRCodeTypeTemp {
		o := database.GetORM()
		if o == nil {
			return nil, fmt.Errorf("database not available for id generation")
		}
		if err := o.Raw("SELECT nextval('wechat_temp_qrcode_id_seq')").QueryRow(&id); err != nil {
			return nil, fmt.Errorf("failed to generate temp qrcode id from pg sequence: %w", err)
		}
	}

	qrCode := &models.QRCode{
		ID:            id, // 临时: PostgreSQL SEQUENCE 自增ID; 永久: 0 (DB BIGSERIAL 自动生成)
		SceneID:       sceneID,
		SceneStr:      sceneStr,
		ActionName:    actionName,
		QRType:        qrType,
		Ticket:        wechatResp.Ticket,
		URL:           wechatResp.URL,
		ExpireSeconds: wechatResp.ExpireSeconds,
		UsedCount:     0,
		Remark:        remark,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// 设置过期时间
	ttlSeconds := 0
	if qrType == QRCodeTypeTemp {
		qrCode.ExpiresAt = now.Add(time.Duration(wechatResp.ExpireSeconds) * time.Second)
		ttlSeconds = wechatResp.ExpireSeconds + 300 // 额外5分钟缓冲
	} else {
		qrCode.ExpiresAt = time.Time{}
	}

	// 分支存储：临时 → Redis，永久 → 仅 PostgreSQL
	if qrType == QRCodeTypeTemp {
		if err := s.saveQRCodeToRedis(qrCode, ttlSeconds); err != nil {
			return nil, fmt.Errorf("failed to save temp qrcode to redis: %w", err)
		}
		// 设置 tickets SET 的 TTL，防止临时二维码过期后 SET 中残留死 ticket
		// Lua 脚本：TTL 只延长不缩短，防止短 TTL 二维码覆盖长 TTL 二维码，导致列表不完整
		setKey := cache.PrefixQRCode + suffixTickets
		script := `
			local current = redis.call('TTL', KEYS[1])
			local new_ttl = tonumber(ARGV[1])
			if current == -2 then return redis.call('EXPIRE', KEYS[1], new_ttl) end
			if current == -1 then return 0 end
			if new_ttl > current then return redis.call('EXPIRE', KEYS[1], new_ttl) end
			return 0
		`
		conn.Do("EVAL", script, 1, setKey, ttlSeconds)
	} else {
		// 永久二维码：写入 PostgreSQL 并缓存到 Redis（持久化 key，无 TTL）
		if err := s.saveQRCodeToDB(qrCode); err != nil {
			return nil, fmt.Errorf("failed to save permanent qrcode to database: %w", err)
		}
		if err := s.saveQRCodeToRedis(qrCode, 0); err != nil {
			log.Error("QRCode: failed to cache permanent qrcode to redis | id=%d error=%v", qrCode.ID, err)
		}
	}

	// 永久二维码 ExpiresAt 为零值 time.Time，Unix() 会返回 -62135596800
	expiresAtUnix := int64(0)
	if !qrCode.ExpiresAt.IsZero() {
		expiresAtUnix = qrCode.ExpiresAt.Unix()
	}

	return &QRCodeResult{
		Ticket:        wechatResp.Ticket,
		URL:           wechatResp.URL,
		ExpireSeconds: wechatResp.ExpireSeconds,
		ExpiresAt:     expiresAtUnix,
		QRCode:        qrCode,
	}, nil
}

// GetQRCodeImageURL 获取二维码图片URL
// ticket 是 Base64 编码，含 /+= 等特殊字符，必须 URL 编码后方可拼入查询参数
func (s *QRCodeService) GetQRCodeImageURL(ticket string) string {
	return "https://mp.weixin.qq.com/cgi-bin/showqrcode?ticket=" + url.QueryEscape(ticket)
}

// GetQRCodeByTicket 通过ticket获取二维码 (先查 Redis，miss 则查 DB)
func (s *QRCodeService) GetQRCodeByTicket(ticket string) (*models.QRCode, error) {
	var qrCode models.QRCode
	err := cache.GetJSON(cache.PrefixQRCode+suffixTicketData+ticket, &qrCode)
	if err == nil {
		s.resolveUsedCount(&qrCode)
		return &qrCode, nil
	}

	// Redis miss，尝试从 DB 加载
	return s.getQRCodeFromDBByTicket(ticket)
}

// GetQRCodeByID 通过ID获取二维码 (先查 Redis ID 索引，miss 则查 DB)
func (s *QRCodeService) GetQRCodeByID(id int64) (*models.QRCode, error) {
	ticket, err := cache.GetStr(cache.PrefixQRCode + suffixIDTicket + strconv.FormatInt(id, 10))
	if err == nil && ticket != "" {
		qr, err := s.GetQRCodeByTicket(ticket)
		if err == nil {
			return qr, nil
		}
	}

	// Redis miss，尝试从 DB 加载
	return s.getQRCodeFromDBByID(id)
}

// resolveUsedCount 从原子计数器填充 UsedCount（解决并发竞态）
func (s *QRCodeService) resolveUsedCount(qrCode *models.QRCode) {
	usedKey := cache.PrefixQRCode + suffixUsedCount + strconv.FormatInt(qrCode.ID, 10)
	if v, err := cache.GetStr(usedKey); err == nil {
		if n, err := strconv.Atoi(v); err == nil {
			qrCode.UsedCount = n
		}
	}
}

// ListQRCodes 获取二维码列表
// type: 1=临时(Redis), 2=永久(DB), 0不再支持（调用方必须指定类型）
func (s *QRCodeService) ListQRCodes(page, pageSize int, qrType int) ([]models.QRCode, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	if qrType == QRCodeTypePermanent {
		return s.listPermanentQRCodesFromDB(page, pageSize)
	}
	if qrType == QRCodeTypeTemp {
		return s.listTempQRCodesFromRedis(page, pageSize)
	}

	// 不指定类型：分别查询后合并（每种来源取足量，防止分页截断）
	perSourceLimit := page*pageSize + 500 // 预留足够的数据用于本地分页合并
	if perSourceLimit > 5000 {
		perSourceLimit = 5000
	}
	tempCodes, _, _ := s.listTempQRCodesFromRedis(1, perSourceLimit)
	permCodes, _, _ := s.listPermanentQRCodesFromDB(1, perSourceLimit)

	// 去重合并（永久码同时存在于 Redis tickets SET 和 DB，避免重复）
	seen := make(map[int64]bool, len(tempCodes)+len(permCodes))
	allCodes := make([]models.QRCode, 0, len(tempCodes)+len(permCodes))
	for i := range tempCodes {
		if !seen[tempCodes[i].ID] {
			seen[tempCodes[i].ID] = true
			allCodes = append(allCodes, tempCodes[i])
		}
	}
	for i := range permCodes {
		if !seen[permCodes[i].ID] {
			seen[permCodes[i].ID] = true
			allCodes = append(allCodes, permCodes[i])
		}
	}

	// 混合模式下按创建时间降序排序，否则永久二维码永远排在临时二维码后面
	sort.Slice(allCodes, func(i, j int) bool {
		return allCodes[i].CreatedAt.After(allCodes[j].CreatedAt)
	})

	// 简单分页
	start := (page - 1) * pageSize
	if start >= len(allCodes) {
		return []models.QRCode{}, int64(len(allCodes)), nil
	}
	end := start + pageSize
	if end > len(allCodes) {
		end = len(allCodes)
	}

	// total 为实际合并后可分页总数（不返回源系统虚高总数，避免前端翻到空页）
	return allCodes[start:end], int64(len(allCodes)), nil
}

// listPermanentQRCodesFromDB 从 PostgreSQL 分页获取永久二维码
func (s *QRCodeService) listPermanentQRCodesFromDB(page, pageSize int) ([]models.QRCode, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent)
	total, err := qs.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count permanent qrcodes: %w", err)
	}

	var qrcodes []models.QRCode
	offset := (page - 1) * pageSize
	_, err = qs.OrderBy("-created_at").Limit(pageSize, offset).All(&qrcodes)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list permanent qrcodes: %w", err)
	}

	// 补齐 UsedCount（从 Redis 原子计数器）并写回 Redis 缓存
	for i := range qrcodes {
		s.resolveUsedCount(&qrcodes[i])
		if err := s.saveQRCodeToRedis(&qrcodes[i], 0); err != nil {
			log.Error("QRCode: failed to cache permanent qrcode to redis on list | id=%d error=%v", qrcodes[i].ID, err)
		}
	}

	return qrcodes, total, nil
}

// listTempQRCodesFromRedis 从 Redis SSCAN 分页获取临时二维码
func (s *QRCodeService) listTempQRCodesFromRedis(page, pageSize int) ([]models.QRCode, int64, error) {
	tickets, err := s.scanTempTicketSet()
	if err != nil {
		return nil, 0, err
	}

	// 先过滤掉死 ticket（JSON 已 TTL 过期），再分页，避免页内空洞
	// 由于 saveQRCodeToRedis 将全部类型二维码都加入 tickets SET，需额外按 qrType 过滤
	var qrcodes []models.QRCode
	for _, ticket := range tickets {
		var qrCode models.QRCode
		if err := cache.GetJSON(cache.PrefixQRCode+suffixTicketData+ticket, &qrCode); err != nil {
			continue
		}
		// 跳过非临时二维码（SET 中混入了永久码，用于列表去重合并）
		if qrCode.QRType != QRCodeTypeTemp {
			continue
		}
		s.resolveUsedCount(&qrCode)
		qrcodes = append(qrcodes, qrCode)
	}

	total := int64(len(qrcodes))

	// 分页
	start := (page - 1) * pageSize
	if start >= len(qrcodes) {
		return []models.QRCode{}, total, nil
	}
	end := start + pageSize
	if end > len(qrcodes) {
		end = len(qrcodes)
	}

	return qrcodes[start:end], total, nil
}

// scanTempTicketSet 使用 SSCAN 遍历临时二维码 ticket 集合（非阻塞）
func (s *QRCodeService) scanTempTicketSet() ([]string, error) {
	conn := cache.GetRedisConn()
	if conn == nil {
		return nil, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	setKey := cache.PrefixQRCode + suffixTickets
	var tickets []string
	cursor := "0"

	for {
		reply, err := redis.Values(conn.Do("SSCAN", setKey, cursor, "COUNT", 500))
		if err != nil {
			return nil, err
		}
		if len(reply) != 2 {
			return nil, fmt.Errorf("unexpected SSCAN reply format")
		}
		cursor, _ = redis.String(reply[0], nil)
		members, _ := redis.Strings(reply[1], nil)
		tickets = append(tickets, members...)
		if cursor == "0" {
			break
		}
	}

	return tickets, nil
}

// MarkAsUsed 标记二维码已使用（原子扫码计数，并发安全）
func (s *QRCodeService) MarkAsUsed(id int64) error {
	qrCode, err := s.GetQRCodeByID(id)
	if err != nil {
		return err
	}
	return s.MarkQRAsUsed(qrCode)
}

// MarkQRAsUsed 使用已加载的二维码对象标记已使用（原子扫码计数，并发安全）
// 调用方已持有 *models.QRCode 时使用，避免额外一次 GetQRCodeByID 调用
func (s *QRCodeService) MarkQRAsUsed(qrCode *models.QRCode) error {
	// 原子递增扫码计数（避免无效 ID 污染 Redis）
	usedKey := cache.PrefixQRCode + suffixUsedCount + strconv.FormatInt(qrCode.ID, 10)
	conn := cache.GetRedisConn()
	if conn == nil {
		return cache.ErrRedisUnavailable
	}
	defer conn.Close()
	_, err := conn.Do("INCR", usedKey)
	if err != nil {
		return fmt.Errorf("failed to increment scan count: %w", err)
	}

	// 获取最新的 UsedCount
	s.resolveUsedCount(qrCode)
	qrCode.UpdatedAt = time.Now()

	if qrCode.QRType == QRCodeTypeTemp {
		// 累加全局临时扫码计数器（供 GetQRCodeStats O(1) 统计）
		conn.Do("INCR", cache.PrefixQRCode+suffixStatsTempScans)

		// 临时二维码：更新 Redis
		ttl := int(time.Until(qrCode.ExpiresAt).Seconds())
		if ttl < 1 {
			ttl = 300 // 最低 5 分钟保护，防止已过期扫码生成永久 key
		}
		// used 计数器 TTL 与 ticket JSON 保持一致，避免计数器过期后仍指向已不存在的 JSON
		conn.Do("EXPIRE", usedKey, ttl)

		if err1 := s.saveQRCodeToRedis(qrCode, ttl); err1 != nil {
			return err1
		}
		// 延长 tickets SET 的 TTL，防止 SET 提前过期
		setKey := cache.PrefixQRCode + suffixTickets
		script := `
			local current = redis.call('TTL', KEYS[1])
			local new_ttl = tonumber(ARGV[1])
			if current == -2 then return redis.call('EXPIRE', KEYS[1], new_ttl) end
			if current == -1 then return 0 end
			if new_ttl > current then return redis.call('EXPIRE', KEYS[1], new_ttl) end
			return 0
		`
		conn.Do("EVAL", script, 1, setKey, ttl)
		return nil
	}

	// 永久二维码：更新 DB 并刷新 Redis 缓存
	if err := s.updateQRCodeInDB(qrCode); err != nil {
		return err
	}
	// 刷新 Redis 中的 ticket JSON（used_count 已更新）
	if err := s.saveQRCodeToRedis(qrCode, 0); err != nil {
		log.Error("QRCode: failed to refresh permanent qrcode cache on mark used | id=%d error=%v", qrCode.ID, err)
	}
	return nil
}

// DeleteQRCode 删除二维码
// 临时二维码：从 Redis 删除（TTL 自动处理大部分场景）
// 永久二维码：从 DB 删除 QR + 关联扫码日志，清理 Redis 计数器
func (s *QRCodeService) DeleteQRCode(id int64) error {
	qr, err := s.GetQRCodeByID(id)
	if err != nil {
		// 二维码不存在，清理残留的 Redis 和 DB 数据
		retryDeleteKey(cache.PrefixQRCode+suffixUsedCount+strconv.FormatInt(id, 10), 3)
		retryDeleteKey(cache.PrefixQRCode+suffixIDTicket+strconv.FormatInt(id, 10), 3)
		o := database.GetORM()
		if o != nil {
			o.QueryTable(new(models.QRCode)).Filter("id", id).Delete()
			o.QueryTable(new(models.QRCodeScanLog)).Filter("qrcode_id", id).Delete()
		}
		return nil
	}

	if qr.QRType == QRCodeTypeTemp {
		return s.deleteQRCodeData(qr.Ticket, qr)
	}

	// 永久二维码：从 DB 删除 QR 及关联扫码日志，清理 Redis 计数器
	if err := database.WithTransaction(func(txOrm orm.TxOrmer) error {
		if _, err := txOrm.Delete(qr); err != nil {
			return fmt.Errorf("failed to delete permanent qrcode from db: %w", err)
		}
		// 在同一事务中删除关联扫码日志，保证 DB 层面原子性
		if _, scanErr := txOrm.QueryTable(new(models.QRCodeScanLog)).Filter("qrcode_id", id).Delete(); scanErr != nil {
			log.Error("QRCode: failed to delete scan logs for permanent qrcode | id=%d error=%v", id, scanErr)
		}
		return nil
	}); err != nil {
		return err
	}
	// Redis key 删除增加重试，避免 DB 删除成功但 Redis 删除失败产生孤儿 key
	retryDeleteKey(cache.PrefixQRCode+suffixUsedCount+strconv.FormatInt(id, 10), 3)
	retryDeleteKey(cache.PrefixQRCode+suffixIDTicket+strconv.FormatInt(id, 10), 3)

	return nil
}

// CleanupExpiredQRCodes 清理过期的临时二维码（含 JSON 已 TTL 过期的死 ticket）
// 使用 Redis pipeline 批量检查，减少网络往返次数
func (s *QRCodeService) CleanupExpiredQRCodes() (int64, error) {
	tickets, err := s.scanTempTicketSet()
	if err != nil {
		return 0, err
	}
	if len(tickets) == 0 {
		return 0, nil
	}

	conn := cache.GetRedisConn()
	if conn == nil {
		return 0, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	now := time.Now()
	var deleted int64
	ticketDataPrefix := cache.PrefixQRCode + suffixTicketData
	setKey := cache.PrefixQRCode + suffixTickets

	// 批量检查：用 pipeline 一次性发送所有 GET，减少 O(n) 网络往返
	for i := 0; i < len(tickets); i += 50 {
		batch := tickets[i:]
		if len(batch) > 50 {
			batch = batch[:50]
		}

		// pipeline 发送 GET
		for _, ticket := range batch {
			if err := conn.Send("GET", ticketDataPrefix+ticket); err != nil {
				log.Error("QRCode: pipeline GET error | ticket=%s error=%v", ticket, err)
			}
		}
		if err := conn.Flush(); err != nil {
			log.Error("QRCode: pipeline flush error: %v", err)
			continue
		}

		// pipeline 接收结果
		for _, ticket := range batch {
			jsonBytes, err := redis.Bytes(conn.Receive())
			if err != nil {
				// JSON 已 TTL 过期（key 自动删除），清理 SET 中的死 ticket
				conn.Send("SREM", setKey, ticket)
				deleted++
				continue
			}

			var qrCode models.QRCode
			if err := json.Unmarshal(jsonBytes, &qrCode); err != nil {
				conn.Send("SREM", setKey, ticket)
				deleted++
				continue
			}

			if qrCode.QRType == QRCodeTypeTemp && !qrCode.ExpiresAt.IsZero() && qrCode.ExpiresAt.Before(now) {
				s.deleteQRCodeData(ticket, &qrCode)
				deleted++
			}
		}
		conn.Flush()
		// 消费 SREM 响应（忽略错误）
		for range batch {
			conn.Receive()
		}
	}

	return deleted, nil
}

// GetQRCodeStats 获取二维码统计信息
func (s *QRCodeService) GetQRCodeStats() (map[string]interface{}, error) {
	// SCARD 返回 SET 总大小，含 JSON 已 TTL 过期但仍留在 SET 中的死 ticket
	// 改用 SSCAN 遍历 + EXISTS 校验，只计数 JSON 仍存活的有效 ticket
	// 复杂度 O(n)，n 为 SET 成员数（临时二维码通常数百量级，可接受）
	var tempCount, tempScans int64
	conn := cache.GetRedisConn()
	if conn != nil {
		defer conn.Close()
		setKey := cache.PrefixQRCode + suffixTickets
		ticketDataPrefix := cache.PrefixQRCode + suffixTicketData
		cursor := "0"
		for {
			reply, err := redis.Values(conn.Do("SSCAN", setKey, cursor, "COUNT", 200))
			if err != nil {
				break
			}
			if len(reply) != 2 {
				break
			}
			cursor, _ = redis.String(reply[0], nil)
			members, _ := redis.Strings(reply[1], nil)
			for _, ticket := range members {
				// 读取 ticket JSON 并校验 qrType（tickets SET 可能混有永久码）
				var qrCode struct {
					QRType int `json:"qr_type"`
				}
				jsonStr, err := redis.String(conn.Do("GET", ticketDataPrefix+ticket))
				if err != nil {
					continue
				}
				if err := json.Unmarshal([]byte(jsonStr), &qrCode); err != nil {
					continue
				}
				if qrCode.QRType == QRCodeTypeTemp {
					tempCount++
				}
			}
			if cursor == "0" {
				break
			}
		}
	}
	if v, err := cache.GetStr(cache.PrefixQRCode + suffixStatsTempScans); err == nil {
		tempScans, _ = strconv.ParseInt(v, 10, 64)
	}
	// 注：tempUsed 无法用 O(1) 方式精确统计，在此不计入

	// 永久二维码统计（DB 聚合，避免全量加载到内存）
	var permCount, permUsed, permScans int64
	o := database.GetORM()
	if o != nil {
		// 总数
		total, _ := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent).Count()
		permCount = total
		// 已使用计数（DB 中 used_count > 0 即为已使用；注：DB 为异步近似值，Redis used:{id} 原子计数器更精确）
		used, _ := o.QueryTable(new(models.QRCode)).Filter("qr_type", QRCodeTypePermanent).Filter("used_count__gt", 0).Count()
		permUsed = used
		// 扫码总次数聚合
		var row struct{ SumUsedCount int64 }
		if err := o.Raw("SELECT COALESCE(SUM(used_count), 0) AS sum_used_count FROM wechat_qrcode WHERE qr_type = ?", QRCodeTypePermanent).QueryRow(&row); err == nil {
			permScans = row.SumUsedCount
		}
	}

	return map[string]interface{}{
		"total":       tempCount + permCount,
		"temp_count":  tempCount,
		"perm_count":  permCount,
		"perm_used":   permUsed,
		"total_scans": tempScans + permScans,
	}, nil
}

// ============================================================
// PostgreSQL 操作（永久二维码）
// ============================================================

// saveQRCodeToDB 保存永久二维码到 PostgreSQL（DB 自动生成 ID 并回填到 qrCode.ID）
func (s *QRCodeService) saveQRCodeToDB(qrCode *models.QRCode) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	qrCode.CreatedAt = time.Now()
	qrCode.UpdatedAt = time.Now()

	id, err := o.Insert(qrCode)
	if err != nil {
		return fmt.Errorf("failed to insert qrcode into db: %w", err)
	}

	qrCode.ID = id
	return nil
}

// updateQRCodeInDB 原子自增永久二维码 used_count（避免并发覆盖丢失计数）
func (s *QRCodeService) updateQRCodeInDB(qrCode *models.QRCode) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	now := time.Now()
	_, err := o.Raw("UPDATE wechat_qrcode SET used_count = used_count + 1, updated_at = ? WHERE id = ?",
		now, qrCode.ID).Exec()
	if err == nil {
		qrCode.UpdatedAt = now
		qrCode.UsedCount++ // 保持对象内 UsedCount 同步
	}
	return err
}

// getQRCodeFromDBByTicket 从 DB 根据 ticket 查询二维码，查后写回 Redis 缓存
func (s *QRCodeService) getQRCodeFromDBByTicket(ticket string) (*models.QRCode, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var qrCode models.QRCode
	err := o.QueryTable(new(models.QRCode)).Filter("ticket", ticket).One(&qrCode)
	if err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("QRCode not found")
		}
		return nil, fmt.Errorf("failed to query qrcode: %w", err)
	}

	s.resolveUsedCount(&qrCode)

	// DB 查询成功后写回 Redis 缓存（write-through）
	if err := s.saveQRCodeToRedis(&qrCode, 0); err != nil {
		log.Error("QRCode: failed to cache qrcode to redis after db query | ticket=%s error=%v", ticket, err)
	}

	return &qrCode, nil
}

// getQRCodeFromDBByID 从 DB 根据 ID 查询二维码，查后写回 Redis 缓存
func (s *QRCodeService) getQRCodeFromDBByID(id int64) (*models.QRCode, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("database not available")
	}

	var qrCode models.QRCode
	err := o.QueryTable(new(models.QRCode)).Filter("id", id).One(&qrCode)
	if err != nil {
		if err == orm.ErrNoRows {
			return nil, fmt.Errorf("QRCode not found")
		}
		return nil, fmt.Errorf("failed to query qrcode: %w", err)
	}

	s.resolveUsedCount(&qrCode)

	// DB 查询成功后写回 Redis 缓存
	if err := s.saveQRCodeToRedis(&qrCode, 0); err != nil {
		log.Error("QRCode: failed to cache qrcode to redis after db query | id=%d error=%v", id, err)
	}

	return &qrCode, nil
}

// ============================================================
// Redis 辅助方法
// ============================================================

// saveQRCodeToRedis 保存二维码到 Redis（含 ticket JSON + tickets SET + ID 索引）
// 临时二维码：带 TTL 自动过期；永久二维码：持久化 key（TTL=0）
func (s *QRCodeService) saveQRCodeToRedis(qrCode *models.QRCode, ttlSeconds int) error {
	key := cache.PrefixQRCode + suffixTicketData + qrCode.Ticket
	if err := cache.SetJSON(key, qrCode, ttlSeconds); err != nil {
		return err
	}

	// 所有二维码都加入 tickets SET（用作统一列表遍历数据源）
	if err := cache.SetAdd(cache.PrefixQRCode+suffixTickets, qrCode.Ticket); err != nil {
		log.Error("QRCode: failed to add ticket to SET | ticket=%s error=%v", qrCode.Ticket, err)
	}

	// 保存 ID→ticket 反向索引（O(1) 查找）
	idKey := cache.PrefixQRCode + suffixIDTicket + strconv.FormatInt(qrCode.ID, 10)
	if ttlSeconds > 0 {
		// 临时二维码：带 TTL
		if err := cache.SetCache(idKey, qrCode.Ticket, time.Duration(ttlSeconds)*time.Second); err != nil {
			return err
		}
	} else {
		// 永久二维码：持久化 key，无 TTL
		if err := cache.SetStr(idKey, qrCode.Ticket); err != nil {
			return err
		}
	}

	return nil
}

// deleteQRCodeFromRedis 从 Redis 删除二维码（含 ID 索引、扫码日志、scene 映射）
// 调用方已知 qrCode 时改用 deleteQRCodeData 避免重复 GetJSON
func (s *QRCodeService) deleteQRCodeFromRedis(ticket string) error {
	// 先读取二维码以获取 ID
	var qrCode models.QRCode
	if err := cache.GetJSON(cache.PrefixQRCode+suffixTicketData+ticket, &qrCode); err == nil {
		return s.deleteQRCodeData(ticket, &qrCode)
	}
	return s.deleteQRCodeData(ticket, nil)
}

// retryDeleteKey 带重试的 Redis key 删除
func retryDeleteKey(key string, attempts int) {
	for i := 0; i < attempts; i++ {
		if err := cache.DeleteKey(key); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	log.Error("QRCode: failed to delete Redis key after %d attempts | key=%s", attempts, key)
}

// deleteQRCodeData 清理 Redis 中与 ticket 关联的所有数据（qrCode 可预先加载避免重复读）
func (s *QRCodeService) deleteQRCodeData(ticket string, qrCode *models.QRCode) error {
	if qrCode != nil && qrCode.ID > 0 {
		// 删除 ID→ticket 索引
		idKey := cache.PrefixQRCode + suffixIDTicket + strconv.FormatInt(qrCode.ID, 10)
		retryDeleteKey(idKey, 3)
		// 删除原子扫码计数器
		usedKey := cache.PrefixQRCode + suffixUsedCount + strconv.FormatInt(qrCode.ID, 10)
		retryDeleteKey(usedKey, 3)
		// 删除扫码日志 ZSet
		scanLogKey := cache.PrefixQRCode + suffixScanLog + strconv.FormatInt(qrCode.ID, 10)
		retryDeleteKey(scanLogKey, 3)
	}

	key := cache.PrefixQRCode + suffixTicketData + ticket
	if err := cache.DeleteKey(key); err != nil {
		return err
	}
	// 从 SET 移除
	if err := cache.SetRemove(cache.PrefixQRCode+suffixTickets, ticket); err != nil {
		log.Error("QRCode: failed to remove ticket from SET | ticket=%s error=%v", ticket, err)
	}
	return nil
}

// ============================================================
// 扫码日志（临时二维码存 Redis ZSet，永久二维码存 PostgreSQL）
// ============================================================

const maxScanLogsPerQRCode = 10000

// RecordScanLog 记录扫码日志
// eventType: "subscribe"（扫码关注）或 "SCAN"（已关注后扫码）
func (s *QRCodeService) RecordScanLog(qrcodeID int64, openID string, eventType string) error {
	// OpenID 格式校验
	if !openIDRegex.MatchString(openID) {
		return fmt.Errorf("invalid OpenID format: %s", openID)
	}

	// 获取二维码信息
	qrCode, err := s.GetQRCodeByID(qrcodeID)
	if err != nil {
		return err
	}

	// 委托给内部方法，避免重复查询
	return s.RecordScanLogWithQR(qrCode, openID, eventType)
}

// RecordScanLogWithQR 使用已加载的二维码对象记录扫码日志（跳过重复查询）
// 调用方已持有 *models.QRCode 时使用，避免额外一次 GetQRCodeByID 调用
func (s *QRCodeService) RecordScanLogWithQR(qrCode *models.QRCode, openID string, eventType string) error {
	if !openIDRegex.MatchString(openID) {
		return fmt.Errorf("invalid OpenID format: %s", openID)
	}

	scanLog := models.QRCodeScanLog{
		QRCodeID:  qrCode.ID,
		OpenID:    openID,
		ScanTime:  time.Now(),
		SceneID:   qrCode.SceneID,
		SceneStr:  qrCode.SceneStr,
		EventType: eventType,
		CreatedAt: time.Now(),
	}

	if qrCode.QRType == QRCodeTypeTemp {
		return s.recordScanLogToRedis(qrCode, &scanLog)
	}
	return s.recordScanLogToDB(&scanLog)
}

// recordScanLogLua 原子写入并裁剪扫码日志的 Lua 脚本
// KEYS[1] = ZSet key
// ARGV[1] = log JSON string
// ARGV[2] = openid
// ARGV[3] = event_type
// ARGV[4] = current timestamp (ms)
// ARGV[5] = max log entries
// ARGV[6] = dedup window (ms)
// 返回: 1=写入成功, 0=重复跳过
var recordScanLogLua = redis.NewScript(1, `
	local zsetKey = KEYS[1]
	local logJson = ARGV[1]
	local openId = ARGV[2]
	local eventType = ARGV[3]
	local nowMs = tonumber(ARGV[4])
	local maxSize = tonumber(ARGV[5])
	local dedupMs = tonumber(ARGV[6])

	-- 去重检查：过去 dedupMs 毫秒内是否有同 OpenID + EventType 的记录
	local members = redis.call('ZREVRANGEBYSCORE', zsetKey, nowMs, nowMs - dedupMs, 'LIMIT', 0, 500)
	for _, m in ipairs(members) do
		local ok, obj = pcall(cjson.decode, m)
		if ok and obj.openid == openId and obj.event_type == eventType then
			return 0
		end
	end

	-- 写入新日志
	redis.call('ZADD', zsetKey, nowMs, logJson)

	-- 原子裁剪：ZCARD + ZREMRANGEBYRANK 在同一个脚本中执行，无竞态
	local size = redis.call('ZCARD', zsetKey)
	if size > maxSize + 100 then
		redis.call('ZREMRANGEBYRANK', zsetKey, 0, size - maxSize - 1)
	end

	return 1
`)

// recordScanLogToRedis 记录临时二维码扫码日志到 Redis ZSet（Lua 原子操作：去重 + 写入 + 裁剪）
func (s *QRCodeService) recordScanLogToRedis(qrCode *models.QRCode, scanLog *models.QRCodeScanLog) error {
	zsetKey := cache.PrefixQRCode + suffixScanLog + strconv.FormatInt(scanLog.QRCodeID, 10)

	conn := cache.GetRedisConn()
	if conn == nil {
		return cache.ErrRedisUnavailable
	}
	defer conn.Close()

	logJSON, err := json.Marshal(scanLog)
	if err != nil {
		return fmt.Errorf("failed to marshal scan log: %w", err)
	}

	nowMs := time.Now().UnixMilli()
	dedupMs := int64(60000) // 60 秒去重窗口

	// Lua 脚本保证去重检查、写入、裁剪三者原子执行，消除竞态
	result, err := redis.Int(recordScanLogLua.Do(conn,
		zsetKey,
		string(logJSON),
		scanLog.OpenID,
		scanLog.EventType,
		nowMs,
		maxScanLogsPerQRCode,
		dedupMs,
	))
	if err != nil {
		return fmt.Errorf("failed to record scan log: %w", err)
	}
	if result == 0 {
		// 去重命中，跳过
		return nil
	}

	// 为临时二维码扫码日志设置 TTL（跟随二维码过期时间）
	if qrCode != nil && !qrCode.ExpiresAt.IsZero() {
		ttl := int(time.Until(qrCode.ExpiresAt).Seconds()) + 300
		if ttl < 1 {
			ttl = 300 // 最低 5 分钟保护，防止已过期扫码生成永久 ZSet
		}
		conn.Do("EXPIRE", zsetKey, ttl)
	}

	return nil
}

// recordScanLogToDB 记录永久二维码扫码日志到 PostgreSQL
func (s *QRCodeService) recordScanLogToDB(scanLog *models.QRCodeScanLog) error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("database not available")
	}

	_, err := o.Insert(scanLog)
	return err
}

// GetScanLogs 分页获取指定二维码的扫码日志
// 临时二维码 → Redis ZSet，永久二维码 → PostgreSQL
// ID 范围推断：临时二维码 ID ≥ 10,000,000（Redis 自增），永久二维码 ID < 10,000,000（DB BIGSERIAL）
func (s *QRCodeService) GetScanLogs(qrcodeID int64, page, pageSize int) ([]models.QRCodeScanLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// 根据 ID 范围直接推断二维码类型，避免先查 QRCode 再判断类型的冗余查询
	// 也解决了二维码被删除后 GetQRCodeByID 失败导致日志无法查询的问题
	if qrcodeID >= 10000000 {
		logs, total, err := s.getScanLogsFromRedis(qrcodeID, page, pageSize)
		if err == nil {
			return logs, total, nil
		}
		// Redis 不可用时回退 DB
		return s.getScanLogsFromDB(qrcodeID, page, pageSize)
	}
	return s.getScanLogsFromDB(qrcodeID, page, pageSize)
}

// getScanLogsFromRedis 从 Redis ZSet 分页获取扫码日志（临时二维码）
func (s *QRCodeService) getScanLogsFromRedis(qrcodeID int64, page, pageSize int) ([]models.QRCodeScanLog, int64, error) {
	zsetKey := cache.PrefixQRCode + suffixScanLog + strconv.FormatInt(qrcodeID, 10)

	conn := cache.GetRedisConn()
	if conn == nil {
		return nil, 0, cache.ErrRedisUnavailable
	}
	defer conn.Close()

	total, err := redis.Int64(conn.Do("ZCARD", zsetKey))
	if err != nil {
		return nil, 0, err
	}

	start := int64((page - 1) * pageSize)
	stop := start + int64(pageSize) - 1
	if start >= total {
		return []models.QRCodeScanLog{}, total, nil
	}

	// ZREVRANGE 按时间倒序（最新的在前）
	results, err := redis.Strings(conn.Do("ZREVRANGE", zsetKey, start, stop))
	if err != nil {
		return nil, 0, err
	}

	var logs []models.QRCodeScanLog
	for _, r := range results {
		var scanLog models.QRCodeScanLog
		if err := json.Unmarshal([]byte(r), &scanLog); err != nil {
			continue
		}
		logs = append(logs, scanLog)
	}

	return logs, total, nil
}

// CleanupExpiredScanLogs 清理过期的永久二维码扫码日志（保留最近 90 天）
func (s *QRCodeService) CleanupExpiredScanLogs(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		retentionDays = 90
	}
	o := database.GetORM()
	if o == nil {
		return 0, fmt.Errorf("database not available")
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	n, err := o.QueryTable(new(models.QRCodeScanLog)).Filter("scan_time__lt", cutoff).Delete()
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired scan logs: %w", err)
	}

	if n > 0 {
		log.Info("QRCode: cleaned up %d expired scan logs older than %d days", n, retentionDays)
	}
	return n, nil
}

// getScanLogsFromDB 从 PostgreSQL 分页获取扫码日志（永久二维码）
func (s *QRCodeService) getScanLogsFromDB(qrcodeID int64, page, pageSize int) ([]models.QRCodeScanLog, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("database not available")
	}

	qs := o.QueryTable(new(models.QRCodeScanLog)).Filter("qrcode_id", qrcodeID)
	total, err := qs.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count scan logs: %w", err)
	}

	var logs []models.QRCodeScanLog
	offset := (page - 1) * pageSize
	_, err = qs.OrderBy("-scan_time").Limit(pageSize, offset).All(&logs)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list scan logs: %w", err)
	}

	return logs, total, nil
}
