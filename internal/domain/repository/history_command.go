package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// HistoryCommandRepository は履歴の書き込み専用リポジトリインターフェース
type HistoryCommandRepository interface {
	// Save は履歴エントリを保存する
	Save(ctx context.Context, entry *model.HistoryEntry) error

	// DeleteOldest は古い履歴を削除し、指定された件数のみを保持する
	DeleteOldest(ctx context.Context, keepCount int) error
}
