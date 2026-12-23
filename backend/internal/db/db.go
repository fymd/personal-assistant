package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open 打开 SQLite 并执行迁移
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
	}

	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if err := configurePragmas(database, path != ":memory:"); err != nil {
		_ = database.Close()
		return nil, err
	}

	if err := migrate(database); err != nil {
		_ = database.Close()
		return nil, err
	}

	return database, nil
}

func configurePragmas(db *sql.DB, enableWAL bool) error {
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return fmt.Errorf("enable foreign_keys: %w", err)
	}
	if _, err := db.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		return fmt.Errorf("set busy_timeout: %w", err)
	}
	if enableWAL {
		if _, err := db.Exec(`PRAGMA journal_mode = WAL;`); err != nil {
			return fmt.Errorf("set journal_mode=WAL: %w", err)
		}
	}
	return nil
}

func migrate(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
    phone                TEXT PRIMARY KEY,
    created_at           TEXT NOT NULL DEFAULT (datetime('now')),
    membership_tier      TEXT NOT NULL DEFAULT 'free',
    membership_expire_at TEXT,
    theme_preference     TEXT NOT NULL DEFAULT 'notion'
);

CREATE TABLE IF NOT EXISTS memos (
    id         TEXT PRIMARY KEY,
    user_phone TEXT NOT NULL,
    title      TEXT NOT NULL,
    content    TEXT NOT NULL DEFAULT '',
    tag        TEXT NOT NULL DEFAULT '',
    completed  INTEGER NOT NULL DEFAULT 0,
    starred    INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY (user_phone) REFERENCES users(phone)
);

CREATE TABLE IF NOT EXISTS remote_desktop_profiles (
    id           TEXT PRIMARY KEY,
    user_phone   TEXT NOT NULL,
    name         TEXT NOT NULL,
    protocol     TEXT NOT NULL DEFAULT 'RDP',
    host         TEXT NOT NULL,
    port         INTEGER NOT NULL DEFAULT 3389,
    username     TEXT NOT NULL DEFAULT '',
    note         TEXT NOT NULL DEFAULT '',
    connect_mode TEXT NOT NULL DEFAULT 'external',
    gateway_url  TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    FOREIGN KEY (user_phone) REFERENCES users(phone)
);

CREATE TABLE IF NOT EXISTS ops_tool_history (
    id         TEXT PRIMARY KEY,
    user_phone TEXT NOT NULL,
    tool       TEXT NOT NULL,
    target     TEXT NOT NULL DEFAULT '',
    summary    TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    FOREIGN KEY (user_phone) REFERENCES users(phone)
);

CREATE INDEX IF NOT EXISTS idx_memos_user ON memos(user_phone);
CREATE INDEX IF NOT EXISTS idx_memos_updated ON memos(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_rd_profiles_user ON remote_desktop_profiles(user_phone);
CREATE INDEX IF NOT EXISTS idx_ops_history_user ON ops_tool_history(user_phone, created_at DESC);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// 兼容旧库增量列迁移：显式检查列名后再 ALTER，避免吞掉真实错误
	for _, col := range []struct {
		table string
		name  string
		def   string
	}{
		{"users", "membership_tier", "TEXT NOT NULL DEFAULT 'free'"},
		{"users", "membership_expire_at", "TEXT"},
		{"users", "theme_preference", "TEXT NOT NULL DEFAULT 'notion'"},
		{"remote_desktop_profiles", "connect_mode", "TEXT NOT NULL DEFAULT 'external'"},
		{"remote_desktop_profiles", "gateway_url", "TEXT NOT NULL DEFAULT ''"},
	} {
		if err := ensureColumn(db, col.table, col.name, col.def); err != nil {
			return err
		}
	}

	return nil
}

func ensureColumn(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return fmt.Errorf("table_info %s: %w", table, err)
	}
	defer rows.Close()

	var (
		cid     int
		name    string
		colType string
		notnull int
		dflt    sql.NullString
		pk      int
	)
	for rows.Next() {
		if err := rows.Scan(&cid, &name, &colType, &notnull, &dflt, &pk); err != nil {
			return fmt.Errorf("scan table_info %s: %w", table, err)
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, definition)); err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}
