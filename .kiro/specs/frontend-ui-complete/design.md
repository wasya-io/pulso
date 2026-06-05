# Design: Frontend UI Complete

## Overview

API Client のフロントエンド UI を完全に実装する。バックエンド（Go + Wails）とStore層は完成済みであり、UI コンポーネントの実装が主な課題である。既存のコレクション管理 UI（2カラムレイアウト、カスタムダイアログ）をベースに、リクエストエディタ、環境変数管理、履歴表示、コレクションランナーの UI を段階的に実装する。

---

## Architecture

### システム全体の構成

```
┌─────────────────────────────────────────────────────────────┐
│                      Wails Desktop App                       │
├─────────────────────────────────────────────────────────────┤
│  Frontend (Svelte)                                           │
│  ┌───────────────┐  ┌───────────────┐  ┌─────────────────┐ │
│  │  Components   │  │   Services    │  │    API Layer    │ │
│  │   (UI層)     │→│  (Store層)   │→│ (Wails Binding) │ │
│  │               │  │               │  │                 │ │
│  │ - Collections │  │ - Stores      │  │ - request.js    │ │
│  │ - Request Ed. │  │ - UseCases    │  │ - collection.js │ │
│  │ - Environment │  │               │  │ - environment.js│ │
│  │ - History     │  │               │  │ - history.js    │ │
│  │ - Runner      │  │               │  │ - runner.js     │ │
│  └───────────────┘  └───────────────┘  └─────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│  Backend (Go)                                                │
│  Presentation → Application → Domain → Infrastructure       │
│  (Handler層)    (Command/Query)  (Model)  (HTTP/SQLite)     │
└─────────────────────────────────────────────────────────────┘
```

### フロントエンドレイヤー

- **Components**: UI表示とユーザー入力の受付（Presentational + Container）
- **Services**: 状態管理（Svelte Store）とビジネスロジック（UseCases）
- **API Layer**: Wails自動生成コード（`wailsjs/`）のラッパー、型変換とエラーハンドリング

**依存の方向**: Components → Services → API Layer（一方向）

### UI レイアウト設計

2カラムレイアウト（実装済み）にサイドバーセクションを追加して拡張する。

```
┌────────────────────────────────────────────────────────┐
│ Header: API Client                                     │
├──────────────┬─────────────────────────────────────────┤
│  Sidebar     │  Main Content                           │
│  (300px)     │  (Flex 1)                               │
│              │                                         │
│ Collections  │ Request Editor (Tabs: Body/Headers/...) │
│ Environments │ Response Viewer (Tabs: Body/Headers/...) │
│ History      │                                         │
└──────────────┴─────────────────────────────────────────┘
```

---

## Components and Interfaces

### 1. コレクション管理（実装済み ✅）

**実装済みコンポーネント**:
- `CollectionSidebar.svelte`: サイドバー本体
- `CollectionTree.svelte`: ツリー表示
- `TreeNode.svelte`: 再帰的ノード
- `CollectionModal.svelte`: コレクション作成モーダル
- `FolderModal.svelte`: フォルダ作成モーダル
- `ConfirmDialog.svelte`: カスタム確認ダイアログ

**Store**: `collectionStore.js`

### 2. リクエストエディタ（拡張必須）

**新規コンポーネント**:
- `RequestEditor.svelte`: タブコンテナ
- `HeadersTab.svelte`: Headers Key-Value エディタ
- `QueryTab.svelte`: Query Params Key-Value エディタ
- `AuthTab.svelte`: 認証設定（None/Bearer/Basic）
- `KeyValueEditor.svelte`: 汎用 Key-Value エディタ（共通化）

**Store**: `requestStore.js`

### 3. 環境変数管理（新規実装必須）

**新規コンポーネント**:
- `EnvironmentSection.svelte`: サイドバーセクション
- `EnvironmentModal.svelte`: 環境作成・編集モーダル

**Store**: `environmentStore.js`

**API**:
- `EnvironmentHandler.ListEnvironments()`
- `EnvironmentHandler.SetActiveEnvironment(id)`
- `EnvironmentHandler.CreateEnvironment(input)`
- `EnvironmentHandler.UpdateEnvironment(input)`
- `EnvironmentHandler.DeleteEnvironment(id)`

### 4. 履歴表示（新規実装必須）

**新規コンポーネント**:
- `HistorySection.svelte`: サイドバーセクション
- `HistoryModal.svelte`: 全履歴表示モーダル
- `HistoryDetailModal.svelte`: 履歴詳細表示モーダル

**Store**: `historyStore.js`

**API**:
- `HistoryHandler.ListHistory(offset, limit)`
- `HistoryHandler.GetHistoryEntry(historyID)`

### 5. コレクションランナー（新規実装必須）

**新規コンポーネント**:
- `RunnerPanel.svelte`: ランナー実行パネル
- `RunnerProgressModal.svelte`: 実行中のプログレス表示
- `RunnerResultModal.svelte`: 実行結果サマリー

**API**:
- `RunnerHandler.RunCollection(input)`

### 共通コンポーネント

**KeyValueEditor.svelte** (最重要):
- Headers, Query Params, Environment Variables で共通化
- Props: `items`, `showEnabled`, `showSecret`, `onChange`

**Modal.svelte** (実装済み):
- 全モーダルコンポーネントで再利用

