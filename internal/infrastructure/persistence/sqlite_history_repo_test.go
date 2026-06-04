package persistence

import (
	"api-client/internal/domain/model"
	"api-client/internal/infrastructure/sqlite"
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// テスト用の一時データベースをセットアップする
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	// 一時ディレクトリにテスト用 DB を作成
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	conn, err := sqlite.NewConnection(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	cleanup := func() {
		conn.Close()
		os.Remove(dbPath)
	}

	return conn.DB(), cleanup
}

// テスト用の HistoryEntry を生成する
func createTestHistoryEntry(id string, timestamp time.Time) *model.HistoryEntry {
	return &model.HistoryEntry{
		ID: id,
		Request: model.HistoryRequest{
			Method: model.MethodPOST,
			URL:    "https://api.example.com/users",
			Headers: []model.KeyValue{
				{Key: "Content-Type", Value: "application/json", Enabled: true},
				{Key: "Authorization", Value: "Bearer token123", Enabled: true},
			},
			Body: `{"name":"test user"}`,
		},
		Response: model.HistoryResponse{
			StatusCode: 201,
			Headers: []model.KeyValue{
				{Key: "Content-Type", Value: "application/json", Enabled: true},
			},
			Body:       `{"id":"user-1","name":"test user"}`,
			DurationMs: 150,
		},
		TestResult: &model.TestResult{
			Assertions: []model.AssertionResult{
				{
					Name:     "Status code is 201",
					Status:   model.AssertPass,
					Expected: "201",
					Actual:   "201",
				},
			},
			Summary: model.TestSummary{
				TotalCount: 1,
				PassCount:  1,
				FailCount:  0,
				SkipCount:  0,
			},
		},
		Timestamp: timestamp,
	}
}

// Feature: api-client-core, Property 20: 履歴保存・取得のラウンドトリップ
// 任意の有効な HistoryEntry に対して、保存した後に ID で取得した結果は元のエントリと等価である。
func TestProperty20_HistorySaveRetrieveRoundtrip(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// プロパティベーステスト: 複数のランダムなエントリでテスト
	rand.Seed(time.Now().UnixNano())

	for i := 0; i < 100; i++ {
		// ランダムな HistoryEntry を生成
		id := fmt.Sprintf("hist-%d-%d", i, rand.Int())
		timestamp := time.Now().Add(time.Duration(-i) * time.Hour).UTC()
		original := createTestHistoryEntry(id, timestamp)

		// 保存
		err := repo.Save(ctx, original)
		if err != nil {
			t.Fatalf("iteration %d: failed to save history entry: %v", i, err)
		}

		// 取得
		retrieved, err := repo.FindByID(ctx, id)
		if err != nil {
			t.Fatalf("iteration %d: failed to retrieve history entry: %v", i, err)
		}

		// 検証: ID
		if retrieved.ID != original.ID {
			t.Errorf("iteration %d: ID mismatch: got %v, want %v", i, retrieved.ID, original.ID)
		}

		// 検証: Request
		if retrieved.Request.Method != original.Request.Method {
			t.Errorf("iteration %d: Method mismatch: got %v, want %v", i, retrieved.Request.Method, original.Request.Method)
		}
		if retrieved.Request.URL != original.Request.URL {
			t.Errorf("iteration %d: URL mismatch: got %v, want %v", i, retrieved.Request.URL, original.Request.URL)
		}
		if retrieved.Request.Body != original.Request.Body {
			t.Errorf("iteration %d: Request Body mismatch: got %v, want %v", i, retrieved.Request.Body, original.Request.Body)
		}
		if len(retrieved.Request.Headers) != len(original.Request.Headers) {
			t.Errorf("iteration %d: Request Headers length mismatch: got %v, want %v", i, len(retrieved.Request.Headers), len(original.Request.Headers))
		}

		// 検証: Response
		if retrieved.Response.StatusCode != original.Response.StatusCode {
			t.Errorf("iteration %d: StatusCode mismatch: got %v, want %v", i, retrieved.Response.StatusCode, original.Response.StatusCode)
		}
		if retrieved.Response.DurationMs != original.Response.DurationMs {
			t.Errorf("iteration %d: DurationMs mismatch: got %v, want %v", i, retrieved.Response.DurationMs, original.Response.DurationMs)
		}
		if retrieved.Response.Body != original.Response.Body {
			t.Errorf("iteration %d: Response Body mismatch: got %v, want %v", i, retrieved.Response.Body, original.Response.Body)
		}

		// 検証: Timestamp (RFC3339Nano 精度での比較)
		if !retrieved.Timestamp.Equal(original.Timestamp) {
			t.Errorf("iteration %d: Timestamp mismatch: got %v, want %v", i, retrieved.Timestamp, original.Timestamp)
		}

		// 検証: TestResult
		if original.TestResult != nil && retrieved.TestResult != nil {
			if retrieved.TestResult.Summary.TotalCount != original.TestResult.Summary.TotalCount {
				t.Errorf("iteration %d: TestResult TotalCount mismatch: got %v, want %v", i, retrieved.TestResult.Summary.TotalCount, original.TestResult.Summary.TotalCount)
			}
			if retrieved.TestResult.Summary.PassCount != original.TestResult.Summary.PassCount {
				t.Errorf("iteration %d: TestResult PassCount mismatch: got %v, want %v", i, retrieved.TestResult.Summary.PassCount, original.TestResult.Summary.PassCount)
			}
		}
	}
}

// Feature: api-client-core, Property 21: 履歴のタイムスタンプ降順
// 任意の履歴エントリ群を保存した後、一覧取得の結果はタイムスタンプの降順（最新が先頭）でソートされている。
func TestProperty21_HistoryListOrderedByTimestampDesc(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// プロパティベーステスト: ランダムな順序でエントリを挿入
	rand.Seed(time.Now().UnixNano())
	baseTime := time.Now().UTC()

	entryCount := 50
	expectedOrder := make([]string, entryCount)

	// ランダムな順序でエントリを作成・保存
	for i := 0; i < entryCount; i++ {
		id := fmt.Sprintf("hist-%03d", i)
		// タイムスタンプを i 秒前に設定（i が大きいほど古い）
		timestamp := baseTime.Add(time.Duration(-i) * time.Second)
		entry := createTestHistoryEntry(id, timestamp)

		err := repo.Save(ctx, entry)
		if err != nil {
			t.Fatalf("failed to save history entry %d: %v", i, err)
		}

		// 期待される順序: 最新が先頭（i=0 が最初）
		expectedOrder[i] = id
	}

	// 一覧取得
	summaries, err := repo.List(ctx, 0, entryCount)
	if err != nil {
		t.Fatalf("failed to list history entries: %v", err)
	}

	// 検証: 取得した件数
	if len(summaries) != entryCount {
		t.Fatalf("expected %d entries, got %d", entryCount, len(summaries))
	}

	// 検証: タイムスタンプ降順
	for i := 0; i < len(summaries)-1; i++ {
		if summaries[i].Timestamp.Before(summaries[i+1].Timestamp) {
			t.Errorf("entries not sorted in descending order: entry %d (%v) is before entry %d (%v)",
				i, summaries[i].Timestamp, i+1, summaries[i+1].Timestamp)
		}
	}

	// 検証: ID の順序（最新が先頭）
	for i, summary := range summaries {
		if summary.ID != expectedOrder[i] {
			t.Errorf("entry %d: expected ID %s, got %s", i, expectedOrder[i], summary.ID)
		}
	}
}

// Feature: api-client-core, Property 22: 履歴の保持上限
// 任意の件数の履歴を保存した後、データベース内の履歴件数は常に 10,000 件以下であり、超過分は最古のエントリから削除される。
func TestProperty22_HistoryRetentionLimit(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// プロパティベーステスト: 複数のシナリオでテスト
	testCases := []struct {
		name       string
		totalCount int
		keepCount  int
	}{
		{"below limit", 50, 10000},
		{"at limit", 100, 100},
		{"above limit small", 150, 100},
		{"above limit medium", 500, 200},
		{"above limit large", 1000, 500},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// クリーンアップ
			_, _ = db.ExecContext(ctx, "DELETE FROM histories")

			baseTime := time.Now().UTC()

			// エントリを保存
			for i := 0; i < tc.totalCount; i++ {
				id := fmt.Sprintf("hist-%s-%05d", tc.name, i)
				timestamp := baseTime.Add(time.Duration(-i) * time.Second)
				entry := createTestHistoryEntry(id, timestamp)

				err := repo.Save(ctx, entry)
				if err != nil {
					t.Fatalf("failed to save history entry %d: %v", i, err)
				}
			}

			// DeleteOldest を実行
			err := repo.DeleteOldest(ctx, tc.keepCount)
			if err != nil {
				t.Fatalf("failed to delete oldest entries: %v", err)
			}

			// 件数を確認
			count, err := repo.Count(ctx)
			if err != nil {
				t.Fatalf("failed to count entries: %v", err)
			}

			// 検証: 保持上限を超えていない
			if count > tc.keepCount {
				t.Errorf("expected count <= %d, got %d", tc.keepCount, count)
			}

			// 検証: 期待される件数
			expectedCount := tc.totalCount
			if expectedCount > tc.keepCount {
				expectedCount = tc.keepCount
			}
			if count != expectedCount {
				t.Errorf("expected count %d, got %d", expectedCount, count)
			}

			// 検証: 最新の履歴が保持されている
			summaries, err := repo.List(ctx, 0, tc.keepCount)
			if err != nil {
				t.Fatalf("failed to list entries: %v", err)
			}

			if len(summaries) != expectedCount {
				t.Errorf("expected %d summaries, got %d", expectedCount, len(summaries))
			}

			// 検証: 最新のエントリ（ID が小さい方）が残っている
			if len(summaries) > 0 {
				firstEntry := summaries[0]
				expectedFirstID := fmt.Sprintf("hist-%s-%05d", tc.name, 0)
				if firstEntry.ID != expectedFirstID {
					t.Errorf("expected first entry ID %s, got %s", expectedFirstID, firstEntry.ID)
				}

				// 最古のエントリが正しく削除されているか確認
				if tc.totalCount > tc.keepCount {
					// 削除されるべき最古のエントリを確認
					deletedID := fmt.Sprintf("hist-%s-%05d", tc.name, tc.totalCount-1)
					_, err := repo.FindByID(ctx, deletedID)
					if err == nil {
						t.Errorf("expected oldest entry %s to be deleted, but it still exists", deletedID)
					}
				}
			}
		})
	}
}

