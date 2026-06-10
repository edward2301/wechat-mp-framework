// Package log 提供轻量级日志功能
// 核心能力：多级别、异步写入、日志轮转、文件输出、线程安全、结构化日志、请求追踪
package log

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"wechat-beego-framework/pkg/utils"
)

// ============================================================
// 日志级别
// ============================================================

type Level int32

const (
	LvDebug Level = iota
	LvInfo
	LvWarn
	LvError
	LvFatal
	LvOff
)

func (l Level) String() string {
	switch l {
	case LvDebug:
		return "DEBUG"
	case LvInfo:
		return "INFO"
	case LvWarn:
		return "WARN"
	case LvError:
		return "ERROR"
	case LvFatal:
		return "FATAL"
	case LvOff:
		return "OFF"
	default:
		return "UNKNOWN"
	}
}

func ParseLevel(s string) Level {
	switch strings.ToLower(s) {
	case "debug":
		return LvDebug
	case "info":
		return LvInfo
	case "warn", "warning":
		return LvWarn
	case "error":
		return LvError
	case "fatal":
		return LvFatal
	case "off":
		return LvOff
	default:
		return LvInfo
	}
}

// ============================================================
// 日志上下文信息
// ============================================================

// ContextKey 日志上下文键名
type ContextKey string

const (
	ContextKeyRequestID     ContextKey = "request_id"
	ContextKeyUserID        ContextKey = "user_id"
	ContextKeyClientIP      ContextKey = "client_ip"
	ContextKeyUserAgent     ContextKey = "user_agent"
	ContextKeyMethod        ContextKey = "method"
	ContextKeyPath          ContextKey = "path"
	ContextKeyDuration      ContextKey = "duration"
	ContextKeyStatusCode    ContextKey = "status_code"
	ContextKeyError         ContextKey = "error"
	ContextKeyStackTrace    ContextKey = "stack_trace"
	ContextKeyWechatErrCode ContextKey = "wechat_errcode"
	ContextKeyWechatErrMsg  ContextKey = "wechat_errmsg"
)

// LogContext 日志上下文结构
type LogContext struct {
	mu        sync.RWMutex
	fields    map[string]interface{}
	requestID string
	startTime time.Time
}

// NewLogContext 创建新的日志上下文
func NewLogContext() *LogContext {
	return &LogContext{
		fields:    make(map[string]interface{}),
		requestID: GenerateRequestID(),
		startTime: time.Now(),
	}
}

// WithField 添加单个字段
func (c *LogContext) WithField(key string, value interface{}) *LogContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fields[key] = value
	return c
}

// WithFields 批量添加字段
func (c *LogContext) WithFields(fields map[string]interface{}) *LogContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range fields {
		c.fields[k] = v
	}
	return c
}

// WithError 添加错误信息（含微信原生错误码提取）
func (c *LogContext) WithError(err error) *LogContext {
	if err != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.fields[string(ContextKeyError)] = err.Error()
		c.fields[string(ContextKeyStackTrace)] = getStackTrace()
		if wechatErr, ok := extractWechatErr(err); ok {
			c.fields[string(ContextKeyWechatErrCode)] = wechatErr.code
			c.fields[string(ContextKeyWechatErrMsg)] = wechatErr.msg
		}
	}
	return c
}

// WithRequest 添加请求信息
func (c *LogContext) WithRequest(method, path, clientIP string) *LogContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fields[string(ContextKeyMethod)] = method
	c.fields[string(ContextKeyPath)] = path
	c.fields[string(ContextKeyClientIP)] = clientIP
	return c
}

// WithUser 添加用户信息
func (c *LogContext) WithUser(userID string) *LogContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fields[string(ContextKeyUserID)] = userID
	return c
}

// GetRequestID 获取请求ID
func (c *LogContext) GetRequestID() string {
	return c.requestID
}

// GetDuration 获取执行耗时
func (c *LogContext) GetDuration() time.Duration {
	return time.Since(c.startTime)
}

// GetFields 获取所有字段
func (c *LogContext) GetFields() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	fields := make(map[string]interface{}, len(c.fields)+2)
	for k, v := range c.fields {
		fields[k] = v
	}
	fields[string(ContextKeyRequestID)] = c.requestID
	fields[string(ContextKeyDuration)] = c.GetDuration().String()
	return fields
}

// Finish 结束上下文计时
func (c *LogContext) Finish() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fields[string(ContextKeyDuration)] = time.Since(c.startTime).String()
}

// FormatFields 格式化字段为字符串
func (c *LogContext) FormatFields() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	fields := make(map[string]interface{}, len(c.fields)+2)
	for k, v := range c.fields {
		fields[k] = v
	}
	fields[string(ContextKeyRequestID)] = c.requestID
	fields[string(ContextKeyDuration)] = c.GetDuration().String()

	// 转换为易读格式
	var parts []string
	for k, v := range fields {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	return strings.Join(parts, " | ")
}

// getStackTrace 获取堆栈跟踪
func getStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// GenerateRequestID 生成唯一请求ID
func GenerateRequestID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ============================================================
// 配置
// ============================================================

