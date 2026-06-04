package persistence

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
	"database/sql"
)

// SQLiteSecretRepository は SQLite によるシークレット変数永続化の実装
type SQLiteSecretRepository struct {
	db *sql.DB
}

// NewSQLiteSecretRepository は新しい SQLiteSecretRepository を生成する
func NewSQLiteSecretRepository(db *sql.DB) *SQLiteSecretRepository {
	return &SQLiteSecretRepository{
		db: db,
	}
}

// GetSecret は指定された環境 ID とキー名のシークレット変数を取得する
func (r *SQLiteSecretRepository) GetSecret(ctx context.Context, envID string, key string) (string, error) {
	var value string
	err := r.db.QueryRowContext(ctx,
		"SELECT value FROM secrets WHERE environment_id = ? AND key = ?",
		envID, key,
	).Scan(&value)

	if err == sql.ErrNoRows {
		return "", model.NewAppError(
			model.ErrNodeNotFound,
			"secret variable not found",
			map[string]string{"envID": envID, "key": key},
		)
	}

	if err != nil {
		return "", model.NewAppError(
			model.ErrDBConnection,
			"failed to get secret variable",
			map[string]any{"envID": envID, "key": key, "error": err.Error()},
		)
	}

	return value, nil
}

// ListSecrets は指定された環境 ID のすべてのシークレット変数を取得する
func (r *SQLiteSecretRepository) ListSecrets(ctx context.Context, envID string) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT key, value FROM secrets WHERE environment_id = ?",
		envID,
	)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"failed to list secret variables",
			map[string]any{"envID": envID, "error": err.Error()},
		)
	}
	defer rows.Close()

	secrets := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, model.NewAppError(
				model.ErrDBConnection,
				"failed to scan secret variable",
				map[string]any{"envID": envID, "error": err.Error()},
			)
		}
		secrets[key] = value
	}

	if err := rows.Err(); err != nil {
		return nil, model.NewAppError(
			model.ErrDBConnection,
			"error iterating secret variables",
			map[string]any{"envID": envID, "error": err.Error()},
		)
	}

	return secrets, nil
}

// SaveSecret はシークレット変数を保存する
func (r *SQLiteSecretRepository) SaveSecret(ctx context.Context, envID string, key string, value string) error {
	// Variable キー名のバリデーション
	if err := validateVariableKey(key); err != nil {
		return err
	}

	// INSERT OR REPLACE でアップサート
	_, err := r.db.ExecContext(ctx,
		"INSERT OR REPLACE INTO secrets (environment_id, key, value) VALUES (?, ?, ?)",
		envID, key, value,
	)
	if err != nil {
		return model.NewAppError(
			model.ErrDBConnection,
			"failed to save secret variable",
			map[string]any{"envID": envID, "key": key, "error": err.Error()},
		)
	}

	return nil
}

// DeleteSecret は指定されたシークレット変数を削除する
func (r *SQLiteSecretRepository) DeleteSecret(ctx context.Context, envID string, key string) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM secrets WHERE environment_id = ? AND key = ?",
		envID, key,
	)
	if err != nil {
		return model.NewAppError(
			model.ErrDBConnection,
			"failed to delete secret variable",
			map[string]any{"envID": envID, "key": key, "error": err.Error()},
		)
	}

	// 削除された行数を確認
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.NewAppError(
			model.ErrDBConnection,
			"failed to get rows affected",
			map[string]any{"envID": envID, "key": key, "error": err.Error()},
		)
	}

	if rowsAffected == 0 {
		return model.NewAppError(
			model.ErrNodeNotFound,
			"secret variable not found",
			map[string]string{"envID": envID, "key": key},
		)
	}

	return nil
}

// validateVariableKey はVariable キー名が有効かバリデーションする
func validateVariableKey(key string) error {
	// キー名の長さチェック（1〜128文字）
	if len(key) < 1 || len(key) > 128 {
		return model.NewAppError(
			model.ErrInvalidVariableKey,
			"variable key must be 1-128 characters",
			map[string]any{"key": key, "length": len(key)},
		)
	}

	// 英数字・アンダースコア・ハイフンのみ許可
	for _, ch := range key {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '_' || ch == '-') {
			return model.NewAppError(
				model.ErrInvalidVariableKey,
				"variable key must contain only alphanumeric characters, underscores, and hyphens",
				map[string]string{"key": key},
			)
		}
	}

	return nil
}

// Compile-time interface check
var _ repository.SecretQueryRepository = (*SQLiteSecretRepository)(nil)
var _ repository.SecretCommandRepository = (*SQLiteSecretRepository)(nil)
