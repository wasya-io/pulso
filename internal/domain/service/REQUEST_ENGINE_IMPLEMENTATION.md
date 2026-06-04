# RequestEngine 実装完了

## 実装概要

Task 9: リクエストエンジン（RequestEngine）の実装を完了しました。

### 実装内容

#### 1. RequestEngine の Send メソッド

`internal/domain/service/request_engine.go` に以下の機能を実装:

- **Variable 解決**: VariableResolver を使用して URL、ヘッダー、ボディ、認証情報内のプレースホルダを解決
- **認証ヘッダー付与**:
  - Bearer Token: `Authorization: Bearer <token>` ヘッダーを生成
  - Basic Auth: `Authorization: Basic <base64(username:password)>` ヘッダーを生成
- **認証バリデーション**:
  - Bearer Token が空の場合はエラー (ErrEmptyToken)
  - Basic Auth のユーザー名またはパスワードが空の場合はエラー (ErrEmptyCredentials)
- **HTTP 送信**: HTTPClient インターフェースを使用してリクエストを送信
- **テスト実行**: TestRunner を使用してレスポンスに対するアサーションを実行
- **値抽出**: ExtractionRule に基づいてレスポンスボディから値を抽出
  - JSONPath で値を抽出
  - スカラー値（文字列、数値、真偽値、null）は文字列に変換
  - 配列・オブジェクトは JSON 文字列に変換
  - パス不一致の場合はスキップ（既存変数は変更しない）

#### 2. プロパティテストの実装

`internal/domain/service/request_engine_test.go` に以下のプロパティテストを作成:

- **Property 14: Bearer Token ヘッダー生成**
  - 任意のトークン文字列に対して `Bearer <token>` 形式のヘッダーを生成
  - 7つのテストケース（通常、長いトークン、特殊文字、スペース、Unicode、単一文字、数値）

- **Property 15: Basic Auth ヘッダー生成（Base64 ラウンドトリップ）**
  - 任意のユーザー名・パスワードに対して Base64 エンコードされた認証ヘッダーを生成
  - デコード後に元の `username:password` 形式に戻ることを確認
  - 10のテストケース（通常、特殊文字、Unicode、コロン含む、長い認証情報）

- **Property 34: 抽出ルール実行時の JSON 値型変換**
  - スカラー値（string, number, boolean, null）は文字列に変換
  - 配列・オブジェクトは JSON 文字列に変換
  - 12のテストケース（各型、ネスト、配列要素）

- **Property 35: 抽出ルールのパス不一致時の既存値保持**
  - JSONPath が一致しない場合、抽出はスキップされる
  - 既存の同名変数は変更されない（Value フィールドが空のまま）
  - 6つのテストケース（存在しないフィールド、配列範囲外、型不一致）

#### 3. 追加テスト

以下の追加テストも実装:

- **認証バリデーション**: 空のトークン・認証情報でエラーが返されることを確認
- **URL バリデーション**: 有効・無効な URL の検証
- **Variable 解決**: URL 内のプレースホルダが正しく解決されることを確認

### テスト結果

すべてのテストが PASS:

```
=== RUN   TestProperty14_BearerTokenHeaderGeneration
--- PASS: TestProperty14_BearerTokenHeaderGeneration (0.00s)

=== RUN   TestProperty15_BasicAuthHeaderGeneration
--- PASS: TestProperty15_BasicAuthHeaderGeneration (0.00s)

=== RUN   TestProperty34_ExtractionJSONValueTypeConversion
--- PASS: TestProperty34_ExtractionJSONValueTypeConversion (0.00s)

=== RUN   TestProperty35_ExtractionPathNotFoundPreservesExistingValue
--- PASS: TestProperty35_ExtractionPathNotFoundPreservesExistingValue (0.00s)
```

### ファイル構成

```
internal/domain/service/
├── request_engine.go           # RequestEngine 実装
└── request_engine_test.go      # プロパティテストを含む包括的なテスト
```

### 依存コンポーネント

- ✅ VariableResolver (Task 2)
- ✅ TestRunner (Task 4)
- ✅ JSONPath (Task 3)
- ✅ HTTPClient Interface

### 次のステップ

Task 10: プリリクエスト実行の実装に進むことができます。

## 設計判断

### 1. 認証ヘッダー生成

- Bearer Token: シンプルに `"Bearer " + token` の形式
- Basic Auth: 標準ライブラリの `encoding/base64` を使用
- Variable 解決後に認証情報を処理することで、プレースホルダをサポート

### 2. 値抽出

- JSONPath で抽出した値の型変換は TestRunner と同じロジックを共有
- パス不一致時は Value を空文字列のままにすることで、既存変数が変更されないことを保証
- ExtractionStatus で成功・スキップを明確に区別

### 3. エラーハンドリング

- 認証バリデーションは Send 実行前に行う（早期エラー検出）
- Variable 解決失敗は即座にエラーを返す
- HTTP エラーは classifyHTTPError で分類（将来的に詳細なエラーコードを追加予定）

### 4. テスト戦略

- MockHTTPClient を使用して HTTP 通信を隔離
- プロパティテストでは境界値と特殊ケースを網羅
- ラウンドトリップテスト（Base64 エンコード・デコード）で正確性を保証
