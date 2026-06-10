package storage

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/storage"
)

// Handler 存储管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建存储处理器
func NewHandler() *Handler {
	return &Handler{}
}

// UploadMedia 上传媒体文件
// POST /storage/media
func (h *Handler) UploadMedia() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] UploadMedia failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	file, header, err := h.GetFile("file")
	if err != nil {
		log.Get().Warnf("[STORAGE] UploadMedia failed: get file error | request_id=%s client_ip=%s error=%v", requestID, clientIP, err)
		h.Fail(400, "Failed to get uploaded file: "+err.Error())
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.ErrorEntry("UploadMedia: read file failed").
			WithField("request_id", requestID).
			WithError(err).
			Log()
		h.Fail(500, "Failed to read file: "+err.Error())
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	ext := filepath.Ext(header.Filename)
	mediaID := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

	log.Get().Infof("[STORAGE] UploadMedia | request_id=%s client_ip=%s filename=%s size=%d content_type=%s",
		requestID, clientIP, header.Filename, len(data), contentType)

	storageSvc := storage.GetStorageService()
	url, err := storageSvc.UploadMedia(mediaID, data, contentType, time.Now(), "file")
	if err != nil {
		log.ErrorEntry("UploadMedia: upload failed").
			WithField("request_id", requestID).
			WithField("filename", header.Filename).
			WithError(err).
			Log()
		h.Fail(500, "Failed to upload media: "+err.Error())
		return
	}

	log.Get().Infof("[STORAGE] UploadMedia success | request_id=%s filename=%s size=%d duration=%v",
		requestID, header.Filename, len(data), time.Since(startTime))

	h.Success(UploadMediaResponse{
		MediaID:     mediaID,
		URL:         url,
		Filename:    header.Filename,
		Size:        len(data),
		ContentType: contentType,
	})
}

// GetMedia 获取媒体文件
// GET /storage/media/:bucket/:path
func (h *Handler) GetMedia() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] GetMedia failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	bucket := h.GetString(":bucket")
	objectName := h.GetString(":path")

	if bucket == "" || objectName == "" {
		log.Get().Warnf("[STORAGE] GetMedia failed: missing params | request_id=%s bucket=%s path=%s", requestID, bucket, objectName)
		h.Fail(400, "Bucket and path are required")
		return
	}

	log.Get().Infof("[STORAGE] GetMedia | request_id=%s client_ip=%s bucket=%s object=%s", requestID, clientIP, bucket, objectName)

	storageSvc := storage.GetStorageService()
	data, err := storageSvc.DownloadFile(bucket, objectName)
	if err != nil {
		log.Get().Warnf("[STORAGE] GetMedia failed: not found | request_id=%s bucket=%s object=%s error=%v", requestID, bucket, objectName, err)
		h.Fail(404, "File not found: "+err.Error())
		return
	}

	stat, err := storageSvc.StatObject(bucket, objectName)
	if err == nil {
		h.Ctx.Output.Header("Content-Type", stat.ContentType)
		h.Ctx.Output.Header("Content-Length", strconv.FormatInt(stat.Size, 10))
		h.Ctx.Output.Header("Last-Modified", stat.LastModified.Format(http.TimeFormat))
	} else {
		h.Ctx.Output.Header("Content-Type", "application/octet-stream")
	}

	log.Get().Infof("[STORAGE] GetMedia success | request_id=%s bucket=%s object=%s size=%d duration=%v",
		requestID, bucket, objectName, len(data), time.Since(startTime))

	h.Ctx.ResponseWriter.Write(data)
	h.StopRun()
}

// DeleteMedia 删除媒体文件
// DELETE /storage/media/:bucket/:path
func (h *Handler) DeleteMedia() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] DeleteMedia failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	bucket := h.GetString(":bucket")
	objectName := h.GetString(":path")

	if bucket == "" || objectName == "" {
		log.Get().Warnf("[STORAGE] DeleteMedia failed: missing params | request_id=%s", requestID)
		h.Fail(400, "Bucket and path are required")
		return
	}

	log.Get().Infof("[STORAGE] DeleteMedia | request_id=%s client_ip=%s bucket=%s object=%s", requestID, clientIP, bucket, objectName)

	storageSvc := storage.GetStorageService()
	if err := storageSvc.DeleteFile(bucket, objectName); err != nil {
		log.ErrorEntry("DeleteMedia failed").
			WithField("request_id", requestID).
			WithField("bucket", bucket).
			WithField("object", objectName).
			WithError(err).
			Log()
		if strings.Contains(err.Error(), "bucket does not exist") || strings.Contains(err.Error(), "Bucket does not exist") {
			h.Fail(404, "Bucket not found: "+bucket)
			return
		}
		h.Fail(500, "Failed to delete file: "+err.Error())
		return
	}

	log.Get().Infof("[STORAGE] DeleteMedia success | request_id=%s bucket=%s object=%s duration=%v",
		requestID, bucket, objectName, time.Since(startTime))

	h.SuccessMsg("File deleted successfully")
}

