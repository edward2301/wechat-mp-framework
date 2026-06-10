package dto

import (
	"errors"
	"fmt"
	"net/http"
)

// ============================================================
// 统一错误码定义
// ============================================================

// ErrorCode 错误码枚举
type ErrorCode int

const (
	// 成功
	ErrCodeSuccess ErrorCode = 0

	// 客户端错误 (4xx)
	ErrCodeBadRequest          ErrorCode = 400 // 请求参数错误
	ErrCodeUnauthorized        ErrorCode = 401 // 未授权
	ErrCodeForbidden           ErrorCode = 403 // 禁止访问
	ErrCodeNotFound            ErrorCode = 404 // 资源不存在
	ErrCodeMethodNotAllowed    ErrorCode = 405 // 方法不允许
	ErrCodeConflict            ErrorCode = 409 // 资源冲突
	ErrCodeGone                ErrorCode = 410 // 资源已删除
	ErrCodeUnprocessableEntity ErrorCode = 422 // 无法处理的实体
	ErrCodeTooManyRequests     ErrorCode = 429 // 请求过多

	// 服务端错误 (5xx)
	ErrCodeInternalServerError ErrorCode = 500 // 内部服务器错误
	ErrCodeNotImplemented      ErrorCode = 501 // 未实现
	ErrCodeServiceUnavailable  ErrorCode = 503 // 服务不可用
	ErrCodeGatewayTimeout      ErrorCode = 504 // 网关超时

	// 业务错误 (1xxx)
	ErrCodeBusinessBase ErrorCode = 1000

	ErrCodeInvalidToken      ErrorCode = 1001 // Token无效
	ErrCodeTokenExpired      ErrorCode = 1002 // Token过期
	ErrCodeUserNotFound      ErrorCode = 1003 // 用户不存在
	ErrCodeUserExists        ErrorCode = 1004 // 用户已存在
	ErrCodePasswordIncorrect ErrorCode = 1005 // 密码错误
	ErrCodePermissionDenied  ErrorCode = 1006 // 权限不足

	// 微信业务错误 (2xxx)
	ErrCodeWechatBase ErrorCode = 2000

	ErrCodeWechatAPIError     ErrorCode = 2001 // 微信API调用失败
	ErrCodeWechatAuthFailed   ErrorCode = 2002 // 微信授权失败
	ErrCodeAccessTokenInvalid ErrorCode = 2003 // AccessToken无效
	ErrCodeMenuLimitExceeded  ErrorCode = 2004 // 菜单数量超限
	ErrCodeMediaUploadFailed  ErrorCode = 2005 // 素材上传失败
	ErrCodeTemplateSendFailed ErrorCode = 2006 // 模板消息发送失败
	ErrCodeFeatureNotSupport  ErrorCode = 2007 // 功能不支持（订阅号）

	// 参数校验错误 (3xxx)
	ErrCodeValidationBase ErrorCode = 3000

	ErrCodeMissingRequired ErrorCode = 3001 // 缺少必填参数
	ErrCodeInvalidFormat   ErrorCode = 3002 // 格式错误
	ErrCodeOutOfRange      ErrorCode = 3003 // 超出范围
	ErrCodeTooLong         ErrorCode = 3004 // 超过最大长度
	ErrCodeInvalidEnum     ErrorCode = 3005 // 无效的枚举值
)