type Config struct {
	Path     string // 日志路径
	Filename string // 文件名（不含扩展名）
	Level    Level  // 日志级别
	Format   string // 格式模板

	EnableConsole    bool // 控制台输出
	EnableFile       bool // 文件输出
	EnableJSON       bool // JSON 格式输出
	MaxSize          int  // MB
	MaxBackups       int  // 保留备份数
	MaxAge           int  // 保留天数
	AsyncBuffer      int  // 异步缓冲区大小（0=同步）
	SeparateErrorLog bool // 分类输出：分离错误日志到独立文件
	DailyRotation    bool // 按日分割日志文件
}

// LoadConfigFromUtils 从 utils 配置加载日志配置
func LoadConfigFromUtils() Config {
	return Config{
		Path:             utils.GetLogPath(),
		Filename:         utils.GetLogFilename(),
		Level:            ParseLevel(utils.GetLogLevel()),
		Format:           "[%{time}] [%{level}] [%{caller}] %{message}",
		EnableConsole:    utils.IsLogConsoleEnabled(),
		EnableFile:       utils.IsLogEnabled(),
		EnableJSON:       utils.IsLogJSONEnabled(),
		MaxSize:          utils.GetLogMaxSize(),
		MaxBackups:       utils.GetLogMaxBackups(),
		MaxAge:           utils.GetLogMaxAge(),
		AsyncBuffer:      4096,
		SeparateErrorLog: utils.IsLogSeparateErrorEnabled(),
		DailyRotation:    utils.IsLogDailyRotationEnabled(),
	}
}

// DefaultConfig 返回默认配置（用于测试或无配置文件场景）
func DefaultConfig() Config {
	return Config{
		Path:             "./logs",
		Filename:         "app",
		Level:            LvInfo,
		Format:           "[%{time}] [%{level}] [%{caller}] %{message}",
		EnableConsole:    true,
		EnableFile:       true,
		EnableJSON:       false,
		MaxSize:          100,
		MaxBackups:       30,
		MaxAge:           7,
		AsyncBuffer:      0,
		SeparateErrorLog: false,
		DailyRotation:    false,
	}
}

// ============================================================
// Writer 接口
// ============================================================

type Writer interface {
	io.Closer
	Write(p []byte) (n int, err error)
}

// ConsoleWriter 控制台写入
type ConsoleWriter struct{ mu sync.Mutex }

func NewConsoleWriter() *ConsoleWriter { return &ConsoleWriter{} }

func (w *ConsoleWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	trimmed := bytes.TrimSuffix(p, []byte{'\n'})
	n1, err1 := os.Stdout.Write(trimmed)
	if err1 != nil {
		return n1, fmt.Errorf("console write error: %w", err1)
	}
	n2, err2 := os.Stdout.WriteString("\r\n")
	if err2 != nil {
		return n1 + n2, fmt.Errorf("console newline write error: %w", err2)
	}
	return n1 + n2, nil
}

func (w *ConsoleWriter) Close() error { return nil }

// FileWriter 文件写入（支持大小轮转 + 按日分割）
type FileWriter struct {
	mu            sync.RWMutex
	dir           string
	filename      string
	file          *os.File
	maxSize       int64
	maxBackups    int
	maxAge        int
	currentSize   int64
	closeChan     chan struct{}
	dailyRotation bool
	currentDate   string // Format: "2006-01-02"
}

type FileConfig struct {
	Dir           string
	Filename      string
	MaxSize       int64
	MaxBackups    int
	MaxAge        int
	DailyRotation bool
}

// currentFilePath 计算当前日志文件的完整路径
func (w *FileWriter) currentFilePath() string {
	if w.dailyRotation && w.currentDate != "" {
		return filepath.Join(w.dir, fmt.Sprintf("%s_%s.log", w.filename, w.currentDate))
	}
	return filepath.Join(w.dir, w.filename+".log")
}

func NewFileWriter(cfg FileConfig) (*FileWriter, error) {
	// Windows 保留设备名黑名单
	reservedNames := map[string]bool{
		"nul": true, "NUL": true, "con": true, "CON": true,
		"prn": true, "PRN": true, "aux": true, "AUX": true,
		"com1": true, "COM1": true, "lpt1": true, "LPT1": true,
	}

	// 验证目录名不包含保留设备名
	dirBase := filepath.Base(cfg.Dir)
	if reservedNames[dirBase] {
		return nil, fmt.Errorf("invalid log directory: %s is a reserved device name on Windows", cfg.Dir)
	}

	// 验证文件名不包含保留设备名
	if reservedNames[cfg.Filename] {
		return nil, fmt.Errorf("invalid log filename: %s is a reserved device name on Windows", cfg.Filename)
	}

	if cfg.Dir == "" {
		cfg.Dir = "./logs"
	}
	if cfg.Filename == "" {
		cfg.Filename = "app"
	}
	if cfg.MaxSize == 0 {
		cfg.MaxSize = 100
	}
	if cfg.MaxBackups == 0 {
		cfg.MaxBackups = 30
	}
	if cfg.MaxAge == 0 {
		cfg.MaxAge = 7
	}

	// 计算绝对路径
	absDir, err := filepath.Abs(cfg.Dir)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for log directory: %v", err)
	}

	// 确保目录存在
	if err := os.MkdirAll(absDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %v", err)
	}

	currentDate := ""
	if cfg.DailyRotation {
		currentDate = time.Now().Format("2006-01-02")
	}

	w := &FileWriter{
		dir:           absDir,
		filename:      cfg.Filename,
		maxSize:       cfg.MaxSize * 1024 * 1024,
		maxBackups:    cfg.MaxBackups,
		maxAge:        cfg.MaxAge,
		closeChan:     make(chan struct{}),
		dailyRotation: cfg.DailyRotation,
		currentDate:   currentDate,
	}

	if err := w.openFile(); err != nil {
		return nil, err
	}
	if stat, err := w.file.Stat(); err == nil {
		w.currentSize = stat.Size()
	}
	go w.cleanupLoop()
	return w, nil
}

