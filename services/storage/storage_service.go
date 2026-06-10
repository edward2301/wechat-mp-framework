package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/utils"
	"wechat-beego-framework/services/cache"
)

// ============================================================
// MinIO 对象存储服务
// ============================================================

const (
	// 默认 Bucket 名称
	BucketMedia = "wechat-media"

	// 预签名 URL 有效期
	PresignedExpiry = 7 * 24 * time.Hour // 7天
)

// StorageService MinIO 存储服务
type StorageService struct {
	client         *minio.Client
	endpoint       string
	accessKey      string
	secretKey      string
	useSSL         bool
	defaultBuckets []string
	// 改进: 添加互斥锁保护客户端重连
	mu          sync.RWMutex
	reconnectMu sync.Mutex // 序列化重连操作，避免并发 goroutine 各自重连
	// 连接状态监控
	monitor *ConnectionStateManager
	// 健康检查控制
	stopHealthCheck chan struct{}
	healthCheckDone chan struct{}
	stopOnce        sync.Once // 确保 StopHealthCheck 只执行一次
	// 初始化失败标记
	failed bool
}

var (
	storageService     *StorageService
	storageServiceOnce sync.Once
)

// GetStorageService 获取存储服务实例
// MinIO 是必需服务，初始化失败时不退出程序，也不自动重连
func GetStorageService() *StorageService {
	storageServiceOnce.Do(func() {
		endpoint := utils.GetConfig("minio_endpoint")
		accessKey := utils.GetConfig("minio_access_key")
		secretKey := utils.GetConfig("minio_secret_key")
		useSSL := utils.GetConfig("minio_use_ssl") == "true"

		// 创建 MinIO 客户端
		client, err := minio.New(endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
			Secure: useSSL,
		})
		if err != nil {
			log.Error("存储服务: 创建 MinIO 客户端失败: %v", err)
			storageService = &StorageService{failed: true}
			return
		}

		storageService = &StorageService{
			client:    client,
			endpoint:  endpoint,
			accessKey: accessKey,
			secretKey: secretKey,
			useSSL:    useSSL,
			defaultBuckets: []string{
				BucketMedia,
			},
			stopHealthCheck: make(chan struct{}),
			healthCheckDone: make(chan struct{}),
		}

		// 初始化连接状态监控
		storageService.monitor = NewConnectionStateManager(endpoint)

		// 验证 MinIO 服务可用性
		if err := storageService.ping(); err != nil {
			log.Error("存储服务: MinIO 初始连接失败: %v", err)
			panic(fmt.Sprintf("MinIO is required but failed to connect: %v. Program cannot start.", err))
		}

		storageService.monitor.RecordEvent(EventConnected, nil, "initial connection established")
		log.Info("存储服务: MinIO 初始连接成功, endpoint=%s", endpoint)

		// 初始化 Bucket
		if err := storageService.initBuckets(); err != nil {
			log.Error("存储服务: 初始化存储桶失败: %v", err)
			panic(fmt.Sprintf("MinIO bucket initialization failed: %v. Program cannot start.", err))
		}

		// 启动后台健康检查
		go storageService.healthCheckLoop()
	})

	return storageService
}

// ping 验证 MinIO 服务是否可用
// 使用 ListBuckets 作为连接测试，比 HealthCheck 更可靠
func (s *StorageService) ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.client.ListBuckets(ctx)
	if err != nil {
		return fmt.Errorf("MinIO server not reachable at %s: %w", s.endpoint, err)
	}
	return nil
}

