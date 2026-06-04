package repository

import (
	"api-client/internal/domain/model"
	"context"
)

// EnvironmentCommandRepository は環境の書き込み専用リポジトリインターフェース
type EnvironmentCommandRepository interface {
	// Save は環境を保存する（作成または更新）
	Save(ctx context.Context, env *model.Environment) error

	// Delete は指定された ID の環境を削除する
	Delete(ctx context.Context, id string) error

	// SetActive は指定された ID の環境をアクティブにする
	SetActive(ctx context.Context, id string) error
}
