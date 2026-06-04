# HTTP クライアント実装

本パッケージは `net/http` 標準ライブラリをベースとした HTTPClient インターフェースの実装を提供する。

## 概要

`Client` 構造体は `domain/service.HTTPClient` インターフェースを実装し、以下の機能を提供する：

- HTTP リクエストの送信とレスポンスの受信
- 応答時間の自動計測（ミリ秒単位）
- タイムアウト制御（デフォルト 30000ms、設定可能範囲 1〜300000ms）
- URL バリデーション（スキーム http/https、ホスト名必須）
- ネットワークエラーの自動分類
  - タイムアウト
  - DNS 解決失敗
  - 接続拒否
  - TLS ハンドシェイク失敗

## 使用例

```go
import (
    "context"
    "api-client/internal/domain/service"
    httpinfra "api-client/internal/infrastructure/http"
)

// クライアントの生成
client := httpinfra.NewClient()

// リクエストの作成
req := &service.HTTPRequest{
    Method:    "GET",
    URL:       "https://api.example.com/v1/users",
    Headers:   map[string]string{
        "Content-Type": "application/json",
        "Authorization": "Bearer token123",
    },
    Body:      []byte(`{"query":"test"}`),
    TimeoutMs: 5000, // 5秒
}

// リクエストの送信
ctx := context.Background()
resp, err := client.Do(ctx, req)
if err != nil {
    // エラーハンドリング
    if appErr, ok := err.(*model.AppError); ok {
        switch appErr.Code {
        case model.ErrTimeout:
            // タイムアウト処理
        case model.ErrDNSResolution:
            // DNS エラー処理
        case model.ErrConnectionRefused:
            // 接続拒否処理
        case model.ErrTLSHandshake:
            // TLS エラー処理
        }
    }
    return err
}

// レスポンスの利用
fmt.Printf("Status: %d\n", resp.StatusCode)
fmt.Printf("Duration: %dms\n", resp.DurationMs)
fmt.Printf("Body: %s\n", string(resp.Body))
```

## URL バリデーション

URL は以下の条件を満たす必要がある：

- スキームが `http` または `https` であること
- ホスト名が空でないこと

### 有効な URL の例

- `http://example.com`
- `https://api.example.com:8080`
- `https://example.com/api/v1/users?id=123`
- `http://192.168.1.1`
- `http://localhost:3000`

### 無効な URL の例

- `ftp://example.com` （スキームが http/https でない）
- `http://` （ホスト名が空）
- `example.com` （スキームがない）
- ` ` （空文字列）

## タイムアウト設定

タイムアウト値は以下の範囲で設定可能：

- **最小値**: 1 ミリ秒
- **最大値**: 300000 ミリ秒（5分）
- **デフォルト**: 30000 ミリ秒（30秒）

`TimeoutMs` が 0 の場合、デフォルト値（30000ms）が自動的に適用される。

範囲外の値を指定した場合、`ErrLimitExceeded` エラーが返される。

## エラー分類

ネットワークエラーは以下のように分類される：

| エラーコード | 説明 | 発生条件 |
|------------|------|---------|
| `ErrTimeout` | タイムアウト | 設定されたタイムアウト時間内にレスポンスが返されない |
| `ErrDNSResolution` | DNS 解決失敗 | ホスト名を IP アドレスに解決できない |
| `ErrConnectionRefused` | 接続拒否 | サーバーが接続を拒否した（ECONNREFUSED） |
| `ErrTLSHandshake` | TLS ハンドシェイク失敗 | HTTPS 接続時の TLS ネゴシエーションに失敗 |
| `ErrInvalidURL` | 無効な URL | URL のフォーマットが不正、またはバリデーションに失敗 |
| `ErrLimitExceeded` | 範囲外の値 | タイムアウト値が許可範囲外 |

## パフォーマンス最適化

`Client` は以下の最適化を行っている：

1. **HTTP クライアントのキャッシュ**: タイムアウト値ごとに `http.Client` をキャッシュし、再利用する
2. **接続プール**: `http.Transport` により接続を再利用する
   - 最大アイドル接続数: 100
   - ホストごとの最大アイドル接続数: 10
   - アイドル接続タイムアウト: 90秒
3. **Keep-Alive**: デフォルトで有効（30秒）

## テスト

本パッケージには以下のテストが含まれる：

### Property 12: URL バリデーション

任意の文字列に対して、スキームが http または https であり且つホスト名が空でない場合のみ有効な URL として受理され、それ以外は無効として拒否されることを検証する。

- ユニットテスト: 具体的な有効/無効 URL パターン
- プロパティベーステスト（PBT）: ランダムな URL 構造の生成とバリデーション（100回反復）

### Property 13: タイムアウト値バリデーション

任意の整数値に対して、1〜300000 の範囲内は有効なタイムアウト値として受理され、範囲外は拒否されることを検証する。

- ユニットテスト: 境界値を含む具体的なテストケース
- プロパティベーステスト（PBT）: ランダムな整数値の生成とバリデーション（100回反復）

### 統合テスト

- リクエスト送信の成功ケース
- タイムアウト発生ケース
- 無効な URL のエラーハンドリング
- 無効なタイムアウト値のエラーハンドリング
- POST リクエストのボディ送信

### テストの実行

```bash
# HTTP クライアントのテストのみ実行
go test -v ./internal/infrastructure/http/...

# 全テストの実行
go test ./...
```

## 設計方針

### 依存性の最小化

本実装は Go 標準ライブラリのみを使用し、サードパーティ依存を持たない：

- `net/http`: HTTP クライアント機能
- `net/url`: URL パース・バリデーション
- `context`: コンテキスト管理
- `time`: タイムアウト・応答時間計測

### インターフェース分離

`Client` は `domain/service.HTTPClient` インターフェースを実装することで、ドメイン層から独立している。これにより：

- ドメインロジックの純粋性を保つ
- テスト時のモック化が容易
- 将来的な実装の差し替えが可能

### エラーハンドリング

全てのエラーは `model.AppError` 型で返され、以下の情報を含む：

- `Code`: エラー種別を識別する列挙型
- `Message`: 人間が読めるエラーメッセージ
- `Details`: エラーの詳細情報（URL、ホスト名、タイムアウト値など）

これにより、呼び出し側で一貫したエラーハンドリングが可能になる。

## 将来の拡張

以下の機能は現時点では実装されていないが、将来的に追加可能：

- リトライ機構（指数バックオフ）
- レスポンスボディのストリーミング
- プロキシ設定
- カスタム TLS 設定
- HTTP/2 の明示的なサポート
- リクエスト/レスポンスのロギング
- メトリクス収集（リクエスト数、成功率など）

## 関連ドキュメント

- [アーキテクチャ方針](../../../.kiro/steering/architecture.md)
- [技術設計ドキュメント](../../../.kiro/specs/api-client-core/design.md)
- [要件ドキュメント](../../../.kiro/specs/api-client-core/requirements.md)
