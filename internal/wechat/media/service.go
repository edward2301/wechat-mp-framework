// Package media 微信素材管理服务
//
// 存储策略：DB 主存储（PostgreSQL）+ Redis 缓存（双写）
//   - 写操作：先写 DB → 再写 Redis（Redis 失败不阻塞）
//   - 读操作：Redis 优先 → 未命中查 DB → 回填 Redis
//   - 删除操作：先删 DB → 再清 Redis
//   - Redis Key 使用 media_id 作为标识（微信素材的唯一业务主键）
package media

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/dualstore"
	"wechat-beego-framework/services/storage"
	"wechat-beego-framework/services/wechat_core"
)

// HTTP客户端（带超时控制）
var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// materialModelType Material 的 reflect.Type，供 DualStore 使用
var materialModelType = reflect.TypeOf(models.Material{})

// mediaDualStore 永久素材双写存储（Redis 永不过期）
var mediaDualStore = dualstore.NewDualStore(dualstore.DualStoreConfig{
	KeyPrefix:     cache.PrefixMedia,
	IDsSetSuffix:  "ids",
	CacheTTL:      0, // 永不过期（素材数据变化由双写保证一致性）
	LockKey:       "",
	IDField:       "media_id",
	IDFieldGoName: "MediaID",
	LogTag:        "[MEDIA]",
})

// tempMediaDualStore 临时素材双写存储（Redis 72h 自动过期，与微信 CDN 过期时间对齐）
var tempMediaDualStore = dualstore.NewDualStore(dualstore.DualStoreConfig{
	KeyPrefix:     cache.PrefixMedia,
	IDsSetSuffix:  "ids",
	CacheTTL:      72 * 3600, // 72 小时
	LockKey:       "",
	IDField:       "media_id",
	IDFieldGoName: "MediaID",
	LogTag:        "[MEDIA-TEMP]",
})

// MediaService 素材服务
type MediaService struct{}

var (
	mediaService     *MediaService
	mediaServiceOnce sync.Once
)

// GetMediaService 获取素材服务实例（线程安全单例）
func GetMediaService() *MediaService {
	mediaServiceOnce.Do(func() {
		mediaService = &MediaService{}
	})
	return mediaService
}

// UploadImage 上传图片素材（永久）
func (s *MediaService) UploadImage(filePath string) (*models.Material, error) {
	return s.uploadMaterial(filePath, models.MediaTypeImage, "image")
}

// UploadImageBytes 从字节数据上传图片素材
func (s *MediaService) UploadImageBytes(fileData []byte, filename string) (*models.Material, error) {
	return s.uploadMaterialFromBytes(fileData, filename, models.MediaTypeImage, "image")
}

// UploadVoice 上传语音素材（永久）
func (s *MediaService) UploadVoice(filePath string) (*models.Material, error) {
	return s.uploadMaterial(filePath, models.MediaTypeVoice, "voice")
}

// UploadVoiceBytes 从字节数据上传语音素材
func (s *MediaService) UploadVoiceBytes(fileData []byte, filename string) (*models.Material, error) {
	return s.uploadMaterialFromBytes(fileData, filename, models.MediaTypeVoice, "voice")
}

// UploadVideo 上传视频素材（永久）
func (s *MediaService) UploadVideo(filePath string, title, introduction string) (*models.Material, error) {
	return s.uploadVideoMaterial(filePath, title, introduction)
}

// UploadVideoBytes 从字节数据上传视频素材
func (s *MediaService) UploadVideoBytes(fileData []byte, filename, title, introduction string) (*models.Material, error) {
	return s.uploadVideoMaterialFromBytes(fileData, filename, title, introduction, int64(len(fileData)))
}

// UploadThumb 上传缩略图素材（永久）
func (s *MediaService) UploadThumb(filePath string) (*models.Material, error) {
	return s.uploadMaterial(filePath, models.MediaTypeThumb, "thumb")
}

// UploadThumbBytes 从字节数据上传缩略图素材
func (s *MediaService) UploadThumbBytes(fileData []byte, filename string) (*models.Material, error) {
	return s.uploadMaterialFromBytes(fileData, filename, models.MediaTypeThumb, "thumb")
}

// UploadNews 上传图文素材（永久）
func (s *MediaService) UploadNews(articles []NewsArticle) (*models.Material, error) {
	return s.uploadNewsMaterial(articles)
}

// uploadMaterial 通用的素材上传方法
func (s *MediaService) uploadMaterial(filePath string, mediaType string, apiType string) (*models.Material, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// 读取文件内容
	fileData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return s.uploadMaterialFromBytes(fileData, filepath.Base(filePath), mediaType, apiType)
}

// uploadMaterialFromBytes 从字节数组上传素材
// 双写策略：微信 API → MinIO 备份 → DB 持久化 → Redis 缓存
func (s *MediaService) uploadMaterialFromBytes(fileData []byte, filename string, mediaType string, apiType string) (*models.Material, error) {
	client := wechat_core.GetWechatAPIClient()
	token, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// 构建表单请求
	apiURL := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/material/add_material?access_token=%s&type=%s", token, apiType)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("media", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	part.Write(fileData)
	writer.Close()

	req, err := http.NewRequest("POST", apiURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 使用带超时的HTTP客户端
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to wechat: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result UploadResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "上传"+mediaType+"素材")
	}

	// 保存到 MinIO（本地备份，失败仅告警不中断）
	contentType := http.DetectContentType(fileData)
	storageSvc := storage.GetStorageService()

	now := time.Now()
	material := &models.Material{
		MediaID:    result.MediaID,
		Name:       filename,
		MediaType:  mediaType,
		URL:        result.URL,
		ThumbURL:   result.ThumbURL,
		AppID:      utils.GetConfig("wechat_appid"),
		FileSize:   int64(len(fileData)),
		UpdateTime: now,
		CreatedAt:  now,
	}

	localURL, minioErr := storageSvc.UploadMedia(result.MediaID, fileData, contentType, time.Now(), mediaType)
	if minioErr != nil {
		log.Get().Warnf("[MEDIA] MinIO upload failed (backup only) | media_id=%s error=%v", result.MediaID, minioErr)
	} else {
		material.LocalPath = localURL
		log.Get().Infof("[MEDIA] MinIO upload success | media_id=%s url=%s", result.MediaID, localURL)
	}

	// 双写：DB + Redis
	if err := s.dualCreateMaterial(material); err != nil {
		return nil, fmt.Errorf("failed to save material: %w", err)
	}

	return material, nil
}