func (w *FileWriter) openFile() error {
	path := filepath.ToSlash(w.currentFilePath())
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	w.file = f
	return nil
}

func (w *FileWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	// 按日分割：日期变更时切换到新文件
	if w.dailyRotation {
		today := time.Now().Format("2006-01-02")
		if today != w.currentDate {
			if err := w.rotateDailyLocked(today); err != nil {
				// 日期轮转失败，尝试继续写入当前文件，不丢失本条日志
				fmt.Fprintf(os.Stderr, "[LOG] daily rotation failed: %v, continuing with current file\n", err)
			}
		}
	}

	// 大小轮转
	if w.maxSize > 0 && w.currentSize >= w.maxSize {
		if err := w.rotateSizeLocked(); err != nil {
			return 0, fmt.Errorf("log rotate failed: %w", err)
		}
	}

	// 处理部分写入：循环写直到全部写入或出错
	totalWritten := 0
	for totalWritten < len(p) {
		n, err = w.file.Write(p[totalWritten:])
		totalWritten += n
		if err != nil {
			w.currentSize += int64(totalWritten)
			return totalWritten, err
		}
	}
	w.currentSize += int64(totalWritten)
	return totalWritten, nil
}

// rotateDailyLocked 日期轮转：关闭当前文件，打开新日期文件
func (w *FileWriter) rotateDailyLocked(newDate string) error {
	if w.file != nil {
		w.file.Sync()
		w.file.Close()
	}
	w.currentDate = newDate
	if err := w.openFile(); err != nil {
		return fmt.Errorf("failed to open new daily log file: %w", err)
	}
	if stat, err := w.file.Stat(); err == nil {
		w.currentSize = stat.Size()
	} else {
		w.currentSize = 0
	}
	go w.cleanup()
	return nil
}

// rotateSizeLocked 大小轮转：重命名当前文件，打开新文件
func (w *FileWriter) rotateSizeLocked() error {
	if w.file != nil {
		w.file.Close()
	}

	currentPath := w.currentFilePath()
	now := time.Now()

	var backup string
	if w.dailyRotation {
		// 按日分割模式: app_2026-05-23.log -> app_2026-05-23_15-04-05.log
		timeSuffix := now.Format("15-04-05")
		backup = filepath.Join(w.dir, fmt.Sprintf("%s_%s_%s.log", w.filename, w.currentDate, timeSuffix))
	} else {
		// 普通模式: app.log -> app_2026-05-23_15-04-05.log
		ts := now.Format("2006-01-02_15-04-05")
		backup = filepath.Join(w.dir, fmt.Sprintf("%s_%s.log", w.filename, ts))
	}

	if renameErr := os.Rename(currentPath, backup); renameErr != nil {
		// rename 失败（如 Windows 文件锁定），尝试重新打开当前文件继续追加
		fmt.Fprintf(os.Stderr, "[LOG] rotation rename failed: %v, attempting to continue\n", renameErr)
	}

	if err := w.openFile(); err != nil {
		return fmt.Errorf("failed to open new log file after rotation: %w", err)
	}
	w.currentSize = 0
	go w.cleanup()
	return nil
}

// Rotate 手动触发轮转
func (w *FileWriter) Rotate() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.rotateSizeLocked()
}

func (w *FileWriter) cleanup() {
	if w.maxBackups <= 0 && w.maxAge <= 0 {
		return
	}
	entries, _ := os.ReadDir(w.dir)
	var backups []os.FileInfo
	prefix := w.filename + "_"
	cutoff := time.Now().AddDate(0, 0, -w.maxAge)
	currentPath := w.currentFilePath()

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".log") {
			continue
		}

		// 排除当前正在写入的日志文件
		fullPath := filepath.Join(w.dir, name)
		if fullPath == currentPath {
			continue
		}

		// 验证前缀后紧跟的是日期数字，防止不同 FileWriter 的文件误删
		// 例如: 成功日志 writer (prefix="app_") 不应匹配到 "app_error_2026-05-23.log"
		afterPrefix := name[len(prefix):]
		if len(afterPrefix) < 5 {
			continue
		}
		// 日期格式以数字开头（如 "2026-05-23..."）
		if afterPrefix[0] < '0' || afterPrefix[0] > '9' {
			continue
		}

		if info, err := e.Info(); err == nil {
			backups = append(backups, info)
		}
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].ModTime().After(backups[j].ModTime())
	})

	for i, info := range backups {
		if w.maxBackups > 0 && i >= w.maxBackups {
			os.Remove(filepath.Join(w.dir, info.Name()))
		} else if w.maxAge > 0 && info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(w.dir, info.Name()))
		}
	}
}

