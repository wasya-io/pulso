# Next Steps: フロントエンド UI 実装

**最終更新**: 2026-06-05  
**現在の進捗**: Phase 3 完了（17/30 タスク完了、57%）

---

## 📊 現在の状況

### ✅ 完了済み（Phase 1-3）

1. **Phase 1: コレクション管理** - Task 1-5 ✅
2. **Phase 2: リクエストエディタの拡張** - Task 6-12 ✅
3. **Phase 3: 環境変数管理** - Task 13-17 ✅
   - **✅ 2026-06-05 セッションで完全動作確認済み**
   - チェックボックス動作修正
   - API スキーマ準拠に統一
   - エラーメッセージ UI 表示
   - ドロップダウン外側クリック対応

### 🎯 次に実装すべき内容（Phase 4: 履歴表示）

**Task 18-21** を実装する

---

## 🚀 Phase 4 実装ガイド

### Task 18: HistorySection をサイドバーに追加

**目的**: 最近の履歴（5件程度）をサイドバーに表示し、[View All History] ボタンで全履歴モーダルを開く

**参考実装**: `frontend/src/components/environment/EnvironmentSection.svelte`

**実装ステップ**:
1. `frontend/src/components/history/HistorySection.svelte` を作成
2. `frontend/src/services/stores/historyStore.js` を確認・実装
3. Svelte の `$historyStore` で自動購読
4. リアクティブステートメントで履歴一覧を生成
5. `App.svelte` のサイドバーに追加

**重要**: 
- `.kiro/API_SCHEMA.md` で履歴関連の型定義を必ず確認
- フィールド名は camelCase（例: `result.entries` ではなく `result.Entries` ではないか確認）

**チェックポイント**:
- [ ] Go の構造体にすべて JSON タグが付いているか？
- [ ] JSON タグは camelCase か？
- [ ] フロントエンドは API_SCHEMA.md と一致しているか？
- [ ] 大文字・小文字の両対応コードが混入していないか？

---

### 2. Svelte のリアクティビティパターン

#### Store の正しい使い方

```javascript
// ✅ 推奨：自動購読（$store）
$: storeState = $environmentStore;
$: environments = storeState.environments || [];

// ❌ 非推奨：手動購読（更新が反映されないことがある）
let environments = [];
environmentStore.subscribe(state => {
  environments = state.environments;
});
```

#### リアクティブステートメント

```javascript
// ✅ 関数呼び出しではなく、リアクティブステートメント
$: dropdownOptions = [
  { label: 'No Environment', value: '' },
  ...environments.map(env => ({ label: env.name, value: env.id }))
];

// ❌ 関数呼び出しは再計算されない
function getOptions() {
  return environments.map(env => ({ label: env.name, value: env.id }));
}
```

#### Svelte Store の state スコープ

```javascript
// ❌ update の外で state にアクセスできない
async updateData(input) {
  update(state => ({ ...state, loading: true }));
  if (input.id === state.currentItem?.id) { // エラー！
    // ...
  }
}

// ✅ state へのアクセスは update 内で
async updateData(input) {
  update(state => ({ ...state, loading: true }));
  await apiCall(input);
  update(state => {
    if (input.id === state.currentItem?.id) {
      // ここなら OK
    }
    return { ...state, loading: false };
  });
}
```

---

### 3. データ更新後のキャッシュ管理

**問題パターン**: データを更新しても UI に反映されない

**原因**: 関連するキャッシュを再読み込みしていない

```javascript
// ❌ 不十分
async updateEnvironment(input) {
  await environmentAPI.updateEnvironment(input);
  await this.loadEnvironments(); // 一覧だけ更新
  // → アクティブ環境の詳細は古いまま
}

// ✅ 完全
async updateEnvironment(input) {
  await environmentAPI.updateEnvironment(input);
  await this.loadEnvironments();        // 一覧を更新
  await this.loadActiveEnvironment();   // アクティブ環境も更新
}
```

**チェックリスト**:
- [ ] データ更新後、一覧を再読み込みしているか？
- [ ] データ更新後、詳細を再読み込みしているか？
- [ ] データ更新後、関連する派生データも更新されるか？

---

### 4. Wails 固有の制約

#### ブラウザ API の制限