// reconnect 尝试重新连接 MinIO 服务
// 使用 sync.Mutex 序列化重连操作：首个 goroutine 执行实际重连，
// 后续 goroutine 在获取锁后检查状态，若已恢复则直接返回，避免重复重连。
// 使用指数退避重试，最多尝试 maxRetries 次
func (s *StorageService) reconnect() error {
	// 快速路径：连接已恢复，无需重连
	if s.monitor != nil && s.monitor.GetCurrentStatus() == StatusConnected {
		return nil
	}

	s.reconnectMu.Lock()
	defer s.reconnectMu.Unlock()

	// 双重检查：等待锁期间可能已被其他 goroutine 恢复
	if s.monitor != nil && s.monitor.GetCurrentStatus() == StatusConnected {
		return nil
	}

	maxRetries := 5
	backoff := 500 * time.Millisecond
	maxBackoff := 10 * time.Second
	var lastErr error
	startTime := time.Now()

	for attempt := 1; attempt <= maxRetries; attempt++ {
		client, err := minio.New(s.endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(s.accessKey, s.secretKey, ""),
			Secure: s.useSSL,
		})
		if err != nil {
			lastErr = err
			log.Warn("存储服务: 重连第 %d 次失败: %v", attempt, err)
			if s.monitor != nil {
				s.monitor.RecordEventWithAttempts(EventReconnecting, err, "client creation failed", attempt, time.Since(startTime).Milliseconds())
			}
			time.Sleep(backoff)
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// 只在设置客户端指针时持写锁
		s.mu.Lock()
		s.client = client
		s.mu.Unlock()

		// 验证新连接
		if err := s.ping(); err != nil {
			lastErr = err
			log.Warn("存储服务: 重连第 %d 次心跳检测失败: %v", attempt, err)
			if s.monitor != nil {
				s.monitor.RecordEventWithAttempts(EventHealthCheckFailed, err, "ping check failed", attempt, time.Since(startTime).Milliseconds())
			}
			time.Sleep(backoff)
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// 重连成功
		if s.monitor != nil {
			s.monitor.RecordEventWithAttempts(EventReconnected, nil, fmt.Sprintf("reconnected after %d attempts", attempt), attempt, time.Since(startTime).Milliseconds())
		}
		log.Info("存储服务: 重连成功, 耗时 %dms, 第 %d 次尝试", time.Since(startTime).Milliseconds(), attempt)
		return nil
	}

	// 记录重连失败
	if s.monitor != nil {
		s.monitor.RecordEventWithAttempts(EventReconnectFailed, lastErr, fmt.Sprintf("failed after %d attempts", maxRetries), maxRetries, time.Since(startTime).Milliseconds())
	}

	return fmt.Errorf("存储服务: 重连失败，已尝试 %d 次: %w", maxRetries, lastErr)
}

// getClient 获取 MinIO 客户端（带重连保护）
// 使用监控器的缓存状态判断连接是否正常，避免每次都执行 ping
func (s *StorageService) getClient() (*minio.Client, error) {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return nil, fmt.Errorf("存储服务: MinIO 客户端未初始化")
	}

	// 使用监控器的缓存状态判断连接是否正常，由后台健康检查更新
	// 只有在状态不是已连接时才触发 ping 和重连
	if s.monitor != nil && s.monitor.GetCurrentStatus() != StatusConnected {
		// 状态异常，尝试重连
		log.Warn("存储服务: 连接状态异常 (status=%s)，正在重连", s.monitor.GetCurrentStatus())
		if reconnErr := s.reconnect(); reconnErr != nil {
			return nil, reconnErr
		}
		s.mu.RLock()
		client = s.client
		s.mu.RUnlock()
		// 重连后再次验证状态，防止 TOCTOU 竞态窗口
		if s.monitor != nil && s.monitor.GetCurrentStatus() != StatusConnected {
			return nil, fmt.Errorf("存储服务: 重连后连接状态仍异常 (status=%s)", s.monitor.GetCurrentStatus())
		}
	}

	return client, nil
}

