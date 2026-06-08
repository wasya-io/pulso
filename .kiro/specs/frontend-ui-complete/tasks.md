# Implementation Plan: Frontend UI Complete

## Overview

API Client のフロントエンド UI を完全に実装する。実装は5つのフェーズに分割され、各フェーズは独立してテスト・デプロイ可能である。バックエンドと Store 層は完成済みのため、UI コンポーネントの実装に集中する。

---

## Tasks

- [x] 1. コレクション一覧表示を実装する
- [x] 2. コレクション作成機能を実装する
- [x] 3. コレクション削除機能を実装する
- [x] 4. フォルダ作成機能を実装する
- [x] 5. カスタム確認ダイアログを実装する
- [x] 6. KeyValueEditor 汎用コンポーネントを実装する
- [x] 7. Headers タブを実装する
- [x] 8. Query Params タブを実装する
- [x] 9. Auth タブを実装する
- [x] 10. タブ形式の RequestEditor を実装する
- [x] 11. リクエストの保存機能を実装する
- [x] 12. レスポンスの Tests タブを実装する
- [x] 13. EnvironmentSection をサイドバーに追加する
- [x] 14. EnvironmentModal を実装する
- [x] 15. 環境の作成・編集・削除機能を実装する
- [x] 16. アクティブ環境の切り替え機能を実装する
- [x] 17. Secret 変数のマスク表示を実装する
- [x] 18. HistorySection をサイドバーに追加する
- [x] 19. HistoryModal を実装する
- [x] 20. 履歴の詳細表示を実装する
- [x] 21. 履歴からのリクエスト再実行を実装する
- [x] 22. フロントエンドロギングシステムを実装する
- [x] 23. コレクションと履歴をタブ分離する
- [x] 24. 履歴のページング問題を修正する
- [x] 25. リクエスト中のUI改善を実装する
- [x] 26. RunnerPanel を実装する
- [x] 27. RunnerProgressModal を実装する
- [x] 28. RunnerResultModal を実装する
- [x] 29. ノードの移動機能を実装する（ドラッグ&ドロップ）
- [x] 30. Tests タブを実装する
- [ ] 31. Pre-request タブを実装する
- [ ] 32. Extractions タブを実装する
- [ ] 33. curl コマンド生成機能を実装する
- [x] 34. 変数の自動補完機能を実装する

---

## Task Dependency Graph

```json
{
  "waves": [
    ["1", "2", "3", "4", "5"],
    ["6"],
    ["7", "8", "9"],
    ["10"],
    ["11", "12"],
    ["13", "14"],
    ["15", "16", "17"],
    ["18", "19"],
    ["20", "21"],
    ["22", "23"],
    ["24", "25"],
    ["26", "27", "28"],
    ["29", "30", "31", "32", "33", "34"]
  ]
}
```

---

## Task Details

### Phase 1: コレクション管理（完了 ✅）

#### Task 1: コレクション一覧表示を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- CollectionSidebar でコレクション一覧を表示
- collectionStore から collections を取得
- 各コレクションをクリックで選択可能に

**Files**:
- `frontend/src/components/collections/CollectionSidebar.svelte`
- `frontend/src/services/stores/collectionStore.js`

---

#### Task 2: コレクション作成機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- CollectionModal でコレクション名を入力
- collectionStore.createCollection() を呼び出し
- 作成後に自動的に選択

**Files**:
- `frontend/src/components/collections/CollectionModal.svelte`
- `frontend/src/services/stores/collectionStore.js`

---

#### Task 3: コレクション削除機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- コレクションの ❌ ボタンをクリック
- ConfirmDialog で削除を確認
- collectionStore.deleteCollection() を呼び出し

**Files**:
- `frontend/src/components/collections/CollectionSidebar.svelte`
- `frontend/src/components/common/ConfirmDialog.svelte`

---

#### Task 4: フォルダ作成機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- FolderModal でフォルダ名を入力
- ルートフォルダとサブフォルダの両方に対応
- collectionStore.createFolder() を呼び出し

**Files**:
- `frontend/src/components/collections/FolderModal.svelte`
- `frontend/src/components/collections/TreeNode.svelte`

---

#### Task 5: カスタム確認ダイアログを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- Wails WebView では `confirm()` が動作しないため、カスタムダイアログを実装
- Modal をベースに OK/Cancel ボタンを配置
- 各種削除操作で再利用

**Files**:
- `frontend/src/components/common/ConfirmDialog.svelte`
- `frontend/src/components/common/Modal.svelte`

---

### Phase 2: リクエストエディタの拡張（Phase 1: コア機能）

