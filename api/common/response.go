package common

import (
	"net/http"
	"path/filepath"
)

// ============================================================
// APIHandler RESTful API 控制器（通用页面）
// ============================================================

// APIHandler RESTful API 控制器
type APIHandler struct {
	BaseHandler
}

// Index GET / 首页
func (h *APIHandler) Index() {
	h.renderHTML("index.html")
}

// IndexPage GET /index 首页（别名）
func (h *APIHandler) IndexPage() {
	h.renderHTML("index.html")
}

// AdminPage GET /admin 登录/管理页面
func (h *APIHandler) AdminPage() {
	h.renderHTML("admin.html")
}

// renderHTML 渲染指定 HTML 文件
func (h *APIHandler) renderHTML(filename string) {
	// 设置内容类型
	h.Ctx.Output.Header("Content-Type", "text/html; charset=utf-8")

	// 获取静态文件路径
	staticPath := filepath.Join("static", filename)

	// 设置响应状态码
	h.Ctx.ResponseWriter.WriteHeader(http.StatusOK)

	// 直接输出 HTML 内容（Beego 会自动从 static 目录读取）
	http.ServeFile(h.Ctx.ResponseWriter, h.Ctx.Request, staticPath)
}
