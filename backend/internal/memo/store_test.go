package memo

import (
	"errors"
	"testing"

	"github.com/fymd/personal-assistant/backend/internal/db"
)

func TestMemoCRUDAndUserIsolation(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	store := NewStore(database)

	m1, err := store.Create("13800138001", CreateMemoRequest{Title: "第一条", Content: "内容A", Tag: "工作"})
	if err != nil {
		t.Fatalf("create m1: %v", err)
	}
	m2, err := store.Create("13800138001", CreateMemoRequest{Title: "第二条", Content: "内容B", Tag: "灵感"})
	if err != nil {
		t.Fatalf("create m2: %v", err)
	}

	// 同秒内创建的列表应保证 m2 排在 m1 前（最新更新在前）
	list, err := store.List("13800138001", "all")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].ID != m2.ID || list[1].ID != m1.ID {
		t.Fatalf("unexpected ordering: %+v", list)
	}

	// 跨用户访问应返回 ErrNotFound
	if _, err := store.Get("13800138002", m1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-user get, got %v", err)
	}
	if err := store.Delete("13800138002", m1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-user delete, got %v", err)
	}

	// 星标与完成筛选
	starred := true
	if _, err := store.Update("13800138001", m1.ID, UpdateMemoRequest{Starred: &starred}); err != nil {
		t.Fatalf("update starred: %v", err)
	}
	if _, err := store.ToggleComplete("13800138001", m2.ID); err != nil {
		t.Fatalf("toggle complete: %v", err)
	}

	starredList, err := store.List("13800138001", "starred")
	if err != nil || len(starredList) != 1 || starredList[0].ID != m1.ID {
		t.Fatalf("unexpected starred list: %+v err=%v", starredList, err)
	}
	completedList, err := store.List("13800138001", "completed")
	if err != nil || len(completedList) != 1 || completedList[0].ID != m2.ID {
		t.Fatalf("unexpected completed list: %+v err=%v", completedList, err)
	}
}