```javascript
// ❌ Wails では動作しない
alert('エラーが発生しました');
const confirmed = confirm('削除しますか？');

// ✅ カスタムダイアログを使用
<ConfirmDialog
  isOpen={showConfirm}
  message="削除しますか？"
  onConfirm={handleDelete}
/>
```

**禁止 API**: `alert()`, `confirm()`, `prompt()`  
**代替手段**: カスタムモーダルコンポーネント

---

### 5. チェックボックスの正しい実装

```javascript
// ✅ event.target.checked から値を取得
function handleToggle(index, field, event) {
  const newValue = event.target.checked;
  handleChange(index, field, newValue);
}
```

---

## 🎯 Phase 4 実装ガイド（Task 18-21）

### Task 18: HistorySection をサイドバーに追加

**参考実装**: `EnvironmentSection.svelte`

**実装のポイント**:
1. Svelte の自動購読（`$historyStore`）を使用
2. リアクティブステートメントで履歴一覧を生成
3. 最近の履歴（5件）を表示
4. [View All History] ボタンで HistoryModal を開く

**注意事項**:
- API レスポンスのフィールド名は `API_SCHEMA.md` を確認
- 大文字・小文字の両対応は書かない

---

## 📚 重要なドキュメント

1. **`.kiro/API_SCHEMA.md`** ⭐️⭐️⭐️ 最重要
2. **`.kiro/steering/wails-gotchas.md`** - セクション 9: JSON タグの統一
3. **`.kiro/specs/frontend-ui-complete/design.md`**
4. **`.kiro/specs/frontend-ui-complete/tasks.md`**

---

## 🔍 トラブルシューティング

### UI に反映されない場合

**チェックリスト**:
1. [ ] API レスポンスのフィールド名が正しいか？
2. [ ] Store を `$store` 構文で自動購読しているか？
3. [ ] リアクティブステートメント（`$:`）を使っているか？
4. [ ] データ更新後、関連するキャッシュを再読み込みしているか？
5. [ ] バックエンドのログでデータが正しく取得されているか？

**デバッグ手順**:
```bash
# 1. バックエンドログを確認
tail -f /tmp/api-client.log | grep "Handler"

# 2. フロントエンドにデバッグログを追加
$: console.log('[Component] data changed:', data);

# 3. ビルド・再起動
cd frontend && docker run --rm -v "$(pwd):/app" -w /app node:22-alpine sh -c "npm run build"
cd .. && ~/go/bin/wails build -skipbindings -s
pkill -f "api-client.app" && ./build/bin/api-client.app/Contents/MacOS/api-client &
```

---

## 🛠️ 開発環境

### ビルド手順

```bash
# 1. フロントエンドビルド（Docker コンテナ内）
cd /Volumes/SSPS-US/workspaces/api-client/frontend
docker run --rm -v "$(pwd):/app" -w /app node:22-alpine sh -c "npm run build"

# 2. Wails ビルド
cd /Volumes/SSPS-US/workspaces/api-client
~/go/bin/wails build -skipbindings -s

# 3. アプリ起動
/Volumes/SSPS-US/workspaces/api-client/build/bin/api-client.app/Contents/MacOS/api-client &
```

---

## 📝 コーディング規約

### フィールドアクセス

```javascript
// ✅ API_SCHEMA.md に厳密に従う
const name = environment.name;
const id = environment.id;

// ❌ 大文字・小文字の両対応は書かない
const name = environment.name || environment.Name;
```

### リアクティビティ

```javascript
// ✅ リアクティブステートメント
$: options = items.map(item => ({ label: item.name, value: item.id }));

// ❌ 関数呼び出し
function getOptions() {
  return items.map(item => ({ label: item.name, value: item.id }));
}
```

---

## 🎯 次のセッションでの作業開始方法

1. このドキュメントを確認: `.kiro/NEXT_STEPS.md`
2. API スキーマを確認: `.kiro/API_SCHEMA.md` で履歴関連の型定義を確認
3. Task 18 から開始: `HistorySection.svelte` の実装
4. 参考実装を確認: `EnvironmentSection.svelte` のパターンを参考にする

---

**最終更新**: 2026-06-05  
**次回作業**: Phase 4: 履歴表示機能（Task 18-21）

**Good luck! 🎉**