#### Task 6: KeyValueEditor 汎用コンポーネントを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- Key-Value-Enabled-Secret の汎用エディタを実装
- Headers, Query Params, Environment Variables で共通化
- 行の追加・削除機能
- Enabled チェックボックス（オプション）
- Secret チェックボックス（オプション）、Secret 値のマスク表示

**Props**:
- `items`: Array of `{key, value, enabled, isSecret}`
- `showEnabled`: boolean
- `showSecret`: boolean
- `onChange`: callback

**Files**:
- `frontend/src/components/common/KeyValueEditor.svelte`

**Dependencies**: なし

---

#### Task 7: Headers タブを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- KeyValueEditor を使用して Headers を編集
- 各ヘッダーを有効/無効にできる
- リクエスト送信時に Request.Headers に反映

**Files**:
- `frontend/src/components/request/HeadersTab.svelte`

**Dependencies**: Task 6

---

#### Task 8: Query Params タブを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- KeyValueEditor を使用して Query Params を編集
- 各パラメータを有効/無効にできる
- リクエスト送信時に Request.QueryParams に反映

**Files**:
- `frontend/src/components/request/QueryTab.svelte`

**Dependencies**: Task 6

---

#### Task 9: Auth タブを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 認証方式を選択（None/Bearer Token/Basic Auth）
- Bearer Token: トークン入力フィールド
- Basic Auth: Username/Password 入力フィールド
- リクエスト送信時に Request.Auth に反映

**Files**:
- `frontend/src/components/request/AuthTab.svelte`

**Dependencies**: なし

---

#### Task 10: タブ形式の RequestEditor を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 既存の App.svelte のリクエスト部分を RequestEditor に抽出
- タブコンポーネントを実装（Body/Headers/Query/Auth）
- 各タブのコンテンツを表示
- タブの切り替え機能

**Files**:
- `frontend/src/components/request/RequestEditor.svelte`
- `frontend/src/App.svelte` (リファクタリング)

**Dependencies**: Task 7, 8, 9

---

#### Task 11: リクエストの保存機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 「Save」ボタンを追加
- リクエスト名の入力
- 保存先フォルダの選択（ドロップダウン）
- CollectionHandler.SaveRequest() を呼び出し
- 保存後にツリーを更新

**Files**:
- `frontend/src/components/request/RequestEditor.svelte`
- `frontend/src/components/request/SaveRequestModal.svelte`
- `frontend/src/services/stores/collectionStore.js`

**Dependencies**: Task 10

---

#### Task 12: レスポンスの Tests タブを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- レスポンスタブに Tests タブを追加
- テスト結果を表示（成功/失敗、メッセージ）
- 失敗したテストは赤色で強調

**Files**:
- `frontend/src/components/response/ResponseViewer.svelte`

**Dependencies**: Task 10

---

### Phase 3: 環境変数管理

#### Task 13: EnvironmentSection をサイドバーに追加する（完了 ✅）

**Status**: Completed

**Description**: 
- CollectionSidebar に EnvironmentSection を追加
- アクティブ環境をドロップダウンで表示
- [Edit] ボタンと [+ New] ボタンを配置

**Files**:
- `frontend/src/components/environment/EnvironmentSection.svelte`
- `frontend/src/App.svelte`

**Dependencies**: なし

---

#### Task 14: EnvironmentModal を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 環境名の入力フィールド
- KeyValueEditor を使用して変数を編集
- Secret チェックボックスを有効化
- 作成/編集の両方に対応

**Files**:
- `frontend/src/components/environment/EnvironmentModal.svelte`

**Dependencies**: Task 6

---

#### Task 15: 環境の作成・編集・削除機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 環境の作成: EnvironmentHandler.CreateEnvironment()
- 環境の編集: EnvironmentHandler.UpdateEnvironment()
- 環境の削除: EnvironmentHandler.DeleteEnvironment()
- 削除時に ConfirmDialog を表示

**Files**:
- `frontend/src/components/environment/EnvironmentSection.svelte`
- `frontend/src/components/environment/EnvironmentModal.svelte`
- `frontend/src/services/stores/environmentStore.js`

**Dependencies**: Task 13, 14

---

#### Task 16: アクティブ環境の切り替え機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- ドロップダウンで環境を選択
- EnvironmentHandler.SetActiveEnvironment() を呼び出し
- environmentStore.activeEnvironment を更新
- リクエスト送信時にアクティブ環境の変数を適用（バックエンドで実施）

**Files**:
- `frontend/src/components/environment/EnvironmentSection.svelte`
- `frontend/src/services/stores/environmentStore.js`

**Dependencies**: Task 15

---

