package sqlite

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Connection は SQLite データベース接続を管理する
type Connection struct {
	db *sql.DB
}

// NewConnection は新しい SQLite 接続を作成する
// dbPath が空の場合、デフォルトパス（macOS: ~/Library/Application Support/api-client/data.db）を使用する
func NewConnection(dbPath string) (*Connection, error) {
	// デフォルトパスの決定
	if dbPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get user home directory: %w", err)
		}
		appDataDir := filepath.Join(homeDir, "Library", "Application Support", "api-client")
		dbPath = filepath.Join(appDataDir, "data.db")

		// ディレクトリが存在しない場合は作成
		if err := os.MkdirAll(appDataDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create app data directory: %w", err)
		}
	}

	// データベース接続を開く
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 接続テスト
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	conn := &Connection{db: db}

	// マイグレーション実行
	if err := conn.runMigrations(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return conn, nil
}

// DB は sql.DB インスタンスを返す
func (c *Connection) DB() *sql.DB {
	return c.db
}

// Close はデータベース接続を閉じる
func (c *Connection) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// runMigrations はマイグレーションを実行する
func (c *Connection) runMigrations() error {
	// migrations テーブルを作成（マイグレーション履歴管理用）
	_, err := c.db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			applied_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// マイグレーションファイルを読み込み
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// ファイル名でソート
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	// 各マイグレーションを実行
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		name := entry.Name()

		// 既に適用済みか確認
		var count int
		err := c.db.QueryRow("SELECT COUNT(*) FROM migrations WHERE name = ?", name).Scan(&count)
		if err != nil {
			return fmt.Errorf("failed to check migration status: %w", err)
		}
		if count > 0 {
			// 既に適用済み
			continue
		}

		// マイグレーション SQL を読み込み
		content, err := migrationsFS.ReadFile(filepath.Join("migrations", name))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", name, err)
		}

		// トランザクション内で実行
		tx, err := c.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// SQL を実行
		_, err = tx.Exec(string(content))
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", name, err)
		}

		// マイグレーション履歴を記録
		_, err = tx.Exec("INSERT INTO migrations (name, applied_at) VALUES (?, datetime('now'))", name)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", name, err)
		}

		// コミット
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", name, err)
		}
	}

	return nil
}
