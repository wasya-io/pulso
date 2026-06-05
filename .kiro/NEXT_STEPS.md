# Next Steps: フロントエンド UI 実装

**最終更新**: 2026-06-05  
**前回のコミット**: `8f2400d` - Spec 作成と JSON タグ統一完了

---

## 📊 現在の状況

### ✅ 完了済み

1. **Spec ドキュメント作成**
   - `.kiro/specs/frontend-ui-complete/design.md` - アーキテクチャと設計
   - `.kiro/specs/frontend-ui-complete/requirements.md` - 要件定義
   - `.kiro/specs/frontend-ui-complete/tasks.md` - 30タスクの実装計画

2. **API Schema ドキュメント**
   - `.kiro/API_SCHEMA.md` - Wails API の完全な型定義ドキュメント
   - フィールド名の命名規則を明記（camelCase 統一）

3. **バックエンド改善**
   - `service` 名前空間の構造体に JSON タグを追加
   - すべて camelCase に統一（ベストプラクティス準拠）
   - Wails バインディング再生成済み

4. **コレクション管理 UI**（Phase 1 完了 ✅）
   - コレクション一覧表示、作成、削除
   - フォルダ作成（ルート + サブフォルダ）
   - カスタム確認ダイアログ（Wails WebView 対応）

5. **リクエストエディタの拡張**（Phase 2 完了 ✅）
   - KeyValueEditor 汎用コンポーネント
   - Headers/Query/Auth タブ
   - タブ形式の RequestEditor
   - リクエストの保存機能
   - レスポンスの Tests タブ

6. **環境変数管理**（Phase 3 完了 ✅）
   - EnvironmentSection をサイドバーに追加
   - EnvironmentModal で環境を作成・編集
   - 環境の作成・編集・削除機能
   - アクティブ環境の切り替え機能
   - Secret 変数のマスク表示

### 📈 進捗状況

- **完了**: 17/30 タスク（57%）
- **次のフェーズ**: Phase 4 - 履歴表示

---

## 🎯 Phase 2 完了: リクエストエディタの拡張（完了 ✅）

**実装済み内容**:

### Task 6: KeyValueEditor 汎用コンポーネント ✅
- `frontend/src/components/common/KeyValueEditor.svelte` を作成
- Headers, Query Params, Environment Variables で共通化
- 行の追加・削除、Enabled/Secret のトグル
- ダークモードデザイン統一

### Task 7-9: 各タブの実装 ✅
- **Task 7**: HeadersTab.svelte - KeyValueEditor を使用
- **Task 8**: QueryTab.svelte - KeyValueEditor を使用
- **Task 9**: AuthTab.svelte - 認証方式の選択（None/Bearer/Basic）

### Task 10: タブ形式の RequestEditor ✅
- `frontend/src/components/request/RequestEditor.svelte` を作成
- タブコンポーネント（Body/Headers/Query/Auth）
- バッジ表示（設定数を表示）
- 既存の App.svelte をリファクタリング

### Task 11: リクエストの保存機能 ✅
- SaveRequestModal.svelte を作成
- コレクション・フォルダ選択ドロップダウン
- 保存後にコレクションを自動再読み込み
- Dropdown コンポーネントをダークモード対応

### Task 12: レスポンスの Tests タブ ✅
- ResponseViewer.svelte を作成
- Tests タブを追加（testResult がある場合のみ表示）
- テスト結果のサマリー表示
- 各テストの詳細表示（Pass/Fail/Skip）

---

## 🎯 Phase 3: 環境変数管理（次に実装）

### Task 13: EnvironmentSection をサイドバーに追加

**実装内容**:
- `frontend/src/components/environment/EnvironmentSection.svelte` を新規作成
- サイドバーに環境変数セクションを追加
- 環境一覧の表示
- アクティブ環境の切り替え
- 「+ New」ボタンで環境作成モーダルを開く