#### Task 17: Secret 変数のマスク表示を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- KeyValueEditor で isSecret が true の場合、値を password 型で表示
- 編集時は `type="password"` の入力フィールドを表示
- 保存時に実際の値を送信

**Files**:
- `frontend/src/components/common/KeyValueEditor.svelte`

**Dependencies**: Task 6

**Note**: Task 6 の実装時に既に含まれていました。

---

### Phase 4: 履歴表示

#### Task 18: HistorySection をサイドバーに追加する（完了 ✅）

**Status**: Completed

**Description**: 
- CollectionSidebar に HistorySection を追加
- 最近の履歴（5件程度）を表示
- [View All History] ボタンを配置

**Files**:
- `frontend/src/components/history/HistorySection.svelte`
- `frontend/src/components/collections/CollectionSidebar.svelte`
- `frontend/src/App.svelte`
- `frontend/src/services/stores/historyStore.js`（API スキーマ準拠に修正）

**Dependencies**: なし

---

#### Task 19: HistoryModal を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 全履歴をモーダルで表示
- ページネーション対応（offset/limit）
- フィルタリング（メソッド、ステータスコード）
- HistoryHandler.ListHistory() を呼び出し

**Files**:
- `frontend/src/components/history/HistoryModal.svelte`
- `frontend/src/App.svelte`

**Dependencies**: Task 18

---

#### Task 20: 履歴の詳細表示を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 履歴エントリをクリックして詳細を表示
- リクエスト内容（メソッド、URL、Headers、Body）
- レスポンス内容（ステータス、Headers、Body）
- テスト結果（成功/失敗）
- HistoryHandler.GetHistoryEntry() を呼び出し

**Files**:
- `frontend/src/components/history/HistoryDetailModal.svelte`
- `frontend/src/App.svelte`

**Dependencies**: Task 19

---

#### Task 21: 履歴からのリクエスト再実行を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- 履歴詳細に「Re-run」ボタンを追加
- 元のリクエストと同じ設定で RequestHandler.SendRequest() を呼び出し
- 実行結果をレスポンスビューに表示

**Files**:
- `frontend/src/components/history/HistoryDetailModal.svelte`
- `frontend/src/App.svelte`

**Dependencies**: Task 20

---

### Phase 4.5: デバッグとUI改善

#### Task 22: フロントエンドロギングシステムを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- Wails WebView環境では`console.log`が確認できないため、専用ロギングシステムを実装
- LoggerHandler（Go側）でフロントエンドログを受信し、標準ログに出力
- logger.js（フロントエンド側）でdebug/info/warn/errorレベルをサポート
- オブジェクトのシリアライゼーションとErrorオブジェクトの自動処理
- ログ出力: `/tmp/api-client.log | grep FRONTEND`

**Files**:
- `internal/presentation/logger_handler.go`
- `frontend/src/api/logger.js`

**Dependencies**: なし

**Note**: このシステムによりフロントエンドデバッグが劇的に改善された。ステアリングファイル `.kiro/steering/svelte-best-practices.md` に詳細なガイドを記載。

---

#### Task 23: コレクションと履歴をタブ分離する（完了 ✅）

**Status**: Completed

**Description**: 
- サイドバーの領域不足を解消するため、CollectionとHistoryをタブで分離
- CollectionタブとHistoryタブを実装
- タブ切り替え時に適切なコンテンツを表示
- UIの使いやすさが大幅に向上

**Files**:
- `frontend/src/App.svelte`
- `frontend/src/components/collections/CollectionSidebar.svelte`
- `frontend/src/components/history/HistorySection.svelte`

**Dependencies**: Task 18

---

#### Task 24: 履歴のページング問題を修正する（完了 ✅）

**Status**: Completed

**Description**: 
- HistoryModalの全履歴ページングがHistorySectionの直近5件に影響する問題を修正
- 独立したストア状態管理を実装（recentEntries と modalEntries を分離）
- loadRecentHistory と loadHistory メソッドを分離
- ページング動作が正常化し、UI が安定

**Files**:
- `frontend/src/services/stores/historyStore.js`
- `frontend/src/components/history/HistorySection.svelte`
- `frontend/src/components/history/HistoryModal.svelte`

**Dependencies**: Task 19

---

#### Task 25: リクエスト中のUI改善を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- リクエスト中のプログレス表示を改善
  - スピナーアニメーションをタブ領域全体に表示
  - リクエスト中はすべてのタブとフォーム要素を無効化
  - 「Sending...」ボタンの表示
