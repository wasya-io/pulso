---
inclusion: always
---

# Svelte + Wails フロントエンド開発のベストプラクティス

本プロジェクトの Svelte フロントエンド開発における重要なルールとパターンをまとめる。

---

## 1. API スキーマの厳格な遵守

### ルール

**フロントエンドのフィールドアクセスは `.kiro/API_SCHEMA.md` に厳密に従うこと。**

Go の JSON タグは camelCase で統一されている。フロントエンドコードも必ず camelCase でアクセスすること。

### 正しい実装

```javascript
// ✅ API_SCHEMA.md に記載されている通りに
const environments = result.environments;
const environment = result.environment;
const error = result.error;
```

### 間違った実装

```javascript
// ❌ 絶対にやってはいけない（大文字・小文字の両対応）
const environments = result.environments || result.Environments;
const environment = result.environment || result.Environment;

// ❌ PascalCase でのアクセス
const environments = result.Environments;
```

### チェックポイント

実装前に必ず確認すること：

- [ ] `.kiro/API_SCHEMA.md` で型定義を確認したか？
- [ ] フィールド名が camelCase であることを確認したか？
- [ ] 大文字・小文字の両対応コードを書いていないか？

### 理由

- 大文字・小文字の両対応は技術的負債である
- API_SCHEMA.md が唯一の真実の情報源（Single Source of Truth）
- バグの温床となるため、厳格に従うこと

---

## 2. Svelte のリアクティビティパターン

### Store の自動購読

**Svelte の `$store` 構文を使用すること。**

```javascript
// ✅ 推奨：自動購読
$: storeState = $environmentStore;
$: environments = storeState.environments || [];
$: loading = storeState.loading;

// ❌ 非推奨：手動購読（リアクティビティが効かない場合がある）
let environments = [];
environmentStore.subscribe(state => {
  environments = state.environments;
});
```

### リアクティブステートメント

**関数呼び出しではなく、リアクティブステートメント（`$:`）を使用すること。**

```javascript
// ✅ リアクティブステートメント（依存する値が変更されると自動的に再計算）
$: dropdownOptions = [
  { label: 'No Environment', value: '' },
  ...environments.map(env => ({ label: env.name, value: env.id }))
];

// ❌ 関数呼び出し（再計算されない）
function getOptions() {
  return [
    { label: 'No Environment', value: '' },
    ...environments.map(env => ({ label: env.name, value: env.id }))
  ];
}
// テンプレート: {getOptions()} ← 再計算されない
```

### Svelte Store の state スコープ

**`state` へのアクセスは `update` 関数のコールバック内でのみ可能。**

```javascript
// ❌ update の外で state にアクセスできない
async updateData(input) {
  update(state => ({ ...state, loading: true }));
  
  if (input.id === state.currentItem?.id) { // エラー！
    await this.loadDetail(input.id);
  }
}

// ✅ state へのアクセスは update 内で
async updateData(input) {
  update(state => ({ ...state, loading: true }));
  await apiCall(input);
  
  update(state => {
    if (input.id === state.currentItem?.id) {
      // ここなら OK
      this.loadDetail(input.id);
    }
    return { ...state, loading: false };
  });
}
```

---

## 3. データ更新後のキャッシュ管理

### ルール

**データを更新した際は、関連するすべてのキャッシュを明示的に再読み込みすること。**

### 問題パターン

```javascript
// ❌ 不十分（一覧だけ更新、詳細は古いまま）
async updateEnvironment(input) {
  await environmentAPI.updateEnvironment(input);
  await this.loadEnvironments(); // 一覧だけ更新
  // → アクティブ環境の詳細は古いまま
  // → 次に Edit を開くと古いデータが表示される
}
```

### 正しい実装

```javascript
// ✅ 完全（一覧と詳細の両方を更新）
async updateEnvironment(input) {
  await environmentAPI.updateEnvironment(input);
  
  // 一覧を更新
  await this.loadEnvironments();
  
  // アクティブ環境も更新（詳細情報）
  await this.loadActiveEnvironment();
  
  // → すべてのキャッシュが最新に
}
```

### チェックリスト

データ更新時に確認すること：

- [ ] 一覧データを再読み込みしているか？
- [ ] 詳細データを再読み込みしているか？
- [ ] 関連する派生データも更新されるか？
- [ ] UI が最新データで再レンダリングされるか？

---

## 4. Wails 固有の制約

### ブラウザ API の制限

**`alert()`, `confirm()`, `prompt()` は Wails の WebView 環境では動作しない。**

#### 禁止 API

- `alert()`
- `confirm()`
- `prompt()`

#### 代替手段

カスタムダイアログコンポーネントを使用する。

