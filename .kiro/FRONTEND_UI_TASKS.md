# API Client フロントエンド UI 実装タスク

**作成日**: 2026-06-05  
**目的**: バックエンドで実装済みの全機能をフロントエンド UI として完成させる

---

## 📊 実装状況サマリー

| カテゴリ | 完了 | 未完了 | 進捗率 |
|---------|------|--------|--------|
| コレクション管理 | 4 | 2 | 67% |
| リクエストエディタ | 1 | 7 | 13% |
| 環境変数管理 | 0 | 6 | 0% |
| 履歴表示 | 0 | 3 | 0% |
| コレクションランナー | 0 | 3 | 0% |
| **合計** | **5** | **21** | **19%** |

---

## 1. コレクション管理 UI

### ✅ 完了

- [x] 1-1. コレクション一覧表示
- [x] 1-2. コレクション作成
- [x] 1-3. コレクション削除
- [x] 1-4. フォルダ作成（ルート + サブフォルダ）

### 🔲 未完了

- [ ] 1-5. ノードの移動（ドラッグ＆ドロップ）
  - API: `CollectionHandler.MoveNode(collectionID, nodeID, newParentID)`
  - 説明: フォルダやリクエストを別のフォルダに移動
  
- [ ] 1-6. ノードの並び替え
  - API: `CollectionHandler.ReorderNodes(collectionID, parentID, nodeIDs[])`
  - 説明: 同一フォルダ内でのノードの順序変更

**実装優先度**: 中（基本機能は完了済み）

---

## 2. リクエストエディタ UI

### ✅ 完了

- [x] 2-1. 基本リクエスト送信（メソッド、URL、ボディ）

### 🔲 未完了

#### コア機能

- [ ] 2-2. Headers タブ
  - モデル: `Request.Headers []KeyValue`
  - 機能: Key-Value エディタで複数ヘッダーを追加・編集・削除
  - UI: テーブル形式、各行に Key/Value/Enabled チェックボックス
  
- [ ] 2-3. Query Params タブ
  - モデル: `Request.QueryParams []KeyValue`
  - 機能: クエリパラメータを Key-Value で管理
  - UI: Headers と同様のテーブル形式
  
- [ ] 2-4. Auth タブ
  - モデル: `Request.Auth *AuthConfig`
  - 機能: 認証方式の選択と設定
    - None: 認証なし
    - Bearer Token: トークン入力
    - Basic Auth: Username/Password 入力
  
- [ ] 2-5. リクエストの保存
  - API: `CollectionHandler.SaveRequest(input)`
  - 機能: 現在のリクエストをコレクションに保存
  - UI: 「Save」ボタン、保存先フォルダ選択

#### 高度な機能

- [ ] 2-6. Tests タブ
  - モデル: `Request.Tests []Assertion`
  - 機能: レスポンスのアサーション（ステータス、ヘッダー、JSONPath）
  - UI: テスト項目のリスト、結果表示
  
- [ ] 2-7. Pre-request タブ
  - モデル: `Request.PreRequests []PreRequestRef`
  - 機能: 事前に実行するリクエストの参照
  - UI: リクエストの選択、実行順序の表示
  
- [ ] 2-8. Extractions タブ
  - モデル: `Request.Extractions []ExtractionRule`
  - 機能: レスポンスから変数を抽出（JSONPath → 変数）
  - UI: 抽出ルールのリスト、スコープ選択

#### 補助機能

- [ ] 2-9. curl コマンド生成
  - API: `RequestHandler.GenerateCurl(input)`
  - 機能: 現在のリクエストを curl コマンドとして出力
  - UI: 「Copy as curl」ボタン、コマンドのコピー

**実装優先度**: 高（コア機能優先、高度な機能は後回し可）

---

## 3. 環境変数管理 UI

### 🔲 未完了

- [ ] 3-1. 環境一覧表示
  - API: `EnvironmentHandler.ListEnvironments()`
  - UI: サイドバーまたはドロップダウン
  
- [ ] 3-2. アクティブ環境の表示と切り替え
  - API: `EnvironmentHandler.GetActiveEnvironment()`, `SetActiveEnvironment(id)`
  - UI: ヘッダーのドロップダウンで選択
  
- [ ] 3-3. 環境の作成
  - API: `EnvironmentHandler.CreateEnvironment(input)`
  - UI: モーダルで環境名と変数を入力
  
- [ ] 3-4. 環境の編集
  - API: `EnvironmentHandler.UpdateEnvironment(input)`
  - UI: 変数の追加・編集・削除（Key-Value テーブル）
  
