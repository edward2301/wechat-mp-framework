package comment

import (
	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat/comment"
)

// Handler 留言管理处理器
type Handler struct {
	common.BaseHandler
}

// NewHandler 创建留言处理器
func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Open() {
	var req struct {
		MsgDataID int64 `json:"msg_data_id"`
		Index     int64 `json:"index"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.Open(req.MsgDataID, req.Index)
	if err != nil {
		h.Fail(500, "打开留言失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Close() {
	var req struct {
		MsgDataID int64 `json:"msg_data_id"`
		Index     int64 `json:"index"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.Close(req.MsgDataID, req.Index)
	if err != nil {
		h.Fail(500, "关闭留言失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) List() {
	var req struct {
		MsgDataID int64 `json:"msg_data_id"`
		Index     int64 `json:"index"`
		Begin     int64 `json:"begin"`
		Count     int64 `json:"count"`
		Type      int64 `json:"type"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	if req.Count == 0 {
		req.Count = 50
	}
	svc := comment.GetCommentService()
	result, err := svc.List(req.MsgDataID, req.Index, req.Begin, req.Count, req.Type)
	if err != nil {
		h.Fail(500, "获取留言列表失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) MarkElect() {
	var req struct {
		MsgDataID     int64 `json:"msg_data_id"`
		Index         int64 `json:"index"`
		UserCommentID int64 `json:"user_comment_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.MarkElect(req.MsgDataID, req.Index, req.UserCommentID)
	if err != nil {
		h.Fail(500, "精选留言失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) UnmarkElect() {
	var req struct {
		MsgDataID     int64 `json:"msg_data_id"`
		Index         int64 `json:"index"`
		UserCommentID int64 `json:"user_comment_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.UnmarkElect(req.MsgDataID, req.Index, req.UserCommentID)
	if err != nil {
		h.Fail(500, "取消精选留言失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) Delete() {
	var req struct {
		MsgDataID     int64 `json:"msg_data_id"`
		Index         int64 `json:"index"`
		UserCommentID int64 `json:"user_comment_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.Delete(req.MsgDataID, req.Index, req.UserCommentID)
	if err != nil {
		h.Fail(500, "删除留言失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ReplyAdd() {
	var req struct {
		MsgDataID     int64  `json:"msg_data_id"`
		Index         int64  `json:"index"`
		UserCommentID int64  `json:"user_comment_id"`
		Content       string `json:"content"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.ReplyAdd(req.MsgDataID, req.Index, req.UserCommentID, req.Content)
	if err != nil {
		h.Fail(500, "添加留言回复失败: "+err.Error())
		return
	}
	h.Success(result)
}

func (h *Handler) ReplyDelete() {
	var req struct {
		MsgDataID     int64 `json:"msg_data_id"`
		Index         int64 `json:"index"`
		UserCommentID int64 `json:"user_comment_id"`
	}
	if h.ParseJSON(&req) != nil {
		return
	}
	svc := comment.GetCommentService()
	result, err := svc.ReplyDelete(req.MsgDataID, req.Index, req.UserCommentID)
	if err != nil {
		h.Fail(500, "删除留言回复失败: "+err.Error())
		return
	}
	h.Success(result)
}
