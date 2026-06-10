package routers

import (
	"net/http"

	"wechat-beego-framework/api/middleware"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

func init() {
	// 配置静态文件目录
	web.BConfig.WebConfig.StaticDir["/static"] = "static"

	// 启用请求体拷贝（POST/PUT 需要）
	web.BConfig.CopyRequestBody = true

	// 自定义 404 处理
	web.ErrorHandler("json", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusNotFound)
		rw.Write([]byte(`{"code":404,"message":"Not Found"}`))
	})

	// ============================================================
	// 注册全局中间件
	// 链: CORS → Recovery → SecurityHeaders → RequestTimer → RequestLogger → Auth
	// ============================================================

	// CORS 必须在最前面，确保 OPTIONS 预检请求无需认证（returnOnOutput 中止后续中间件）
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.CORS()), web.WithReturnOnOutput(true))

	// Recovery 捕获 panic，保证服务稳定
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.Recovery()))

	// 安全头
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.SecurityHeaders()))

	// 请求计时（记录 StartTime，供 RequestLoggerExit 计算耗时）
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.RequestTimer()))

	// 请求入口日志
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.RequestLogger()))

	// 认证中间件（对需要认证的路由生效，跳过白名单路径；returnOnOutput 中止后续中间件）
	web.InsertFilter("*", web.BeforeRouter, adaptFilter(middleware.Auth()), web.WithReturnOnOutput(true))

	// 请求退出日志（在路由完成后记录状态码和耗时）
	web.InsertFilter("*", web.FinishRouter, adaptFilter(middleware.RequestLoggerExit()))

	// 初始化各模块路由
	initSystemRoutes()
	initWechatRoutes()
}

// adaptFilter 将自定义 FilterFunc(返回 bool) 适配为 Beego 的 HandleFunc
// FilterFunc 返回 false 表示中止请求（如 CORS OPTIONS 预检、Auth 失败等）
func adaptFilter(fn middleware.FilterFunc) web.FilterFunc {
	return func(ctx *context.Context) {
		if !fn(ctx) {
			// 返回 false 时，写入已设置的响应并中止后续处理
			ctx.ResponseWriter.Flush()
		}
	}
}