- タイムアウト設定機能を実装
  - SettingsTab を新規作成（Use Default / Custom）
  - リクエストレベルのタイムアウトUI（1-300000ms）
  - バックエンド: 階層的タイムアウト解決ロジック
    - Collection.TimeoutMs, Node.TimeoutMs をデータモデルに追加
    - RequestEngine.resolveTimeout() で階層的解決
    - 優先順位: Request → Folder → Collection → System Default (30秒)

**Files**:
- `frontend/src/components/request/SettingsTab.svelte` (新規)
- `frontend/src/components/request/RequestEditor.svelte`
- `frontend/src/App.svelte`
- `internal/domain/model/collection.go`
- `internal/domain/service/request_engine.go`
- `internal/application/command/request_commands.go`

**Dependencies**: Task 10

**Note**: タイムアウト設定はリクエストレベルのUIのみ実装済み。Collection/Folder レベルの設定UIは将来のタスク。

---

### Phase 5: コレクションランナー

#### Task 26: RunnerPanel を実装する

**Status**: Not Started

**Description**: 
- メインエリアに Runner タブを追加
- コレクション選択ドロップダウン
- フォルダ選択ドロップダウン（オプション）
- 「Stop on Error」チェックボックス
- 「Run Collection」ボタン

**Files**:
- `frontend/src/components/runner/RunnerPanel.svelte`
- `frontend/src/App.svelte` (タブ追加)

**Dependencies**: なし

---

#### Task 27: RunnerProgressModal を実装する

**Status**: Not Started

**Description**: 
- 実行中のプログレスを表示
- プログレスバー（完了 / 全体）
- 現在実行中のリクエスト
- 成功/失敗カウント
- RunnerHandler.RunCollection() の実行中に表示

**Files**:
- `frontend/src/components/runner/RunnerProgressModal.svelte`

**Dependencies**: Task 26

---

#### Task 28: RunnerResultModal を実装する

**Status**: Not Started

**Description**: 
- 実行結果サマリーを表示
- 全リクエストの実行結果一覧
- 各リクエストの結果（ステータス、時間、テスト結果）
- 失敗したリクエストの詳細（エラーメッセージ）

**Files**:
- `frontend/src/components/runner/RunnerResultModal.svelte`

**Dependencies**: Task 27

---

### Phase 6: 高度な機能（オプション）

#### Task 29: ノードの移動機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- TreeNode にドラッグ&ドロップ実装（HTML5 Drag and Drop API）
- `dragState.js` でドラッグ中ノード情報をグローバル共有
- ドロップ位置（before/into/after）をホバー位置で判定し視覚的にインジケーター表示
- フォルダへの `into` ドロップで 600ms 後に自動展開
- 同一親内の並び替えは `ReorderNodes` API で正確な位置に反映
- 異なる親からの移動は `MoveNode` → `ReorderNodes` の2段階処理
- ルートエリアへのドロップでルート直下に移動

**Files**:
- `frontend/src/components/collections/TreeNode.svelte`
- `frontend/src/components/collections/CollectionTree.svelte`
- `frontend/src/components/collections/dragState.js`（新規）

**Dependencies**: なし

---

#### Task 26: Tests タブを実装する（完了 ✅）

**Status**: Completed

**Description**: 
- リクエストエディタに Tests タブを追加
- アサーション定義（ステータスコード、ヘッダー、JSONPath）
- ターゲット: `status` / `header` / `jsonpath`
- 演算子: `eq` / `neq` / `gt` / `gte` / `lt` / `lte`
- 2行構成UI: 1行目にターゲット/expression/演算子/期待値、2行目にコメント（任意）
- `Assertion.name` フィールドをコメント用途として使用
- テスト数バッジをタブに表示
- `tests` を sendRequest / handleUpdateRequest / handleSaveSubmit に連携
- テスト実行結果の表示は ResponseViewer の Tests タブ（Task 12 で実装済み）

**Files**:
- `frontend/src/components/request/TestsTab.svelte`（新規）
- `frontend/src/components/request/RequestEditor.svelte`
- `frontend/src/App.svelte`

---

#### Task 27: Pre-request タブを実装する

**Status**: Not Started

**Description**: 
- リクエストエディタに Pre-request タブを追加
- 事前に実行するリクエストの参照
- 実行順序の表示

**Files**:
- `frontend/src/components/request/PreRequestTab.svelte`

**Dependencies**: Task 10

**Priority**: Low

---

#### Task 28: Extractions タブを実装する

**Status**: Not Started

**Description**: 
- リクエストエディタに Extractions タブを追加
- 変数抽出ルール定義（JSONPath → 変数）
- スコープ選択（Request/Folder/Collection）

**Files**:
- `frontend/src/components/request/ExtractionsTab.svelte`

