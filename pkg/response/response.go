// Package response 提供统一 HTTP 响应格式
package response

import "github.com/beego/beego/v2/server/web"

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func Success(c *web.Controller, data interface{}) {
	c.Data["json"] = Response{Code: 0, Message: "success", Data: data}
	c.ServeJSON()
}

func SuccessPage(c *web.Controller, data interface{}, total int64, page, pageSize int) {
	Success(c, PageData{
		List:     data,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func Error(c *web.Controller, code int, message string) {
	c.Data["json"] = Response{Code: code, Message: message}
	c.ServeJSON()
}

func ErrorPage(c *web.Controller, message string) {
	Error(c, 400, message)
}