// uploadVideoMaterial 上传视频素材（需要额外的description）
func (s *MediaService) uploadVideoMaterial(filePath, title, introduction string) (*models.Material, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	fileData, _ := io.ReadAll(file)

	return s.uploadVideoMaterialFromBytes(fileData, filepath.Base(filePath), title, introduction, fileInfo.Size())
}

// uploadVideoMaterialFromBytes 从字节数据上传视频素材
// 双写策略：微信 API → MinIO 备份 → DB 持久化 → Redis 缓存
func (s *MediaService) uploadVideoMaterialFromBytes(fileData []byte, filename, title, introduction string, fileSize int64) (*models.Material, error) {
	client := wechat_core.GetWechatAPIClient()
	token, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/material/add_material?access_token=%s&type=video", token)

	// 构建表单
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("media", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	part.Write(fileData)

	// 添加视频描述
	desc := map[string]string{
		"title":        title,
		"introduction": introduction,
	}
	descBytes, _ := json.Marshal(desc)
	writer.WriteField("description", string(descBytes))

	writer.Close()

	req, err := http.NewRequest("POST", apiURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 使用带超时的HTTP客户端
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to wechat: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result UploadResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "上传视频素材")
	}

	contentType := http.DetectContentType(fileData)
	storageSvc := storage.GetStorageService()

	now := time.Now()
	material := &models.Material{
		MediaID:      result.MediaID,
		Name:         filename,
		MediaType:    models.MediaTypeVideo,
		URL:          result.URL,
		Title:        title,
		Introduction: introduction,
		FileSize:     fileSize,
		AppID:        utils.GetConfig("wechat_appid"),
		UpdateTime:   now,
		CreatedAt:    now,
	}

	localURL, minioErr := storageSvc.UploadMedia(result.MediaID, fileData, contentType, time.Now(), models.MediaTypeVideo)
	if minioErr != nil {
		log.Get().Warnf("[MEDIA] MinIO upload failed (backup only) | media_id=%s error=%v", result.MediaID, minioErr)
	} else {
		material.LocalPath = localURL
		log.Get().Infof("[MEDIA] MinIO upload success | media_id=%s url=%s", result.MediaID, localURL)
	}

	// 双写：DB + Redis
	if err := s.dualCreateMaterial(material); err != nil {
		return nil, fmt.Errorf("failed to save material: %w", err)
	}

	return material, nil
}