func (w *FileWriter) cleanupLoop() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			w.cleanup()
		case <-w.closeChan:
			return
		}
	}
}

func (w *FileWriter) Close() error {
	w.mu.Lock()
	if w.closeChan != nil {
		close(w.closeChan)
		w.closeChan = nil
	}
	if w.file != nil {
		w.file.Sync()
		w.file.Close()
		w.file = nil // 关闭后置 nil，防止误用已关闭的文件
	}
	w.mu.Unlock()
	return nil
}

// nullWriter 空写入
type nullWriter struct{}

func (w *nullWriter) Write(p []byte) (n int, err error) { return len(p), nil }
func (w *nullWriter) Close() error                      { return nil }

// asyncWriter 异步写入包装器
type asyncWriter struct {
	writer  Writer
	buffer  chan []byte
	closeCh chan struct{}
	doneCh  chan struct{}
	dropped int64
	closed  atomic.Int32 // 防止 Close 后继续写入
}

func newAsyncWriter(w Writer, bufferSize int) *asyncWriter {
	aw := &asyncWriter{
		writer:  w,
		buffer:  make(chan []byte, bufferSize),
		closeCh: make(chan struct{}),
		doneCh:  make(chan struct{}),
	}
	go aw.run()
	return aw
}

func (aw *asyncWriter) run() {
	defer close(aw.doneCh)
	for {
		select {
		case p := <-aw.buffer:
			if len(p) > 0 {
				aw.writer.Write(p)
			}
		case <-aw.closeCh:
			// 排空缓冲区中剩余的日志
			for {
				select {
				case p := <-aw.buffer:
					if len(p) > 0 {
						aw.writer.Write(p)
					}
				default:
					return
				}
			}
		}
	}
}

func (aw *asyncWriter) Write(p []byte) (n int, err error) {
	if aw.closed.Load() == 1 {
		return 0, fmt.Errorf("async writer is closed")
	}
	if len(p) == 0 {
		return 0, nil
	}
	select {
	case aw.buffer <- p:
		return len(p), nil
	default:
		// 缓冲区满时降级为同步写入，防止日志丢失
		n, err = aw.writer.Write(p)
		if err != nil {
			atomic.AddInt64(&aw.dropped, 1)
		}
		return n, err
	}
}

func (aw *asyncWriter) Close() error {
	if !aw.closed.CompareAndSwap(0, 1) {
		return nil
	}
	close(aw.closeCh)
	<-aw.doneCh
	// 排空在 closed 标志设置前后的极短窗口中可能进入缓冲区的残留消息
	for {
		select {
		case p := <-aw.buffer:
			if len(p) > 0 {
				aw.writer.Write(p)
			}
		default:
			return aw.writer.Close()
		}
	}
}

// GetDroppedCount 获取丢失/降级的日志条数
func (aw *asyncWriter) GetDroppedCount() int64 {
	return atomic.LoadInt64(&aw.dropped)
}

// ============================================================
// 格式化器
// ============================================================

type Formatter interface {
	Format(level Level, msg string) []byte
}

type defaultFormatter struct {
	template string
}

func NewFormatter(format string) Formatter {
	if format == "" {
		format = "[%{time}] [%{level}] [%{caller}] %{message}"
	}
	return &defaultFormatter{template: format}
}

func (f *defaultFormatter) Format(level Level, msg string) []byte {
	s := f.template
	s = strings.ReplaceAll(s, "%{time}", time.Now().Format("2006-01-02 15:04:05.000"))
	s = strings.ReplaceAll(s, "%{level}", level.String())
	s = strings.ReplaceAll(s, "%{message}", msg)

	if strings.Contains(s, "%{caller}") {
		_, file, line, ok := runtime.Caller(3)
		caller := "unknown"
		if ok {
			caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
		}
		s = strings.ReplaceAll(s, "%{caller}", caller)
	}
	return append([]byte(s), '\n')
}

// ============================================================
// Logger 核心
// ============================================================

type Logger struct {
	mu            sync.RWMutex
	level         atomic.Int32
	formatter     Formatter
	writer        Writer // 通用 writer（leveled=false 时使用）
	successWriter Writer // Debug/Info 级别写入器
	errorWriter   Writer // Warn/Error/Fatal 级别写入器
	consoleWriter Writer // 控制台写入器（接收所有级别日志）
	leveled       bool   // 是否启用分类写入
	closed        atomic.Int32
}

var (
	defaultLogger *Logger
	loggerMu      sync.Mutex
)