**Dependencies**: Task 10

**Priority**: Low

---

#### Task 29: curl コマンド生成機能を実装する

**Status**: Not Started

**Description**: 
- リクエストエディタに「Copy as curl」ボタンを追加
- RequestHandler.GenerateCurl() を呼び出し
- 生成した curl コマンドをクリップボードにコピー

**Files**:
- `frontend/src/components/request/RequestEditor.svelte`

**Dependencies**: Task 10

**Priority**: Low

---

#### Task 34: 変数の自動補完機能を実装する（完了 ✅）

**Status**: Completed

**Description**: 
- URL・ヘッダー・クエリパラメータ値・Auth 入力欄で `{{` を入力すると候補表示
- `EnvVarInput.svelte`（contenteditable div）で `{{VAR}}` をアンバー色でハイライト
- ↑↓で候補移動、Enter で確定、Esc で閉じる
- Body エディタは CodeMirror 6 に移行
  - JSON 構文ハイライト・リアルタイム lint（空時はエラー非表示）
  - `{{VAR}}` ハイライト＋環境変数補完（`jsonLanguage.data.of` で組み込み補完と共存）
- 候補リストは `position: fixed` で overflow クリッピングを回避
- クイックリクエスト時もアクティブ環境変数を解決するよう Go 側を修正

**Files**:
- `frontend/src/components/common/EnvVarInput.svelte`（新規）
- `frontend/src/components/common/JsonEditor.svelte`（新規）
- `frontend/src/services/envVarCompletions.js`（新規）
- `frontend/src/components/common/KeyValueEditor.svelte`
- `frontend/src/components/request/RequestEditor.svelte`
- `internal/application/command/request_commands.go`

**Dependencies**: Task 10, 16

---

## Notes

### 実装順序の優先度

1. **Phase 2 (Task 6-12)**: リクエストエディタの拡張 — 完了 ✅
2. **Phase 3 (Task 13-17)**: 環境変数管理 — 完了 ✅
3. **Phase 4 (Task 18-21)**: 履歴表示 — 完了 ✅
4. **Phase 4.5 (Task 22-25)**: デバッグとUI改善 — 完了 ✅
5. **Phase 5 (Task 26-28)**: コレクションランナー — 未実装
6. **Phase 6 (Task 29-34)**: 高度な機能 — 未実装（オプション）

### 共通コンポーネントの再利用

- **KeyValueEditor** (Task 6): Headers, Query Params, Environment Variables で共通化 ✅
- **Modal**: Collection, Folder, Environment, History, Runner で再利用 ✅
- **ConfirmDialog**: コレクション、環境、リクエスト、履歴の削除で再利用 ✅
- **Logger API** (Task 22): フロントエンドのデバッグ用ロギング ✅

### Wails 固有の制約

- `alert()` / `confirm()` は動作しない → カスタムダイアログを使用（実装済み ✅）
- JSON フィールド名の大文字・小文字に注意（`id`/`ID`, `name`/`Name`） → API_SCHEMA.md で統一 ✅
- `[]byte` は `string` フィールドを追加する（`BodyString` の例） ✅
- `console.log` が見えない → LoggerAPI を使用（実装済み ✅）

### テスト方針

- 各タスク完了後に手動テストを実施
- バックエンド API を実際に呼び出して動作確認
- Wails の開発モード（`~/go/bin/wails dev`）でテスト

---

**最終更新**: 2026-06-08

### 追加実装済み機能（タスク番号なし）

以下はタスクリスト外で実装された機能：

- **コレクション操作の右クリックコンテキストメニュー化** — コレクション名重複表示と＋Folderボタンを廃止、右クリックでメニュー表示
- **フォルダ・リクエストの削除機能** — TreeNode 右クリック→削除（ConfirmDialog付き）、Go側 `DeleteNode` 実装
- **リクエストの上書き保存** — 選択中リクエストの Save で上書き、Go側 `UpdateRequest` 実装
- **コレクションのトグル展開** — 再クリックで折りたたみ
- **選択状態のビジュアル表示** — 選択リクエストの左ボーダーハイライト
- **未保存インジケーター** — スナップショット比較による `isDirty` 表示
- **ブレッドクラム表示** — コレクション→フォルダ→リクエスト名のパス表示
- **新規リクエスト機能** — New ボタン・×ボタン・右クリックメニューから作成
- **UIデザイン刷新** — Inter フォント・Lucide アイコン・メソッドバッジカラー・CSS デザイントークン
- **フォントサイズ調整** — ベース 13px → 15px、全体バランス調整
- **デバッグパネル削除**