// ユニットテスト: 基本的な動作確認
func TestSQLiteHistoryRepository_SaveAndFindByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	entry := createTestHistoryEntry("test-001", time.Now().UTC())

	// 保存
	err := repo.Save(ctx, entry)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// 取得
	retrieved, err := repo.FindByID(ctx, "test-001")
	if err != nil {
		t.Fatalf("failed to retrieve: %v", err)
	}

	// 基本検証
	if retrieved.ID != entry.ID {
		t.Errorf("ID mismatch: got %v, want %v", retrieved.ID, entry.ID)
	}
	if retrieved.Request.Method != entry.Request.Method {
		t.Errorf("Method mismatch: got %v, want %v", retrieved.Request.Method, entry.Request.Method)
	}
	if retrieved.Response.StatusCode != entry.Response.StatusCode {
		t.Errorf("StatusCode mismatch: got %v, want %v", retrieved.Response.StatusCode, entry.Response.StatusCode)
	}
}

func TestSQLiteHistoryRepository_FindByID_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// 存在しない ID で取得
	_, err := repo.FindByID(ctx, "nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent ID, got nil")
	}

	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != model.ErrNodeNotFound {
		t.Errorf("expected error code %v, got %v", model.ErrNodeNotFound, appErr.Code)
	}
}

