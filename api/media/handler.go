package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/media"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
)

// 微信公众平台素材格式与大小限制
// 参考：https://developers.weixin.qq.com/doc/offiaccount/Asset_Management/Adding_Permanent_Assets.html
const (
	maxImageSize = 2 * 1024 * 1024  // 图片：2 MB
	maxVoiceSize = 2 * 1024 * 1024  // 语音：2 MB
	maxVideoSize = 10 * 1024 * 1024 // 视频：10 MB
	maxThumbSize = 64 * 1024        // 缩略图：64 KB
)

// 素材文件格式白名单（扩展名小写）
var (
	imageFormats = map[string]string{".bmp": "BMP", ".png": "PNG", ".jpg": "JPG", ".jpeg": "JPEG", ".gif": "GIF"}
	voiceFormats = map[string]string{".mp3": "MP3", ".wma": "WMA", ".wav": "WAV", ".amr": "AMR", ".m4a": "M4A", ".ogg": "OGG"}
	videoFormats = map[string]string{".mp4": "MP4"}
	thumbFormats = map[string]string{".jpg": "JPG", ".jpeg": "JPEG"}
)

// materialFileErr 素材文件校验错误（内部使用）
type materialFileErr struct {
	code int
	msg  string
}

func (e *materialFileErr) Error() string { return e.msg }

// validateMaterialFile 校验上传的素材文件是否符合微信公众平台规范
// 检查项：文件大小、扩展名格式、图片可解码
// 返回 nil 表示通过校验
func validateMaterialFile(materialType string, header *multipart.FileHeader, data []byte) *materialFileErr {
	ext := strings.ToLower(filepath.Ext(header.Filename))
	actualSize := len(data)

	switch materialType {
	case "image":
		if actualSize > maxImageSize {
			return &materialFileErr{400, fmt.Sprintf("图片过大：%d KB（最大 2 MB = 2048 KB），微信公众平台要求图片不超过 2MB，请压缩后重新上传", actualSize/1024)}
		}
		if _, ok := imageFormats[ext]; !ok {
			return &materialFileErr{400, fmt.Sprintf("不支持的图片格式：%s，微信公众平台仅支持 BMP / PNG / JPEG / JPG / GIF", ext)}
		}
		// 校验图片可解码（Go 标准库支持 PNG/JPEG/GIF；BMP 直接放行）
		if ext != ".bmp" {
			if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
				return &materialFileErr{400, fmt.Sprintf("无法识别的图片文件：%s，请确认文件未损坏", header.Filename)}
			}
		}

	case "voice":
		if actualSize > maxVoiceSize {
			return &materialFileErr{400, fmt.Sprintf("语音过大：%d KB（最大 2 MB = 2048 KB），微信公众平台要求语音不超过 2MB，且时长不超过 60 秒", actualSize/1024)}
		}
		if _, ok := voiceFormats[ext]; !ok {
			return &materialFileErr{400, fmt.Sprintf("不支持的语音格式：%s，微信公众平台仅支持 MP3 / WMA / WAV / AMR / M4A / OGG，且时长不超过 60 秒", ext)}
		}

	case "video":
		if actualSize > maxVideoSize {
			return &materialFileErr{400, fmt.Sprintf("视频过大：约 %d MB（最大 10 MB），微信公众平台要求视频不超过 10MB", actualSize/(1024*1024))}
		}
		if _, ok := videoFormats[ext]; !ok {
			return &materialFileErr{400, fmt.Sprintf("不支持的视频格式：%s，微信公众平台仅支持 MP4 格式", ext)}
		}

	case "thumb":
		if actualSize > maxThumbSize {
			return &materialFileErr{400, fmt.Sprintf("缩略图过大：%d KB（最大 64 KB），微信公众平台要求缩略图不超过 64KB，请压缩后重新上传", actualSize/1024)}
		}
		if _, ok := thumbFormats[ext]; !ok {
			return &materialFileErr{400, fmt.Sprintf("不支持的缩略图格式：%s，微信公众平台仅支持 JPG 格式", ext)}
		}
		// 校验缩略图可解码
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return &materialFileErr{400, fmt.Sprintf("无法识别的缩略图文件：%s，请确认文件未损坏", header.Filename)}
		}
		// 建议尺寸 (微信推荐 200x200 以内)
		if cfg.Width > 500 || cfg.Height > 500 {
			log.Get().Warnf("[MEDIA] Thumb image dimension hint | filename=%s width=%d height=%d (recommend <= 200x200)",
				header.Filename, cfg.Width, cfg.Height)
		}
	}

	return nil
}