// uploadNewsMaterial 上传图文素材
// 双写策略：微信 API → DB 持久化 → Redis 缓存
func (s *MediaService) uploadNewsMaterial(articles []NewsArticle) (*models.Material, error) {
	client := wechat_core.GetWechatAPIClient()

	// 先上传封面图片获取thumb_media_id
	if len(articles) == 0 {
		return nil, fmt.Errorf("articles cannot be empty")
	}

	// 构建图文内容
	newsArticles := make([]map[string]interface{}, len(articles))
	for i, art := range articles {
		newsArticles[i] = map[string]interface{}{
			"title":              art.Title,
			"thumb_media_id":     art.ThumbMediaID,
			"author":             art.Author,
			"digest":             art.Digest,
			"show_cover_pic":     art.ShowCoverPic,
			"content":            art.Content,
			"content_source_url": art.ContentSourceURL,
			"url":                art.URL,
			"pic_url":            art.PicURL,
		}
	}

	newsData := map[string]interface{}{
		"articles": newsArticles,
	}

	jsonData, _ := json.Marshal(newsData)
	apiURL := "https://api.weixin.qq.com/cgi-bin/material/add_news"

	resp, err := client.WechatHTTPPost(apiURL, jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to upload news: %w", err)
	}

	var result struct {
		MediaID string `json:"media_id"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "上传图文素材")
	}

	now := time.Now()
	material := &models.Material{
		MediaID:      result.MediaID,
		Name:         articles[0].Title,
		MediaType:    models.MediaTypeNews,
		Title:        articles[0].Title,
		Description:  articles[0].Digest,
		ArticleCount: len(articles),
		AppID:        utils.GetConfig("wechat_appid"),
		UpdateTime:   now,
		CreatedAt:    now,
	}

	// 双写：DB + Redis
	if err := s.dualCreateMaterial(material); err != nil {
		return nil, fmt.Errorf("failed to save material: %w", err)
	}

	return material, nil
}

// UploadResult 上传结果
type UploadResult struct {
	MediaID  string `json:"media_id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
	ErrCode  int    `json:"errcode"`
	ErrMsg   string `json:"errmsg"`
}

// NewsArticle 图文文章
type NewsArticle struct {
	Title            string `json:"title"`
	ThumbMediaID     string `json:"thumb_media_id"`
	Author           string `json:"author"`
	Digest           string `json:"digest"`
	ShowCoverPic     int    `json:"show_cover_pic"`
	Content          string `json:"content"`
	ContentSourceURL string `json:"content_source_url"`
	URL              string `json:"url"`
	PicURL           string `json:"pic_url"`
}

// GetMaterialList 获取素材列表（从微信 API）
func (s *MediaService) GetMaterialList(mediaType string, offset, count int) ([]models.Material, int64, error) {
	client := wechat_core.GetWechatAPIClient()

	apiURL := "https://api.weixin.qq.com/cgi-bin/material/batchget_material"

	reqData := map[string]interface{}{
		"type":   mediaType,
		"offset": offset,
		"count":  count,
	}

	jsonData, _ := json.Marshal(reqData)
	resp, err := client.WechatHTTPPost(apiURL, jsonData)
	if err != nil {
		return nil, 0, err
	}

	var result struct {
		TotalCount int            `json:"total_count"`
		ItemCount  int            `json:"item_count"`
		Items      []MaterialItem `json:"item"`
		ErrCode    int            `json:"errcode"`
		ErrMsg     string         `json:"errmsg"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, 0, err
	}

	// 二次校验：WechatHTTPPost 做了第一层校验，这里兜底 batchget_material 特有的错误结构
	if result.ErrCode != 0 {
		if result.ErrCode == 40004 {
			return nil, 0, fmt.Errorf("微信不支持此素材类型「%s」，请检查公众号类型（订阅号不支持视频/语音永久素材同步）", mediaType)
		}
		return nil, 0, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "获取"+mediaType+"素材列表")
	}

	var materials []models.Material
	for _, item := range result.Items {
		material := models.Material{
			MediaID:    item.MediaID,
			Name:       item.Name,
			MediaType:  mediaType,
			URL:        item.URL,
			ThumbURL:   item.ThumbURL,
			UpdateTime: time.Unix(item.UpdateTime, 0),
		}

		if item.VideoInfo != nil {
			material.Title = item.VideoInfo.Title
			material.Description = item.VideoInfo.Description
		}

		materials = append(materials, material)
	}

	return materials, int64(result.TotalCount), nil
}

// MaterialItem 素材项
type MaterialItem struct {
	MediaID    string     `json:"media_id"`
	Name       string     `json:"name"`
	URL        string     `json:"url"`
	ThumbURL   string     `json:"thumb_url"`
	UpdateTime int64      `json:"update_time"`
	VideoInfo  *VideoInfo `json:"video_info"`
}

// VideoInfo 视频信息
type VideoInfo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// GetMaterial 获取单个素材（从微信 API）
func (s *MediaService) GetMaterial(mediaID string) (*models.Material, error) {
	client := wechat_core.GetWechatAPIClient()

	apiURL := "https://api.weixin.qq.com/cgi-bin/material/get_material"

	reqData := map[string]string{"media_id": mediaID}
	jsonData, _ := json.Marshal(reqData)

	resp, err := client.WechatHTTPPost(apiURL, jsonData)
	if err != nil {
		return nil, err
	}

	var result struct {
		MediaID    string `json:"media_id"`
		UpdateTime int64  `json:"update_time"`
		Title      string `json:"title"`
		Name       string `json:"name"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &models.Material{
		MediaID:    result.MediaID,
		Name:       result.Name,
		Title:      result.Title,
		UpdateTime: time.Unix(result.UpdateTime, 0),
	}, nil
}

// videoMaterialResponse 视频素材 get_material 返回的 JSON 结构
type videoMaterialResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DownURL     string `json:"down_url"`
}

// DownloadMaterialRaw 从微信API下载素材二进制内容（用于视频/语音流式播放）
// 对视频素材的 down_url 支持自动重试（down_url 有时效性）
func (s *MediaService) DownloadMaterialRaw(mediaID string) (*http.Response, error) {
	client := wechat_core.GetWechatAPIClient()
	apiURL := "https://api.weixin.qq.com/cgi-bin/material/get_material"

	reqData := map[string]string{"media_id": mediaID}
	jsonData, _ := json.Marshal(reqData)

	// 最多重试 2 次（处理 down_url 过期场景）
	const maxRetries = 2
	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, err := client.WechatHTTPPostRaw(apiURL, jsonData)
		if err != nil {
			return nil, fmt.Errorf("download material from wechat failed: %w", err)
		}

		contentType := resp.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/json") || strings.Contains(contentType, "text/plain") {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			var apiErr wechat_core.WechatAPIError
			if json.Unmarshal(body, &apiErr) == nil && apiErr.ErrCode != 0 {
				return nil, dto.NewWechatAPIError(apiErr.ErrCode, apiErr.ErrMsg, "下载素材")
			}

			var videoResp videoMaterialResponse
			if json.Unmarshal(body, &videoResp) == nil && videoResp.DownURL != "" {
				cdnResp, err := downloadFromURL(videoResp.DownURL)
				if err == nil {
					return cdnResp, nil
				}
				// down_url 可能过期，重试获取新的 down_url
				if attempt < maxRetries {
					log.Get().Warnf("[MEDIA] CDN download failed, retrying with fresh down_url (attempt %d/%d) | media_id=%s err=%v",
						attempt+1, maxRetries, mediaID, err)
					continue
				}
				return nil, fmt.Errorf("cdn download failed after %d retries: %w", maxRetries+1, err)
			}

			return nil, fmt.Errorf("unexpected response for material download")
		}

		return resp, nil
	}

	return nil, fmt.Errorf("unreachable: max retry exceeded")
}