// GetPresignedURL 获取预签名下载 URL
// GET /storage/presigned/:bucket/:path
func (h *Handler) GetPresignedURL() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] GetPresignedURL failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	bucket := h.GetString(":bucket")
	objectName := h.GetString(":path")
	expiry, _ := h.GetInt("expiry", 3600)

	if bucket == "" || objectName == "" {
		log.Get().Warnf("[STORAGE] GetPresignedURL failed: missing params | request_id=%s", requestID)
		h.Fail(400, "Bucket and path are required")
		return
	}

	log.Get().Infof("[STORAGE] GetPresignedURL | request_id=%s client_ip=%s bucket=%s object=%s expiry=%d",
		requestID, clientIP, bucket, objectName, expiry)

	storageSvc := storage.GetStorageService()
	url, err := storageSvc.GetPresignedURL(bucket, objectName, time.Duration(expiry)*time.Second)
	if err != nil {
		log.ErrorEntry("GetPresignedURL failed").
			WithField("request_id", requestID).
			WithError(err).
			Log()
		if strings.Contains(err.Error(), "bucket does not exist") || strings.Contains(err.Error(), "Bucket does not exist") {
			h.Fail(404, "Bucket not found: "+bucket)
			return
		}
		h.Fail(500, "Failed to generate presigned URL: "+err.Error())
		return
	}

	log.Get().Infof("[STORAGE] GetPresignedURL success | request_id=%s duration=%v", requestID, time.Since(startTime))

	h.Success(PresignedURLResponse{
		URL:     url,
		Expiry:  expiry,
		Expires: time.Now().Add(time.Duration(expiry) * time.Second).Format(time.RFC3339),
	})
}

// ListMedia 列出媒体文件
// GET /storage/list/:bucket
func (h *Handler) ListMedia() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] ListMedia failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	bucket := h.GetString(":bucket")
	prefix := h.GetString("prefix")
	limit, _ := h.GetInt("limit", 100)

	if bucket == "" {
		log.Get().Warnf("[STORAGE] ListMedia failed: missing bucket | request_id=%s", requestID)
		h.Fail(400, "Bucket is required")
		return
	}

	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	log.Get().Infof("[STORAGE] ListMedia | request_id=%s client_ip=%s bucket=%s prefix=%s limit=%d",
		requestID, clientIP, bucket, prefix, limit)

	storageSvc := storage.GetStorageService()
	objects, err := storageSvc.ListObjects(bucket, prefix, limit)
	if err != nil {
		log.ErrorEntry("ListMedia failed").
			WithField("request_id", requestID).
			WithField("bucket", bucket).
			WithError(err).
			Log()
		if strings.Contains(err.Error(), "bucket does not exist") || strings.Contains(err.Error(), "Bucket does not exist") {
			h.Fail(404, "Bucket not found: "+bucket)
			return
		}
		h.Fail(500, "Failed to list objects: "+err.Error())
		return
	}

	result := make([]MediaObjectInfo, 0, len(objects))
	for _, obj := range objects {
		result = append(result, MediaObjectInfo{
			Key:          obj.Key,
			Size:         obj.Size,
			ContentType:  obj.ContentType,
			LastModified: obj.LastModified.Format(time.RFC3339),
		})
	}

	log.Get().Infof("[STORAGE] ListMedia success | request_id=%s bucket=%s count=%d duration=%v",
		requestID, bucket, len(result), time.Since(startTime))

	h.Success(ListMediaResponse{
		Bucket:  bucket,
		Prefix:  prefix,
		Count:   len(result),
		Objects: result,
	})
}

// GetStorageStats 获取存储统计
// GET /storage/stats
func (h *Handler) GetStorageStats() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !storage.IsStorageEnabled() {
		log.Get().Warnf("[STORAGE] GetStorageStats failed: service disabled | request_id=%s", requestID)
		h.Fail(503, "Storage service is not available")
		return
	}

	log.Get().Infof("[STORAGE] GetStorageStats | request_id=%s client_ip=%s", requestID, clientIP)

	storageSvc := storage.GetStorageService()

	buckets := []string{
		storage.BucketMedia,
	}

	stats := make(map[string]BucketStatsInfo)
	totalSize := int64(0)
	totalObjects := 0

	for _, bucket := range buckets {
		// 单次 ListObjects 同时获取 size 和 count，避免两次独立调用时间差导致的不一致
		objects, listErr := storageSvc.ListObjects(bucket, "", 0)
		if listErr != nil {
			log.Get().Warnf("[STORAGE] GetStorageStats: failed to list bucket %s | request_id=%s error=%v", bucket, requestID, listErr)
			stats[bucket] = BucketStatsInfo{
				Size:    0,
				Objects: 0,
				Error:   listErr.Error(),
			}
			continue
		}
		var bucketSize int64
		for _, obj := range objects {
			bucketSize += obj.Size
		}
		stats[bucket] = BucketStatsInfo{
			Size:    bucketSize,
			Objects: len(objects),
		}
		totalSize += bucketSize
		totalObjects += len(objects)
	}

	log.Get().Infof("[STORAGE] GetStorageStats success | request_id=%s total_size=%d total_objects=%d duration=%v",
		requestID, totalSize, totalObjects, time.Since(startTime))

	h.Success(StorageStatsResponse{
		TotalSize:    totalSize,
		TotalObjects: totalObjects,
		Buckets:      stats,
	})
}

// GetStorageHealth 健康检查
// GET /storage/health
func (h *Handler) GetStorageHealth() {
	requestID := log.GenerateRequestID()
	enabled := storage.IsStorageEnabled()

	result := StorageHealthResponse{
		Connected:    false,
		Endpoint:     "",
		Bucket:       storage.BucketMedia,
		BucketExists: false,
	}

	if enabled {
		storageSvc := storage.GetStorageService()
		result.Endpoint = storageSvc.GetEndpoint()

		if err := storageSvc.HealthCheck(); err == nil {
			result.Connected = true
			result.BucketExists = true
			log.Get().Debugf("[STORAGE] GetStorageHealth: healthy | request_id=%s", requestID)
		} else {
			result.Error = err.Error()
			log.Get().Warnf("[STORAGE] GetStorageHealth: unhealthy | request_id=%s error=%v", requestID, err)
		}
	} else {
		result.Message = "Storage service is disabled"
		log.Get().Debugf("[STORAGE] GetStorageHealth: disabled | request_id=%s", requestID)
	}

	h.Success(result)
}

// StorageHandler 向后兼容别名
type StorageHandler = Handler