// validateFileSizePreCheck 上传前快速检查 header.Size（避免超大文件被全部读入内存）
func validateFileSizePreCheck(materialType string, header *multipart.FileHeader) *materialFileErr {
	if header.Size <= 0 {
		return nil // SIZE_UNKNOWN，交给后续实际读取后的校验
	}

	switch materialType {
	case "image":
		if header.Size > maxImageSize*2 {
			return &materialFileErr{400, fmt.Sprintf("图片过大：约 %d KB（最大 2 MB），请压缩后重新上传", header.Size/1024)}
		}
	case "voice":
		if header.Size > maxVoiceSize*2 {
			return &materialFileErr{400, fmt.Sprintf("语音过大：约 %d KB（最大 2 MB），请压缩后重新上传", header.Size/1024)}
		}
	case "video":
		if header.Size > maxVideoSize*2 {
			return &materialFileErr{400, fmt.Sprintf("视频过大：约 %d MB（最大 10 MB），请压缩后重新上传", header.Size/(1024*1024))}
		}
	case "thumb":
		if header.Size > maxThumbSize*2 {
			return &materialFileErr{400, fmt.Sprintf("缩略图过大：约 %d KB（最大 64 KB），请压缩后重新上传", header.Size/1024)}
		}
	}
	return nil
}

// Handler 素材管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建素材处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetMaterialList 获取素材列表
func (h *Handler) GetMaterialList() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	materialType := h.GetString("type")
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	source := h.GetString("source", "local")
	isTemporaryStr := h.GetString("is_temporary")

	var isTemporary *bool
	if isTemporaryStr == "true" {
		t := true
		isTemporary = &t
	} else if isTemporaryStr == "false" {
		f := false
		isTemporary = &f
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	log.Get().Infof("[MEDIA] GetMaterialList | request_id=%s client_ip=%s type=%s page=%d page_size=%d source=%s is_temporary=%v",
		requestID, clientIP, materialType, page, pageSize, source, isTemporary)

	svc := media.GetMediaService()

	if source == "wechat" {
		materials, total, err := svc.GetMaterialList(materialType, (page-1)*pageSize, pageSize)
		if err != nil {
			if h.HandleError(err, "获取素材列表") {
				return
			}
			return
		}
		log.Get().Infof("[MEDIA] GetMaterialList success | request_id=%s source=wechat total=%d duration=%v",
			requestID, total, time.Since(startTime))
		h.Success(MaterialListResponse{
			List:     materials,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		})
	} else {
		// 如果指定了临时/永久筛选，使用新方法
		if isTemporary != nil {
			materials, total, err := svc.GetLocalMaterialListWithTempFilter(materialType, isTemporary, page, pageSize)
			if err != nil {
				if h.HandleError(err, "获取本地素材列表") {
					return
				}
				return
			}
			log.Get().Infof("[MEDIA] GetMaterialList success | request_id=%s source=local is_temporary=%v total=%d duration=%v",
				requestID, *isTemporary, total, time.Since(startTime))
			h.Success(MaterialListResponse{
				List:     materials,
				Total:    total,
				Page:     page,
				PageSize: pageSize,
			})
		} else {
			materials, total, err := svc.GetLocalMaterialList(materialType, page, pageSize)
			if err != nil {
				if h.HandleError(err, "获取本地素材列表") {
					return
				}
				return
			}
			log.Get().Infof("[MEDIA] GetMaterialList success | request_id=%s source=local total=%d duration=%v",
				requestID, total, time.Since(startTime))
			h.Success(MaterialListResponse{
				List:     materials,
				Total:    total,
				Page:     page,
				PageSize: pageSize,
			})
		}
	}
}