- [ ] 3-5. 環境の削除
  - API: `EnvironmentHandler.DeleteEnvironment(id)`
  - UI: 削除ボタン + 確認ダイアログ
  
- [ ] 3-6. Secret 変数のマスク表示
  - モデル: `Variable.IsSecret bool`
  - 機能: Secret 変数を `•••••` で表示、編集時のみ入力可能
  - UI: パスワードフィールド形式

**実装優先度**: 高（変数解決機能の基盤）

---

## 4. 履歴表示 UI

### 🔲 未完了

- [ ] 4-1. 履歴一覧表示
  - API: `HistoryHandler.ListHistory(offset, limit)`
  - UI: サイドパネルまたはモーダル、ページネーション対応
  - 表示内容: メソッド、URL、ステータスコード、実行時間、テスト結果
  
- [ ] 4-2. 履歴の詳細表示
  - API: `HistoryHandler.GetHistoryEntry(historyID)`
  - UI: 詳細モーダル、リクエスト/レスポンス/テスト結果を表示
  
- [ ] 4-3. 履歴からのリクエスト再実行
  - 機能: 履歴エントリを選択して再実行
  - UI: 「Re-run」ボタン

**実装優先度**: 中（デバッグに便利だが必須ではない）

---

## 5. コレクションランナー UI

### 🔲 未完了

- [ ] 5-1. ランナー実行パネル
  - API: `RunnerHandler.RunCollection(input)`
  - UI: コレクション/フォルダ選択、「Run」ボタン
  - オプション: `StopOnError` チェックボックス
  
- [ ] 5-2. 実行中のプログレス表示
  - 機能: リアルタイムで実行状況を表示
  - UI: プログレスバー、現在実行中のリクエスト、成功/失敗カウント
  
- [ ] 5-3. 実行結果サマリー
  - 機能: 全リクエストの実行結果を表示
  - UI: 結果一覧、各リクエストの詳細（ステータス、時間、テスト結果）

**実装優先度**: 中（自動化・テストに便利）

---

## 6. 変数とスコープの可視化

### 🔲 未完了（将来的な拡張）

- [ ] 6-1. 変数の可視化
  - API: `EnvironmentHandler.ListVariablesForScope(input)`
  - UI: 現在のスコープで利用可能な変数を表示
  - 表示内容: 変数名、値、スコープ（Environment/Collection/Folder/Request）
  
- [ ] 6-2. 変数の自動補完
  - 機能: URL やヘッダーの入力時に `{{変数名}}` を自動補完
  - UI: ドロップダウンで候補を表示

**実装優先度**: 低（UX 向上だが必須ではない）

---

## 実装順序の推奨

### フェーズ1: コア機能（完了）
- ✅ コレクション管理の基本（作成、削除、フォルダ）

### フェーズ2: リクエストエディタの拡張
1. Headers タブ (2-2)
2. Query Params タブ (2-3)
3. Auth タブ (2-4)
4. リクエストの保存 (2-5)

### フェーズ3: 環境変数管理
1. 環境一覧とアクティブ環境の切り替え (3-1, 3-2)
2. 環境の作成・編集・削除 (3-3, 3-4, 3-5)
3. Secret 変数のマスク (3-6)

### フェーズ4: 履歴とランナー
1. 履歴一覧と詳細表示 (4-1, 4-2)
2. コレクションランナー (5-1, 5-2, 5-3)

### フェーズ5: 高度な機能
1. Tests タブ (2-6)
2. Pre-request タブ (2-7)
3. Extractions タブ (2-8)
4. ノードの移動・並び替え (1-5, 1-6)

---

## 技術的な注意事項

### Wails 固有の制約
- `alert()` / `confirm()` は動作しない → カスタムダイアログコンポーネントを使用
- JSON フィールド名の大文字・小文字に注意（`id`/`ID`, `name`/`Name` の両方に対応）
- `[]byte` は `string` フィールドを追加する（`BodyString` の例）

### UI コンポーネントの再利用
- ConfirmDialog: 削除確認などに使用
- Modal: 各種モーダルの基底
- Button, Input: 共通コンポーネント
- KeyValueEditor: Headers/QueryParams/Variables で共通化可能

### 状態管理
- 既存の Store（`collectionStore`, `environmentStore`, `historyStore`）を活用
- 新規機能は `requestStore` を拡張または新規 Store を作成

---

## 参考ドキュメント

- `NEXT_STEPS.md` - 全体的な実装ガイド
- `wails-gotchas.md` - Wails 開発の落とし穴と解決策
- `architecture.md` - アーキテクチャ方針
- `frontend/wailsjs/go/models.ts` - Go 構造体の TypeScript 型定義

---

**最終更新**: 2026-06-05