// downloadFromURL 从指定 URL 下载二进制内容
// 使用独立 CDN 客户端（120s 超时），以兼容大视频文件下载场景
func downloadFromURL(url string) (*http.Response, error) {
	log.Get().Debugf("[MEDIA] downloadFromURL | url=%s", url)

	cdnClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := cdnClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("download from cdn failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("cdn download returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Get().Debugf("[MEDIA] downloadFromURL success | url=%s status=%d content-type=%s content-length=%s",
		url, resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Content-Length"))
	return resp, nil
}

// DownloadAndBackupToMinIO 从微信下载素材文件并备份到 MinIO
func (s *MediaService) DownloadAndBackupToMinIO(mediaID string, updateTime time.Time, mediaType string) (localURL string, fileSize int64, err error) {
	const maxRetries = 3

	var lastErr error
	for attempt := range maxRetries {
		if attempt > 0 {
			backoff := time.Duration(attempt) * 5 * time.Second
			log.Get().Infof("[MEDIA] retrying backup | media_id=%s attempt=%d/%d backoff=%v", mediaID, attempt+1, maxRetries, backoff)
			time.Sleep(backoff)
		}

		localURL, fileSize, err = s.downloadAndBackupOnce(mediaID, updateTime, mediaType)
		if err == nil {
			return localURL, fileSize, nil
		}

		lastErr = err
		log.Get().Warnf("[MEDIA] backup attempt %d/%d failed | media_id=%s error=%v", attempt+1, maxRetries, mediaID, err)
	}

	return "", 0, fmt.Errorf("all %d backup attempts failed: %w", maxRetries, lastErr)
}

// downloadAndBackupOnce 单次下载+上传
// TODO: 改为流式上传（UploadMedia 接受 io.Reader）以避免大文件双重缓冲
func (s *MediaService) downloadAndBackupOnce(mediaID string, updateTime time.Time, mediaType string) (string, int64, error) {
	resp, err := s.DownloadMaterialRaw(mediaID)
	if err != nil {
		return "", 0, fmt.Errorf("download material from wechat failed: %w", err)
	}
	defer resp.Body.Close()

	// 大文件限制：视频 500MB，其他类型 50MB，防止内存溢出
	maxBytes := int64(50 * 1024 * 1024)
	if mediaType == models.MediaTypeVideo {
		maxBytes = 500 * 1024 * 1024
	}
	limitedReader := io.LimitReader(resp.Body, maxBytes+1) // +1 用于溢出检测

	data, err := io.ReadAll(limitedReader)
	if err != nil {
		return "", 0, fmt.Errorf("read material body failed: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return "", 0, fmt.Errorf("素材文件过大（超过 %d MB），不允许下载到内存", maxBytes/(1024*1024))
	}
	if len(data) == 0 {
		return "", 0, fmt.Errorf("downloaded material is empty (0 bytes)")
	}

	storageSvc := storage.GetStorageService()

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = http.DetectContentType(data)
	}
	log.Get().Debugf("[MEDIA] downloadAndBackupOnce | media_id=%s content-type=%s size=%d", mediaID, contentType, len(data))

	localURL, uploadErr := storageSvc.UploadMedia(mediaID, data, contentType, updateTime, mediaType)
	if uploadErr != nil {
		return "", 0, fmt.Errorf("upload to MinIO failed: %w", uploadErr)
	}

	log.Get().Infof("[MEDIA] downloadAndBackupOnce success | media_id=%s local_url=%s size=%d", mediaID, localURL, len(data))
	return localURL, int64(len(data)), nil
}

// DeleteMaterial 删除素材（完整删除：微信 + MinIO + DB + Redis）
// 注意：临时素材没有微信删除 API（3天后自动过期），仅清理本地 MinIO + DB + Redis
func (s *MediaService) DeleteMaterial(mediaID string) error {
	// 拦截空 media_id，避免调用微信 API 浪费配额
	if mediaID == "" {
		return fmt.Errorf("media_id 不能为空")
	}

	// 0. 从 DB 直接查询素材信息（绕过 Redis 缓存，确保在缓存 miss / DB 抖动时也能获取到 isTemporary）
	material, err := s.loadMaterialFromDBByMediaID(mediaID)
	localPath := ""
	isTemporary := false
	if err == nil && material != nil {
		localPath = material.LocalPath
		isTemporary = material.IsTemporary
	} else {
		// DB 查询失败时（如记录已被并发删除、DB 不可用），无法确定素材类型，默认按永久素材处理。
		// 此时可能误调微信 del_material 对临时素材（微信返回 40007，不影响数据），
		// 或 MinIO 路径为空跳过文件清理。两者都是仅影响日志，不产生数据不一致。
		log.Get().Warnf("[MEDIA] DeleteMaterial: 查询本地素材记录失败，按永久素材处理 | media_id=%s error=%v", mediaID, err)
	}

	// 1. 删除微信服务器素材（仅永久素材，临时素材无此 API）
	// 微信 API 失败不中断本地清理，降级为 WARN 日志 + 最终返回错误
	var wechatErr error
	if !isTemporary {
		client := wechat_core.GetWechatAPIClient()

		apiURL := "https://api.weixin.qq.com/cgi-bin/material/del_material"
		reqData := map[string]string{"media_id": mediaID}
		jsonData, _ := json.Marshal(reqData)

		resp, err := client.WechatHTTPPost(apiURL, jsonData)
		if err != nil {
			wechatErr = fmt.Errorf("删除微信素材失败: %w", err)
			log.Get().Warnf("[MEDIA] DeleteMaterial: 微信 API 删除失败（继续清理本地）| media_id=%s error=%v", mediaID, err)
		} else {
			var result struct {
				ErrCode int    `json:"errcode"`
				ErrMsg  string `json:"errmsg"`
			}
			if err := json.Unmarshal(resp, &result); err != nil {
				wechatErr = fmt.Errorf("解析微信响应失败: %w", err)
				log.Get().Warnf("[MEDIA] DeleteMaterial: 微信响应解析失败（继续清理本地）| media_id=%s error=%v", mediaID, err)
			} else if result.ErrCode != 0 {
				wechatErr = fmt.Errorf("微信 API 错误: %s", result.ErrMsg)
				log.Get().Warnf("[MEDIA] DeleteMaterial: 微信 API 返回错误（继续清理本地）| media_id=%s errcode=%d errmsg=%s", mediaID, result.ErrCode, result.ErrMsg)
			}
		}
	} else {
		log.Get().Infof("[MEDIA] DeleteMaterial: 跳过微信 API 删除（临时素材无需调用 del_material）| media_id=%s", mediaID)
	}

	// 2. 删除 MinIO 上的文件
	if localPath != "" {
		storageSvc := storage.GetStorageService()
		objectName := extractObjectName(localPath)
		if objectName != "" {
			if err := storageSvc.DeleteFile(storage.BucketMedia, objectName); err != nil {
				log.Get().Warnf("[MEDIA] DeleteMaterial: MinIO delete failed | object=%s error=%v", objectName, err)
			} else {
				log.Get().Infof("[MEDIA] DeleteMaterial: MinIO delete success | object=%s", objectName)
			}
		}
	}

	// 3. 删除 DB + Redis 记录（永久/临时统一走 DualStore 双删，保证缓存一致性）
	var localErr error
	if isTemporary {
		localErr = tempMediaDualStore.DualDeleteByBizID(materialModelType, mediaID)
		if localErr != nil {
			log.Get().Errorf("[MEDIA] DeleteMaterial: 临时素材双删失败 | media_id=%s error=%v", mediaID, localErr)
		}
	} else {
		localErr = mediaDualStore.DualDeleteByBizID(materialModelType, mediaID)
		if localErr != nil {
			log.Get().Errorf("[MEDIA] DeleteMaterial: 永久素材双删失败 | media_id=%s error=%v", mediaID, localErr)
		}
	}

	// 合并所有错误：本地清理失败 + 微信 API 失败都需要暴露
	if localErr != nil {
		if wechatErr != nil {
			return fmt.Errorf("素材删除部分失败: 本地=%v, 微信=%v", localErr, wechatErr)
		}
		return fmt.Errorf("本地素材记录删除失败: %w", localErr)
	}

	// 微信 API 删除失败不阻塞本地清理，但最终返回错误提示用户重试
	return wechatErr
}

// loadMaterialFromDBByMediaID 绕过 Redis 缓存，直接从 DB 查询素材记录。
// DeleteMaterial 路径专用：Redis 可能已过期或不存在，必须从 DB 获取权威的 isTemporary 标记。
func (s *MediaService) loadMaterialFromDBByMediaID(mediaID string) (*models.Material, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var material models.Material
	if err := o.QueryTable(reflect.New(materialModelType).Interface()).Filter("media_id", mediaID).One(&material); err != nil {
		return nil, err
	}
	return &material, nil
}

// DeleteMaterialByID 根据本地DB主键删除素材（支持 media_id 为空的历史遗留数据）
//
//   - media_id 正常：走标准路径（含微信 API + MinIO + DB/Redis 双删）
//   - media_id 为空：仅做本地清理（MinIO + DB/Redis，微信无对应 API 可调）
//
func (s *MediaService) DeleteMaterialByID(id int64) error {
	material, err := s.GetLocalMaterialByID(id)
	if err != nil {
		return fmt.Errorf("素材不存在")
	}

	// 正常 media_id → 走标准路径（含微信 API）
	if material.MediaID != "" {
		return s.DeleteMaterial(material.MediaID)
	}

	// media_id 为空（历史遗留：旧临时缩略图）
	log.Get().Warnf("[MEDIA] DeleteMaterialByID: media_id 为空，仅执行本地清理 | id=%d type=%s is_temporary=%v",
		material.ID, material.MediaType, material.IsTemporary)

	// 1. 删除 MinIO 文件
	if material.LocalPath != "" {
		storageSvc := storage.GetStorageService()
		objectName := extractObjectName(material.LocalPath)
		if objectName != "" {
			if delErr := storageSvc.DeleteFile(storage.BucketMedia, objectName); delErr != nil {
				log.Get().Warnf("[MEDIA] DeleteMaterialByID: MinIO 清理失败 | id=%d object=%s error=%v",
					material.ID, objectName, delErr)
			} else {
				log.Get().Infof("[MEDIA] DeleteMaterialByID: MinIO 清理成功 | id=%d object=%s",
					material.ID, objectName)
			}
		}
	}

	// 2. DB + Redis 清理（通过 int64 主键定位，避免空 bizID 触发全表删除）
	var localErr error
	if material.IsTemporary {
		localErr = tempMediaDualStore.DualDelete(material, material.ID)
	} else {
		localErr = mediaDualStore.DualDelete(material, material.ID)
	}

	if localErr != nil {
		return fmt.Errorf("本地素材记录删除失败: %w", localErr)
	}

	log.Get().Infof("[MEDIA] DeleteMaterialByID: 本地清理完成 | id=%d", material.ID)
	return nil
}

// GetPresignedDownloadURL 为素材生成新的 MinIO 预签名下载 URL
// 用于 DownloadMaterial handler 的 302 重定向，解决 URL 过期问题
func (s *MediaService) GetPresignedDownloadURL(material *models.Material) string {
	if material == nil || material.LocalPath == "" {
		return ""
	}
	objectName := extractObjectName(material.LocalPath)
	if objectName == "" {
		return ""
	}
	storageSvc := storage.GetStorageService()
	presignedURL, err := storageSvc.GetPresignedURL(storage.BucketMedia, objectName, storage.PresignedExpiry)
	if err != nil {
		log.Get().Warnf("[MEDIA] Failed to generate presigned URL | media_id=%s err=%v", material.MediaID, err)
		return ""
	}
	return presignedURL
}

// extractObjectName 从 MinIO URL 中提取 object name
func extractObjectName(minioURL string) string {
	if minioURL == "" {
		return ""
	}

	if strings.HasPrefix(minioURL, "http://") || strings.HasPrefix(minioURL, "https://") {
		u, err := url.Parse(minioURL)
		if err != nil {
			return ""
		}
		path := strings.TrimPrefix(u.Path, "/")
		parts := strings.SplitN(path, "/", 2)
		if len(parts) > 1 {
			return parts[1]
		}
		return ""
	}

	return minioURL
}

// ============================================================
// 本地存储操作（DB 主存储 + Redis 缓存双写）
// ============================================================

// dualCreateMaterial 双写创建素材：DB Insert → Redis Save
func (s *MediaService) dualCreateMaterial(material *models.Material) error {
	if material.AppID == "" {
		material.AppID = utils.GetConfig("wechat_appid")
	}

	// 通过 DualStore 抽象层双写（确保分布式锁 + bizID 校验 + 操作顺序一致性）
	dbID, err := mediaDualStore.DualCreateByBizID(material)
	if err != nil {
		if isDuplicateKeyError(err) {
			return fmt.Errorf("素材重复上传：media_id=%s 已存在于本地记录中，不允许重复上传", material.MediaID)
		}
		return err
	}

	// 确保 material.ID 被正确设置（ORM Insert 回写 + 显式赋值双重保障）
	if material.ID == 0 {
		material.ID = dbID
	}

	return nil
}

// CreateMaterial 创建本地素材记录（DB + Redis 双写）
// 供同步等场景使用：素材数据已从微信获取，只需本地持久化
func (s *MediaService) CreateMaterial(material *models.Material) error {
	return s.dualCreateMaterial(material)
}

// UpdateMaterial 更新本地素材信息（DB + Redis 双写）
func (s *MediaService) UpdateMaterial(material *models.Material) error {
	return mediaDualStore.DualUpdateByBizID(material, material.MediaID)
}

// DeleteLocalMaterial 删除本地素材记录（DB + Redis 双写）
func (s *MediaService) DeleteLocalMaterial(id int64) error {
	material, err := s.GetLocalMaterialByID(id)
	if err != nil {
		return fmt.Errorf("material not found")
	}
	return mediaDualStore.DualDeleteByBizID(materialModelType, material.MediaID)
}

// GetLocalMaterialList 获取本地素材列表（DB 分页）
func (s *MediaService) GetLocalMaterialList(mediaType string, page, pageSize int) ([]models.Material, int64, error) {
	offset := (page - 1) * pageSize
	return s.getMaterialsFromDBPaginated(mediaType, nil, "", offset, pageSize)
}

// CleanExpiredTempMaterials 清理已过期的临时素材（DB + MinIO）
// 应在定时任务（cron）中定期调用，清理 is_temporary=true AND expires_at < NOW() 的记录
// 返回：已清理数量、失败数量
func (s *MediaService) CleanExpiredTempMaterials() (cleaned int, failed int) {
	o := database.GetORM()
	if o == nil {
		log.Get().Errorf("[MEDIA] CleanExpiredTempMaterials: 数据库不可用，跳过清理")
		return 0, 0
	}

	// 查询所有过期的临时素材
	var expired []models.Material
	_, err := o.QueryTable(reflect.New(materialModelType).Interface()).
		Filter("is_temporary", true).
		Filter("expires_at__lt", time.Now()).
		All(&expired)
	if err != nil {
		log.Get().Errorf("[MEDIA] CleanExpiredTempMaterials: 查询过期临时素材失败 | error=%v", err)
		return 0, 0
	}

	if len(expired) == 0 {
		return 0, 0
	}

	log.Get().Infof("[MEDIA] CleanExpiredTempMaterials: 发现 %d 条过期临时素材，开始清理", len(expired))
	storageSvc := storage.GetStorageService()

	for _, m := range expired {
		// 1. 清理 MinIO 文件
		if m.LocalPath != "" {
			if objectName := extractObjectName(m.LocalPath); objectName != "" {
				if delErr := storageSvc.DeleteFile(storage.BucketMedia, objectName); delErr != nil {
					log.Get().Warnf("[MEDIA] CleanExpiredTempMaterials: MinIO 删除失败 | media_id=%s object=%s error=%v",
						m.MediaID, objectName, delErr)
				}
			}
		}

		// 2. 删除 DB + Redis 记录（统一走 DualStore 双删，保证缓存一致性）
		if delErr := tempMediaDualStore.DualDeleteByBizID(materialModelType, m.MediaID); delErr != nil {
			log.Get().Errorf("[MEDIA] CleanExpiredTempMaterials: 双删失败 | media_id=%s id=%d error=%v",
				m.MediaID, m.ID, delErr)
			failed++
		} else {
			cleaned++
		}
	}

	log.Get().Infof("[MEDIA] CleanExpiredTempMaterials: 清理完成 | cleaned=%d failed=%d", cleaned, failed)
	return cleaned, failed
}

// GetLocalMaterialByID 根据ID获取本地素材（Redis 优先 → DB 兜底 + 回填）
func (s *MediaService) GetLocalMaterialByID(id int64) (*models.Material, error) {
	// 1. 尝试从 Redis 获取（需要遍历，因为 Redis Key 是 media_id）
	ids, err := mediaDualStore.GetAllIDsFromRedis()
	if err == nil {
		for _, bizID := range ids {
			var m models.Material
			if cache.GetJSON(cache.PrefixMedia+bizID, &m) == nil {
				if m.ID == id {
					return &m, nil
				}
			}
		}
	}

	// 2. 从 DB 查询
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}

	material := &models.Material{ID: id}
	if err := o.Read(material); err != nil {
		return nil, fmt.Errorf("material not found")
	}

	// 3. 回填 Redis：按 is_temporary 选择对应 TTL 的 DualStore
	if material.MediaID != "" {
		ds := mediaDualStore
		if material.IsTemporary {
			ds = tempMediaDualStore
		}
		if err := ds.FillCacheOnMissByBizID(material, material.MediaID); err != nil {
			log.Get().Warnf("[MEDIA] 回填缓存失败: id=%d media_id=%s is_temporary=%v error=%v",
				id, material.MediaID, material.IsTemporary, err)
		}
	}

	return material, nil
}

// GetLocalMaterialByMediaID 根据 media_id 获取本地素材（Redis 优先 → DB 兜底 + 回填）
// 临时素材与永久素材共享同一 Redis namespace，但 TTL 不同（temp 72h、perm 永久）。
// 回填时根据 is_temporary 选择正确的 DualStore 以保持正确的 TTL。
func (s *MediaService) GetLocalMaterialByMediaID(mediaID string) (*models.Material, error) {
	// Redis 优先：两个 DualStore 共享 cache.PrefixMedia，GET 都读到同一个 key
	var material models.Material
	cacheHit := mediaDualStore.GetFromRedisByBizID(mediaID, &material) == nil
	if cacheHit {
		return &material, nil
	}

	// DB 兜底加载
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}

	if err := o.QueryTable(reflect.New(materialModelType).Interface()).Filter("media_id", mediaID).One(&material); err != nil {
		return nil, err
	}

	// 回填 Redis：按 is_temporary 选择对应 TTL 的 DualStore
	if material.IsTemporary {
		if err := tempMediaDualStore.FillCacheOnMissByBizID(&material, material.MediaID); err != nil {
			log.Get().Warnf("[MEDIA] 回填临时素材缓存失败: media_id=%s error=%v", material.MediaID, err)
		}
	} else {
		if err := mediaDualStore.FillCacheOnMissByBizID(&material, material.MediaID); err != nil {
			log.Get().Warnf("[MEDIA] 回填永久素材缓存失败: media_id=%s error=%v", material.MediaID, err)
		}
	}

	return &material, nil
}