// GetMaterial 获取单个素材
func (h *Handler) GetMaterial() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	id, _ := h.GetInt(":id")

	log.Get().Infof("[MEDIA] GetMaterial | request_id=%s client_ip=%s id=%d", requestID, clientIP, id)

	svc := media.GetMediaService()
	material, err := svc.GetLocalMaterialByID(int64(id))
	if err != nil {
		log.Get().Warnf("[MEDIA] GetMaterial failed: not found | request_id=%s id=%d", requestID, id)
		h.Fail(404, "素材不存在")
		return
	}

	log.Get().Infof("[MEDIA] GetMaterial success | request_id=%s id=%d duration=%v", requestID, id, time.Since(startTime))
	h.Success(material)
}

// UploadMaterial 上传素材
func (h *Handler) UploadMaterial() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	// 判断是否临时素材
	isTemporary := h.GetString("is_temporary") == "true"

	// 优先从 query/args 读取，再从 JSON body 读取
	materialType := h.GetString("type")
	if materialType == "" && h.Ctx.Request.Method == "POST" {
		var req struct {
			Type string `json:"type"`
		}
		if err := h.ParseJSON(&req); err == nil && req.Type != "" {
			materialType = req.Type
		}
	}
	if materialType == "" {
		materialType = "image"
	}

	// 临时素材类型校验（不支持 news）
	if isTemporary {
		validTempTypes := map[string]bool{"image": true, "voice": true, "video": true, "thumb": true}
		if !validTempTypes[materialType] {
			h.Fail(400, "临时素材不支持的上传类型，仅支持: image / voice / video / thumb")
			return
		}
	}

	file, header, err := h.GetFile("file")
	if err != nil {
		log.Get().Warnf("[MEDIA] UploadMaterial failed: get file error | request_id=%s error=%v", requestID, err)
		h.Fail(400, "Failed to get file: "+err.Error())
		return
	}
	defer file.Close()

	// 上传前快速大小校验（避免超大文件被全部读入内存）
	if preErr := validateFileSizePreCheck(materialType, header); preErr != nil {
		h.Fail(preErr.code, preErr.msg)
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.ErrorEntry("UploadMedia: read file failed").
			WithField("request_id", requestID).
			WithError(err).
			Log()
		h.Fail(500, "Failed to read file: "+err.Error())
		return
	}

	// 文件大小与格式校验（微信公众平台规范）
	if valErr := validateMaterialFile(materialType, header, data); valErr != nil {
		h.Fail(valErr.code, valErr.msg)
		return
	}

	svc := media.GetMediaService()

	// 检查同名素材（所有类型统一命名空间，不允许重名）
	if dupErr := svc.CheckDuplicateName(header.Filename); dupErr != nil {
		h.Fail(400, dupErr.Error())
		return
	}

	var result interface{}
	var uploadErr error

	if isTemporary {
		log.Get().Infof("[MEDIA] 上传临时素材 | request_id=%s client_ip=%s type=%s name=%s size=%d",
			requestID, clientIP, materialType, header.Filename, len(data))
		material, tempErr := svc.UploadTempMedia(data, header.Filename, materialType)
		if tempErr != nil {
			if h.HandleError(tempErr, "上传临时素材") {
				return
			}
			return
		}
		result = map[string]interface{}{
			"media_id":   material.MediaID,
			"type":       material.MediaType,
			"name":       material.Name,
			"expires_at": material.ExpiresAt,
			"file_size":  material.FileSize,
		}
	} else {
		switch materialType {
		case "image":
			log.Get().Infof("[MEDIA] UploadMaterial | request_id=%s client_ip=%s type=image filename=%s size=%d",
				requestID, clientIP, header.Filename, len(data))
			result, uploadErr = svc.UploadImageBytes(data, header.Filename)
		case "voice":
			log.Get().Infof("[MEDIA] UploadMaterial | request_id=%s client_ip=%s type=voice filename=%s size=%d",
				requestID, clientIP, header.Filename, len(data))
			result, uploadErr = svc.UploadVoiceBytes(data, header.Filename)
		case "video":
			title := h.GetString("title")
			introduction := h.GetString("introduction")
			if title == "" {
				title = header.Filename
			}

			// 微信要求：标题不超过64个字符，简介不超过120个字符
			if len([]rune(title)) > 64 {
				h.Fail(400, fmt.Sprintf("视频标题不能超过64个字符，当前%d个字符", len([]rune(title))))
				return
			}
			if len([]rune(introduction)) > 120 {
				h.Fail(400, fmt.Sprintf("视频简介不能超过120个字符，当前%d个字符", len([]rune(introduction))))
				return
			}

			log.Get().Infof("[MEDIA] UploadMaterial | request_id=%s client_ip=%s type=video filename=%s title=%s size=%d",
				requestID, clientIP, header.Filename, title, len(data))
			result, uploadErr = svc.UploadVideoBytes(data, header.Filename, title, introduction)
		case "thumb":
			log.Get().Infof("[MEDIA] UploadMaterial | request_id=%s client_ip=%s type=thumb filename=%s size=%d",
				requestID, clientIP, header.Filename, len(data))
			result, uploadErr = svc.UploadThumbBytes(data, header.Filename)
		default:
			log.Get().Warnf("[MEDIA] UploadMaterial failed: unsupported type | request_id=%s type=%s", requestID, materialType)
			h.Fail(400, "不支持的素材类型: "+materialType)
			return
		}

		if uploadErr != nil {
			if h.HandleError(uploadErr, "上传素材") {
				return
			}
			return
		}
	}

	log.Get().Infof("[MEDIA] UploadMaterial success | request_id=%s is_temporary=%v duration=%v",
		requestID, isTemporary, time.Since(startTime))

	h.Success(result)
}

