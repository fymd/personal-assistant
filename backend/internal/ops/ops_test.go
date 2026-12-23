package ops

import (
	"errors"
	"testing"

	"github.com/fymd/personal-assistant/backend/internal/db"
)

func TestSignalHubOwnerIsolation(t *testing.T) {
	hub := NewSignalHub()
	sess := hub.Create("13800138001", CreateSessionRequest{
		HostHint: "192.168.1.10:3389",
		Protocol: "RDP",
	})

	// 归属者可正常存取
	if _, err := hub.Get(sess.ID, "13800138001"); err != nil {
		t.Fatalf("owner get failed: %v", err)
	}
	if err := hub.Post(sess.ID, "13800138001", "agent", SignalMessage{Type: "offer", SDP: "v=0"}); err != nil {
		t.Fatalf("owner post failed: %v", err)
	}

	// 其他用户尝试获取/发送/轮询/删除应被拒绝
	if _, err := hub.Get(sess.ID, "13800138002"); !errors.Is(err, ErrSessionForbidden) {
		t.Fatalf("expected ErrSessionForbidden on Get, got %v", err)
	}
	if err := hub.Post(sess.ID, "13800138002", "viewer", SignalMessage{Type: "answer", SDP: "x"}); !errors.Is(err, ErrSessionForbidden) {
		t.Fatalf("expected ErrSessionForbidden on Post, got %v", err)
	}
	if _, err := hub.Poll(sess.ID, "13800138002", "viewer", 0); !errors.Is(err, ErrSessionForbidden) {
		t.Fatalf("expected ErrSessionForbidden on Poll, got %v", err)
	}
	if err := hub.Delete(sess.ID, "13800138002"); !errors.Is(err, ErrSessionForbidden) {
		t.Fatalf("expected ErrSessionForbidden on Delete, got %v", err)
	}

	// 归属者正常轮询与删除
	msgs, err := hub.Poll(sess.ID, "13800138001", "viewer", 0)
	if err != nil || len(msgs) != 1 || msgs[0].Type != "offer" {
		t.Fatalf("unexpected poll result: msgs=%+v err=%v", msgs, err)
	}
	if err := hub.Delete(sess.ID, "13800138001"); err != nil {
		t.Fatalf("owner delete failed: %v", err)
	}
	if _, err := hub.Get(sess.ID, "13800138001"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestProfileAndHistoryCRUD(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	store := NewStore(database)

	p, err := store.CreateProfile("13800138001", CreateProfileRequest{
		Name:     "办公机",
		Protocol: "SSH",
		Host:     "10.0.0.5",
	})
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}
	if p.Port != 22 {
		t.Fatalf("expected default SSH port 22, got %d", p.Port)
	}

	if _, err := store.UpdateProfile("13800138001", "missing-id", UpdateProfileRequest{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on missing profile update, got %v", err)
	}

	h, err := store.CreateHistory("13800138001", CreateHistoryRequest{
		Tool:    "ping",
		Target:  "10.0.0.5:22",
		Summary: "成功 4/4",
		Detail:  `{"version":1}`,
	})
	if err != nil {
		t.Fatalf("CreateHistory failed: %v", err)
	}
	list, err := store.ListHistory("13800138001", "ping", 10)
	if err != nil || len(list) != 1 || list[0].ID != h.ID {
		t.Fatalf("unexpected history list: %+v err=%v", list, err)
	}
}