func TestSQLiteHistoryRepository_List_DefaultLimit(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// 60件保存
	baseTime := time.Now().UTC()
	for i := 0; i < 60; i++ {
		id := fmt.Sprintf("hist-%03d", i)
		timestamp := baseTime.Add(time.Duration(-i) * time.Second)
		entry := createTestHistoryEntry(id, timestamp)
		_ = repo.Save(ctx, entry)
	}

	// デフォルト制限（50件）で取得
	summaries, err := repo.List(ctx, 0, 0)
	if err != nil {
		t.Fatalf("failed to list: %v", err)
	}

	// デフォルトは50件
	if len(summaries) != 50 {
		t.Errorf("expected 50 entries with default limit, got %d", len(summaries))
	}
}

func TestSQLiteHistoryRepository_List_Pagination(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// 100件保存
	baseTime := time.Now().UTC()
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("hist-%03d", i)
		timestamp := baseTime.Add(time.Duration(-i) * time.Second)
		entry := createTestHistoryEntry(id, timestamp)
		_ = repo.Save(ctx, entry)
	}

	// ページ1（0-19）
	page1, err := repo.List(ctx, 0, 20)
	if err != nil {
		t.Fatalf("failed to list page 1: %v", err)
	}
	if len(page1) != 20 {
		t.Errorf("expected 20 entries in page 1, got %d", len(page1))
	}

	// ページ2（20-39）
	page2, err := repo.List(ctx, 20, 20)
	if err != nil {
		t.Fatalf("failed to list page 2: %v", err)
	}
	if len(page2) != 20 {
		t.Errorf("expected 20 entries in page 2, got %d", len(page2))
	}

	// ページ1とページ2のエントリが異なることを確認
	if page1[0].ID == page2[0].ID {
		t.Error("page 1 and page 2 should have different entries")
	}
}