// UploadNews 上传图文消息
func (h *Handler) UploadNews() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	var req UploadNewsRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "无效的请求参数")
		return
	}

	log.Get().Infof("[MEDIA] UploadNews | request_id=%s client_ip=%s article_count=%d",
		requestID, clientIP, len(req.Articles))

	// 转换 DTO 到内部服务类型
	articles := make([]media.NewsArticle, 0, len(req.Articles))
	for _, a := range req.Articles {
		articles = append(articles, media.NewsArticle{
			Title:            a.Title,
			ThumbMediaID:     a.ThumbMediaID,
			Author:           a.Author,
			Digest:           a.Digest,
			ShowCoverPic:     a.ShowCoverPic,
			Content:          a.Content,
			ContentSourceURL: a.ContentSourceURL,
		})
	}

	svc := media.GetMediaService()

	// 检查同名素材（图文用第一篇标题作为名称）
	if len(articles) > 0 {
		if dupErr := svc.CheckDuplicateName(articles[0].Title); dupErr != nil {
			h.Fail(400, dupErr.Error())
			return
		}
	}

	result, err := svc.UploadNews(articles)
	if err != nil {
		if h.HandleError(err, "上传图文") {
			return
		}
		return
	}

	log.Get().Infof("[MEDIA] UploadNews success | request_id=%s media_id=%s duration=%v",
		requestID, result.MediaID, time.Since(startTime))

	h.Success(result)
}

// DeleteMaterialByLocalID 根据本地DB主键删除素材（兼容 media_id 为空的旧数据）
// DELETE /wechat/media/local/:id
func (h *Handler) DeleteMaterialByLocalID() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	idStr := h.GetString(":id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		h.Fail(400, "无效的素材 ID")
		return
	}

	log.Get().Infof("[MEDIA] DeleteMaterialByLocalID | request_id=%s client_ip=%s local_id=%d", requestID, clientIP, id)

	svc := media.GetMediaService()
	if err := svc.DeleteMaterialByID(id); err != nil {
		if h.HandleError(err, "删除素材") {
			return
		}
		return
	}

	log.Get().Infof("[MEDIA] DeleteMaterialByLocalID success | request_id=%s local_id=%d duration=%v",
		requestID, id, time.Since(startTime))
	h.SuccessMsg("素材已删除")
}

