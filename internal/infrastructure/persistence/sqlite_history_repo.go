package persistence

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SQLiteHistoryRepository は SQLite による履歴永続化の実装
type SQLiteHistoryRepository struct {
	db *sql.DB
}

// NewSQLiteHistoryRepository は新しい SQLiteHistoryRepository を生成する
func NewSQLiteHistoryRepository(db *sql.DB) *SQLiteHistoryRepository {
	return &SQLiteHistoryRepository{
		db: db,
	}
}

// FindByID は指定された ID の履歴エントリを取得する
func (r *SQLiteHistoryRepository) FindByID(ctx context.Context, id string) (*model.HistoryEntry, error) {
	var entry model.HistoryEntry
	var reqHeadersJSON, resHeadersJSON string
	var reqBody, resBody sql.NullString
	var testResultJSON sql.NullString
	var timestampStr string

	err := r.db.QueryRowContext(ctx,
		`SELECT id, method, url, req_headers, req_body, status_code, res_headers, res_body, duration_ms, test_result, timestamp
		FROM histories WHERE id = ?`,
		id,
	).Scan(
		&entry.ID,
		&entry.Request.Method,
		&entry.Request.URL,
		&reqHeadersJSON,
		&reqBody,
		&entry.Response.StatusCode,
		&resHeadersJSON,
		&resBody,
		&entry.Response.DurationMs,
		&testResultJSON,
		&timestampStr,
	)

	if err == sql.ErrNoRows {
		return nil, model.NewAppError(
			model.ErrNodeNotFound,
			"history entry not found",
			map[string]string{"id": id},
		)
	}

	if err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"failed to get history entry",
			map[string]any{"id": id, "error": err.Error()},
		)
	}

	// タイムスタンプをパース
	timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"failed to parse timestamp",
			map[string]any{"id": id, "timestamp": timestampStr, "error": err.Error()},
		)
	}
	entry.Timestamp = timestamp

	// JSON をデシリアライズ
	if err := json.Unmarshal([]byte(reqHeadersJSON), &entry.Request.Headers); err != nil {
		return nil, model.NewAppError(
			model.ErrJSONParse,
			"failed to parse request headers",
			map[string]any{"id": id, "error": err.Error()},
		)
	}

	if err := json.Unmarshal([]byte(resHeadersJSON), &entry.Response.Headers); err != nil {
		return nil, model.NewAppError(
			model.ErrJSONParse,
			"failed to parse response headers",
			map[string]any{"id": id, "error": err.Error()},
		)
	}

	if reqBody.Valid {
		entry.Request.Body = reqBody.String
	}

	if resBody.Valid {
		entry.Response.Body = resBody.String
	}

	if testResultJSON.Valid {
		var testResult model.TestResult
		if err := json.Unmarshal([]byte(testResultJSON.String), &testResult); err != nil {
			return nil, model.NewAppError(
				model.ErrJSONParse,
				"failed to parse test result",
				map[string]any{"id": id, "error": err.Error()},
			)
		}
		entry.TestResult = &testResult
	}

	return &entry, nil
}

// List は履歴一覧を取得する（降順、ページネーション）
func (r *SQLiteHistoryRepository) List(ctx context.Context, offset int, limit int) ([]model.HistorySummary, error) {
	// デフォルト値の設定
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, method, url, status_code, duration_ms, test_result, timestamp
		FROM histories
		ORDER BY timestamp DESC
		LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"failed to list history entries",
			map[string]any{"error": err.Error()},
		)
	}
	defer rows.Close()

	summaries := make([]model.HistorySummary, 0)
	for rows.Next() {
		var summary model.HistorySummary
		var testResultJSON sql.NullString
		var timestampStr string

		if err := rows.Scan(
			&summary.ID,
			&summary.Method,
			&summary.URL,
			&summary.StatusCode,
			&summary.DurationMs,
			&testResultJSON,
			&timestampStr,
		); err != nil {
			return nil, model.NewAppError(
				model.ErrDBConnection,
				"failed to scan history entry",
				map[string]any{"error": err.Error()},
			)
		}

		// タイムスタンプをパース
		timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
		if err != nil {
			return nil, model.NewAppError(
				model.ErrDBConnection,
				"failed to parse timestamp",
				map[string]any{"timestamp": timestampStr, "error": err.Error()},
			)
		}
		summary.Timestamp = timestamp

		// テストサマリーを生成
		if testResultJSON.Valid {
			var testResult model.TestResult
			if err := json.Unmarshal([]byte(testResultJSON.String), &testResult); err != nil {
				// テスト結果のパースエラーは無視してサマリーなしで返す
				summary.TestSummary = ""
			} else {
				summary.TestSummary = fmt.Sprintf("%d/%d", testResult.Summary.PassCount, testResult.Summary.TotalCount)
			}
		} else {
			summary.TestSummary = ""
		}

		summaries = append(summaries, summary)
	}

	if err := rows.Err(); err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"error iterating history entries",
			map[string]any{"error": err.Error()},
		)
	}

	return summaries, nil
}