// GetMaterialCount 获取素材数量（按类型统计）
// 使用 DB COUNT GROUP BY 替代全量加载+内存计数，O(1) 内存开销
func (s *MediaService) GetMaterialCount() (map[string]int64, error) {
	return s.GetMaterialCountByType(nil)
}

// getMaterialsFromDBPaginated 从 DB 分页查询素材（支持类型、临时/永久、关键词筛选）
// 替代全量加载 + 内存分页，大数据量场景下大幅减少内存开销
func (s *MediaService) getMaterialsFromDBPaginated(mediaType string, isTemporary *bool, keyword string, offset, limit int) ([]models.Material, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("数据库不可用")
	}

	qs := o.QueryTable(reflect.New(materialModelType).Interface())

	if mediaType != "" {
		qs = qs.Filter("media_type", mediaType)
	}
	if isTemporary != nil {
		qs = qs.Filter("is_temporary", *isTemporary)
	}
	if keyword != "" {
		qs = qs.Filter("name__icontains", keyword)
	}

	total, err := qs.Count()
	if err != nil {
		return nil, 0, err
	}

	var materials []models.Material
	if total > 0 {
		_, err = qs.OrderBy("-update_time").Limit(limit, offset).All(&materials)
		if err != nil {
			return nil, 0, err
		}
	}

	return materials, total, nil
}

