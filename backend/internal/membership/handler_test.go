package membership

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fymd/personal-assistant/backend/internal/auth"
	"github.com/fymd/personal-assistant/backend/internal/auth/sms"
	"github.com/fymd/personal-assistant/backend/internal/db"
)

func TestActivateDisabledInProd(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	authSvc := auth.NewService(database, "test-secret-at-least-16-bytes", sms.NewMock(), "123456")
	if _, err := authSvc.SendCode("13800138000"); err != nil {
		t.Fatalf("send code: %v", err)
	}
	token, err := authSvc.Login("13800138000", "123456")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	store := NewStore(database)

	// 生产环境禁止直接调用占位 activate 接口
	prodHandler := NewHandler(store, authSvc, false)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/membership/activate", bytes.NewBufferString(`{"tier":"premium","days":30}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	prodHandler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 in prod, got %d body=%s", rr.Code, rr.Body.String())
	}

	// 开发环境允许调用
	devHandler := NewHandler(store, authSvc, true)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/membership/activate", bytes.NewBufferString(`{"tier":"pro","days":30}`))
	req2.Header.Set("Authorization", "Bearer "+token)
	rr2 := httptest.NewRecorder()
	devHandler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 in dev, got %d body=%s", rr2.Code, rr2.Body.String())
	}
}