// DeleteMaterial 删除素材
func (h *Handler) DeleteMaterial() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	id := h.GetString(":id")

	log.Get().Infof("[MEDIA] DeleteMaterial | request_id=%s client_ip=%s id=%s", requestID, clientIP, id)

	svc := media.GetMediaService()
	if err := svc.DeleteMaterial(id); err != nil {
		if h.HandleError(err, "删除素材") {
			return
		}
		return
	}

	log.Get().Infof("[MEDIA] DeleteMaterial success | request_id=%s id=%s duration=%v", requestID, id, time.Since(startTime))
	h.SuccessMsg("素材已删除")
}

// GetMaterialCount 获取素材统计
func (h *Handler) GetMaterialCount() {
	isTemporaryStr := h.GetString("is_temporary")

	svc := media.GetMediaService()

	// 如果指定了临时/永久筛选，使用 DB 级别 COUNT GROUP BY
	if isTemporaryStr == "true" || isTemporaryStr == "false" {
		filterTemp := isTemporaryStr == "true"
		counts, err := svc.GetMaterialCountByType(&filterTemp)
		if err != nil {
			if h.HandleError(err, "获取素材统计") {
				return
			}
			return
		}
		h.Success(counts)
		return
	}

	count, err := svc.GetMaterialCountByType(nil)
	if err != nil {
		if h.HandleError(err, "获取素材统计") {
			return
		}
		return
	}

	h.Success(count)
}

// GetMaterialTypes 获取素材类型
func (h *Handler) GetMaterialTypes() {
	types := []MaterialTypeItem{
		{Value: "image", Label: "图片"},
		{Value: "voice", Label: "语音"},
		{Value: "video", Label: "视频"},
		{Value: "thumb", Label: "缩略图"},
		{Value: "news", Label: "图文"},
	}
	h.Success(types)
}

