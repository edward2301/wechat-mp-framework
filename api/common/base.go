package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/beego/beego/v2/core/validation"
	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"wechat-beego-framework/api/dto"
	"wechat-beego-framework/api/middleware"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/pkg/response"
)

// ============================================================
// BaseHandler - 基础控制器
// 提供统一的响应、日志、参数解析等公共方法
// ============================================================

type BaseHandler struct {
	web.Controller
	requestID string
	userID    int64
	module    string // 当前模块名称，用于日志
}

// InitBaseHandler 初始化基础控制器
func (h *BaseHandler) InitBaseHandler(c *context.Context, controllerName, actionName string) {
	h.Controller.Init(c, controllerName, actionName, nil)
	h.requestID = middleware.GetRequestID(h.Ctx)
}

// SetUserID 设置用户ID（从认证中间件获取）
func (h *BaseHandler) SetUserID(userID int64) {
	h.userID = userID
}

// GetUserID 获取用户ID
func (h *BaseHandler) GetUserID() int64 {
	return h.userID
}

// GetRequestID 获取请求ID
func (h *BaseHandler) GetRequestID() string {
	return h.requestID
}

// ============================================================
// 统一响应方法
// ============================================================

// Success 返回成功响应
func (h *BaseHandler) Success(data interface{}) {
	h.Ctx.Output.Header("Content-Type", "application/json")
	h.Ctx.Output.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	h.Data["json"] = response.Response{Code: 0, Message: "success", Data: data}
	h.ServeJSON()
	h.StopRun()
}

// Fail 返回失败响应（使用统一错误码）
// code 作为 JSON body 中的业务错误码，HTTP 状态码根据错误码范围自动映射
func (h *BaseHandler) Fail(code int, message string) {
	h.Ctx.Output.Header("Content-Type", "application/json")
	h.Ctx.Output.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	httpCode := mapToHTTPStatus(code)
	h.Ctx.ResponseWriter.WriteHeader(httpCode)
	h.Data["json"] = response.Response{Code: code, Message: message}
	h.ServeJSON()
	h.StopRun()
}

// FailWithError 使用统一错误码返回失败响应
func (h *BaseHandler) FailWithError(err *dto.APIError) {
	h.Fail(err.Code, err.Msg)
}

// FailWithData 返回带数据的失败响应
func (h *BaseHandler) FailWithData(code int, message string, data interface{}) {
	h.Ctx.Output.Header("Content-Type", "application/json")
	httpCode := mapToHTTPStatus(code)
	h.Ctx.ResponseWriter.WriteHeader(httpCode)
	h.Data["json"] = response.Response{Code: code, Message: message, Data: data}
	h.ServeJSON()
	h.StopRun()
}

// mapToHTTPStatus 将业务错误码映射为 HTTP 状态码
func mapToHTTPStatus(code int) int {
	// 标准 HTTP 状态码 (400-599) 直接使用
	if code >= 400 && code <= 599 {
		return code
	}
	switch {
	case code >= 1000 && code < 2000: // 认证/业务错误 → 400
		return 400
	case code >= 2000 && code < 3000: // 微信业务错误 → 400
		return 400
	case code >= 3000 && code < 4000: // 参数校验错误 → 400
		return 400
	default:
		return 400
	}
}

// SuccessMsg 返回成功消息
func (h *BaseHandler) SuccessMsg(message string) {
	h.Ctx.Output.Header("Content-Type", "application/json")
	h.Ctx.Output.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	h.Data["json"] = response.Response{Code: 0, Message: message}
	h.ServeJSON()
	h.StopRun()
}