// ErrorMessage 错误码对应的默认消息
var ErrorMessage = map[ErrorCode]string{
	ErrCodeSuccess:             "success",
	ErrCodeBadRequest:          "请求参数错误",
	ErrCodeUnauthorized:        "未授权，请先登录",
	ErrCodeForbidden:           "禁止访问",
	ErrCodeNotFound:            "资源不存在",
	ErrCodeMethodNotAllowed:    "不支持该请求方法",
	ErrCodeConflict:            "资源冲突",
	ErrCodeGone:                "资源已不存在",
	ErrCodeUnprocessableEntity: "请求格式正确但无法处理",
	ErrCodeTooManyRequests:     "请求过于频繁，请稍后重试",
	ErrCodeInternalServerError: "服务器内部错误",
	ErrCodeNotImplemented:      "功能未实现",
	ErrCodeServiceUnavailable:  "服务暂时不可用",
	ErrCodeGatewayTimeout:      "请求超时，请稍后重试",
	ErrCodeInvalidToken:        "Token无效",
	ErrCodeTokenExpired:        "Token已过期，请重新登录",
	ErrCodeUserNotFound:        "用户不存在",
	ErrCodeUserExists:          "用户已存在",
	ErrCodePasswordIncorrect:   "密码错误",
	ErrCodePermissionDenied:    "权限不足",
	ErrCodeWechatAPIError:      "微信API调用失败",
	ErrCodeWechatAuthFailed:    "微信授权失败",
	ErrCodeAccessTokenInvalid:  "微信AccessToken无效",
	ErrCodeMenuLimitExceeded:   "菜单数量超过限制",
	ErrCodeMediaUploadFailed:   "素材上传失败",
	ErrCodeTemplateSendFailed:  "模板消息发送失败",
	ErrCodeFeatureNotSupport:   "该功能仅支持服务号",
	ErrCodeMissingRequired:     "缺少必填参数",
	ErrCodeInvalidFormat:       "参数格式错误",
	ErrCodeOutOfRange:          "参数超出允许范围",
	ErrCodeTooLong:             "参数超过最大长度",
	ErrCodeInvalidEnum:         "参数值不在允许的枚举范围内",
}

// HTTPStatusCode 获取错误码对应的HTTP状态码
func (e ErrorCode) HTTPStatusCode() int {
	if e >= 400 && e < 600 {
		return int(e)
	}
	// 1xxx 业务错误 / 2xxx 微信业务错误 / 3xxx 参数校验错误 → 400
	if e >= 1000 && e < 4000 {
		return http.StatusBadRequest
	}
	return http.StatusOK
}

// Message 获取错误码对应的默认消息
func (e ErrorCode) Message() string {
	if msg, ok := ErrorMessage[e]; ok {
		return msg
	}
	return "未知错误"
}

// NewAPIError 创建API错误
func NewAPIError(code ErrorCode, message ...string) *APIError {
	err := &APIError{
		Code: int(code),
		Msg:  code.Message(),
	}
	if len(message) > 0 && message[0] != "" {
		err.Msg = message[0]
	}
	return err
}

// NewValidationError 创建参数校验错误
func NewValidationError(message string) *APIError {
	return NewAPIError(ErrCodeMissingRequired, message)
}

// NewBusinessError 创建业务错误
func NewBusinessError(message string) *APIError {
	return NewAPIError(ErrCodeBusinessBase, message)
}

// NewWechatError 创建微信业务错误
func NewWechatError(message string) *APIError {
	return NewAPIError(ErrCodeWechatBase, message)
}

// APIError API错误结构
type APIError struct {
	Code int    `json:"code"`
	Msg  string `json:"message"`
}

// Error 实现error接口
func (e *APIError) Error() string {
	return e.Msg
}

// IsSuccess 检查是否成功
func (e *APIError) IsSuccess() bool {
	return e.Code == 0
}

// IsClientError 检查是否是客户端错误
func (e *APIError) IsClientError() bool {
	return e.Code >= 400 && e.Code < 500
}

// IsServerError 检查是否是服务端错误
func (e *APIError) IsServerError() bool {
	return e.Code >= 500 && e.Code < 600
}

// IsBusinessError 检查是否是业务错误
func (e *APIError) IsBusinessError() bool {
	return e.Code >= 1000 && e.Code < 4000
}

// HTTPStatusCode 获取对应的HTTP状态码
func (e *APIError) HTTPStatusCode() int {
	return ErrorCode(e.Code).HTTPStatusCode()
}

