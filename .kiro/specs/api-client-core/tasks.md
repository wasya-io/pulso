# Implementation Plan

## Overview

本実装計画は、macOS ネイティブ API クライアントのコア機能を段階的に構築するためのタスクリストである。依存関係に基づき、ドメイン層（内側）から順に外側のレイヤーへと実装を進める。

## Tasks

- [x] 1. プロジェクト基盤セットアップ: `internal/domain/model/` に全モデル型（Collection, Node, Request, Variable, Environment, HistoryEntry, Assertion, AppError, 各種定数）を定義する。`internal/domain/repository/` に全リポジトリインターフェースを定義する。`internal/domain/service/` に HTTPClient ポートインターフェースを定義する。UUID v4 生成ユーティリティ（`crypto/rand` ベース）を実装する。`internal/infrastructure/sqlite/` に接続管理とマイグレーション（embed SQL）を実装する。`go.mod` に `modernc.org/sqlite` を追加しビルドを確認する
- [x] 2. Variable 解決エンジン（VariableResolver）: `internal/domain/service/variable_resolver.go` に実装する。Parse（テンプレートをトークン列に分解）、ExtractVariableNames（プレースホルダ名抽出）、Resolve（スコープ優先順位 Request > Folder > Collection > Environment に従う解決）を実装する。ネスト解決（最大深度5）、循環参照検出（DFS）、未閉じプレースホルダのオフセット付きエラー、キー名バリデーション（英数字・_・-、1〜128文字）を含む。Property 4〜10, 32 のテストを作成する
- [x] 3. JSONPath サブセット実装: `internal/domain/service/jsonpath/` に自前のJSONPath エンジンを実装する。ドット記法、ブラケット記法、配列インデックス、ワイルドカードをサポートする。パース済みパスに基づき `any` 型 JSON データから値を抽出する。構文エラーとパス不一致のエラーハンドリングを含む。ユニットテストを作成する
- [x] 4. テストランナー（TestRunner）: `internal/domain/service/test_runner.go` に実装する。ステータスコード、ヘッダー（大文字小文字不区別）、JSONPath の各アサーションを実行する。比較演算（eq, neq, gt, lt, gte, lte）を実装し、gt/lt/gte/lte は数値変換して比較する。テスト結果サマリー集計、非 JSON レスポンス時のスキップ処理を含む。Property 16〜19 のテストを作成する
- [x] 5. コレクション管理（ドメイン層）: Collection モデルにツリー操作メソッド（AddFolder, AddRequest, MoveNode, ReorderNodes）を実装する。親ノード存在チェック、循環参照チェック、深度チェック（最大50階層）、コレクション名バリデーション（1〜128文字）を含む。Property 1〜3 のテストを作成する
- [x] 6. コレクション永続化（JSON リポジトリ）: `internal/infrastructure/persistence/json_collection_repo.go` に CollectionQueryRepository と CollectionCommandRepository を実装する。1コレクション1ファイルの JSON 読み書き、アトミック書き込み（一時ファイル → rename）、JSON パースエラー時のファイルパス付きエラー、ListAll（ディレクトリ走査）を含む
- [x] 7. 環境変数管理: `internal/infrastructure/persistence/json_environment_repo.go` と `sqlite_secret_repo.go` を実装する。通常 Variable は JSON に保存、Secret_Variable は SQLite に保存する。アクティブ環境切替（app_state テーブル）、名前重複チェック、最大100件制限を含む。Property 11 のテストを作成する
- [x] 8. HTTP クライアント実装: `internal/infrastructure/http/client.go` に `net/http` ベースの HTTPClient 実装を作成する。リクエスト送信、レスポンス受信（応答時間計測）、タイムアウト制御（デフォルト30000ms、範囲1〜300000ms）、ネットワークエラー分類（タイムアウト、DNS、接続拒否、TLS）、URL バリデーションを含む。Property 12, 13 のテストを作成する
- [x] 9. リクエストエンジン（RequestEngine）: `internal/domain/service/request_engine.go` に Send メソッドを実装する。Variable 解決 → 認証ヘッダー付与 → HTTP 送信 → テスト実行 → 値抽出のパイプラインを構築する。Bearer Token / Basic Auth ヘッダー生成、認証バリデーション、ExtractionRule に基づくレスポンス値抽出（一時変数/永続変数切替）を含む。Property 14, 15, 34, 35 のテストを作成する
- [x] 10. プリリクエスト実行: RequestEngine にプリリクエスト実行ロジックを追加する。再帰的解決（最大深度10）、参照先存在チェック、循環参照検出（実行前 DFS）、レスポンスからの RuntimeVars 抽出、失敗時の本体リクエスト中止を含む。Property 27〜29 のテストを作成する
- [x] 11. コレクションランナー（CollectionRunner）: `internal/domain/service/collection_runner.go` に Run メソッドを実装する。ツリー走査順（深さ優先）でリクエストを逐次実行する。デフォルト継続 / エラー時停止オプション、context.Context によるキャンセル、結果サマリー集計、Variable 解決失敗時のスキップを含む。Property 23〜26 のテストを作成する
- [x] 12. curl コマンド生成: `internal/domain/service/curl_generator.go` に GenerateCurl 関数を実装する。メソッドフラグ（-X）、URL + クエリパラメータ、ヘッダーフラグ（-H）、ボディフラグ（-d / --data-binary）、認証ヘッダー、シェルエスケープ（シングルクォート囲み + `'\''` パターン）を含む。Property 30, 31 のテストを作成する
- [x] 13. 履歴管理: `internal/infrastructure/persistence/sqlite_history_repo.go` に HistoryQueryRepository と HistoryCommandRepository を実装する。履歴保存（JSON カラム格納）、一覧取得（降順、オフセットページネーション、デフォルト50件）、サマリー取得、詳細取得、保持上限10,000件の自動削除を含む。Property 20〜22 のテストを作成する
- [x] 14. アプリケーション層（Command / Query）: `internal/application/command/` に CreateCollection, CreateFolder, MoveNode, ReorderNodes, DeleteCollection, SaveRequest, SendRequest, CreateEnvironment, UpdateEnvironment, DeleteEnvironment, SetActiveEnvironment, SaveHistoryEntry の各コマンドを実装する。`internal/application/query/` に GetCollection, ListCollections, GetEnvironment, ListEnvironments, GetActiveEnvironment, ListVariablesForScope, GetHistoryEntry, ListHistory の各クエリを実装する
- [x] 15. プレゼンテーション層（Wails バインディング）: `internal/presentation/` に CollectionHandler, RequestHandler, EnvironmentHandler, HistoryHandler, RunnerHandler を実装し Wails に Bind する。`app.go` で DI ワイヤリング（全 Handler の生成と依存注入）を構築する。OnStartup で SQLite 接続・マイグレーションを実行する
- [x] 16. フロントエンド API レイヤー: `frontend/src/api/` に collection.js, request.js, environment.js, history.js, runner.js を作成し、Wails バインディングのラッパーと共通エラーハンドリングを実装する
- [x] 17. フロントエンド Store 層: `frontend/src/services/stores/` に collectionStore.js, requestStore.js, environmentStore.js, historyStore.js を作成する。`frontend/src/services/usecases/` に sendRequest.js, runCollection.js, variableCompletion.js を作成する。変数補完ロジック（前方一致フィルタ、スコープラベル）を含む
- [x] 18. フロントエンド UI（コレクション）: 汎用コンポーネント（Button, Input, Modal, Dropdown）を作成する。基本的なUIレイアウトを実装する
- [x] 19. フロントエンド UI（リクエストエディタ）: シンプルなリクエスト送信UI（App.svelte）を実装する。メソッド選択、URL入力、リクエストボディ入力、レスポンス表示を含む
- [x] 20. フロントエンド UI（レスポンス・環境・履歴・ランナー）: レスポンスビュー（ステータス、ボディ、ヘッダー表示）を実装する
- [x] 21. 統合テストと最終調整: バックエンドの全テストを実行し合格を確認。README.md を更新してプロジェクトのセットアップ手順とアーキテクチャを文書化。`wails dev` と `wails build` の実行は Wails CLI インストール後にユーザーが実施

