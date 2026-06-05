package command

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"api-client/internal/pkg/uuid"
	"context"
	"time"
)

// HistoryCommands は履歴関連のコマンドを提供する
type HistoryCommands struct {
	historyRepo repository.HistoryCommandRepository
}

// NewHistoryCommands は新しい HistoryCommands を生成する
func NewHistoryCommands(historyRepo repository.HistoryCommandRepository) *HistoryCommands {
	return &HistoryCommands{
		historyRepo: historyRepo,
	}
}

// SaveHistoryEntryInput は SaveHistoryEntry の入力パラメータ
type SaveHistoryEntryInput struct {
	Request    model.HistoryRequest  `json:"request"`
	Response   model.HistoryResponse `json:"response"`
	TestResult *model.TestResult     `json:"testResult"`
}

// SaveHistoryEntryOutput は SaveHistoryEntry の出力
type SaveHistoryEntryOutput struct {
	HistoryID string          `json:"historyId"`
	Error     *model.AppError `json:"error,omitempty"`
}

// SaveHistoryEntry は履歴エントリを保存する
func (c *HistoryCommands) SaveHistoryEntry(ctx context.Context, input SaveHistoryEntryInput) SaveHistoryEntryOutput {
	// 履歴 ID を生成
	historyID, err := uuid.New()
	if err != nil {
		return SaveHistoryEntryOutput{
			Error: model.NewAppError(
				model.ErrLimitExceeded,
				"failed to generate history ID",
				err,
			),
		}
	}

	// 履歴エントリを作成
	entry := &model.HistoryEntry{
		ID:         historyID,
		Request:    input.Request,
		Response:   input.Response,
		TestResult: input.TestResult,
		Timestamp:  time.Now(),
	}

	// 履歴を保存
	if saveErr := c.historyRepo.Save(ctx, entry); saveErr != nil {
		return SaveHistoryEntryOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save history entry",
				saveErr,
			),
		}
	}

	// 履歴の上限チェック（10,000件）
	if deleteErr := c.historyRepo.DeleteOldest(ctx, 10000); deleteErr != nil {
		// エラーは無視（保存自体は成功しているため）
	}

	return SaveHistoryEntryOutput{
		HistoryID: historyID,
	}
}