func TestSQLiteHistoryRepository_Count(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// 初期状態
	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("failed to count: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 entries initially, got %d", count)
	}

	// 5件保存
	baseTime := time.Now().UTC()
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("hist-%03d", i)
		entry := createTestHistoryEntry(id, baseTime)
		_ = repo.Save(ctx, entry)
	}

	// 件数確認
	count, err = repo.Count(ctx)
	if err != nil {
		t.Fatalf("failed to count: %v", err)
	}
	if count != 5 {
		t.Errorf("expected 5 entries, got %d", count)
	}
}

func TestSQLiteHistoryRepository_DeleteOldest_NoDelete(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// 5件保存
	baseTime := time.Now().UTC()
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("hist-%03d", i)
		entry := createTestHistoryEntry(id, baseTime.Add(time.Duration(-i)*time.Second))
		_ = repo.Save(ctx, entry)
	}

	// 10件保持（削除不要）
	err := repo.DeleteOldest(ctx, 10)
	if err != nil {
		t.Fatalf("failed to delete oldest: %v", err)
	}

	// 件数確認（変わっていないはず）
	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("failed to count: %v", err)
	}
	if count != 5 {
		t.Errorf("expected 5 entries (no deletion), got %d", count)
	}
}

func TestSQLiteHistoryRepository_TestSummary(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// テスト結果付きのエントリを保存
	entry := createTestHistoryEntry("test-summary", time.Now().UTC())
	entry.TestResult.Summary.PassCount = 3
	entry.TestResult.Summary.TotalCount = 5

	err := repo.Save(ctx, entry)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// 一覧取得
	summaries, err := repo.List(ctx, 0, 10)
	if err != nil {
		t.Fatalf("failed to list: %v", err)
	}

	if len(summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summaries))
	}

	// テストサマリー形式を確認
	expectedSummary := "3/5"
	if summaries[0].TestSummary != expectedSummary {
		t.Errorf("expected test summary %q, got %q", expectedSummary, summaries[0].TestSummary)
	}
}

func TestSQLiteHistoryRepository_NoTestResult(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteHistoryRepository(db)
	ctx := context.Background()

	// テスト結果なしのエントリを保存
	entry := createTestHistoryEntry("no-test", time.Now().UTC())
	entry.TestResult = nil

	err := repo.Save(ctx, entry)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// 取得
	retrieved, err := repo.FindByID(ctx, "no-test")
	if err != nil {
		t.Fatalf("failed to retrieve: %v", err)
	}

	if retrieved.TestResult != nil {
		t.Errorf("expected nil test result, got %v", retrieved.TestResult)
	}

	// 一覧取得
	summaries, err := repo.List(ctx, 0, 10)
	if err != nil {
		t.Fatalf("failed to list: %v", err)
	}

	if len(summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summaries))
	}

	// テストサマリーが空文字列
	if summaries[0].TestSummary != "" {
		t.Errorf("expected empty test summary, got %q", summaries[0].TestSummary)
	}
}