func New(cfg Config) *Logger {
	// 根据配置选择格式化器
	var formatter Formatter
	if cfg.EnableJSON {
		formatter = NewStructuredFormatter(true)
	} else {
		formatter = NewFormatter(cfg.Format)
	}

	l := &Logger{
		formatter: formatter,
	}
	l.level.Store(int32(cfg.Level))

	if !cfg.EnableFile && !cfg.EnableConsole {
		l.writer = &nullWriter{}
		return l
	}

	// 分类输出模式：成功日志与异常日志分别写入不同文件
	if cfg.SeparateErrorLog && cfg.EnableFile {
		l.leveled = true

		// 成功日志 FileWriter (Debug/Info)
		successFW, err := NewFileWriter(FileConfig{
			Dir:           cfg.Path,
			Filename:      cfg.Filename,
			MaxSize:       int64(cfg.MaxSize),
			MaxBackups:    cfg.MaxBackups,
			MaxAge:        cfg.MaxAge,
			DailyRotation: cfg.DailyRotation,
		})
		if err != nil {
			l.leveled = false
			l.writer = NewConsoleWriter()
			return l
		}

		// 异常日志 FileWriter (Warn/Error/Fatal)
		errorFW, err := NewFileWriter(FileConfig{
			Dir:           cfg.Path,
			Filename:      cfg.Filename + "_error",
			MaxSize:       int64(cfg.MaxSize),
			MaxBackups:    cfg.MaxBackups,
			MaxAge:        cfg.MaxAge,
			DailyRotation: cfg.DailyRotation,
		})
		if err != nil {
			successFW.Close()
			l.leveled = false
			l.writer = NewConsoleWriter()
			return l
		}

		// 异步包装
		if cfg.AsyncBuffer > 0 {
			l.successWriter = newAsyncWriter(successFW, cfg.AsyncBuffer)
			l.errorWriter = newAsyncWriter(errorFW, cfg.AsyncBuffer)
		} else {
			l.successWriter = successFW
			l.errorWriter = errorFW
		}

		// 控制台写入器（接收所有级别）
		if cfg.EnableConsole {
			if cfg.AsyncBuffer > 0 {
				l.consoleWriter = newAsyncWriter(NewConsoleWriter(), cfg.AsyncBuffer)
			} else {
				l.consoleWriter = NewConsoleWriter()
			}
		}

		return l
	}

	// 非分类模式
	var writer Writer
	if cfg.EnableConsole && cfg.EnableFile {
		fw, err := NewFileWriter(FileConfig{
			Dir:           cfg.Path,
			Filename:      cfg.Filename,
			MaxSize:       int64(cfg.MaxSize),
			MaxBackups:    cfg.MaxBackups,
			MaxAge:        cfg.MaxAge,
			DailyRotation: cfg.DailyRotation,
		})
		if err != nil {
			writer = NewConsoleWriter()
		} else {
			mw := &multiWriter{writers: []Writer{NewConsoleWriter(), fw}}
			if cfg.AsyncBuffer > 0 {
				writer = newAsyncWriter(mw, cfg.AsyncBuffer)
			} else {
				writer = mw
			}
		}
	} else if cfg.EnableFile {
		fw, err := NewFileWriter(FileConfig{
			Dir:           cfg.Path,
			Filename:      cfg.Filename,
			MaxSize:       int64(cfg.MaxSize),
			MaxBackups:    cfg.MaxBackups,
			MaxAge:        cfg.MaxAge,
			DailyRotation: cfg.DailyRotation,
		})
		if err != nil {
			writer = &nullWriter{}
		} else {
			if cfg.AsyncBuffer > 0 {
				writer = newAsyncWriter(fw, cfg.AsyncBuffer)
			} else {
				writer = fw
			}
		}
	} else if cfg.EnableConsole {
		if cfg.AsyncBuffer > 0 {
			writer = newAsyncWriter(NewConsoleWriter(), cfg.AsyncBuffer)
		} else {
			writer = NewConsoleWriter()
		}
	} else {
		writer = &nullWriter{}
	}
	l.writer = writer
	return l
}

// Get 获取默认 Logger（双重检查锁）
func Get() *Logger {
	if defaultLogger != nil {
		return defaultLogger
	}
	loggerMu.Lock()
	defer loggerMu.Unlock()
	if defaultLogger == nil {
		defaultLogger = New(DefaultConfig())
	}
	return defaultLogger
}

func (l *Logger) SetLevel(level Level) {
	l.level.Store(int32(level))
}

func (l *Logger) log(level Level, msg string) {
	if l.closed.Load() == 1 {
		return
	}
	if Level(l.level.Load()) > level {
		return
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	data := l.formatter.Format(level, msg)

	if l.leveled {
		// 分类写入：成功日志 vs 异常日志
		if level >= LvWarn {
			l.errorWriter.Write(data)
		} else {
			l.successWriter.Write(data)
		}
		// 控制台始终输出所有级别
		if l.consoleWriter != nil {
			l.consoleWriter.Write(data)
		}
	} else {
		l.writer.Write(data)
	}
}

func (l *Logger) Debug(msg string) { l.log(LvDebug, msg) }
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(LvDebug, fmt.Sprintf(format, args...))
}
func (l *Logger) Info(msg string) { l.log(LvInfo, msg) }
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(LvInfo, fmt.Sprintf(format, args...))
}
func (l *Logger) Warn(msg string) { l.log(LvWarn, msg) }
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(LvWarn, fmt.Sprintf(format, args...))
}
func (l *Logger) Error(msg string) { l.log(LvError, msg) }
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.log(LvError, fmt.Sprintf(format, args...))
}
func (l *Logger) Fatal(msg string) {
	l.log(LvFatal, msg)
	l.Close() // 刷盘确保 Fatal 消息写入
	os.Exit(1)
}
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.log(LvFatal, fmt.Sprintf(format, args...))
	l.Close()
	os.Exit(1)
}

