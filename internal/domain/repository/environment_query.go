package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// EnvironmentQueryRepository は環境の読み取り専用リポジトリインターフェース
type EnvironmentQueryRepository interface {
	// FindByID は指定された ID の環境を取得する
	FindByID(ctx context.Context, id string) (*model.Environment, error)

	// ListAll は全ての環境のサマリーを取得する
	ListAll(ctx context.Context) ([]EnvironmentSummary, error)

	// GetActiveEnvironment は現在アクティブな環境を取得する
	GetActiveEnvironment(ctx context.Context) (*model.Environment, error)
}

// EnvironmentSummary は環境一覧表示用のサマリー情報
type EnvironmentSummary struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"isActive"`
}
