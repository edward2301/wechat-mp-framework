package middleware

import (
	"time"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"wechat-beego-framework/pkg/log"
)

// FilterFunc 是中间件函数类型
type FilterFunc func(*context.Context) bool

// Chain 将多个中间件链接成链
func Chain(filters ...FilterFunc) FilterFunc {
	return func(ctx *context.Context) bool {
		for _, filter := range filters {
			if !filter(ctx) {
				return false
			}
		}
		return true
	}
}

// RequestLogger 请求日志中间件
func RequestLogger() FilterFunc {
	return func(ctx *context.Context) bool {
		requestID := log.GenerateRequestID()

		// 记录请求入口
		log.InfoEntry("Request Enter").
			WithField("request_id", requestID).
			WithField("method", ctx.Request.Method).
			WithField("path", ctx.Request.URL.Path).
			WithField("client_ip", ctx.Input.IP()).
			WithField("user_agent", ctx.Request.UserAgent()).
			Log()

		// 在响应后记录退出日志
		ctx.ResponseWriter.Header().Set("X-Request-ID", requestID)

		return true
	}
}

// GetRequestID 获取请求ID
func GetRequestID(ctx *context.Context) string {
	return ctx.ResponseWriter.Header().Get("X-Request-ID")
}

// GetClientIP 获取客户端IP
func GetClientIP(ctx *context.Context) string {
	return ctx.Input.IP()
}

// GetStartTime 获取请求开始时间（用于计算耗时）
func GetStartTime(ctx *context.Context) time.Time {
	return ctx.Input.GetData("middleware_start_time").(time.Time)
}

// SetStartTime 设置请求开始时间
func SetStartTime(ctx *context.Context, t time.Time) {
	ctx.Input.SetData("middleware_start_time", t)
}

// InitMiddleware 初始化中间件全局设置
func InitMiddleware() {
	// 设置 beego Flash 配置
	web.BConfig.WebConfig.FlashName = "X-Flash"
}
