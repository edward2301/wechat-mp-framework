package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"wechat-beego-framework/pkg/log"
)

// Recovery 异常恢复中间件
func Recovery() FilterFunc {
	return func(ctx *context.Context) bool {
		defer func() {
			if err := recover(); err != nil {
				// StopRun() 抛出的 ErrAbort 是 Beego 控制流机制，
				// 不可拦截——必须让它传播到 Beego 内部 handler。
				// 拦截后 Beego 无法正常完成响应，会导致浏览器"Failed to fetch"
				if err == web.ErrAbort {
					panic(err)
				}

				requestID := GetRequestID(ctx)
				clientIP := GetClientIP(ctx)

				log.ErrorEntry("Panic recovered").
					WithField("request_id", requestID).
					WithField("client_ip", clientIP).
					WithField("path", ctx.Request.URL.Path).
					WithField("panic", fmt.Sprintf("%v", err)).
					WithField("stack", string(getStack())).
					Log()

				ctx.ResponseWriter.Header().Set("Content-Type", "application/json")
				ctx.ResponseWriter.WriteHeader(http.StatusInternalServerError)
				ctx.ResponseWriter.Write([]byte(`{"code":500,"message":"internal server error"}`))
			}
		}()
		return true
	}
}

// getStack 获取调用栈
func getStack() []byte {
	return make([]byte, 4096)
}

// CORS 跨域资源共享中间件
func CORS() FilterFunc {
	return func(ctx *context.Context) bool {
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		ctx.ResponseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		ctx.ResponseWriter.Header().Set("Access-Control-Max-Age", "86400")

		if ctx.Request.Method == "OPTIONS" {
			ctx.ResponseWriter.WriteHeader(http.StatusOK)
			return false
		}
		return true
	}
}

// SecurityHeaders 安全头中间件
func SecurityHeaders() FilterFunc {
	return func(ctx *context.Context) bool {
		ctx.ResponseWriter.Header().Set("X-Content-Type-Options", "nosniff")
		ctx.ResponseWriter.Header().Set("X-Frame-Options", "DENY")
		ctx.ResponseWriter.Header().Set("X-XSS-Protection", "1; mode=block")
		ctx.ResponseWriter.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		return true
	}
}

// RequestTimer 请求计时中间件
func RequestTimer() FilterFunc {
	return func(ctx *context.Context) bool {
		SetStartTime(ctx, time.Now())
		return true
	}
}

// RequestLoggerExit 记录请求退出日志（需配合 RequestTimer 使用）
func RequestLoggerExit() FilterFunc {
	return func(ctx *context.Context) bool {
		duration := time.Since(GetStartTime(ctx))
		requestID := GetRequestID(ctx)
		clientIP := GetClientIP(ctx)

		statusCode := ctx.ResponseWriter.Status
		level := log.LvInfo
		if statusCode >= 500 {
			level = log.LvError
		} else if statusCode >= 400 {
			level = log.LvWarn
		}

		entry := log.InfoEntry("Request Exit").
			WithField("request_id", requestID).
			WithField("method", ctx.Request.Method).
			WithField("path", ctx.Request.URL.Path).
			WithField("status_code", statusCode).
			WithField("duration", duration.String()).
			WithField("client_ip", clientIP)

		if duration > time.Second {
			entry = entry.WithField("slow_request", true)
		}

		if level == log.LvError {
			entry.SetLevel(log.LvError)
		} else if level == log.LvWarn {
			entry.SetLevel(log.LvWarn)
		}

		entry.Log()
		return true
	}
}
