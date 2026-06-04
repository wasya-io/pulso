package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// CollectionQueryRepository はコレクションの読み取り専用リポジトリインターフェース
type CollectionQueryRepository interface {
	// FindByID は指定された ID のコレクションを取得する
	FindByID(ctx context.Context, id string) (*model.Collection, error)

	// ListAll は全てのコレクションのサマリーを取得する
	ListAll(ctx context.Context) ([]CollectionSummary, error)
}

// CollectionSummary はコレクション一覧表示用のサマリー情報
type CollectionSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	NodeCount int    `json:"nodeCount"`
}