// initBuckets 初始化所有 Bucket
func (s *StorageService) initBuckets() error {
	client, err := s.getClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var errs []string
	for _, bucket := range s.defaultBuckets {
		exists, err := client.BucketExists(ctx, bucket)
		if err != nil {
			log.Warn("StorageService: check bucket %s failed: %v", bucket, err)
			errs = append(errs, fmt.Sprintf("check %s: %v", bucket, err))
			continue
		}

		if !exists {
			err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
			if err != nil {
				log.Warn("StorageService: create bucket %s failed: %v", bucket, err)
				errs = append(errs, fmt.Sprintf("create %s: %v", bucket, err))
				continue
			}
			log.Info("StorageService: created bucket %s", bucket)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("StorageService: bucket initialization errors: %s", strings.Join(errs, "; "))
	}
	return nil
}

// UploadFile 上传文件到指定 Bucket
func (s *StorageService) UploadFile(bucket, objectName string, reader io.Reader, size int64, contentType string) (string, error) {
	client, err := s.getClient()
	if err != nil {
		return "", err
	}

	if bucket == "" || objectName == "" {
		return "", fmt.Errorf("StorageService: bucket and objectName cannot be empty")
	}

	if size < 0 {
		return "", fmt.Errorf("StorageService: size cannot be negative")
	}

	// 确保 reader 支持重试：非 Seekable reader 先缓冲全部内容以便重试
	rs, isSeeker := reader.(io.ReadSeeker)
	if !isSeeker {
		data, err := io.ReadAll(reader)
		if err != nil {
			return "", fmt.Errorf("StorageService: failed to read input: %w", err)
		}
		return s.UploadFile(bucket, objectName, bytes.NewReader(data), int64(len(data)), contentType)
	}

	var lastErr error
	maxRetries := 3
	// 根据不同文件大小动态设置超时：小文件 60s，大文件（>10MB）300s
	uploadTimeout := 60 * time.Second
	if size > 10*1024*1024 {
		uploadTimeout = 300 * time.Second
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		// 重试前将 reader 重置到起始位置
		if attempt > 1 {
			if _, seekErr := rs.Seek(0, io.SeekStart); seekErr != nil {
				return "", fmt.Errorf("StorageService: failed to reset reader for retry %d: %w", attempt, seekErr)
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), uploadTimeout)

		info, err := client.PutObject(ctx, bucket, objectName, rs, size, minio.PutObjectOptions{
			ContentType: contentType,
		})
		cancel()
		if err == nil {
			log.Debug("StorageService: uploaded %s to %s, size=%d (attempt %d)",
				objectName, bucket, info.Size, attempt)
			cache.RecordSparkline("spark:storage")
			return s.GetFileURL(bucket, objectName)
		}

		lastErr = err
		log.Warn("StorageService: upload attempt %d failed for %s: %v", attempt, objectName, err)

		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}

	return "", fmt.Errorf("StorageService: failed to upload %s after %d attempts: %w",
		objectName, maxRetries, lastErr)
}

// UploadBytes 上传字节数据
func (s *StorageService) UploadBytes(bucket, objectName string, data []byte, contentType string) (string, error) {
	return s.UploadFile(bucket, objectName, bytes.NewReader(data), int64(len(data)), contentType)
}

// contentTypeToExtension 将 MIME Content-Type 映射为文件扩展名
func contentTypeToExtension(contentType string) string {
	switch {
	case strings.Contains(contentType, "jpeg") || strings.Contains(contentType, "jpg"):
		return ".jpg"
	case strings.Contains(contentType, "png"):
		return ".png"
	case strings.Contains(contentType, "gif"):
		return ".gif"
	case strings.Contains(contentType, "bmp"):
		return ".bmp"
	case strings.Contains(contentType, "webp"):
		return ".webp"
	case strings.Contains(contentType, "svg"):
		return ".svg"
	case strings.Contains(contentType, "mp4"):
		return ".mp4"
	case strings.Contains(contentType, "mpeg") || strings.Contains(contentType, "mpg"):
		return ".mpg"
	case strings.Contains(contentType, "quicktime"):
		return ".mov"
	case strings.Contains(contentType, "x-msvideo"):
		return ".avi"
	case strings.Contains(contentType, "mp3") || (strings.Contains(contentType, "mpeg") && strings.Contains(contentType, "audio")):
		return ".mp3"
	case strings.Contains(contentType, "wav"):
		return ".wav"
	case strings.Contains(contentType, "amr"):
		return ".amr"
	case strings.Contains(contentType, "ogg"):
		return ".ogg"
	case strings.Contains(contentType, "flac"):
		return ".flac"
	case strings.Contains(contentType, "aac"):
		return ".aac"
	default:
		// 兜底：从 Content-Type 中提取子类型作为扩展名
		if parts := strings.SplitN(contentType, "/", 2); len(parts) == 2 {
			return "." + strings.SplitN(parts[1], ";", 2)[0]
		}
		return ".bin"
	}
}

// UploadMedia 上传媒体文件（到 wechat-media bucket）
// updateTime: 素材的微信更新时间（上传时用 time.Now()）
// mediaType: 素材类型（image/video/voice/thumb）
// 路径格式: {mediaType}/{updateTime:2006/01/02}/{mediaID}{.ext}
func (s *StorageService) UploadMedia(mediaID string, data []byte, contentType string, updateTime time.Time, mediaType string) (string, error) {
	ext := contentTypeToExtension(contentType)
	datePath := updateTime.Format("2006/01/02")
	objectName := fmt.Sprintf("%s/%s/%s%s", mediaType, datePath, mediaID, ext)
	return s.UploadBytes(BucketMedia, objectName, data, contentType)
}

// DownloadFile 下载文件
func (s *StorageService) DownloadFile(bucket, objectName string) ([]byte, error) {
	client, err := s.getClient()
	if err != nil {
		return nil, err
	}

	if bucket == "" || objectName == "" {
		return nil, fmt.Errorf("StorageService: bucket and objectName cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	obj, err := client.GetObject(ctx, bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("StorageService: failed to get object %s: %w", objectName, err)
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("StorageService: failed to read object data: %w", err)
	}

	cache.RecordSparkline("spark:storage")
	return data, nil
}

// DeleteFile 删除文件
func (s *StorageService) DeleteFile(bucket, objectName string) error {
	client, err := s.getClient()
	if err != nil {
		return err
	}

	if bucket == "" || objectName == "" {
		return fmt.Errorf("StorageService: bucket and objectName cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err = client.RemoveObject(ctx, bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("StorageService: failed to delete object %s: %w", objectName, err)
	}

	cache.RecordSparkline("spark:storage")
	log.Debug("StorageService: deleted %s from %s", objectName, bucket)
	return nil
}

// DeleteObjects 批量删除文件
func (s *StorageService) DeleteObjects(bucket string, objectNames []string) error {
	client, err := s.getClient()
	if err != nil {
		return err
	}

	if bucket == "" || len(objectNames) == 0 {
		return fmt.Errorf("StorageService: bucket and objectNames cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var errors []string
	for _, objectName := range objectNames {
		err := client.RemoveObject(ctx, bucket, objectName, minio.RemoveObjectOptions{})
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", objectName, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("StorageService: failed to delete some objects: %s", strings.Join(errors, "; "))
	}

	cache.RecordSparkline("spark:storage")
	log.Debug("StorageService: deleted %d objects from %s", len(objectNames), bucket)
	return nil
}

// GetFileURL 获取文件 URL（需要 public 访问权限）
func (s *StorageService) GetFileURL(bucket, objectName string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.client == nil {
		return "", fmt.Errorf("StorageService: MinIO client not initialized")
	}

	scheme := "http"
	if s.useSSL {
		scheme = "https"
	}

	return fmt.Sprintf("%s://%s/%s/%s", scheme, s.endpoint, bucket, objectName), nil
}

// GetPresignedURL 生成预签名 URL（用于私有 Bucket 访问）
func (s *StorageService) GetPresignedURL(bucket, objectName string, expiry time.Duration) (string, error) {
	client, err := s.getClient()
	if err != nil {
		return "", err
	}

	if expiry <= 0 {
		expiry = PresignedExpiry
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	presignedURL, err := client.PresignedGetObject(ctx, bucket, objectName, expiry, url.Values{})
	if err != nil {
		return "", fmt.Errorf("StorageService: failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

// GetPresignedPutURL 生成预签名上传 URL
// 注意: 当前使用的 minio-go SDK 中 PresignedPutObject 不支持传入额外的查询参数，
// contentType 参数保留以便将来 API 升级时使用。客户端需在实际 PUT 请求时自行设置 Content-Type 头。
func (s *StorageService) GetPresignedPutURL(bucket, objectName string, contentType string, expiry time.Duration) (string, error) {
	client, err := s.getClient()
	if err != nil {
		return "", err
	}

	if expiry <= 0 {
		expiry = PresignedExpiry
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PresignedPutObject 当前不支持额外查询参数，contentType 由调用方实际请求时设置
	_ = contentType

	presignedURL, err := client.PresignedPutObject(ctx, bucket, objectName, expiry)
	if err != nil {
		return "", fmt.Errorf("StorageService: failed to generate presigned PUT URL: %w", err)
	}

	return presignedURL.String(), nil
}

// ListObjects 列出 Bucket 中的对象
func (s *StorageService) ListObjects(bucket, prefix string, limit int) ([]minio.ObjectInfo, error) {
	client, err := s.getClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	objects := make([]minio.ObjectInfo, 0)

	for obj := range client.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if obj.Err != nil {
			return objects, obj.Err
		}
		objects = append(objects, obj)
		if limit > 0 && len(objects) >= limit {
			cancel() // 主动取消 context，释放内部 ListObjects goroutine
			break
		}
	}

	return objects, nil
}

// StatObject 获取对象元数据
func (s *StorageService) StatObject(bucket, objectName string) (minio.ObjectInfo, error) {
	client, err := s.getClient()
	if err != nil {
		return minio.ObjectInfo{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return client.StatObject(ctx, bucket, objectName, minio.StatObjectOptions{})
}

// SetBucketPolicy 设置 Bucket 访问策略
func (s *StorageService) SetBucketPolicy(bucket, policy string) error {
	client, err := s.getClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return client.SetBucketPolicy(ctx, bucket, policy)
}

// MakeBucketPublic 设置 Bucket 为公开读取
func (s *StorageService) MakeBucketPublic(bucket string) error {
	policy := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}
		]
	}`, bucket)

	return s.SetBucketPolicy(bucket, policy)
}

// MakeBucketPrivate 设置 Bucket 为私有
func (s *StorageService) MakeBucketPrivate(bucket string) error {
	const policy = `{
		"Version": "2012-10-17",
		"Statement": []
	}`

	return s.SetBucketPolicy(bucket, policy)
}

// GetBucketSize 获取 Bucket 总大小
func (s *StorageService) GetBucketSize(bucket string) (int64, error) {
	objects, err := s.ListObjects(bucket, "", 0)
	if err != nil {
		return 0, err
	}

	var totalSize int64
	for _, obj := range objects {
		totalSize += obj.Size
	}

	return totalSize, nil
}

// HealthCheck 健康检查
func (s *StorageService) HealthCheck() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.client == nil {
		return fmt.Errorf("StorageService: MinIO client not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.client.BucketExists(ctx, BucketMedia)
	return err
}

// GetMonitor 获取连接状态监控器
func (s *StorageService) GetMonitor() *ConnectionStateManager {
	return s.monitor
}

// GetConnectionStatus 获取当前连接状态
func (s *StorageService) GetConnectionStatus() ConnectionStatus {
	if s.monitor == nil {
		return StatusUnknown
	}
	return s.monitor.GetCurrentStatus()
}

// GetConnectionStats 获取连接统计信息
func (s *StorageService) GetConnectionStats() ConnectionStats {
	if s.monitor == nil {
		return ConnectionStats{}
	}
	return s.monitor.GetStats()
}

// GetConnectionLogs 获取最近的连接日志
func (s *StorageService) GetConnectionLogs(lines int) ([]string, error) {
	if s.monitor == nil || s.monitor.logger == nil {
		return nil, fmt.Errorf("monitor not available")
	}
	return s.monitor.logger.GetRecentLogs(lines)
}

// GetRecentConnectionEvents 获取最近的事件
func (s *StorageService) GetRecentConnectionEvents(count int) []*ConnectionEvent {
	if s.monitor == nil {
		return nil
	}
	return s.monitor.GetRecentEvents(count)
}

// IsStorageAvailable 检查存储服务是否可用
func (s *StorageService) IsStorageAvailable() bool {
	if s.monitor == nil {
		return false
	}
	status := s.monitor.GetCurrentStatus()
	return status == StatusConnected
}

// IsStorageEnabled 检查存储服务是否启用
func IsStorageEnabled() bool {
	if storageService == nil || storageService.failed {
		return false
	}
	storageService.mu.RLock()
	defer storageService.mu.RUnlock()
	return storageService.client != nil
}

// GetEndpoint 获取 MinIO endpoint 地址
func (s *StorageService) GetEndpoint() string {
	return s.endpoint
}

// GetDefaultBucket 获取默认媒体 Bucket 名称
func (s *StorageService) GetDefaultBucket() string {
	return BucketMedia
}

// ============================================================
// 后台健康检查
// ============================================================

const (
	healthCheckInterval = 3 * time.Second // 健康检查间隔（缩短提高响应速度）
	healthCheckTimeout  = 2 * time.Second // 单次检查超时
)

// healthCheckLoop 后台健康检查循环
// 定期检测 MinIO 连接状态，断线时自动重连并记录日志
func (s *StorageService) healthCheckLoop() {
	defer close(s.healthCheckDone)

	ticker := time.NewTicker(healthCheckInterval)
	defer ticker.Stop()

	log.Info("存储服务: 健康检查已启动, 间隔=%v", healthCheckInterval)

	for {
		select {
		case <-s.stopHealthCheck:
			log.Info("存储服务: 健康检查已停止")
			return
		case <-ticker.C:
			s.doHealthCheck()
		}
	}
}

// doHealthCheck 执行单次健康检查
func (s *StorageService) doHealthCheck() {
	// 快速 ping 检测
	ctx, cancel := context.WithTimeout(context.Background(), healthCheckTimeout)
	err := s.pingWithContext(ctx)
	cancel()

	if err != nil {
		// 连接失败
		currentStatus := s.GetConnectionStatus()
		if currentStatus == StatusConnected || currentStatus == StatusUnknown {
			// 状态应该是已连接但现在失败了，记录断开
			if s.monitor != nil {
				s.monitor.RecordEvent(EventDisconnected, err, "health check failed")
			}
			log.Warn("存储服务: 健康检查失败，连接已断开: %v", err)
		}

		// 尝试重连（reconnect 内部用 sync.Mutex 序列化，并发安全）
		log.Info("存储服务: 正在尝试重连...")
		if reconnErr := s.reconnect(); reconnErr != nil {
			log.Error("存储服务: 自动重连失败: %v", reconnErr)
		}
	} else {
		// 连接正常
		currentStatus := s.GetConnectionStatus()
		if currentStatus != StatusConnected {
			// 从断开状态恢复
			if s.monitor != nil {
				s.monitor.RecordEvent(EventRecovery, nil, "health check recovered")
			}
			log.Info("存储服务: MinIO 连接已恢复")
		}
	}
}

// pingWithContext 使用指定 context 执行 ping
func (s *StorageService) pingWithContext(ctx context.Context) error {
	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	if client == nil {
		return fmt.Errorf("MinIO 客户端未初始化")
	}

	_, err := client.ListBuckets(ctx)
	return err
}

// StopHealthCheck 停止健康检查循环
// 使用 sync.Once 确保只执行一次，避免 close(channel) 两次导致的 panic
func (s *StorageService) StopHealthCheck() {
	s.stopOnce.Do(func() {
		if s.stopHealthCheck != nil {
			close(s.stopHealthCheck)
		}
		if s.healthCheckDone != nil {
			select {
			case <-s.healthCheckDone:
			case <-time.After(30 * time.Second):
				log.Warn("存储服务: 等待健康检查停止超时，强制退出")
			}
		}
	})
}
