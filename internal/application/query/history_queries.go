package query

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
)

// HistoryQueries は履歴関連のクエリを提供する
type HistoryQueries struct {
	historyRepo repository.HistoryQueryRepository
}

// NewHistoryQueries は新しい HistoryQueries を生成する
func NewHistoryQueries(historyRepo repository.HistoryQueryRepository) *HistoryQueries {
	return &HistoryQueries{
		historyRepo: historyRepo,
	}
}

// GetHistoryEntryInput は GetHistoryEntry の入力パラメータ
type GetHistoryEntryInput struct {
	HistoryID string `json:"historyId"`
}

// GetHistoryEntryOutput は GetHistoryEntry の出力
type GetHistoryEntryOutput struct {
	Entry *model.HistoryEntry `json:"entry"`
	Error *model.AppError     `json:"error,omitempty"`
}

// GetHistoryEntry は指定された ID の履歴エントリを取得する
func (q *HistoryQueries) GetHistoryEntry(ctx context.Context, input GetHistoryEntryInput) GetHistoryEntryOutput {
	entry, err := q.historyRepo.FindByID(ctx, input.HistoryID)
	if err != nil {
		return GetHistoryEntryOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"history entry not found",
				map[string]string{"historyId": input.HistoryID},
			),
		}
	}

	return GetHistoryEntryOutput{
		Entry: entry,
	}
}

// ListHistoryInput は ListHistory の入力パラメータ
type ListHistoryInput struct {
	Offset int `json:"offset"` // デフォルト: 0
	Limit  int `json:"limit"`  // デフォルト: 50
}

// ListHistoryOutput は ListHistory の出力
type ListHistoryOutput struct {
	Entries    []model.HistorySummary `json:"entries"`
	TotalCount int                    `json:"totalCount"`
	Error      *model.AppError        `json:"error,omitempty"`
}

// ListHistory は履歴一覧を取得する（降順、ページネーション）
func (q *HistoryQueries) ListHistory(ctx context.Context, input ListHistoryInput) ListHistoryOutput {
	// デフォルト値を設定
	offset := input.Offset
	if offset < 0 {
		offset = 0
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 50
	}

	// 履歴一覧を取得
	entries, err := q.historyRepo.List(ctx, offset, limit)
	if err != nil {
		return ListHistoryOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to list history",
				err,
			),
		}
	}

	// 総件数を取得
	totalCount, countErr := q.historyRepo.Count(ctx)
	if countErr != nil {
		return ListHistoryOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to count history",
				countErr,
			),
		}
	}

	return ListHistoryOutput{
		Entries:    entries,
		TotalCount: totalCount,
	}
}
