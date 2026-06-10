package system

import (
	"errors"
	"fmt"
	"runtime"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/cache"
	"wechat-beego-framework/services/cron"
	"wechat-beego-framework/services/database"
	"wechat-beego-framework/services/mq"
	"wechat-beego-framework/services/storage"
)

// Handler 系统监控处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建系统处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetSystemInfo 获取系统信息
// GET /system/info
func (h *Handler) GetSystemInfo() {
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	log.Get().Debugf("[SYSTEM] GetSystemInfo | request_id=%s client_ip=%s", requestID, clientIP)

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	info := SystemInfoResponse{
		GoVersion:    runtime.Version(),
		NumCPU:       runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(),
		GOOS:         runtime.GOOS,
		Arch:         runtime.GOARCH,
		MemoryAlloc:  memStats.Alloc,
		MemoryTotal:  memStats.Sys,
		GCCount:      memStats.NumGC,
		GCPauseTotal: memStats.PauseTotalNs,
		Uptime:       time.Since(appStartTime).Seconds(),
		StartTime:    appStartTime.Format(time.RFC3339),
	}

	log.Get().Debugf("[SYSTEM] GetSystemInfo success | request_id=%s goroutines=%d memory_alloc=%d",
		requestID, runtime.NumGoroutine(), memStats.Alloc)

	h.Success(info)
}

// GetServiceStatus 获取服务状态
// GET /system/status
func (h *Handler) GetServiceStatus() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	log.Get().Infof("[SYSTEM] GetServiceStatus | request_id=%s client_ip=%s", requestID, clientIP)

	status := &ServiceStatusResponse{
		Redis:            cache.IsRedisEnabled(),
		Database:         database.IsDatabaseEnabled(),
		Storage:          storage.IsStorageEnabled(),
		MQ:               mq.IsMQEnabled(),
		Cron:             cron.IsCronEnabled(),
		WebsocketClients: common.GetWebSocketClientCount(),
	}

	// 检查 Redis 连接
	if cache.IsRedisEnabled() {
		conn := cache.GetRedisConn()
		if conn != nil {
			defer conn.Close()
			if _, err := conn.Do("PING"); err != nil {
				connected := false
				status.RedisConnected = &connected
				status.RedisError = err.Error()
				log.Get().Warnf("[SYSTEM] Redis ping failed | request_id=%s error=%v", requestID, err)
			} else {
				connected := true
				status.RedisConnected = &connected
			}
		}
	}

	// 检查数据库连接
	if database.IsDatabaseEnabled() {
		o := database.GetORM()
		connected := o != nil
		status.DatabaseConnected = &connected
	}

	// 检查存储连接
	if storage.IsStorageEnabled() {
		storageSvc := storage.GetStorageService()
		if storageSvc != nil {
			connected := true
			if err := storageSvc.HealthCheck(); err == nil {
				status.StorageConnected = &connected
			} else {
				connected := false
				status.StorageConnected = &connected
				status.StorageError = err.Error()
				log.Get().Warnf("[SYSTEM] Storage health check failed | request_id=%s error=%v", requestID, err)
			}
		} else {
			connected := false
			status.StorageConnected = &connected
			status.StorageError = "service initialization failed"
		}
	}

	// 检查 MQ 连接状态
	if mq.IsMQEnabled() {
		mqSvc := mq.GetMQService()
		connected := mqSvc != nil
		status.MQConnected = &connected
	}

	log.Get().Infof("[SYSTEM] GetServiceStatus success | request_id=%s redis=%v db=%v storage=%v mq=%v cron=%v ws_clients=%d duration=%v",
		requestID, status.Redis, status.Database, status.Storage, status.MQ, status.Cron, status.WebsocketClients, time.Since(startTime))

	h.Success(status)
}

// GetCronTasks 获取定时任务状态
// GET /system/cron
func (h *Handler) GetCronTasks() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] GetCronTasks failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	log.Get().Debugf("[SYSTEM] GetCronTasks | request_id=%s client_ip=%s", requestID, clientIP)

	cronSvc := cron.GetCronService()
	tasks := cronSvc.ListTasks()

	log.Get().Infof("[SYSTEM] GetCronTasks success | request_id=%s task_count=%d duration=%v",
		requestID, len(tasks), time.Since(startTime))

	h.Success(CronTasksResponse{
		Enabled: cron.IsCronEnabled(),
		Tasks:   tasks,
		Count:   len(tasks),
	})
}