// SearchMaterialsFromDB 从 DB 按关键字搜索素材（支持名称模糊匹配 + 类型/临时/永久筛选 + 分页）
func (s *MediaService) SearchMaterialsFromDB(mediaType string, isTemporary *bool, keyword string, offset, limit int) ([]models.Material, int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, 0, fmt.Errorf("数据库不可用")
	}

	qs := o.QueryTable(reflect.New(materialModelType).Interface())

	cond := orm.NewCondition()
	if mediaType != "" {
		cond = cond.And("media_type", mediaType)
	}
	if isTemporary != nil {
		cond = cond.And("is_temporary", *isTemporary)
	}
	if keyword != "" {
		kwCond := orm.NewCondition()
		kwCond = kwCond.Or("name__icontains", keyword).Or("title__icontains", keyword).Or("description__icontains", keyword)
		cond = cond.AndCond(kwCond)
	}
	qs = qs.SetCond(cond)

	total, err := qs.Count()
	if err != nil {
		return nil, 0, err
	}

	var materials []models.Material
	if total > 0 {
		_, err = qs.OrderBy("-update_time").Limit(limit, offset).All(&materials)
		if err != nil {
			return nil, 0, err
		}
	}

	return materials, total, nil
}

// GetMaterialCountByType 从 DB 按类型统计素材数量（不加载数据到内存）
func (s *MediaService) GetMaterialCountByType(isTemporary *bool) (map[string]int64, error) {
	o := database.GetORM()
	if o == nil {
		return nil, fmt.Errorf("数据库不可用")
	}

	// Using raw SQL for GROUP BY since Beego ORM's GroupBy support varies
	sql := "SELECT media_type, COUNT(*) as count FROM wechat_material"
	args := make([]any, 0)

	if isTemporary != nil {
		sql += " WHERE is_temporary = ?"
		args = append(args, *isTemporary)
	}
	sql += " GROUP BY media_type"

	var maps []orm.Params
	_, err := o.Raw(sql, args...).Values(&maps)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, m := range maps {
		t := m["media_type"].(string)
		c := m["count"].(string) // Values returns string for counts
		if countVal, parseErr := strconv.ParseInt(c, 10, 64); parseErr == nil {
			counts[t] = countVal
		}
	}

	return counts, nil
}