**ConfirmDialog.svelte** (実装済み):
- Wails WebView 対応（`alert()` / `confirm()` 不可のため必須）

---

## Data Models

### リクエスト送信のフロー

```
User Input (Component)
    ↓
requestStore.sendRequest()
    ↓
api/request.js (sendRequestAPI)
    ↓
Wails Binding (RequestHandler.SendRequest)
    ↓
Go Backend (RequestCommands)
    ↓ (変数解決、HTTP送信、テスト実行)
Result (HTTPResponse + TestResults)
    ↓
requestStore (response 更新)
    ↓
Component (response 表示)
```

### 環境変数の適用フロー

```
User: 環境切り替え
    ↓
environmentStore.setActive(envId)
    ↓
Wails Binding (EnvironmentHandler.SetActiveEnvironment)
    ↓
Go Backend (環境をメモリに保持)

User: リクエスト送信
    ↓
Go Backend: アクティブ環境の変数を解決
    ↓
HTTP送信
```

### 主要データモデル

- **Collection**: コレクション（Nodes ツリーを含む）
- **Node**: フォルダまたはリクエスト
- **Request**: HTTP リクエスト設定（Method, URL, Headers, Body, Auth, etc.）
- **Environment**: 環境変数セット
- **HistoryEntry**: リクエスト実行履歴
- **HTTPResponse**: HTTP レスポンス（Status, Headers, Body, Duration）

---

## Correctness Properties

### Property 1: データ整合性

Store と UI の状態は常に同期される。バックエンドからのデータ取得後、Store を更新し、コンポーネントが自動的に再レンダリングされる。

### Property 2: 変数解決の正確性

環境変数は正しいスコープ（Environment → Collection → Folder → Request）で解決される。バックエンドが変数解決を担当し、フロントエンドは表示のみ行う。

### Property 3: リクエストの再現性

保存したリクエストは元の設定（Method, URL, Headers, Body, Auth）を正確に再現できる。履歴からの再実行も同様。

---

## Error Handling

### API エラー

バックエンドからのエラー（`error` フィールド）は適切なメッセージで表示される。

### 変数未定義エラー

`{{変数名}}` が見つからない場合、バックエンドがエラーを返し、フロントエンドで明確なメッセージを表示する。

### ネットワークエラー

HTTP リクエスト失敗時（タイムアウト、接続エラー）はエラーメッセージを表示する。

### UI エラー

フォームバリデーション（空の入力、無効な URL など）はクライアント側でチェックし、送信前にエラーを表示する。

---

## Testing Strategy

### 手動テスト

各タスク完了後に Wails 開発モード（`~/go/bin/wails dev`）で手動テストを実施。

### コンポーネントテスト（オプション）

Store を mock してコンポーネントを個別にテスト。KeyValueEditor などの汎用コンポーネントは重点的にテスト。

### 統合テスト（オプション）

バックエンドの Handler を実際に呼び出して動作確認。

---

## 技術的な制約と対応

### Wails WebView の制約

| 制約 | 対応 |
|------|------|
| `alert()` / `confirm()` 不可 | カスタム `ConfirmDialog.svelte` を実装済み |
| JSON フィールド名の大文字・小文字混在 | 両方に対応（`id` と `ID`） |
| `[]byte` のシリアライゼーション問題 | `BodyString` フィールドを追加済み |

### 共通UIパターン

- **ダークモード**: 全コンポーネントで統一
- **アクセント色**: `#6366f1` (Indigo)
- **成功**: `#10b981` / **エラー**: `#ef4444` / **警告**: `#f59e0b`

---

## 実装フェーズ

### Phase 1: リクエストエディタの拡張（優先度: 高）

1. KeyValueEditor 汎用コンポーネント
2. Headers/Query/Auth タブ
3. タブ形式の RequestEditor に統合
4. リクエストの保存機能

### Phase 2: 環境変数管理（優先度: 高）

1. EnvironmentSection をサイドバーに追加
2. EnvironmentModal で環境を作成・編集
3. アクティブ環境の切り替え
4. Secret 変数のマスク表示

### Phase 3: 履歴表示（優先度: 中）

1. HistorySection をサイドバーに追加
2. HistoryModal で全履歴を表示
3. 履歴詳細表示
4. 履歴からのリクエスト再実行

### Phase 4: コレクションランナー（優先度: 中）

1. RunnerPanel で実行設定
2. RunnerProgressModal で実行中表示
3. RunnerResultModal で結果サマリー

### Phase 5: 高度な機能（優先度: 低、オプション）

- Tests タブ
- Pre-request タブ
- Extractions タブ
- curl コマンド生成
- ノードの移動・並び替え
- 変数の自動補完

---

## 参考ドキュメント

- **`API_SCHEMA.md`** ⭐️: Wails API の型定義（PascalCase/camelCase の違いを明記）
- `requirements.md`: 要件ドキュメント
- `tasks.md`: 実装タスクドキュメント
- `FRONTEND_UI_TASKS.md`: タスクの詳細リスト
- `wails-gotchas.md`: Wails 開発の落とし穴と解決策
- `architecture.md`: アーキテクチャ方針
- `frontend/wailsjs/go/models.ts`: Wails 自動生成の TypeScript 型定義

---

**最終更新**: 2026-06-05