// SuccessPage 返回分页成功响应
func (h *BaseHandler) SuccessPage(data interface{}, total int64, page, pageSize int) {
	h.Ctx.Output.Header("Content-Type", "application/json")
	h.Ctx.Output.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	h.Data["json"] = response.Response{
		Code:    0,
		Message: "success",
		Data: response.PageData{
			List:     data,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	}
	h.ServeJSON()
	h.StopRun()
}

// FailFeatureNotSupported 功能不支持时返回错误（订阅号）
func (h *BaseHandler) FailFeatureNotSupported(featureName string) {
	h.Fail(int(dto.ErrCodeFeatureNotSupport), featureName+"功能仅支持服务号，订阅号暂不支持")
}

// ============================================================
// 参数解析方法
// ============================================================

// ParseJSON 解析请求 JSON 并验证 binding 标签
func (h *BaseHandler) ParseJSON(v interface{}) error {
	if h.Ctx.Request.Body == nil {
		return fmt.Errorf("request body is empty")
	}

	// 读取完整 body 并跳过 UTF-8 BOM（某些 Windows 客户端会添加 0xEF 0xBB 0xBF 前缀）
	bodyBytes, err := io.ReadAll(h.Ctx.Request.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}
	bodyBytes = bytes.TrimPrefix(bodyBytes, []byte{0xEF, 0xBB, 0xBF})

	decoder := json.NewDecoder(bytes.NewReader(bodyBytes))

	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 验证 binding 标签（required, min, max, email 等）
	if err := h.validateBinding(v); err != nil {
		return err
	}

	return nil
}

// validateBinding 验证结构体的 valid 标签
// RequiredFirst: true — 当字段没有 Required 标签且值为零值时，
// 自动跳过 Email/IP/Mobile 等可选验证器，避免空字符串被 Email 等拒绝
func (h *BaseHandler) validateBinding(v interface{}) error {
	valid := validation.Validation{RequiredFirst: true}
	passed, err := valid.Valid(v)
	if err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	if !passed {
		// 收集所有验证错误
		var errMsgs []string
		for _, e := range valid.Errors {
			errMsgs = append(errMsgs, e.Field+": "+e.Message)
		}
		return fmt.Errorf("参数校验失败: %s", strings.Join(errMsgs, "; "))
	}
	return nil
}

// MustParseJSON 解析 JSON，失败则自动返回错误
func (h *BaseHandler) MustParseJSON(v interface{}) {
	if err := h.ParseJSON(v); err != nil {
		h.Fail(int(dto.ErrCodeBadRequest), err.Error())
	}
}

// GetClientIP 获取客户端 IP
func (h *BaseHandler) GetClientIP() string {
	return h.Ctx.Input.IP()
}

// ============================================================
// 分页参数获取
// ============================================================

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// PageParams 分页参数
type PageParams struct {
	Page     int
	PageSize int
	Offset   int
	Limit    int
}

// GetPageParams 获取分页参数
func (h *BaseHandler) GetPageParams() PageParams {
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", DefaultPageSize)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	return PageParams{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
		Limit:    pageSize,
	}
}

// GetOffsetLimit 获取 offset 和 limit 参数（用于某些 API）
func (h *BaseHandler) GetOffsetLimit() (offset, limit int) {
	offset, _ = h.GetInt("offset", 0)
	limit, _ = h.GetInt("limit", DefaultPageSize)
	if limit <= 0 {
		limit = DefaultPageSize
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}
	return
}

// ============================================================
// ID 参数获取与验证
// ============================================================

// GetIDParam 获取路径 ID 参数
func (h *BaseHandler) GetIDParam(name string) (int64, bool) {
	idStr := h.GetString(name)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		h.Fail(int(dto.ErrCodeMissingRequired), name+" is required")
		return 0, false
	}
	return id, true
}

// GetRequiredString 获取必填字符串参数
func (h *BaseHandler) GetRequiredString(name string) (string, bool) {
	value := strings.TrimSpace(h.GetString(name))
	if value == "" {
		h.Fail(int(dto.ErrCodeMissingRequired), name+" is required")
		return "", false
	}
	return value, true
}

// GetOptionalString 获取可选字符串参数，带默认值
func (h *BaseHandler) GetOptionalString(name, defaultValue string) string {
	value := strings.TrimSpace(h.GetString(name))
	if value == "" {
		return defaultValue
	}
	return value
}

// ============================================================
// 账号类型检查
// ============================================================

// CheckAccountType 检查账号类型是否为服务号
func (h *BaseHandler) CheckAccountType() bool {
	return wechat.GetAccountTypeManager().IsServiceAccount()
}

// GetAccountType 获取当前账号类型
func (h *BaseHandler) GetAccountType() wechat.AccountType {
	return wechat.GetAccountTypeManager().GetAccountType()
}

// CheckPermission 检查是否拥有指定权限
func (h *BaseHandler) CheckPermission(permission string) bool {
	return wechat.GetAccountTypeManager().HasPermission(permission)
}

// RequireServiceAccount 要求服务号，否则返回错误
func (h *BaseHandler) RequireServiceAccount(featureName string) bool {
	if !h.CheckAccountType() {
		h.FailFeatureNotSupported(featureName)
		return false
	}
	return true
}

// ============================================================
// 日志记录辅助方法
// ============================================================

// GetStartTime 获取请求开始时间
func (h *BaseHandler) GetStartTime() time.Time {
	return middleware.GetStartTime(h.Ctx)
}

// LogRequest 记录请求日志
func (h *BaseHandler) LogRequest(action string) *LogBuilder {
	return &LogBuilder{
		requestID: h.requestID,
		clientIP:  h.GetClientIP(),
		module:    h.module,
		action:    action,
		startTime: time.Now(),
	}
}

// LogBuilder 结构化日志构建器
type LogBuilder struct {
	requestID string
	clientIP  string
	module    string
	action    string
	startTime time.Time
	fields    map[string]interface{}
	err       error
}