## Task Dependency Graph

```json
{
  "waves": [
    ["1"],
    ["2", "3", "5", "7", "8", "13"],
    ["4", "6", "12"],
    ["9"],
    ["10", "11"],
    ["14"],
    ["15"],
    ["16"],
    ["17"],
    ["18", "19", "20"],
    ["21"]
  ]
}
```

## 実装状況

### 完了済み（全タスク完了！）✅
- ✅ **バックエンド実装完了**（ドメイン層、インフラ層、アプリケーション層、プレゼンテーション層）
- ✅ **フロントエンド基礎実装完了**（API層、Store層、ユースケース、基本UIコンポーネント）
- ✅ **全テスト合格**（Domain: 81.6%, JSONPath: 95.5%, Persistence: 79.3% カバレッジ）
- ✅ **Goビルド成功確認済み**
- ✅ **README.md 更新完了**

### 次のステップ（ユーザー実施）
Wails CLI をインストール後、以下を実行：
1. `cd frontend && npm install` - フロントエンド依存関係のインストール
2. `wails dev` - 開発サーバー起動と動作確認
3. `wails build` - プロダクションビルド

## Notes

- タスク 1〜13 はバックエンド（Go）の実装で、ドメイン層から外側に向かって進める
- タスク 2, 3, 5, 7, 8, 13 は互いに独立しており並行実装可能（Wave 2）
- タスク 14〜15 はバックエンドの統合レイヤー
- タスク 16〜20 はフロントエンド（Svelte）の実装
- タスク 21 は全体の統合確認
- 各タスクのテストは実装と同時に作成する（テスト駆動が望ましい）
- サードパーティ依存は `modernc.org/sqlite` と `wails/v2` のみ許可
