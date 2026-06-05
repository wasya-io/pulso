# 次のセッションへの引き継ぎ事項

**作成日**: 2026-06-05  
**現在の状態**: api-client-core スペック完了、基本動作確認済み

---

## 📋 現在の実装状況

### ✅ 完了済み

#### バックエンド（Go）- 100% 完了
- ドメイン層: 全モデル、サービス、リポジトリインターフェース
- インフラ層: HTTP クライアント、SQLite/JSON 永続化
- アプリケーション層: Command/Query（CQRS）
- プレゼンテーション層: Wails バインディング（5つの Handler）

**実装済み機能**:
- コレクション管理（CRUD、ツリー操作、フォルダ管理）
- リクエスト送信エンジン（Variable 解決、認証、テスト実行）
- 環境変数管理（通常変数 + Secret 変数）
- 履歴管理（10,000件保持、ページネーション）
- コレクションランナー（深さ優先実行、エラー制御）
- プリリクエスト（再帰実行、循環参照検出）
- テストアサーション（ステータス、ヘッダー、JSONPath）
- curl コマンド生成

#### フロントエンド（Svelte）- 部分完了

**完全実装済み**:
- API レイヤー (`frontend/src/api/`): 全 Handler のラッパー
- Store 層 (`frontend/src/services/stores/`): 全機能の状態管理
- ユースケース層 (`frontend/src/services/usecases/`): sendRequest, runCollection, variableCompletion
- 汎用コンポーネント (`frontend/src/components/common/`): Button, Input, Modal, Dropdown

**最小限のみ実装**:
- UI (`frontend/src/App.svelte`): **クイックリクエストのみ**
  - メソッド選択
  - URL 入力
  - リクエストボディ入力
  - レスポンス表示（ステータス、ボディ、ヘッダー）

### ❌ 未実装（フロントエンド UI）

以下の機能はバックエンドとデータ層は完成しているが、**UI が存在しない**：

1. コレクション管理 UI
2. 環境変数管理 UI
3. 履歴表示 UI
4. コレクションランナー UI
5. リクエストエディタの拡張機能

---

## 🎯 次のセッションの目標

### 新しい Spec の作成

**Spec 名**: `collection-management-ui` または `api-client-full-ui`

**目的**: バックエンドで実装済みの全機能をフロントエンド UI として実装し、フル機能の API Client を完成させる

### 実装すべき機能の詳細

#### 1. コレクション管理 UI

**参照する既存実装**:
- API: `frontend/src/api/collection.js`
- Store: `frontend/src/services/stores/collectionStore.js`
- Backend Handler: `internal/presentation/collection_handler.go`

**実装する UI コンポーネント**:
- `CollectionList.svelte` - コレクション一覧
- `CollectionTree.svelte` - フォルダ/リクエストのツリー表示
- `CollectionEditor.svelte` - コレクション作成/編集モーダル
- `FolderEditor.svelte` - フォルダ作成/編集
- `RequestEditor.svelte` - リクエスト保存/編集

**主な機能**:
- コレクション一覧表示（`ListCollections`）
- コレクション作成/削除（`CreateCollection`, `DeleteCollection`）
- ツリー表示（フォルダとリクエストの階層構造）
- ドラッグ＆ドロップでの並び替え（`ReorderNodes`）
- ノードの移動（`MoveNode`）
- フォルダ作成（`CreateFolder`）
- リクエストの保存（`SaveRequest`）

**UI 配置案**:
```
┌─────────────────────────────────────────┐
│ [Collections ▼]  [+ New]                │
├───────────┬─────────────────────────────┤
│           │                             │
│ My APIs   │  Request Editor             │
│ ├─ Auth   │  ┌─────────────────────┐   │
│ │  └─ Login │  GET https://...      │   │
│ └─ Users  │  └─────────────────────┘   │
│    ├─ List│                             │
│    └─ Get │  Response                   │
│           │  ┌─────────────────────┐   │
│           │  │ { "data": ... }     │   │
│           │  └─────────────────────┘   │
└───────────┴─────────────────────────────┘
```

#### 2. 環境変数管理 UI

**参照する既存実装**:
- API: `frontend/src/api/environment.js`
- Store: `frontend/src/services/stores/environmentStore.js`
- Backend Handler: `internal/presentation/environment_handler.go`

**実装する UI コンポーネント**:
- `EnvironmentSelector.svelte` - アクティブ環境の切り替え（ヘッダーに配置）
- `EnvironmentList.svelte` - 環境一覧
- `EnvironmentEditor.svelte` - 環境作成/編集モーダル
- `VariableList.svelte` - 変数一覧（Key-Value テーブル）

**主な機能**:
- 環境一覧表示（`ListEnvironments`）
- アクティブ環境の表示と切り替え（`GetActiveEnvironment`, `SetActiveEnvironment`）
- 環境の作成/編集/削除（`CreateEnvironment`, `UpdateEnvironment`, `DeleteEnvironment`）
- 変数の追加/編集/削除（Key-Value ペア）
- Secret 変数のマスク表示（`•••••` で表示、編集時のみ入力可能）