// TriggerCronTask 触发定时任务
// POST /system/cron/:name
func (h *Handler) TriggerCronTask() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] TriggerCronTask failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	taskName := h.GetString(":name")
	if taskName == "" {
		log.Get().Warnf("[SYSTEM] TriggerCronTask failed: missing task name | request_id=%s", requestID)
		h.Fail(400, "Task name is required")
		return
	}

	log.Get().Infof("[SYSTEM] TriggerCronTask | request_id=%s client_ip=%s task_name=%s", requestID, clientIP, taskName)

	cronSvc := cron.GetCronService()
	if err := cronSvc.RunTask(taskName); err != nil {
		log.ErrorEntry("TriggerCronTask failed").
			WithField("request_id", requestID).
			WithField("task_name", taskName).
			WithError(err).
			Log()
		switch {
		case errors.Is(err, cron.ErrTaskNotFound):
			h.Fail(404, "Task not found: "+err.Error())
		case errors.Is(err, cron.ErrTaskPaused):
			h.Fail(400, "Task is paused, please resume first")
		default:
			h.Fail(500, "Failed to trigger task: "+err.Error())
		}
		return
	}

	log.Get().Infof("[SYSTEM] TriggerCronTask success | request_id=%s task_name=%s duration=%v", requestID, taskName, time.Since(startTime))
	h.SuccessMsg("Task triggered successfully")
}

// UpdateCronSchedule 修改定时任务调度表达式
// POST /system/cron/:name/schedule
func (h *Handler) UpdateCronSchedule() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] UpdateCronSchedule failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	taskName := h.GetString(":name")
	if taskName == "" {
		h.Fail(400, "Task name is required")
		return
	}

	var req UpdateScheduleRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	log.Get().Infof("[SYSTEM] UpdateCronSchedule | request_id=%s client_ip=%s task_name=%s schedule=%s", requestID, clientIP, taskName, req.Schedule)

	cronSvc := cron.GetCronService()
	if err := cronSvc.UpdateSchedule(taskName, req.Schedule); err != nil {
		log.ErrorEntry("UpdateCronSchedule failed").
			WithField("request_id", requestID).
			WithField("task_name", taskName).
			WithField("schedule", req.Schedule).
			WithError(err).
			Log()
		if errors.Is(err, cron.ErrTaskNotFound) {
			h.Fail(404, "Task not found: "+err.Error())
		} else {
			h.Fail(400, "Failed to update schedule: "+err.Error())
		}
		return
	}

	log.Get().Infof("[SYSTEM] UpdateCronSchedule success | request_id=%s task_name=%s duration=%v", requestID, taskName, time.Since(startTime))
	h.SuccessMsg("Schedule updated successfully")
}

// UpdateCronDescription 修改定时任务描述
// POST /system/cron/:name/description
func (h *Handler) UpdateCronDescription() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] UpdateCronDescription failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	taskName := h.GetString(":name")
	if taskName == "" {
		h.Fail(400, "Task name is required")
		return
	}

	var req UpdateDescriptionRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, err.Error())
		return
	}

	log.Get().Infof("[SYSTEM] UpdateCronDescription | request_id=%s task_name=%s desc=%s", requestID, taskName, req.Description)

	cronSvc := cron.GetCronService()
	if err := cronSvc.UpdateDescription(taskName, req.Description); err != nil {
		log.ErrorEntry("UpdateCronDescription failed").
			WithField("request_id", requestID).
			WithField("task_name", taskName).
			WithError(err).
			Log()
		if errors.Is(err, cron.ErrTaskNotFound) {
			h.Fail(404, "Task not found: "+err.Error())
		} else {
			h.Fail(400, "Failed to update description: "+err.Error())
		}
		return
	}

	log.Get().Infof("[SYSTEM] UpdateCronDescription success | request_id=%s task_name=%s duration=%v", requestID, taskName, time.Since(startTime))
	h.SuccessMsg("Description updated successfully")
}

// PauseCronTask 暂停定时任务
// POST /system/cron/:name/pause
func (h *Handler) PauseCronTask() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] PauseCronTask failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	taskName := h.GetString(":name")
	if taskName == "" {
		log.Get().Warnf("[SYSTEM] PauseCronTask failed: missing task name | request_id=%s", requestID)
		h.Fail(400, "Task name is required")
		return
	}

	log.Get().Infof("[SYSTEM] PauseCronTask | request_id=%s client_ip=%s task_name=%s", requestID, clientIP, taskName)

	cronSvc := cron.GetCronService()
	if err := cronSvc.PauseTask(taskName); err != nil {
		log.ErrorEntry("PauseCronTask failed").
			WithField("request_id", requestID).
			WithField("task_name", taskName).
			WithError(err).
			Log()
		switch {
		case errors.Is(err, cron.ErrTaskNotFound):
			h.Fail(404, "Task not found: "+err.Error())
		case errors.Is(err, cron.ErrTaskAlreadyPaused):
			h.Fail(400, "Task is already paused")
		default:
			h.Fail(500, "Failed to pause task: "+err.Error())
		}
		return
	}

	log.Get().Infof("[SYSTEM] PauseCronTask success | request_id=%s task_name=%s duration=%v", requestID, taskName, time.Since(startTime))
	h.SuccessMsg("Task paused successfully")
}