// SyncMaterialsFromWechat 从微信同步素材
func (h *Handler) SyncMaterialsFromWechat() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	// 优先从 query/args 读取（GET 请求），再从 JSON body 读取（POST 请求）
	materialType := h.GetString("type")
	// 封面缩略图搜索时同时返回缩略图和图片类型的素材
	if materialType == "thumb" {
		materialType = "thumb,image"
	}
	if materialType == "" && h.Ctx.Request.Method == "POST" {
		// POST JSON body 兼容（如缩略图选择器的 "从微信同步" 按钮）
		var req struct {
			Type string `json:"type"`
		}
		if err := h.ParseJSON(&req); err == nil && req.Type != "" {
			materialType = req.Type
		}
	}
	if materialType == "" {
		materialType = "image"
	}

	log.Get().Infof("[MEDIA] SyncMaterialsFromWechat | request_id=%s client_ip=%s type=%s",
		requestID, clientIP, materialType)

	svc := media.GetMediaService()

	var synced atomic.Int64
	var failed atomic.Int64
	var minioFailed atomic.Int64
	offset := 0
	batchSize := 20
	totalFetched := 0
	totalCount := int64(0)

	// 协程池并发数：同时最多 3 个素材并行下载上传
	const maxWorkers = 3

	// 分页拉取全部素材
	for {
		materials, total, err := svc.GetMaterialList(materialType, offset, batchSize)
		if err != nil {
			if h.HandleError(err, "从微信获取素材") {
				return
			}
			return
		}

		if offset == 0 {
			totalCount = total
		}

		// 协程池：并行下载上传（大幅加速大文件处理，特别是视频）
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup

		for _, m := range materials {

			// 检查是否已存在
			existing, _ := svc.GetLocalMaterialByMediaID(m.MediaID)
			exists := existing != nil
			if exists {
				m.ID = existing.ID
				m.LocalPath = existing.LocalPath
				m.FileSize = existing.FileSize
				m.AppID = existing.AppID
				m.CreatedAt = existing.CreatedAt
			}

			if m.MediaType == "news" {
				// 图文素材无需下载文件，直接保存
				if exists {
					if svc.UpdateMaterial(&m) != nil {
						failed.Add(1)
					} else {
						synced.Add(1)
					}
				} else {
					if svc.CreateMaterial(&m) != nil {
						// 并发场景可能因 UNIQUE 约束冲突导致 Create 失败，回退到 Update
						if svc.UpdateMaterial(&m) != nil {
							failed.Add(1)
						} else {
							synced.Add(1)
						}
					} else {
						synced.Add(1)
					}
				}
				continue
			}

			// 非图文素材：协程中下载 + 上传到 MinIO
			wg.Add(1)
			sem <- struct{}{} // 获取信号量，满时阻塞直到有协程完成

			go func(m models.Material, exists bool) {
				defer wg.Done()
				defer func() { <-sem }() // 释放信号量

				// 兜底 panic 恢复，避免单个素材异常导致进程崩溃
				defer func() {
					if r := recover(); r != nil {
						log.Get().Errorf("[MEDIA] goroutine panic during sync | media_id=%s name=%s panic=%v",
							m.MediaID, m.Name, r)
						minioFailed.Add(1)
					}
				}()

				localURL, size, minioErr := svc.DownloadAndBackupToMinIO(m.MediaID, m.UpdateTime, m.MediaType)

				if minioErr != nil {
					log.Get().Warnf("[MEDIA] SyncMaterialsFromWechat: MinIO backup failed | media_id=%s name=%s error=%v",
						m.MediaID, m.Name, minioErr)
					minioFailed.Add(1)
				} else {
					m.LocalPath = localURL
					m.FileSize = size
				}

				if exists {
					if svc.UpdateMaterial(&m) != nil {
						failed.Add(1)
					} else {
						synced.Add(1)
					}
				} else {
					if svc.CreateMaterial(&m) != nil {
						// 并发场景可能因 UNIQUE 约束冲突导致 Create 失败，回退到 Update
						if svc.UpdateMaterial(&m) != nil {
							failed.Add(1)
						} else {
							synced.Add(1)
						}
					} else {
						synced.Add(1)
					}
				}
			}(m, exists)
		}

		wg.Wait() // 等待当前批次所有协程完成

		totalFetched += len(materials)
		offset += batchSize

		if totalFetched >= int(totalCount) || len(materials) == 0 {
			break
		}
	}

	syncedVal := synced.Load()
	failedVal := failed.Load()
	minioFailedVal := minioFailed.Load()

	log.Get().Infof("[MEDIA] SyncMaterialsFromWechat success | request_id=%s synced=%d failed=%d minio_failed=%d total_wechat=%d duration=%v",
		requestID, syncedVal, failedVal, minioFailedVal, totalCount, time.Since(startTime))

	message := fmt.Sprintf("成功同步 %d 个素材，失败 %d 个", syncedVal, failedVal)
	if minioFailedVal > 0 {
		message += fmt.Sprintf("（%d 个文件备份到 MinIO 失败，播放仍可通过微信 CDN 正常使用）", minioFailedVal)
	}

	h.Success(SyncMaterialResponse{
		Synced:      syncedVal,
		Failed:      failedVal,
		MinioFailed: minioFailedVal,
		Total:       totalCount,
		Message:     message,
	})
}

// PreviewMaterial 预览素材
func (h *Handler) PreviewMaterial() {
	ticket := h.GetString("ticket")

	if ticket == "" {
		h.Fail(400, "ticket is required")
		return
	}

	h.Success(PreviewMaterialResponse{
		Ticket: ticket,
		URL:    fmt.Sprintf("https://mp.weixin.qq.com/mp/redirect?ticket=%s", ticket),
	})
}