**ファイル**:
- `frontend/src/components/environment/EnvironmentSection.svelte` - 新規作成
- `frontend/src/App.svelte` - サイドバーに EnvironmentSection を追加

---

## 🎯 次に実装すべきこと

### Phase 3: 環境変数管理（優先度: 高）

**目標**: 環境変数の作成・編集・切り替えを可能にする

#### Task 13: EnvironmentSection をサイドバーに追加（最優先 ⭐️）

**このタスクから開始してください**

**実装内容**:
- `frontend/src/components/common/KeyValueEditor.svelte` を新規作成
- Headers, Query Params, Environment Variables で共通化する汎用コンポーネント

**Props**:
```typescript
interface Props {
  items: Array<{
    key: string
    value: string
    enabled: boolean
    isSecret?: boolean
  }>
  showEnabled: boolean      // Enabled チェックボックスを表示するか
  showSecret: boolean       // Secret チェックボックスを表示するか
  onChange: (items: Array) => void
}
```

**機能**:
- 行の追加・削除
- Key/Value の編集
- Enabled のトグル（オプション）
- Secret のトグル（オプション）
- Secret 値のマスク表示（`type="password"`）

**参考実装**:
- 既存の `CollectionSidebar.svelte` のスタイルと構造を参考にする
- ダークモードのデザインに統一

---

#### Task 7-9: 各タブの実装

**Task 6 完了後に実装**

**Task 7: HeadersTab.svelte**
- KeyValueEditor を使用
- `showEnabled=true`, `showSecret=false`
- リクエスト送信時に `Request.headers` に反映

**Task 8: QueryTab.svelte**
- KeyValueEditor を使用
- `showEnabled=true`, `showSecret=false`
- リクエスト送信時に `Request.queryParams` に反映

**Task 9: AuthTab.svelte**
- 認証方式の選択（None/Bearer Token/Basic Auth）
- Bearer Token: トークン入力フィールド
- Basic Auth: Username/Password 入力フィールド
- リクエスト送信時に `Request.auth` に反映

---

#### Task 10: タブ形式の RequestEditor

**Task 7-9 完了後に実装**

**実装内容**:
- 既存の `App.svelte` のリクエスト部分を `RequestEditor.svelte` に抽出
- タブコンポーネントを実装（Body/Headers/Query/Auth）
- 各タブのコンテンツを表示
- タブの切り替え機能

**ファイル**:
- `frontend/src/components/request/RequestEditor.svelte` - 新規作成
- `frontend/src/App.svelte` - リファクタリング

---

#### Task 11-12: 保存機能とテスト結果表示

**Task 10 完了後に実装**

**Task 11: リクエストの保存**
- 「Save」ボタンを追加
- リクエスト名の入力
- 保存先フォルダの選択（ドロップダウン）
- `CollectionHandler.SaveRequest()` を呼び出し

**Task 12: レスポンスの Tests タブ**
- レスポンスタブに Tests タブを追加
- テスト結果を表示（成功/失敗、メッセージ）

---

## 📚 重要なドキュメント

### 必読ドキュメント

1. **`.kiro/API_SCHEMA.md`** ⭐️ 最重要
   - Wails API の完全な型定義
   - フィールド名の命名規則（camelCase）
   - ベストプラクティスとコード例

2. **`.kiro/specs/frontend-ui-complete/design.md`**
   - アーキテクチャと設計方針
   - コンポーネント設計
   - 実装フェーズ

3. **`.kiro/specs/frontend-ui-complete/tasks.md`**
   - 30タスクの詳細定義
   - 依存関係グラフ（Wave ベース）

4. **`.kiro/steering/wails-gotchas.md`**
   - Wails 開発の落とし穴と解決策
   - JSON タグの統一（セクション 9）

### 参考実装

- `frontend/src/components/collections/CollectionSidebar.svelte` - サイドバーパターン
- `frontend/src/components/common/ConfirmDialog.svelte` - カスタムダイアログ
- `frontend/src/services/stores/collectionStore.js` - Store パターン