func (l *Logger) Close() error {
	if !l.closed.CompareAndSwap(0, 1) {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	var firstErr error
	closeWriter := func(w Writer) {
		if w != nil {
			if err := w.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	closeWriter(l.writer)
	closeWriter(l.successWriter)
	closeWriter(l.errorWriter)
	closeWriter(l.consoleWriter)
	return firstErr
}

// multiWriter 多目标写入
type multiWriter struct {
	writers []Writer
	mu      sync.RWMutex
}

func (m *multiWriter) Write(p []byte) (n int, err error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, w := range m.writers {
		if _, wErr := w.Write(p); wErr != nil {
			// 记录第一个错误，但继续写入其他 writer
			if err == nil {
				err = wErr
			}
		}
	}
	return len(p), err
}

func (m *multiWriter) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var firstErr error
	for _, w := range m.writers {
		if err := w.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// ============================================================
// 结构化日志功能
// ============================================================

// StructuredFormatter 支持结构化输出的格式化器
type StructuredFormatter struct {
	template    string
	enableJSON  bool
	enableColor bool
}

func NewStructuredFormatter(enableJSON bool) *StructuredFormatter {
	return &StructuredFormatter{
		template:    "[%{time}] [%{level}] [%{caller}] %{message}",
		enableJSON:  enableJSON,
		enableColor: false,
	}
}

func (f *StructuredFormatter) Format(level Level, msg string) []byte {
	if f.enableJSON {
		return f.formatJSON(level, msg)
	}
	return f.formatText(level, msg)
}

func (f *StructuredFormatter) formatText(level Level, msg string) []byte {
	_, file, line, ok := runtime.Caller(3)
	caller := "unknown"
	if ok {
		caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	entry := fmt.Sprintf("[%s] [%s] [%s] %s\n", timestamp, level.String(), caller, msg)
	return []byte(entry)
}

func (f *StructuredFormatter) formatJSON(level Level, msg string) []byte {
	_, file, line, ok := runtime.Caller(3)
	caller := "unknown"
	if ok {
		caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}

	entry := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339Nano),
		"level":     level.String(),
		"caller":    caller,
		"message":   msg,
	}

	data, _ := json.Marshal(entry)
	return append(data, '\n')
}

// StructuredEntry 结构化日志条目
type StructuredEntry struct {
	level     Level
	message   string
	timestamp time.Time
	caller    string
	requestID string
	fields    map[string]interface{}
}

func newEntry(level Level, message string) *StructuredEntry {
	_, file, line, ok := runtime.Caller(3)
	caller := "unknown"
	if ok {
		caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}
	return &StructuredEntry{
		level:     level,
		message:   message,
		timestamp: time.Now(),
		caller:    caller,
		requestID: GenerateRequestID(),
		fields:    make(map[string]interface{}),
	}
}

func (e *StructuredEntry) WithField(key string, value interface{}) *StructuredEntry {
	e.fields[key] = value
	return e
}

func (e *StructuredEntry) WithFields(fields map[string]interface{}) *StructuredEntry {
	for k, v := range fields {
		e.fields[k] = v
	}
	return e
}

func (e *StructuredEntry) WithError(err error) *StructuredEntry {
	if err != nil {
		e.fields[string(ContextKeyError)] = err.Error()
		e.fields[string(ContextKeyStackTrace)] = getStackTrace()

		// 提取微信原生错误码为独立结构化字段，方便日志查询和过滤
		// 使用本地接口通过 errors.As 匹配，不依赖 api/dto 包
		if wechatErr, ok := extractWechatErr(err); ok {
			e.fields[string(ContextKeyWechatErrCode)] = wechatErr.code
			e.fields[string(ContextKeyWechatErrMsg)] = wechatErr.msg
		}
	}
	return e
}

// wechatErrCodeGetter 本地接口，用于 errors.As 提取微信错误码
// 不依赖 api/dto，任何实现了 GetErrCode/GetErrMsg 的类型都可被匹配
type wechatErrCodeGetter interface {
	error
	GetErrCode() int
	GetErrMsg() string
}

type wechatErrInfo struct {
	code int
	msg  string
}

func extractWechatErr(err error) (wechatErrInfo, bool) {
	var wErr wechatErrCodeGetter
	if errors.As(err, &wErr) {
		return wechatErrInfo{code: wErr.GetErrCode(), msg: wErr.GetErrMsg()}, true
	}
	return wechatErrInfo{}, false
}

func (e *StructuredEntry) WithRequest(method, path, clientIP string) *StructuredEntry {
	e.fields[string(ContextKeyMethod)] = method
	e.fields[string(ContextKeyPath)] = path
	e.fields[string(ContextKeyClientIP)] = clientIP
	return e
}

func (e *StructuredEntry) WithUser(userID string) *StructuredEntry {
	e.fields[string(ContextKeyUserID)] = userID
	return e
}

func (e *StructuredEntry) WithDuration(d time.Duration) *StructuredEntry {
	e.fields[string(ContextKeyDuration)] = d.String()
	return e
}

func (e *StructuredEntry) WithRequestID(requestID string) *StructuredEntry {
	e.requestID = requestID
	return e
}

// SetLevel 设置日志级别
func (e *StructuredEntry) SetLevel(level Level) *StructuredEntry {
	e.level = level
	return e
}

func (e *StructuredEntry) String() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("[%s]", e.timestamp.Format("2006-01-02 15:04:05.000")))
	parts = append(parts, fmt.Sprintf("[%s]", e.level.String()))
	parts = append(parts, fmt.Sprintf("[%s]", e.caller))
	if e.requestID != "" {
		parts = append(parts, fmt.Sprintf("[req_id=%s]", e.requestID))
	}
	parts = append(parts, e.message)

	// 添加字段
	for k, v := range e.fields {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}

	return strings.Join(parts, " ")
}

func (e *StructuredEntry) JSON() string {
	entry := map[string]interface{}{
		"timestamp":  e.timestamp.Format(time.RFC3339Nano),
		"level":      e.level.String(),
		"caller":     e.caller,
		"message":    e.message,
		"request_id": e.requestID,
	}
	for k, v := range e.fields {
		entry[k] = v
	}
	data, _ := json.Marshal(entry)
	return string(data)
}

func (e *StructuredEntry) Log() {
	Get().log(e.level, e.String())
}

// Logf 格式化日志
func (e *StructuredEntry) Logf(format string, args ...interface{}) {
	Get().log(e.level, fmt.Sprintf(format, args...))
}

// ============================================================
// 性能追踪器
// ============================================================

// Timer 性能计时器
type Timer struct {
	name      string
	startTime time.Time
	ctx       *LogContext
	logger    *Logger
}

func NewTimer(name string) *Timer {
	return &Timer{
		name:      name,
		startTime: time.Now(),
		ctx:       NewLogContext(),
		logger:    Get(),
	}
}

func (t *Timer) WithContext(ctx *LogContext) *Timer {
	t.ctx = ctx
	return t
}

func (t *Timer) WithRequestID(requestID string) *Timer {
	t.ctx.WithField("request_id", requestID)
	return t
}

func (t *Timer) Stop() time.Duration {
	duration := time.Since(t.startTime)
	t.ctx.Finish()
	t.logger.Infof("[TIMER] %s completed in %v | request_id=%s", t.name, duration, t.ctx.requestID)
	return duration
}

func (t *Timer) StopWithFields(fields map[string]interface{}) time.Duration {
	duration := time.Since(t.startTime)
	for k, v := range fields {
		t.ctx.WithField(k, v)
	}
	t.ctx.Finish()
	t.logger.Infof("[TIMER] %s completed in %v | %s", t.name, duration, t.ctx.FormatFields())
	return duration
}

// StopWarnIf超过阈值时记录警告
func (t *Timer) StopWarnIf(threshold time.Duration, fields map[string]interface{}) time.Duration {
	duration := time.Since(t.startTime)
	t.ctx.Finish()
	t.ctx.WithFields(fields)

	if duration > threshold {
		t.logger.Warnf("[SLOW] %s took %v (threshold: %v) | %s", t.name, duration, threshold, t.ctx.FormatFields())
	} else {
		t.logger.Infof("[TIMER] %s completed in %v | %s", t.name, duration, t.ctx.FormatFields())
	}
	return duration
}

// ============================================================
// 追踪器管理
// ============================================================

var (
	activeTimers sync.Map
)

// StartTrace 开始追踪
func StartTrace(name string) string {
	id := GenerateRequestID()
	timer := NewTimer(name).WithRequestID(id)
	activeTimers.Store(id, timer)
	return id
}

// StopTrace 停止追踪
func StopTrace(id string) time.Duration {
	if timer, ok := activeTimers.LoadAndDelete(id); ok == true {
		return timer.(*Timer).Stop()
	}
	return 0
}

// ============================================================
// 便捷日志方法
// ============================================================

// WithContext 创建带上下文的日志条目
func WithContext(level Level, message string) *StructuredEntry {
	entry := newEntry(level, message)
	entry.fields[string(ContextKeyRequestID)] = GenerateRequestID()
	return entry
}

// DebugEntry 创建调试日志条目
func DebugEntry(message string) *StructuredEntry {
	return newEntry(LvDebug, message)
}

// InfoEntry 创建信息日志条目
func InfoEntry(message string) *StructuredEntry {
	return newEntry(LvInfo, message)
}

// WarnEntry 创建警告日志条目
func WarnEntry(message string) *StructuredEntry {
	return newEntry(LvWarn, message)
}

// ErrorEntry 创建错误日志条目
func ErrorEntry(message string) *StructuredEntry {
	return newEntry(LvError, message)
}

// ============================================================
// 常用日志模板
// ============================================================

// RequestLog 请求日志模板
type RequestLog struct {
	Method     string
	Path       string
	StatusCode int
	Duration   time.Duration
	ClientIP   string
	UserAgent  string
	UserID     string
	RequestID  string
	Error      error
}

func (r *RequestLog) Log() {
	entry := InfoEntry("HTTP Request").
		WithField(string(ContextKeyMethod), r.Method).
		WithField(string(ContextKeyPath), r.Path).
		WithField(string(ContextKeyStatusCode), r.StatusCode).
		WithField(string(ContextKeyDuration), r.Duration.String()).
		WithField(string(ContextKeyClientIP), r.ClientIP)

	if r.UserAgent != "" {
		entry = entry.WithField(string(ContextKeyUserAgent), r.UserAgent)
	}
	if r.UserID != "" {
		entry = entry.WithField(string(ContextKeyUserID), r.UserID)
	}
	if r.RequestID != "" {
		entry = entry.WithField(string(ContextKeyRequestID), r.RequestID)
	}
	if r.Error != nil {
		entry = entry.WithError(r.Error)
		entry.level = LvError
	}

	entry.Log()
}

// ServiceLog 服务调用日志模板
type ServiceLog struct {
	ServiceName string
	MethodName  string
	RequestID   string
	Input       interface{}
	Output      interface{}
	Duration    time.Duration
	Error       error
}

func (s *ServiceLog) Log() {
	entry := InfoEntry(fmt.Sprintf("Service Call: %s.%s", s.ServiceName, s.MethodName)).
		WithField("service", s.ServiceName).
		WithField("method", s.MethodName).
		WithField(string(ContextKeyDuration), s.Duration.String()).
		WithField(string(ContextKeyRequestID), s.RequestID)

	if s.Input != nil {
		if data, err := json.Marshal(s.Input); err == nil {
			entry = entry.WithField("input", string(data))
		}
	}
	if s.Output != nil {
		if data, err := json.Marshal(s.Output); err == nil {
			entry = entry.WithField("output", string(data))
		}
	}
	if s.Error != nil {
		entry = entry.WithError(s.Error)
		entry.level = LvError
	}

	entry.Log()
}

// DBLog 数据库操作日志模板
type DBLog struct {
	Operation    string
	Table        string
	Query        string
	Duration     time.Duration
	RowsAffected int64
	Error        error
}

func (d *DBLog) Log() {
	entry := InfoEntry(fmt.Sprintf("DB %s: %s", d.Operation, d.Table)).
		WithField("operation", d.Operation).
		WithField("table", d.Table).
		WithField(string(ContextKeyDuration), d.Duration.String()).
		WithField("rows_affected", d.RowsAffected)

	if d.Query != "" {
		entry = entry.WithField("query", d.Query)
	}
	if d.Error != nil {
		entry = entry.WithError(d.Error)
		entry.level = LvError
	}

	entry.Log()
}

// ExternalCallLog 外部API调用日志模板
type ExternalCallLog struct {
	Provider     string
	Endpoint     string
	Method       string
	Duration     time.Duration
	StatusCode   int
	RequestBody  interface{}
	ResponseBody interface{}
	Error        error
}

func (e *ExternalCallLog) Log() {
	entry := InfoEntry(fmt.Sprintf("External Call: %s %s", e.Method, e.Endpoint)).
		WithField("provider", e.Provider).
		WithField("endpoint", e.Endpoint).
		WithField("method", e.Method).
		WithField(string(ContextKeyDuration), e.Duration.String()).
		WithField("status_code", e.StatusCode)

	if e.RequestBody != nil {
		if data, err := json.Marshal(e.RequestBody); err == nil {
			entry = entry.WithField("request_body", string(data))
		}
	}
	if e.ResponseBody != nil {
		if data, err := json.Marshal(e.ResponseBody); err == nil {
			entry = entry.WithField("response_body", string(data))
		}
	}
	if e.Error != nil {
		entry = entry.WithError(e.Error)
		entry.level = LvError
	}

	entry.Log()
}

// ============================================================
// 包级别便捷函数
// ============================================================

func Init(cfg Config) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	if defaultLogger != nil {
		defaultLogger.Close()
	}
	defaultLogger = New(cfg)
}
func SetLevel(level Level) {
	Get().SetLevel(level)
}
func Debug(msg string, args ...interface{}) {
	if len(args) > 0 {
		Get().Debugf(msg, args...)
	} else {
		Get().Debug(msg)
	}
}
func Info(msg string, args ...interface{}) {
	if len(args) > 0 {
		Get().Infof(msg, args...)
	} else {
		Get().Info(msg)
	}
}
func Warn(msg string, args ...interface{}) {
	if len(args) > 0 {
		Get().Warnf(msg, args...)
	} else {
		Get().Warn(msg)
	}
}
func Error(msg string, args ...interface{}) {
	if len(args) > 0 {
		Get().Errorf(msg, args...)
	} else {
		Get().Error(msg)
	}
}
func Fatal(msg string, args ...interface{}) {
	if len(args) > 0 {
		Get().Fatalf(msg, args...)
	} else {
		Get().Fatal(msg)
	}
}

// GenerateToken 生成随机 Token
func GenerateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
