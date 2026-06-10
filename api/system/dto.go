package system

// UpdateScheduleRequest 修改定时任务调度表达式
type UpdateScheduleRequest struct {
	Schedule string `json:"schedule" valid:"Required"`
}

// UpdateDescriptionRequest 修改定时任务描述
type UpdateDescriptionRequest struct {
	Description string `json:"description"`
}

// SystemInfoResponse 系统信息响应
type SystemInfoResponse struct {
	GoVersion    string  `json:"go_version"`
	NumCPU       int     `json:"num_cpu"`
	NumGoroutine int     `json:"num_goroutine"`
	GOOS         string  `json:"goos"`
	Arch         string  `json:"arch"`
	MemoryAlloc  uint64  `json:"memory_alloc"`
	MemoryTotal  uint64  `json:"memory_total"`
	GCCount      uint32  `json:"gc_count"`
	GCPauseTotal uint64  `json:"gc_pause_total"`
	Uptime       float64 `json:"uptime"`
	StartTime    string  `json:"start_time"`
}

// ServiceStatusResponse 服务状态响应
type ServiceStatusResponse struct {
	Redis             bool   `json:"redis"`
	Database          bool   `json:"database"`
	Storage           bool   `json:"storage"`
	MQ                bool   `json:"mq"`
	Cron              bool   `json:"cron"`
	WebsocketClients  int    `json:"websocket_clients"`
	RedisConnected    *bool  `json:"redis_connected,omitempty"`
	RedisError        string `json:"redis_error,omitempty"`
	DatabaseConnected *bool  `json:"database_connected,omitempty"`
	StorageConnected  *bool  `json:"storage_connected,omitempty"`
	StorageError      string `json:"storage_error,omitempty"`
	MQConnected       *bool  `json:"mq_connected,omitempty"`
}

// CronTasksResponse 定时任务状态响应
type CronTasksResponse struct {
	Enabled bool        `json:"enabled"`
	Tasks   interface{} `json:"tasks"`
	Count   int         `json:"count"`
}

// SystemMetricsResponse 系统指标响应
type SystemMetricsResponse struct {
	Memory    MetricsMemory    `json:"memory"`
	Runtime   MetricsRuntime   `json:"runtime"`
	Services  MetricsServices  `json:"services"`
	Websocket MetricsWebsocket `json:"websocket"`
	Timestamp int64            `json:"timestamp"`
}

// MetricsMemory 内存指标
type MetricsMemory struct {
	Alloc   uint64  `json:"alloc"`
	Total   uint64  `json:"total"`
	HeapSys uint64  `json:"heap_sys"`
	GC      float64 `json:"gc"`
}

// MetricsRuntime 运行时指标
type MetricsRuntime struct {
	Goroutines int `json:"goroutines"`
	CPU        int `json:"cpu"`
}

// MetricsServices 服务状态
type MetricsServices struct {
	Redis    bool `json:"redis"`
	Database bool `json:"database"`
	Storage  bool `json:"storage"`
	MQ       bool `json:"mq"`
	Cron     bool `json:"cron"`
}

// MetricsWebsocket WebSocket 指标
type MetricsWebsocket struct {
	Clients int `json:"clients"`
}

// UptimeResponse 运行时间响应
type UptimeResponse struct {
	UptimeSeconds float64 `json:"uptime_seconds"`
	UptimeString  string  `json:"uptime_string"`
	StartTime     string  `json:"start_time"`
	CurrentTime   string  `json:"current_time"`
}