---

## 🛠️ 開発環境

### ビルド手順

```bash
# 1. フロントエンドビルド（Docker コンテナ内）
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm run build"

# 2. Wails ビルド
~/go/bin/wails build -skipbindings -s

# 3. アプリ起動
/Volumes/SSPS-US/workspaces/api-client/build/bin/api-client.app/Contents/MacOS/api-client &
```

### 注意事項

- **バインディング再生成**: 構造体を変更した場合は `-skipbindings` を外す
- **JSON タグ**: フロントエンドに公開する構造体には必ず JSON タグを付ける（camelCase）
- **カスタムダイアログ**: `alert()` / `confirm()` は使用不可

---

## 🎨 UI デザインガイドライン

### カラーパレット

- **背景**: `#1e1e1e`, `#252525`, `#2a2a2a`
- **アクセント**: `#6366f1` (Indigo)
- **成功**: `#10b981` (Green)
- **エラー**: `#ef4444` (Red)
- **警告**: `#f59e0b` (Amber)

### コンポーネントスタイル

- ダークモードで統一
- ボーダー: `#3a3a3a`
- ホバー効果: 背景を少し明るく
- アクティブ状態: 左ボーダー `3px solid #6366f1`

---

## 🧪 テスト方針

### 実装後の確認項目

1. **機能動作**: 各機能が正常に動作するか
2. **エラーハンドリング**: エラーケースで適切なメッセージが表示されるか
3. **UI 一貫性**: 既存の UI デザインに従っているか
4. **コード品質**: ESLint エラーがないか

### デバッグ方法

- バックエンド: `log.Printf` でログ出力
- フロントエンド: UI に直接デバッグ情報を表示
- 両側から同時に確認する

---

## 📝 実装時のチェックリスト

Phase 2 実装前に確認すること：

- [ ] `.kiro/API_SCHEMA.md` を読んで型定義を理解した
- [ ] `.kiro/specs/frontend-ui-complete/design.md` を読んで設計方針を理解した
- [ ] 既存の `CollectionSidebar.svelte` のコードを確認した
- [ ] `collectionStore.js` の Store パターンを理解した
- [ ] Wails の制約（WebView、JSON タグ）を理解した

Phase 2 実装後に確認すること：

- [ ] Task 6-12 がすべて完了した
- [ ] Headers, Query Params, Auth を設定してリクエストを送信できる
- [ ] リクエストをコレクションに保存できる
- [ ] テスト結果がレスポンスタブに表示される
- [ ] コードに ESLint エラーがない
- [ ] Git コミットを作成した

---

## 🚀 次のセッションでの作業開始方法

1. **このドキュメントを確認**: `.kiro/NEXT_STEPS.md`
2. **Task 6 から開始**: `KeyValueEditor.svelte` の実装
3. **参考ドキュメントを確認**: `.kiro/API_SCHEMA.md` と `design.md`
4. **既存コードを参照**: `CollectionSidebar.svelte`, `collectionStore.js`
5. **段階的に実装**: Task 6 → 7 → 8 → 9 → 10 → 11 → 12

---

## 💡 ヒント

### KeyValueEditor の実装ポイント

1. **テーブル形式**: `<table>` または `<div>` でグリッドレイアウト
2. **行の追加**: 最後に空行を表示、入力すると新しい空行が追加される
3. **行の削除**: ❌ ボタンをホバー時に表示
4. **Enabled チェックボックス**: `showEnabled` が `true` の場合のみ表示
5. **Secret フィールド**: `type="password"` でマスク表示

### Store の使い方

```javascript
// Store の購読
import { requestStore } from '../../services/stores/requestStore.js'

let headers = []
requestStore.subscribe(state => {
  headers = state.headers
})

// Store の更新
function updateHeaders(newHeaders) {
  requestStore.update(state => ({
    ...state,
    headers: newHeaders
  }))
}
```

---

**Good luck! 🎉**