// CheckDuplicateName 检查素材名称是否重复
func (s *MediaService) CheckDuplicateName(name string) error {
	if name == "" {
		return nil
	}

	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	count, err := o.QueryTable(reflect.New(materialModelType).Interface()).Filter("name", name).Count()
	if err != nil {
		return fmt.Errorf("failed to check duplicate name: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("素材名称「%s」已存在，不允许上传同名素材", name)
	}
	return nil
}

// ============================================================
// 缓存辅助方法
// ============================================================

// RebuildCacheFromDB 从 DB 全量重建 Redis 缓存
// 按 is_temporary 分别写入对应 DualStore：
//   - 永久素材 → mediaDualStore（TTL=0，永不过期）
//   - 临时素材 → tempMediaDualStore（TTL=72h，到期 Redis 自动淘汰）
// 已过期的临时素材跳过重建，由 cron cleanup-expired-media 在 DB 层面清理。
func (s *MediaService) RebuildCacheFromDB() error {
	o := database.GetORM()
	if o == nil {
		return fmt.Errorf("数据库不可用")
	}

	// 1. 清空全部缓存（两个 DualStore 共享 Key 前缀，任意一个 ClearAllCache 即可清空）
	mediaDualStore.ClearAllCache()

	// 2. 从 DB 加载全量素材
	var materials []models.Material
	_, err := o.QueryTable(reflect.New(materialModelType).Interface()).All(&materials)
	if err != nil {
		return fmt.Errorf("查询全量素材失败: %w", err)
	}

	// 3. 按类型分流写入 Redis
	now := time.Now()
	permCount, tempCount, skipCount := 0, 0, 0
	for i := range materials {
		m := &materials[i]
		if m.IsTemporary {
			// 临时素材：跳过已过期，未过期的写入 tempMediaDualStore（72h TTL）
			if m.ExpiresAt != nil && m.ExpiresAt.Before(now) {
				skipCount++
				continue
			}
			if err := tempMediaDualStore.SaveToRedisByBizID(m, m.MediaID); err != nil {
				log.Get().Warnf("[MEDIA] 重建缓存写入临时素材失败: media_id=%s error=%v", m.MediaID, err)
			} else {
				tempCount++
			}
		} else {
			// 永久素材：写入 mediaDualStore（永不过期）
			if err := mediaDualStore.SaveToRedisByBizID(m, m.MediaID); err != nil {
				log.Get().Warnf("[MEDIA] 重建缓存写入永久素材失败: media_id=%s error=%v", m.MediaID, err)
			} else {
				permCount++
			}
		}
	}

	log.Get().Infof("[MEDIA] 缓存重建完成: perm=%d temp=%d skipped=%d total=%d",
		permCount, tempCount, skipCount, len(materials))
	return nil
}

// ============================================================
// 临时素材
// ============================================================

// TempUploadResult 临时素材上传结果
// 注意：缩略图 (thumb) 的临时上传接口返回 thumb_media_id 而非 media_id，
// 这是微信 API 的不一致设计。其他类型（image/voice/video）统一返回 media_id。
type TempUploadResult struct {
	MediaType    string `json:"type"`
	MediaID      string `json:"media_id"`
	ThumbMediaID string `json:"thumb_media_id"` // 仅临时缩略图返回此字段
	CreatedAt    int64  `json:"created_at"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

// getMediaID 根据类型返回正确的 media_id（处理缩略图字段名不一致问题）
func (r *TempUploadResult) getMediaID() string {
	if r.MediaID != "" {
		return r.MediaID
	}
	return r.ThumbMediaID
}

// UploadTempMedia 上传临时素材（调用 /cgi-bin/media/upload）
// mediaType: image / voice / video / thumb
// 临时素材有效期为 3 天（72 小时）
func (s *MediaService) UploadTempMedia(fileData []byte, filename string, fileType string) (*models.Material, error) {
	client := wechat_core.GetWechatAPIClient()
	token, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取 access_token 失败: %w", err)
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/media/upload?access_token=%s&type=%s", token, fileType)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("media", filename)
	if err != nil {
		return nil, fmt.Errorf("创建表单文件失败: %w", err)
	}
	part.Write(fileData)
	writer.Close()

	req, err := http.NewRequest("POST", apiURL, body)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("上传临时素材到微信失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result TempUploadResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, dto.NewWechatAPIError(result.ErrCode, result.ErrMsg, "上传临时"+fileType+"素材")
	}

	// 临时素材有效期 3 天（基于本地服务器时间，避免微信时钟偏差导致剩余时间不准）
	expiresAt := time.Now().Add(72 * time.Hour)

	// 微信对 type=thumb 的临时素材返回 thumb_media_id 而非 media_id，统一归一化
	mediaID := result.getMediaID()
	if mediaID == "" {
		return nil, fmt.Errorf("微信未返回 media_id")
	}

	// 备份到 MinIO
	contentType := http.DetectContentType(fileData)
	storageSvc := storage.GetStorageService()

	now := time.Now()
	material := &models.Material{
		MediaID:     mediaID,
		Name:        filename,
		MediaType:   fileType,
		IsTemporary: true,
		ExpiresAt:   &expiresAt,
		AppID:       utils.GetConfig("wechat_appid"),
		FileSize:    int64(len(fileData)),
		UpdateTime:  now,
		CreatedAt:   now,
	}

	localURL, minioErr := storageSvc.UploadMedia(mediaID, fileData, contentType, now, fileType)
	if minioErr != nil {
		log.Get().Warnf("[MEDIA] 临时素材 MinIO 备份失败 | media_id=%s error=%v", mediaID, minioErr)
	} else {
		material.LocalPath = localURL
	}

	// 持久化：DB + Redis 双写（Redis 72h 自动过期 → CleanExpiredTempMaterials 兜底清理）
	if _, err := tempMediaDualStore.DualCreateByBizID(material); err != nil {
		if isDuplicateKeyError(err) {
			return nil, fmt.Errorf("素材重复上传：media_id=%s 已存在于本地记录中，不允许重复上传", mediaID)
		}
		return nil, fmt.Errorf("临时素材持久化失败: %w", err)
	}

	return material, nil
}

// GetTempMediaRaw 从微信下载临时素材（返回 HTTP Response Body）
func (s *MediaService) GetTempMediaRaw(mediaID string) (*http.Response, error) {
	client := wechat_core.GetWechatAPIClient()
	token, err := client.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取 access_token 失败: %w", err)
	}

	apiURL := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/media/get?access_token=%s&media_id=%s", token, mediaID)

	resp, err := httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("下载临时素材失败: %w", err)
	}

	// 检查 HTTP 状态码（非 200 直接返回错误，避免将错误页当作文件流式传输）
	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("下载临时素材失败: HTTP %d, body=%s", resp.StatusCode, string(bodyBytes))
	}

	// 微信错误会返回 JSON body（非二进制文件），这里判断 Content-Type
	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") || strings.Contains(contentType, "text/plain") {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var errResp struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if json.Unmarshal(bodyBytes, &errResp) == nil && errResp.ErrCode != 0 {
			return nil, dto.NewWechatAPIError(errResp.ErrCode, errResp.ErrMsg, "获取临时素材")
		}
		// errcode=0 但返回了 JSON 而非二进制（非预期场景），返回错误避免调用方读到已关闭的空 body
		return nil, fmt.Errorf("临时素材接口返回非预期的 JSON 响应: %s", string(bodyBytes))
	}

	return resp, nil
}

// GetLocalMaterialListWithTempFilter 获取本地素材列表（支持临时/永久筛选 + DB 分页）
func (s *MediaService) GetLocalMaterialListWithTempFilter(mediaType string, isTemporary *bool, page, pageSize int) ([]models.Material, int64, error) {
	offset := (page - 1) * pageSize
	return s.getMaterialsFromDBPaginated(mediaType, isTemporary, "", offset, pageSize)
}

// isDuplicateKeyError 检测是否为 PostgreSQL 唯一约束冲突（uq_material_media_id）
// 仅用于错误提示优化，不改变业务逻辑——重复上传仍会被拒绝
func isDuplicateKeyError(err error) bool {
	return strings.Contains(err.Error(), "uq_material_media_id")
}
