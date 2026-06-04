package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// HistoryQueryRepository は履歴の読み取り専用リポジトリインターフェース
type HistoryQueryRepository interface {
	// FindByID は指定された ID の履歴エントリを取得する
	FindByID(ctx context.Context, id string) (*model.HistoryEntry, error)

	// List は履歴一覧を取得する（降順、ページネーション）
	List(ctx context.Context, offset int, limit int) ([]model.HistorySummary, error)

	// Count は履歴の総件数を取得する
	Count(ctx context.Context) (int, error)
}
