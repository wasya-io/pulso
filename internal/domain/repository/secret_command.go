package repository

import "context"

// SecretCommandRepository はシークレット変数の書き込み専用リポジトリインターフェース
type SecretCommandRepository interface {
	// SaveSecret はシークレット変数を保存する
	SaveSecret(ctx context.Context, envID string, key string, value string) error

	// DeleteSecret は指定されたシークレット変数を削除する
	DeleteSecret(ctx context.Context, envID string, key string) error
}