**UI 配置案**:
```
Header: [Environment: Development ▼]

Modal:
┌─────────────────────────────────────┐
│ Environment: Development            │
├─────────────────────────────────────┤
│ Variables:                          │
│ ┌─────────────┬───────────┬──────┐ │
│ │ Key         │ Value     │ Type │ │
│ ├─────────────┼───────────┼──────┤ │
│ │ API_URL     │ https://..│ Text │ │
│ │ API_KEY     │ •••••     │Secret│ │
│ └─────────────┴───────────┴──────┘ │
│ [+ Add Variable]                    │
├─────────────────────────────────────┤
│ [Cancel]              [Save]        │
└─────────────────────────────────────┘
```

#### 3. 履歴表示 UI

**参照する既存実装**:
- API: `frontend/src/api/history.js`
- Store: `frontend/src/services/stores/historyStore.js`
- Backend Handler: `internal/presentation/history_handler.go`

**実装する UI コンポーネント**:
- `HistoryPanel.svelte` - 履歴パネル（サイドバーまたはモーダル）
- `HistoryItem.svelte` - 履歴エントリの行表示
- `HistoryDetail.svelte` - 履歴の詳細表示

**主な機能**:
- 履歴一覧表示（`ListHistory` - ページネーション対応）
- 履歴からのリクエスト再実行
- 履歴の詳細表示（リクエスト、レスポンス、テスト結果）
- 履歴の検索・フィルタ（メソッド、URL、ステータスコード）

**UI 配置案**:
```
┌─────────────────────────────────────┐
│ History                   [Clear]   │
├─────────────────────────────────────┤
│ GET /api/users       200  45ms  ✓  │
│ POST /api/login      401  123ms ✗  │
│ GET /api/todos/1     200  64ms  -  │
│ ...                                 │
├─────────────────────────────────────┤
│ [Load More]                         │
└─────────────────────────────────────┘
```

#### 4. コレクションランナー UI

**参照する既存実装**:
- API: `frontend/src/api/runner.js`
- ユースケース: `frontend/src/services/usecases/runCollection.js`
- Backend Handler: `internal/presentation/runner_handler.go`

**実装する UI コンポーネント**:
- `RunnerPanel.svelte` - ランナー実行パネル
- `RunnerProgress.svelte` - 実行中のプログレス表示
- `RunnerResults.svelte` - 実行結果サマリー

**主な機能**:
- コレクション実行の開始（`RunCollection`）
- 実行中のプログレス表示（リアルタイム更新）
- 実行結果のサマリー表示（成功/失敗件数）
- 各リクエストの実行結果詳細
- エラー時の挙動設定（継続 or 停止）

**UI 配置案**:
```
┌─────────────────────────────────────┐
│ Run Collection: My APIs             │
│ [Stop on Error: ☑]                  │
│ [▶ Run]                             │
├─────────────────────────────────────┤
│ Progress: 3/5 requests              │
│ ┌─────────────────────────────────┐ │
│ │ ✓ GET /auth/login      200 45ms │ │
│ │ ✓ GET /users           200 123ms│ │
│ │ ▶ GET /users/1         ...      │ │
│ │   POST /users          pending  │ │
│ │   DELETE /users/1      pending  │ │
│ └─────────────────────────────────┘ │
├─────────────────────────────────────┤
│ Summary: 2 passed, 0 failed         │
└─────────────────────────────────────┘
```

#### 5. リクエストエディタの拡張

**現在の `App.svelte` を拡張または `RequestEditor.svelte` を新規作成**

**追加する機能**:
- **Headers タブ**: Key-Value ペアで複数ヘッダーを追加
- **Auth タブ**: Bearer Token / Basic Auth の設定
- **Tests タブ**: アサーション（ステータス、ヘッダー、JSONPath）の設定
- **Pre-request タブ**: プリリクエストの参照設定
- **Variables タブ**: 抽出ルール（JSONPath → 変数）の設定
- **Settings**: タイムアウト設定

**UI 配置案（タブ方式）**:
```
┌─────────────────────────────────────┐
│ GET https://api.example.com/users   │
│ [▶ Send]  [Save]  [Copy as curl]   │
├─────────────────────────────────────┤
│ [Body] [Headers] [Auth] [Tests] ... │
├─────────────────────────────────────┤
│ Headers:                            │
│ ┌─────────────┬───────────┬───┐    │
│ │ Key         │ Value     │ ☑ │    │
│ ├─────────────┼───────────┼───┤    │
│ │ Content-Type│ app/json  │ ☑ │    │
│ │ X-API-Key   │ {{apiKey}}│ ☑ │    │
│ └─────────────┴───────────┴───┘    │
│ [+ Add Header]                      │
└─────────────────────────────────────┘
```