```svelte
<!-- ❌ Wails では動作しない -->
<script>
  function handleDelete() {
    if (confirm('削除しますか？')) {
      deleteItem();
    }
  }
</script>

<!-- ✅ カスタムダイアログを使用 -->
<script>
  let showConfirm = false;
  
  function handleDelete() {
    showConfirm = true;
  }
  
  function confirmDelete() {
    showConfirm = false;
    deleteItem();
  }
</script>

<ConfirmDialog
  isOpen={showConfirm}
  message="削除しますか？"
  onConfirm={confirmDelete}
  onCancel={() => showConfirm = false}
/>
```

### エラーメッセージの表示

**エラーメッセージは UI に表示すること。`alert()` は使用不可。**

```javascript
// ❌ alert() は使わない
try {
  await apiCall();
} catch (err) {
  alert('エラー: ' + err.message); // Wails では動作しない
}

// ✅ UI にエラーメッセージを表示
try {
  await apiCall();
  closeModal();
} catch (err) {
  if (modalRef && modalRef.setError) {
    modalRef.setError(err.message);
  }
}
```

### デバッグ方法

**`console.log` は標準出力に出力されない場合がある。バックエンドの `log.Printf` を使用する。**

```bash
# バックエンドログの確認
tail -f /tmp/api-client.log | grep "Handler"
```

```go
// Go 側でデバッグログを出力
log.Printf("[Handler] Method called: input=%+v", input)
```

---

## 5. フォーム要素の実装パターン

### チェックボックス

**`event.target.checked` から直接値を取得すること。**

```svelte
<!-- ❌ 動作しない -->
<script>
  function handleToggle(index, field) {
    const newValue = !items[index][field];
    handleChange(index, field, newValue);
  }
</script>

<input
  type="checkbox"
  checked={item.enabled}
  on:change={() => handleToggle(index, 'enabled')}
/>

<!-- ✅ 正しい実装 -->
<script>
  function handleToggle(index, field, event) {
    const newValue = event.target.checked;
    handleChange(index, field, newValue);
  }
</script>

<input
  type="checkbox"
  checked={item.enabled}
  on:change={(e) => handleToggle(index, 'enabled', e)}
/>
```

### Dropdown の外側クリックで閉じる

**Svelte の action ディレクティブを使用する。**

```javascript
function clickOutside(node) {
  const handleClick = (event) => {
    if (node && !node.contains(event.target) && !event.defaultPrevented) {
      isOpen = false;
    }
  };

  document.addEventListener('click', handleClick, true);

  return {
    destroy() {
      document.removeEventListener('click', handleClick, true);
    }
  };
}
```

```svelte
<div class="dropdown" use:clickOutside>
  <!-- ドロップダウンの内容 -->
</div>
```

---

## 6. コンポーネント設計パターン

### コンポーネント間の通信

**Props とイベントを使用する。**

```svelte
<!-- 親コンポーネント -->
<script>
  let showModal = false;
  let modalRef = null;
  
  function handleSubmit(data) {
    try {
      await apiCall(data);
      showModal = false;
    } catch (err) {
      // エラーメッセージを子コンポーネントに渡す
      if (modalRef && modalRef.setError) {
        modalRef.setError(err.message);
      }
    }
  }
</script>

<MyModal
  bind:this={modalRef}
  isOpen={showModal}
  onClose={() => showModal = false}
  onSubmit={handleSubmit}
/>

<!-- 子コンポーネント（MyModal） -->
<script>
  export let isOpen = false;
  export let onClose = () => {};
  export let onSubmit = (data) => {};
  
  let errorMessage = '';
  
  // 外部から呼び出し可能なメソッド
  export function setError(message) {
    errorMessage = message;
  }
  
  function handleSubmit() {
    errorMessage = ''; // エラーメッセージをクリア
    onSubmit(formData);
  }
</script>

{#if errorMessage}
  <div class="error">{errorMessage}</div>
{/if}
```

---

## まとめ

### 実装前チェックリスト

- [ ] API_SCHEMA.md で型定義を確認した
- [ ] フィールド名は camelCase でアクセスする
- [ ] Store は `$store` 構文で自動購読する
- [ ] リアクティブステートメント（`$:`）を使用する
- [ ] データ更新後にキャッシュを再読み込みする
- [ ] `alert()` / `confirm()` は使わない
- [ ] チェックボックスは `event.target.checked` を使う

### トラブルシューティング

**UI に反映されない場合**:

1. API レスポンスのフィールド名が正しいか確認
2. Store を `$store` で自動購読しているか確認
3. リアクティブステートメント（`$:`）を使っているか確認
4. データ更新後にキャッシュを再読み込みしているか確認
5. バックエンドログでデータが正しく取得されているか確認

---

**参考ドキュメント**:
- `.kiro/API_SCHEMA.md` - API の型定義
- `.kiro/steering/wails-gotchas.md` - Wails 開発の落とし穴