// WithField 添加日志字段
func (b *LogBuilder) WithField(key string, value interface{}) *LogBuilder {
	if b.fields == nil {
		b.fields = make(map[string]interface{})
	}
	b.fields[key] = value
	return b
}

// WithFields 添加多个日志字段
func (b *LogBuilder) WithFields(fields map[string]interface{}) *LogBuilder {
	if b.fields == nil {
		b.fields = make(map[string]interface{})
	}
	for k, v := range fields {
		b.fields[k] = v
	}
	return b
}

// WithError 添加错误
// 微信原生错误码由 StructuredEntry.WithError 自动提取，无需在此处理
func (b *LogBuilder) WithError(err error) *LogBuilder {
	b.err = err
	return b
}

// LogInfo 输出 info 级别日志
func (b *LogBuilder) LogInfo(message string) {
	b.log(log.LvInfo, message)
}

// LogWarn 输出 warn 级别日志
func (b *LogBuilder) LogWarn(message string) {
	b.log(log.LvWarn, message)
}

// LogError 输出 error 级别日志
func (b *LogBuilder) LogError(message string) {
	b.log(log.LvError, message)
}

func (b *LogBuilder) log(level log.Level, message string) {
	entry := newEntryByLevel(level, message).
		WithField("request_id", b.requestID).
		WithField("client_ip", b.clientIP).
		WithField("module", b.module).
		WithField("action", b.action).
		WithField("duration", time.Since(b.startTime).String())

	if b.fields != nil {
		for k, v := range b.fields {
			entry = entry.WithField(k, v)
		}
	}
	if b.err != nil {
		entry = entry.WithError(b.err) // WithError 已自动提取并写入 wechat_errcode/wechat_errmsg
		entry.SetLevel(log.LvError)
	}
	entry.Log()
}

// newEntryByLevel 根据日志级别创建对应的 StructuredEntry
func newEntryByLevel(level log.Level, message string) *log.StructuredEntry {
	switch level {
	case log.LvDebug:
		return log.DebugEntry(message)
	case log.LvWarn:
		return log.WarnEntry(message)
	case log.LvError:
		return log.ErrorEntry(message)
	default:
		return log.InfoEntry(message)
	}
}

// LogServiceCall 记录服务调用日志
func (h *BaseHandler) LogServiceCall(serviceName, methodName string, input, output interface{}, err error) {
	duration := time.Since(middleware.GetStartTime(h.Ctx))

	entry := log.InfoEntry(fmt.Sprintf("Service Call: %s.%s", serviceName, methodName)).
		WithField("request_id", h.requestID).
		WithField("service", serviceName).
		WithField("method", methodName).
		WithField("duration", duration.String())

	if input != nil {
		if data, err := json.Marshal(input); err == nil {
			entry = entry.WithField("input", string(data))
		}
	}
	if output != nil {
		if data, err := json.Marshal(output); err == nil {
			entry = entry.WithField("output", string(data))
		}
	}
	if err != nil {
		entry = entry.WithError(err)
		entry.SetLevel(log.LvError)
	}

	entry.Log()
}

// HandleError 统一错误处理（用户安全的版本）
// 对于 WechatAPIError：自动记录原始 errcode/errmsg 到日志，返回安全提示给前端
// 对于其他 error：行为不变
// wechatErrExtractor 本地接口，统一提取微信错误码/消息
// 同时匹配 *dto.WechatAPIError 和 *wechat_core.WechatAPIError，不依赖具体包
type wechatErrExtractor interface {
	error
	GetErrCode() int
	GetErrMsg() string
}

func (h *BaseHandler) HandleError(err error, action string) bool {
	if err == nil {
		return false
	}

	// 微信 API 错误：脱敏处理——日志保留原始 errcode/errmsg，前端只给出安全提示
	var wechatErr wechatErrExtractor
	if errors.As(err, &wechatErr) {
		log.ErrorEntry("HandleError").
			WithField("request_id", h.requestID).
			WithField("action", action).
			WithField("wechat_errcode", wechatErr.GetErrCode()).
			WithField("wechat_errmsg", wechatErr.GetErrMsg()).
			Log()
		h.Fail(int(dto.ErrCodeWechatAPIError), wechatErr.Error())
		return true
	}

	h.Fail(int(dto.ErrCodeInternalServerError), action+"失败: "+err.Error())
	return true
}

// ExtractBearerToken 提取 Bearer Token（导出方法，供外部包调用）
func (h *BaseHandler) ExtractBearerToken() string {
	auth := h.Ctx.Request.Header.Get("Authorization")
	if len(auth) > 7 && strings.ToLower(auth[:7]) == "bearer " {
		return auth[7:]
	}
	return ""
}
