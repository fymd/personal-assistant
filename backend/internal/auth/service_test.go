package auth

import (
	"testing"
	"time"

	"github.com/fymd/personal-assistant/backend/internal/auth/sms"
	"github.com/fymd/personal-assistant/backend/internal/db"
)

func TestSendCodeAndLogin(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	svc := NewService(database, "test-secret-at-least-16-bytes", sms.NewMock(), "123456")

	// 非法手机号应报错
	if _, err := svc.SendCode("12345"); err == nil {
		t.Fatal("expected error for invalid short phone")
	}
	if _, err := svc.SendCode("abcdefghijk"); err == nil {
		t.Fatal("expected error for non-numeric phone")
	}

	// 正常发送
	code, err := svc.SendCode("13800138000")
	if err != nil || code != "123456" {
		t.Fatalf("unexpected SendCode result: code=%q err=%v", code, err)
	}

	// 60 秒内重复发送应限流
	if _, err := svc.SendCode("13800138000"); err == nil {
		t.Fatal("expected rate limit error")
	}

	// 错码尝试，超过 maxAttempts 后应作废
	for i := 0; i < maxAttempts; i++ {
		if _, err := svc.Login("13800138000", "000000"); err == nil {
			t.Fatal("expected wrong code error")
		}
	}
	if _, err := svc.Login("13800138000", "123456"); err == nil {
		t.Fatal("expected code invalidated after max attempts")
	}

	// 重置 SentAt 后重新获取并登录成功
	svc.mu.Lock()
	svc.codes["13800138000"] = codeEntry{
		Code:      "654321",
		ExpiresAt: time.Now().Add(time.Minute),
		SentAt:    time.Now().Add(-2 * time.Minute),
	}
	svc.mu.Unlock()

	token, err := svc.Login("13800138000", "654321")
	if err != nil || token == "" {
		t.Fatalf("expected login success, got err=%v", err)
	}

	phone, ok := svc.PhoneByToken(token)
	if !ok || phone != "13800138000" {
		t.Fatalf("expected PhoneByToken=13800138000, got ok=%v phone=%q", ok, phone)
	}
}

func TestCleanupExpiredCodes(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	svc := NewService(database, "test-secret-at-least-16-bytes", sms.NewMock(), "123456")
	svc.codes["13800000001"] = codeEntry{
		Code:      "111111",
		ExpiresAt: time.Now().Add(-time.Minute),
		SentAt:    time.Now().Add(-2 * time.Minute),
	}

	if _, err := svc.SendCode("13800000002"); err != nil {
		t.Fatalf("SendCode failed: %v", err)
	}

	svc.mu.RLock()
	_, stillExists := svc.codes["13800000001"]
	svc.mu.RUnlock()
	if stillExists {
		t.Fatal("expected expired code entry to be cleaned up")
	}
}
