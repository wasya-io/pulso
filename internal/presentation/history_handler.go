package presentation

import (
	"api-client/internal/application/query"
	"context"
	"log"
)

// HistoryHandler は履歴関連の Wails バインディングを提供する
type HistoryHandler struct {
	queries *query.HistoryQueries
}

// NewHistoryHandler は新しい HistoryHandler を生成する
func NewHistoryHandler(queries *query.HistoryQueries) *HistoryHandler {
	return &HistoryHandler{
		queries: queries,
	}
}

// GetHistoryEntry は履歴エントリを取得する
func (h *HistoryHandler) GetHistoryEntry(historyID string) query.GetHistoryEntryOutput {
	return h.queries.GetHistoryEntry(context.Background(), query.GetHistoryEntryInput{
		HistoryID: historyID,
	})
}

// ListHistory は履歴一覧を取得する
func (h *HistoryHandler) ListHistory(offset int, limit int) query.ListHistoryOutput {
	log.Printf("[HistoryHandler] ListHistory called: offset=%d, limit=%d", offset, limit)
	result := h.queries.ListHistory(context.Background(), query.ListHistoryInput{
		Offset: offset,
		Limit:  limit,
	})
	log.Printf("[HistoryHandler] ListHistory returned: entries=%d, totalCount=%d", len(result.Entries), result.TotalCount)
	return result
}
