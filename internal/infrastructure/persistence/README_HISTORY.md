# 履歴管理リポジトリ実装

## 概要

`sqlite_history_repo.go` は、リクエスト履歴の永続化を担当するリポジトリ実装である。
SQLite データベースを使用し、履歴エントリの保存、取得、削除を行う。

## 実装内容

### インターフェース

以下の2つのリポジトリインターフェースを実装している：

1. **HistoryQueryRepository**: 読み取り専用操作
   - `FindByID`: ID による履歴エントリの取得
   - `List`: 履歴一覧の取得（降順、ページネーション）
   - `Count`: 履歴の総件数を取得

2. **HistoryCommandRepository**: 書き込み操作
   - `Save`: 履歴エントリの保存
   - `DeleteOldest`: 古い履歴の削除（保持上限の維持）

### 主要機能

1. **JSON カラム格納**
   - リクエストヘッダー、レスポンスヘッダー、テスト結果を JSON 形式で格納
   - `encoding/json` を使用したシリアライズ・デシリアライズ

2. **タイムスタンプ降順ソート**
   - 履歴一覧取得時は常にタイムスタンプの降順（最新が先頭）
   - インデックス `idx_histories_timestamp` により高速化

3. **オフセットページネーション**
   - デフォルト50件の制限
   - `LIMIT` と `OFFSET` による効率的なページング

4. **保持上限10,000件の自動削除**
   - `DeleteOldest` メソッドで最古のエントリから削除
   - データベース容量を制限内に保つ

5. **テストサマリー生成**
   - 一覧取得時に "3/5" 形式のサマリーを自動生成
   - テスト結果がない場合は空文字列

## データベーススキーマ

```sql
CREATE TABLE IF NOT EXISTS histories (
    id          TEXT PRIMARY KEY,
    method      TEXT NOT NULL,
    url         TEXT NOT NULL,
    req_headers TEXT NOT NULL,  -- JSON
    req_body    TEXT,
    status_code INTEGER NOT NULL,
    res_headers TEXT NOT NULL,  -- JSON
    res_body    TEXT,
    duration_ms INTEGER NOT NULL,
    test_result TEXT,           -- JSON (nullable)
    timestamp   TEXT NOT NULL   -- ISO 8601
);

CREATE INDEX IF NOT EXISTS idx_histories_timestamp ON histories(timestamp DESC);
```

## テスト

### プロパティベーステスト

以下のプロパティが検証されている：

1. **Property 20: 履歴保存・取得のラウンドトリップ**
   - 任意の有効な HistoryEntry を保存後に取得すると元のエントリと等価
   - 100回の反復テストで検証

2. **Property 21: 履歴のタイムスタンプ降順**
   - 任意の履歴エントリ群を保存後、一覧取得結果はタイムスタンプ降順
   - 50件のエントリで検証

3. **Property 22: 履歴の保持上限**
   - 任意の件数を保存後、データベース内の件数は常に10,000件以下
   - 超過分は最古のエントリから削除される
   - 複数のシナリオ（50件、100件、150件、500件、1000件）で検証

### ユニットテスト

- 基本的な保存・取得操作
- 存在しない ID での取得エラー
- デフォルト制限での一覧取得
- ページネーション動作
- 件数カウント
- 削除不要ケースの動作
- テストサマリー生成
- テスト結果なしのケース

## 使用例

```go
// リポジトリの初期化
db := conn.DB()
repo := NewSQLiteHistoryRepository(db)

// 履歴エントリの保存
entry := &model.HistoryEntry{
    ID: "hist-001",
    Request: model.HistoryRequest{
        Method: model.MethodPOST,
        URL:    "https://api.example.com/users",
        Headers: []model.KeyValue{
            {Key: "Content-Type", Value: "application/json", Enabled: true},
        },
        Body: `{"name":"test"}`,
    },
    Response: model.HistoryResponse{
        StatusCode: 201,
        Headers: []model.KeyValue{
            {Key: "Content-Type", Value: "application/json", Enabled: true},
        },
        Body:       `{"id":"1","name":"test"}`,
        DurationMs: 150,
    },
    Timestamp: time.Now(),
}
err := repo.Save(ctx, entry)

// 履歴の取得
retrieved, err := repo.FindByID(ctx, "hist-001")

// 履歴一覧の取得（最新50件）
summaries, err := repo.List(ctx, 0, 50)

// 古い履歴の削除（10,000件を保持）
err := repo.DeleteOldest(ctx, 10000)
```

## エラーハンドリング

以下のエラーコードが返される可能性がある：

- `ErrNodeNotFound`: 指定された ID の履歴エントリが見つからない
- `ErrDBConnection`: データベース接続エラー
- `ErrJSONParse`: JSON のシリアライズ・デシリアライズエラー

## パフォーマンス

- インデックス `idx_histories_timestamp` により、降順ソートが高速化されている
- ページネーションにより、大量の履歴があっても効率的に取得可能
- `DeleteOldest` は `LIMIT -1 OFFSET ?` を使用して効率的に削除
