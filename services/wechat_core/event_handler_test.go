package wechat_core

import (
	"errors"
	"strings"
	"testing"

	"wechat-beego-framework/models"
)

// resetQRCodeValidator 重置校验函数，避免测试间相互干扰
func resetQRCodeValidator() {
	validateQRCodeTicket = nil
	onQRCodeScanned = nil
}

// registerMockValidator 注册 mock 校验函数
func registerMockValidator(err error) {
	RegisterQRCodeValidator(func(ticket string) (*models.QRCode, error) {
		if err != nil {
			return nil, err
		}
		return &models.QRCode{Ticket: ticket}, nil
	})
	RegisterQRCodeScanHandler(func(qrCode *models.QRCode, openID string, eventType string) {
		// mock scan handler — 什么都不做，测试不关注侧效应
	})
}

// ============================================================
// ScanEventHandler 测试（已关注用户扫码）
// ============================================================

func TestScanEventHandler_ValidTicket(t *testing.T) {
	resetQRCodeValidator()
	registerMockValidator(nil) // ticket 有效
	defer resetQRCodeValidator()

	handler := &ScanEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		EventKey:     "1001",
		Ticket:       "valid_ticket_abc",
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "扫码成功") {
		t.Errorf("有效 ticket 应回复 '扫码成功'，实际: %s", reply)
	}
	if !strings.Contains(reply, "1001") {
		t.Errorf("回复应包含场景值 '1001'，实际: %s", reply)
	}
}

func TestScanEventHandler_InvalidTicket(t *testing.T) {
	resetQRCodeValidator()
	registerMockValidator(errors.New("ticket not found")) // ticket 已删除/失效
	defer resetQRCodeValidator()

	handler := &ScanEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		EventKey:     "1001",
		Ticket:       "deleted_ticket_xyz",
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "该二维码已失效") {
		t.Errorf("无效 ticket 应回复 '该二维码已失效'，实际: %s", reply)
	}
	if strings.Contains(reply, "扫码成功") {
		t.Error("无效 ticket 不应回复 '扫码成功'")
	}
}

func TestScanEventHandler_EmptyTicket(t *testing.T) {
	// ticket 为空时不应调用校验函数，直接回复成功
	resetQRCodeValidator()
	// 故意不注册 validator → validateQRCodeTicket == nil
	defer resetQRCodeValidator()

	handler := &ScanEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		EventKey:     "2002",
		Ticket:       "", // 空 ticket
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "扫码成功") {
		t.Errorf("空 ticket 应回复 '扫码成功'，实际: %s", reply)
	}
}

// ============================================================
// SubscribeEventHandler 测试（未关注用户扫码关注）
// ============================================================

func TestSubscribeEventHandler_NoTicket(t *testing.T) {
	// 非扫码关注（直接搜索公众号关注）
	resetQRCodeValidator()
	defer resetQRCodeValidator()

	handler := &SubscribeEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		Ticket:       "", // 无 ticket，自然关注
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "感谢您的关注") {
		t.Errorf("应回复欢迎消息，实际: %s", reply)
	}
	if strings.Contains(reply, "已失效") {
		t.Error("自然关注不应提示二维码失效")
	}
}

func TestSubscribeEventHandler_ValidTicket(t *testing.T) {
	resetQRCodeValidator()
	registerMockValidator(nil) // ticket 有效
	defer resetQRCodeValidator()

	handler := &SubscribeEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		Ticket:       "valid_ticket_ccc",
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "感谢您的关注") {
		t.Errorf("应回复欢迎消息，实际: %s", reply)
	}
	if strings.Contains(reply, "已失效") {
		t.Error("有效 ticket 不应提示二维码失效")
	}
}

func TestSubscribeEventHandler_InvalidTicket(t *testing.T) {
	resetQRCodeValidator()
	registerMockValidator(errors.New("ticket not found")) // ticket 已删除
	defer resetQRCodeValidator()

	handler := &SubscribeEventHandler{}
	msg := &WechatReceivedMessage{
		FromUserName: "fromUser",
		ToUserName:   "toUser",
		Ticket:       "deleted_ticket_ddd",
	}

	reply := handler.Handle(msg)

	if !strings.Contains(reply, "感谢您的关注") {
		t.Errorf("仍应回复欢迎消息，实际: %s", reply)
	}
	if !strings.Contains(reply, "已失效") {
		t.Error("无效 ticket 应提示二维码已失效")
	}
	if !strings.Contains(reply, "请使用最新二维码") {
		t.Error("应提示用户使用最新二维码")
	}
}