---

## 🏗️ アーキテクチャと実装ガイド

### データフロー

```
UI Component
    ↓ (イベント)
Svelte Store (状態管理)
    ↓ (API 呼び出し)
API Layer (frontend/src/api/)
    ↓ (Wails バインディング)
Presentation Layer (Go Handler)
    ↓
Application Layer (Command/Query)
    ↓
Domain Layer + Infrastructure Layer
```

### 既存コードの活用

全ての API とデータ層は実装済みなので、**新しく実装するのは UI コンポーネントのみ**。

**例: コレクション一覧を表示する場合**

```svelte
<script>
  import { listCollections } from '../api/collection.js'
  import { onMount } from 'svelte'

  let collections = []

  onMount(async () => {
    const result = await listCollections()
    if (!result.error) {
      collections = result.collections || []
    }
  })
</script>

<div class="collection-list">
  {#each collections as collection}
    <div class="collection-item">{collection.Name}</div>
  {/each}
</div>
```

### コンポーネント設計の原則

1. **小さく、再利用可能に**: Button, Input などの汎用コンポーネントを活用
2. **Store を活用**: 状態管理は Store に集約
3. **Wails の制約を理解**: `wails-gotchas.md` を参照
4. **既存の API を活用**: `frontend/src/api/` を必ず経由する

---

## 📚 参考資料

### 既存ファイル

| ファイル | 説明 |
|---------|------|
| `frontend/src/App.svelte` | クイックリクエスト UI（参考実装） |
| `frontend/src/api/*.js` | 全 API ラッパー（使用方法の参考） |
| `frontend/src/services/stores/*.js` | 状態管理 Store |
| `frontend/wailsjs/go/models.ts` | Go 構造体の TypeScript 型定義 |
| `frontend/wailsjs/go/presentation/*.js` | Wails バインディング |

### ステアリングファイル

| ファイル | 説明 |
|---------|------|
| `.kiro/steering/architecture.md` | アーキテクチャ方針（レイヤードアーキテクチャ） |
| `.kiro/steering/wails-gotchas.md` | **必読**: Wails 開発の落とし穴と解決策 |
| `.kiro/steering/tools.md` | Wails CLI の使用方法とビルド戦略 |
| `.kiro/steering/conventions.md` | プロジェクト規約（日本語ドキュメント） |

### バックエンド実装の確認

機能の詳細を確認したい場合：

```bash
# Handler の公開メソッドを確認
ls internal/presentation/*.go

# 各 Handler のメソッドシグネチャを確認
grep "^func (h \*" internal/presentation/collection_handler.go
```

---

## 🚀 次のセッションでの開始手順

### 1. 新しい Spec を作成

新しいセッションで以下のプロンプトを入力：

```
API Client のフロントエンド UI を完全に実装したい。
バックエンドは実装済みで、Store 層も完成している。
コレクション管理、環境変数管理、履歴表示、コレクションランナーの UI を実装する。

参照: .kiro/NEXT_STEPS.md
```

### 2. Spec タイプの選択

- **推奨**: 「Build a Feature」
- Workflow: 「Design-First」（UI デザインから始める方が分かりやすい）

### 3. Requirements または Design の作成

このドキュメント（`NEXT_STEPS.md`）の内容を Requirements または Design として活用する。

### 4. 実装の優先順位（推奨）

1. **フェーズ1**: コレクション管理 UI（最も重要）
2. **フェーズ2**: リクエストエディタの拡張（Headers, Auth）
3. **フェーズ3**: 環境変数管理 UI
4. **フェーズ4**: 履歴表示 UI
5. **フェーズ5**: コレクションランナー UI

---

## ⚠️ 注意事項

### Wails 特有の制約

詳細は `.kiro/steering/wails-gotchas.md` を参照：

1. `[]byte` は `string` フィールドを追加する（`BodyString` の例）
2. JSON フィールド名の大文字・小文字に注意
3. 構造体を変更したらバインディングを再生成
4. デバッグは `log.Printf` + ターミナル出力が確実

### ビルド手順

```bash
# フロントエンドビルド（Docker コンテナ内）
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm run build"

# Wails ビルド
~/go/bin/wails build -s  # 構造体変更時は -skipbindings を外す

# アプリ起動
open build/bin/api-client.app
# または
build/bin/api-client.app/Contents/MacOS/api-client > /tmp/app.log 2>&1 &
```

---

## 📊 現在のプロジェクト統計

- **Go コードカバレッジ**: 79-96% (Domain, JSONPath, Persistence)
- **全テスト**: 合格
- **Git コミット**: api-client-core spec 実装完了
- **ステアリングファイル**: 4ファイル作成済み
- **動作確認**: クイックリクエスト機能で正常動作確認済み

---

このドキュメントを次のセッションで参照して、フロントエンド UI の完全実装を進めてください！🚀
