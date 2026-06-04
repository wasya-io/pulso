package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// CollectionCommandRepository はコレクションの書き込み専用リポジトリインターフェース
type CollectionCommandRepository interface {
	// Save はコレクションを保存する（作成または更新）
	Save(ctx context.Context, collection *model.Collection) error

	// Delete は指定された ID のコレクションを削除する
	Delete(ctx context.Context, id string) error
}