// BatchDeleteMaterials 批量删除素材
func (h *Handler) BatchDeleteMaterials() {
	var req BatchDeleteMaterialsRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	svc := media.GetMediaService()
	deleted := 0
	failed := 0
	for _, mediaID := range req.MediaIDs {
		if err := svc.DeleteMaterial(mediaID); err != nil {
			failed++
		} else {
			deleted++
		}
	}

	h.Success(BatchDeleteMaterialResponse{
		Deleted: deleted,
		Failed:  failed,
		Message: "成功删除 " + strconv.Itoa(deleted) + " 个素材" + condStr(failed > 0, "，"+strconv.Itoa(failed)+" 个失败", ""),
	})
}

// BatchDeleteMaterialsByLocalIDs 按本地 DB 主键批量删除素材
// POST /wechat/media/batch-delete-local
// 适用于媒体素材 (media_id 可能为空的旧临时缩略图历史遗留数据)
func (h *Handler) BatchDeleteMaterialsByLocalIDs() {
	var req BatchDeleteMaterialsByLocalIDsRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	if len(req.LocalIDs) == 0 {
		h.Fail(400, "local_ids 不能为空")
		return
	}

	svc := media.GetMediaService()
	deleted := 0
	failed := 0
	for _, id := range req.LocalIDs {
		if err := svc.DeleteMaterialByID(id); err != nil {
			failed++
		} else {
			deleted++
		}
	}

	h.Success(BatchDeleteMaterialResponse{
		Deleted: deleted,
		Failed:  failed,
		Message: "成功删除 " + strconv.Itoa(deleted) + " 个素材" + condStr(failed > 0, "，"+strconv.Itoa(failed)+" 个失败", ""),
	})
}

