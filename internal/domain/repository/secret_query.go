package repository

import "context"

// SecretQueryRepository はシークレット変数の読み取り専用リポジトリインターフェース
type SecretQueryRepository interface {
	// GetSecret は指定された環境 ID とキー名のシークレット変数を取得する
	GetSecret(ctx context.Context, envID string, key string) (string, error)

	// ListSecrets は指定された環境 ID のすべてのシークレット変数を取得する
	ListSecrets(ctx context.Context, envID string) (map[string]string, error)
}