// Count は履歴の総件数を取得する
func (r *SQLiteHistoryRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM histories").Scan(&count)
	if err != nil {
		return 0, model.NewAppError(
			model.ErrDBConnection,
			"failed to count history entries",
			map[string]any{"error": err.Error()},
		)
	}
	return count, nil
}

// Save は履歴エントリを保存する
func (r *SQLiteHistoryRepository) Save(ctx context.Context, entry *model.HistoryEntry) error {
	// ヘッダーを JSON にシリアライズ
	reqHeadersJSON, err := json.Marshal(entry.Request.Headers)
	if err != nil {
		return model.NewAppError(
			model.ErrJSONParse,
			"failed to marshal request headers",
			map[string]any{"id": entry.ID, "error": err.Error()},
		)
	}

	resHeadersJSON, err := json.Marshal(entry.Response.Headers)
	if err != nil {
		return model.NewAppError(
			model.ErrJSONParse,
			"failed to marshal response headers",
			map[string]any{"id": entry.ID, "error": err.Error()},
		)
	}

	// テスト結果を JSON にシリアライズ（存在する場合）
	var testResultJSON sql.NullString
	if entry.TestResult != nil {
		testJSON, err := json.Marshal(entry.TestResult)
		if err != nil {
			return model.NewAppError(
				model.ErrJSONParse,
				"failed to marshal test result",
				map[string]any{"id": entry.ID, "error": err.Error()},
			)
		}
		testResultJSON = sql.NullString{String: string(testJSON), Valid: true}
	}

	// Body の NULL 対応
	reqBody := sql.NullString{String: entry.Request.Body, Valid: entry.Request.Body != ""}
	resBody := sql.NullString{String: entry.Response.Body, Valid: entry.Response.Body != ""}

	// INSERT
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO histories (id, method, url, req_headers, req_body, status_code, res_headers, res_body, duration_ms, test_result, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.ID,
		entry.Request.Method,
		entry.Request.URL,
		string(reqHeadersJSON),
		reqBody,
		entry.Response.StatusCode,
		string(resHeadersJSON),
		resBody,
		entry.Response.DurationMs,
		testResultJSON,
		entry.Timestamp.Format("2006-01-02T15:04:05.999999999Z07:00"), // ISO 8601
	)
	if err != nil {
		return model.NewAppError(
			model.ErrDBConnection,
			"failed to save history entry",
			map[string]any{"id": entry.ID, "error": err.Error()},
		)
	}

	return nil
}

// DeleteOldest は古い履歴を削除し、指定された件数のみを保持する
func (r *SQLiteHistoryRepository) DeleteOldest(ctx context.Context, keepCount int) error {
	// 現在の件数を取得
	currentCount, err := r.Count(ctx)
	if err != nil {
		return err
	}

	// 削除する必要がない場合は早期リターン
	if currentCount <= keepCount {
		return nil
	}

	// 保持する件数を超える分を削除
	_, err = r.db.ExecContext(ctx,
		`DELETE FROM histories
		WHERE id IN (
			SELECT id FROM histories
			ORDER BY timestamp DESC
			LIMIT -1 OFFSET ?
		)`,
		keepCount,
	)
	if err != nil {
		return model.NewAppError(
			model.ErrDBConnection,
			"failed to delete old history entries",
			map[string]any{"keepCount": keepCount, "error": err.Error()},
		)
	}

	return nil
}

// Compile-time interface check
var _ repository.HistoryQueryRepository = (*SQLiteHistoryRepository)(nil)
var _ repository.HistoryCommandRepository = (*SQLiteHistoryRepository)(nil)
