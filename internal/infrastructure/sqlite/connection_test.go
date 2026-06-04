package sqlite

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNewConnection は SQLite 接続の作成とマイグレーションを検証する
func TestNewConnection(t *testing.T) {
	// 一時ディレクトリを作成
	tmpDir, err := os.MkdirTemp("", "sqlite-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "test.db")

	// 接続を作成
	conn, err := NewConnection(dbPath)
	if err != nil {
		t.Fatalf("NewConnection() returned error: %v", err)
	}
	defer conn.Close()

	// データベースが作成されたことを確認
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created: %s", dbPath)
	}

	// マイグレーションテーブルが存在することを確認
	var count int
	err = conn.DB().QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='migrations'").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query migrations table: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected migrations table to exist, but got count: %d", count)
	}

	// 各テーブルが作成されたことを確認
	tables := []string{"histories", "secrets", "app_state"}
	for _, table := range tables {
		err = conn.DB().QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query table %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("Expected table %s to exist, but got count: %d", table, count)
		}
	}
}

// TestNewConnectionIdempotent は複数回の接続でマイグレーションが冪等であることを検証する
func TestNewConnectionIdempotent(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "sqlite-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "test.db")

	// 最初の接続
	conn1, err := NewConnection(dbPath)
	if err != nil {
		t.Fatalf("First NewConnection() returned error: %v", err)
	}
	conn1.Close()

	// 2回目の接続（既存のDBに対して）
	conn2, err := NewConnection(dbPath)
	if err != nil {
		t.Fatalf("Second NewConnection() returned error: %v", err)
	}
	defer conn2.Close()

	// マイグレーションが1回だけ適用されたことを確認
	var migrationCount int
	err = conn2.DB().QueryRow("SELECT COUNT(*) FROM migrations").Scan(&migrationCount)
	if err != nil {
		t.Fatalf("Failed to count migrations: %v", err)
	}
	if migrationCount != 1 {
		t.Errorf("Expected 1 migration record, got %d", migrationCount)
	}
}

// TestNewConnectionDefaultPath はデフォルトパスでの接続作成を検証する
func TestNewConnectionDefaultPath(t *testing.T) {
	// この関数は実際には実行しない（ホームディレクトリを汚すため）
	// 代わりに空文字列を渡すとデフォルトパスが使用されることを確認
	t.Skip("Skipping default path test to avoid polluting home directory")
}