// ResumeCronTask 恢复定时任务
// POST /system/cron/:name/resume
func (h *Handler) ResumeCronTask() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	if !cron.IsCronEnabled() {
		log.Get().Warnf("[SYSTEM] ResumeCronTask failed: cron disabled | request_id=%s", requestID)
		h.Fail(503, "Cron service is not available")
		return
	}

	taskName := h.GetString(":name")
	if taskName == "" {
		log.Get().Warnf("[SYSTEM] ResumeCronTask failed: missing task name | request_id=%s", requestID)
		h.Fail(400, "Task name is required")
		return
	}

	log.Get().Infof("[SYSTEM] ResumeCronTask | request_id=%s client_ip=%s task_name=%s", requestID, clientIP, taskName)

	cronSvc := cron.GetCronService()
	if err := cronSvc.ResumeTask(taskName); err != nil {
		log.ErrorEntry("ResumeCronTask failed").
			WithField("request_id", requestID).
			WithField("task_name", taskName).
			WithError(err).
			Log()
		switch {
		case errors.Is(err, cron.ErrTaskNotFound):
			h.Fail(404, "Task not found: "+err.Error())
		case errors.Is(err, cron.ErrTaskNotPaused):
			h.Fail(400, "Task is not paused")
		default:
			h.Fail(500, "Failed to resume task: "+err.Error())
		}
		return
	}

	log.Get().Infof("[SYSTEM] ResumeCronTask success | request_id=%s task_name=%s duration=%v", requestID, taskName, time.Since(startTime))
	h.SuccessMsg("Task resumed successfully")
}

// GetSystemMetrics 获取系统指标
// GET /system/metrics
func (h *Handler) GetSystemMetrics() {
	startTime := time.Now()
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	log.Get().Debugf("[SYSTEM] GetSystemMetrics | request_id=%s client_ip=%s", requestID, clientIP)

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	metrics := SystemMetricsResponse{
		Memory: MetricsMemory{
			Alloc:   memStats.Alloc,
			Total:   memStats.Sys,
			HeapSys: memStats.HeapSys,
			GC:      memStats.GCCPUFraction,
		},
		Runtime: MetricsRuntime{
			Goroutines: runtime.NumGoroutine(),
			CPU:        runtime.NumCPU(),
		},
		Services: MetricsServices{
			Redis:    cache.IsRedisEnabled(),
			Database: database.IsDatabaseEnabled(),
			Storage:  storage.IsStorageEnabled(),
			MQ:       mq.IsMQEnabled(),
			Cron:     cron.IsCronEnabled(),
		},
		Websocket: MetricsWebsocket{
			Clients: common.GetWebSocketClientCount(),
		},
		Timestamp: time.Now().Unix(),
	}

	log.Get().Debugf("[SYSTEM] GetSystemMetrics success | request_id=%s goroutines=%d memory=%d duration=%v",
		requestID, runtime.NumGoroutine(), memStats.Alloc, time.Since(startTime))

	h.Success(metrics)
}

// appStartTime 应用启动时间，由 main.go 在 main() 入口处通过 SetAppStartTime 设置
var appStartTime = time.Now()

// SetAppStartTime 设置应用启动时间（由 main.go 调用）
func SetAppStartTime(t time.Time) {
	appStartTime = t
}

// GetUptime 获取运行时间
// GET /system/uptime
func (h *Handler) GetUptime() {
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()
	uptime := time.Since(appStartTime)

	log.Get().Debugf("[SYSTEM] GetUptime | request_id=%s client_ip=%s uptime=%s", requestID, clientIP, formatDuration(uptime))

	h.Success(UptimeResponse{
		UptimeSeconds: uptime.Seconds(),
		UptimeString:  formatDuration(uptime),
		StartTime:     appStartTime.Format(time.RFC3339),
		CurrentTime:   time.Now().Format(time.RFC3339),
	})
}

// formatDuration 格式化时间长度
func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// SystemHandler 向后兼容别名
type SystemHandler = Handler

// GetHealthAlerts 获取健康报警记录
// GET /system/health/alerts
func (h *Handler) GetHealthAlerts() {
	requestID := log.GenerateRequestID()
	clientIP := h.GetClientIP()

	log.Get().Debugf("[SYSTEM] GetHealthAlerts | request_id=%s client_ip=%s", requestID, clientIP)

	alerts, err := cron.GetHealthAlerts()
	if err != nil {
		log.Get().Warnf("[SYSTEM] GetHealthAlerts failed | request_id=%s error=%v", requestID, err)
		h.Fail(500, "Failed to get health alerts: "+err.Error())
		return
	}

	if alerts == nil {
		alerts = []cron.HealthAlert{}
	}

	log.Get().Debugf("[SYSTEM] GetHealthAlerts success | request_id=%s count=%d", requestID, len(alerts))
	h.Success(alerts)
}