// ============================================================
// 微信错误码提取
// ============================================================

// WechatErrInfo 微信 API 返回的原生错误信息
type WechatErrInfo struct {
	ErrCode int
	ErrMsg  string
}

// WechatAPIErrCodeGetter 微信 API 错误码提取接口
// WechatAPIError 实现此接口，用户也可自定义实现
type WechatAPIErrCodeGetter interface {
	error
	GetErrCode() int
	GetErrMsg() string
}

// ExtractWechatErrInfo 从 error 链中提取微信原生错误码
// 遍历 error 链，查找实现 WechatAPIErrCodeGetter 接口的错误
// 返回微信 errcode + errmsg，若未找到则返回 (-1, "")
func ExtractWechatErrInfo(err error) WechatErrInfo {
	if err == nil {
		return WechatErrInfo{ErrCode: -1}
	}

	// 先尝试当前错误是否实现了接口
	var wechatErr WechatAPIErrCodeGetter
	if errors.As(err, &wechatErr) {
		return WechatErrInfo{
			ErrCode: wechatErr.GetErrCode(),
			ErrMsg:  wechatErr.GetErrMsg(),
		}
	}

	return WechatErrInfo{ErrCode: -1}
}

// ============================================================
// WechatAPIError —— 带微信原始错误码的安全错误类型
//
// 设计目标：
//   - Error() 返回用户安全的信息，绝不包含原始 errcode/errmsg
//   - 实现 WechatAPIErrCodeGetter 接口，日志系统通过 errors.As 提取原始码写入日志
//   - Context 字段用于指示当前操作上下文，生成自然语言的用户提示
//
// 使用示例：
//
//	return &WechatAPIError{
//	    ErrCode: 45009,
//	    ErrMsg:  "reach max api daily quota limit",
//	    Context: "获取素材列表",
//	}
//	// → Error() 返回 "微信公众平台获取素材列表接口暂不可用，此为平台限制，请稍后重试"
//	// → 日志侧通过 ExtractWechatErrInfo 拿到 errcode=45009
// ============================================================

// WechatAPIError 微信 API 调用错误（安全版）
// Error() 方法只返回用户安全的提示，不暴露原始微信错误码
type WechatAPIError struct {
	ErrCode int    // 微信原始 errcode（仅用于日志）
	ErrMsg  string // 微信原始 errmsg（仅用于日志）
	Context string // 操作上下文，如 "获取素材列表"、"更新用户备注"
}

// Error 实现 error 接口 —— 返回用户安全的消息，绝不暴露 errcode/errmsg
func (e *WechatAPIError) Error() string {
	if e.Context != "" {
		return "微信公众平台" + e.Context + "接口暂不可用，此为平台限制，请稍后重试"
	}
	return "微信公众平台接口暂不可用，此为平台限制，请稍后重试"
}

// GetErrCode 实现 WechatAPIErrCodeGetter 接口
func (e *WechatAPIError) GetErrCode() int { return e.ErrCode }

// GetErrMsg 实现 WechatAPIErrCodeGetter 接口
func (e *WechatAPIError) GetErrMsg() string { return e.ErrMsg }

// RawString 返回完整的原始错误信息（仅用于日志/调试，不可返回给前端）
func (e *WechatAPIError) RawString() string {
	return fmt.Sprintf("wechat api error: errcode=%d, errmsg=%s", e.ErrCode, e.ErrMsg)
}

// fmt 需要辅助方法
// Unwrap 实现 errors.Unwrap 接口，支持 errors.As/Is 遍历错误链
func (e *WechatAPIError) Unwrap() error {
	return nil
}

// NewWechatAPIError 快捷创建微信 API 安全错误
func NewWechatAPIError(errcode int, errmsg, context string) *WechatAPIError {
	return &WechatAPIError{
		ErrCode: errcode,
		ErrMsg:  errmsg,
		Context: context,
	}
}