// condStr 条件字符串
func condStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// SearchMaterials 搜索素材（DB 级别关键字搜索 + 分页）
func (h *Handler) SearchMaterials() {
	keyword := h.GetString("keyword")
	materialType := h.GetString("type")
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	isTemporaryStr := h.GetString("is_temporary")

	var isTemporary *bool
	if isTemporaryStr == "true" {
		t := true
		isTemporary = &t
	} else if isTemporaryStr == "false" {
		f := false
		isTemporary = &f
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	svc := media.GetMediaService()

	// 优先尝试从缓存搜索（无关键字时使用缓存更高效）
	if keyword == "" {
		materials, total, err := svc.GetLocalMaterialListWithTempFilter(materialType, isTemporary, page, pageSize)
		if err != nil {
			if h.HandleError(err, "搜索素材") {
				return
			}
			return
		}
		h.Success(SearchMaterialResponse{
			List:     materials,
			Total:    int(total),
			Page:     page,
			PageSize: pageSize,
			Keyword:  keyword,
		})
		return
	}

	// 有关键字时走 DB 查询（缓存中没有反向索引，关键字搜索必须查 DB）
	materials, total, err := svc.SearchMaterialsFromDB(materialType, isTemporary, keyword, offset, pageSize)
	if err != nil {
		if h.HandleError(err, "搜索素材") {
			return
		}
		return
	}
	h.Success(SearchMaterialResponse{
		List:     materials,
		Total:    int(total),
		Page:     page,
		PageSize: pageSize,
		Keyword:  keyword,
	})
}

// GetImageURL 获取图片URL
func (h *Handler) GetImageURL() {
	mediaIDStr := h.GetString("media_id")
	if mediaIDStr == "" {
		h.Fail(400, "media_id is required")
		return
	}

	svc := media.GetMediaService()

	// 先尝试按本地ID查询（数字格式）
	mediaIDInt, err := strconv.ParseInt(mediaIDStr, 10, 64)
	if err == nil && mediaIDInt > 0 {
		material, err := svc.GetLocalMaterialByID(mediaIDInt)
		if err == nil {
			h.Success(ImageURLResponse{
				MediaID: material.MediaID,
				URL:     material.URL,
			})
			return
		}
	}

	// 按微信 media_id（字符串格式）查询
	material, err := svc.GetLocalMaterialByMediaID(mediaIDStr)
	if err != nil {
		h.Fail(404, "素材不存在")
		return
	}
	h.Success(ImageURLResponse{
		MediaID: material.MediaID,
		URL:     material.URL,
	})
}

// DownloadMaterial 代理下载素材文件（用于视频/语音播放）
// GET /wechat/media/download/:mediaId
// 优先从 MinIO 本地缓存获取（302 重定向），本地无缓存时从微信 API 实时拉取
// 同时支持永久素材和临时素材（从 DB 中的 is_temporary 标记自动判断）
func (h *Handler) DownloadMaterial() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	mediaID := h.Ctx.Input.Param(":mediaId")

	if mediaID == "" {
		h.Fail(400, "media_id is required")
		return
	}

	log.Get().Infof("[MEDIA] DownloadMaterial | request_id=%s media_id=%s", requestID, mediaID)

	svc := media.GetMediaService()

	// 查本地 DB 获取素材信息（含 is_temporary 标记）
	material, _ := svc.GetLocalMaterialByMediaID(mediaID)
	name := mediaID
	mediaType := ""
	isTemporary := h.GetString("is_temporary") == "true"
	if material != nil {
		if material.Name != "" {
			name = material.Name
		}
		mediaType = material.MediaType
		isTemporary = material.IsTemporary
	}

	// 优先使用 MinIO 本地缓存（生成新的预签名 URL 后 302 重定向）
	if material != nil && material.LocalPath != "" {
		presignedURL := svc.GetPresignedDownloadURL(material)
		if presignedURL != "" {
			log.Get().Infof("[MEDIA] DownloadMaterial redirect to MinIO (presigned) | request_id=%s media_id=%s",
				requestID, mediaID)
			h.Ctx.Output.Header("Cache-Control", "private, max-age=3600")
			h.Ctx.Redirect(302, presignedURL)
			return
		}
		log.Get().Warnf("[MEDIA] DownloadMaterial presigned URL generation failed, falling back | request_id=%s media_id=%s",
			requestID, mediaID)
	}

	// 本地无缓存，从微信 API 实时拉取（根据 is_temporary 调用不同接口）
	log.Get().Infof("[MEDIA] DownloadMaterial from WeChat API | request_id=%s media_id=%s type=%s is_temporary=%v",
		requestID, mediaID, mediaType, isTemporary)

	var resp *http.Response
	var err error
	if isTemporary {
		resp, err = svc.GetTempMediaRaw(mediaID)
	} else {
		resp, err = svc.DownloadMaterialRaw(mediaID)
	}
	if err != nil {
		if h.HandleError(err, "下载素材") {
			return
		}
		return
	}
	defer resp.Body.Close()

	// 转发响应头
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	h.Ctx.Output.Header("Content-Type", contentType)
	h.Ctx.Output.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, sanitizeFilename(name)))

	// 设置缓存头（视频/音频建议短时间缓存）
	h.Ctx.Output.Header("Cache-Control", "private, max-age=3600")

	// 流式写入响应
	h.Ctx.ResponseWriter.WriteHeader(200)
	written, copyErr := io.Copy(h.Ctx.ResponseWriter, resp.Body)

	elapsed := time.Since(startTime)
	if copyErr != nil {
		log.ErrorEntry("DownloadMaterial stream failed").
			WithField("request_id", requestID).
			WithError(copyErr).
			Log()
	} else {
		log.Get().Infof("[MEDIA] DownloadMaterial success | request_id=%s media_id=%s type=%s is_temporary=%v size=%d duration=%v",
			requestID, mediaID, mediaType, isTemporary, written, elapsed)
	}
}

// sanitizeFilename 清理文件名中的危险字符，防止 HTTP 头注入
func sanitizeFilename(name string) string {
	safe := strings.ReplaceAll(name, `"`, `'`)
	safe = strings.ReplaceAll(safe, `\`, ``)
	safe = strings.ReplaceAll(safe, "\n", "")
	safe = strings.ReplaceAll(safe, "\r", "")
	return safe
}

// MediaHandler 向后兼容别名
type MediaHandler = Handler
