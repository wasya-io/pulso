# Wails 開発の落とし穴と解決策

本プロジェクトで遭遇した Wails (Go + Frontend) 開発における問題と解決策をまとめる。

---

## 1. バインディングの初期化タイミング

### ❌ 間違ったパターン

```go
// app.go
func NewApp() *App {
    return &App{} // Handler が nil のまま
}

func (a *App) startup(ctx context.Context) {
    a.wireHandlers() // startup 時に初期化（遅すぎる）
}

// main.go
Bind: []interface{}{
    app.CollectionHandler, // Bind 評価時に nil！
    app.RequestHandler,
}
```

**エラー**: `not a pointer to a struct`

**原因**: Wails の `Bind` は `NewApp()` の直後に評価される。`startup()` での初期化では遅い。

### ✅ 正しいパターン

```go
// app.go
func NewApp() *App {
    app := &App{}
    app.wireHandlers() // NewApp 内で初期化（Bind 評価前）
    return app
}

func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    // その他の初期化処理のみ
}
```

**重要**: Handler の初期化は `NewApp()` 内で完了させること。

---

## 2. `[]byte` のシリアライゼーション問題

### 問題の症状

```go
type HTTPResponse struct {
    StatusCode int
    Headers    map[string]string
    Body       []byte  // これが問題
    DurationMs int64
}
```

**JavaScript 側の受信結果**:
- Go ログ: `BodyLen=83` (正常)
- フロントエンド: `Body.length = 0` (空配列)

### 原因

Wails (または Go の JSON シリアライゼーション) で `[]byte` が正しく送信されない。
フロントエンドでは空配列として受信される。

### ✅ 解決策

```go
type HTTPResponse struct {
    Body       []byte  // 内部処理用（テスト、履歴保存など）
    BodyString string  // Wails バインディング用
    // ...
}

// HTTP クライアントで両方設定
return &service.HTTPResponse{
    Body:       bodyBytes,
    BodyString: string(bodyBytes), // 明示的に文字列化
    DurationMs: durationMs,
}
```

```javascript
// フロントエンド
const resp = result.response
const bodyStr = resp.BodyString  // BodyString を使用
```

**教訓**: フロントエンドに渡すバイナリデータは、必ず `string` フィールドを追加する。

---

## 3. JSON フィールド名の大文字・小文字

### 混乱しやすいポイント

```typescript
// TypeScript 型定義 (models.ts)
export class SendRequestOutput {
    response?: service.HTTPResponse;  // 👈 小文字
    error?: model.AppError;
}

export class HTTPResponse {
    statusCode: number;  // ✅ camelCase に統一
    headers: Record<string, string>;
    bodyString: string;
}
```

```javascript
// 正しいアクセス方法
const result = await sendRequestAPI(input)
if (result.response) {           // 小文字
    const code = result.response.statusCode    // camelCase
    const body = result.response.bodyString    // camelCase
}
```

### ルール

| レベル | 命名規則 | 例 |
|--------|----------|-----|
| トップレベルのフィールド | camelCase | `result.response`, `result.error` |
| struct 内のフィールド | Go の命名のまま (PascalCase) | `StatusCode`, `Headers`, `BodyString` |

**教訓**: 
- 外側（Output struct のフィールド）: 小文字始まり
- 内側（構造体のフィールド）: 大文字始まり

---

## 4. クイックリクエスト vs コレクション内リクエスト

### 問題

UI でシンプルなリクエストを送信したいが、コレクション管理機能が必須になっている：

```go
func (c *RequestCommands) SendRequest(ctx context.Context, input SendRequestInput) {
    // CollectionID と NodeID が必須と仮定
    resolveCtx, err := c.buildResolveContext(ctx, input.CollectionID, input.NodeID)
    if err != nil {
        return SendRequestOutput{Error: err}  // 空文字列でエラー
    }
}
```

### ✅ 解決策

```go
func (c *RequestCommands) SendRequest(ctx context.Context, input SendRequestInput) {
    var resolveCtx service.ResolveContext
    
    if input.CollectionID == "" && input.NodeID == "" {
        // クイックリクエスト: 空の ResolveContext
        resolveCtx = service.ResolveContext{
            EnvironmentVars: make(map[string]string),
            CollectionVars:  make(map[string]string),
            FolderVars:      []map[string]string{},
            RequestVars:     make(map[string]string),
            RuntimeVars:     make(map[string]string),
        }
    } else {
        // コレクション内リクエスト
        resolveCtx, err = c.buildResolveContext(ctx, input.CollectionID, input.NodeID)
        if err != nil {
            return SendRequestOutput{Error: err}
        }
    }
    // ...
}
```

**教訓**: UI テスト用に、オプショナルな ID で動作するモードを用意する。

---

## 5. Wails アプリのデバッグ手法

### 効果的なデバッグ方法

#### バックエンド (Go)

```go
import "log"

func (h *RequestHandler) SendRequest(input command.SendRequestInput) command.SendRequestOutput {
    log.Printf("[RequestHandler] Method=%s, URL=%s", input.Request.Method, input.Request.URL)
    result := h.commands.SendRequest(context.Background(), input)
    if result.Response != nil {
        log.Printf("[RequestHandler] StatusCode=%d, BodyLen=%d", 
            result.Response.StatusCode, len(result.Response.BodyString))
    }
    return result
}
```

**ログ出力先**: 
- ターミナルから実行: 標準出力に表示
- アプリから実行: リダイレクトして確認
  ```bash
  ./build/bin/api-client.app/Contents/MacOS/api-client > /tmp/app.log 2>&1 &
  tail -f /tmp/app.log
  ```

#### フロントエンド (JavaScript)

```javascript
async function sendRequest() {
    console.log('[sendRequest] Starting:', { method, url })
    const result = await sendRequestAPI(input)
    console.log('[sendRequest] Result:', result)
    // ...
}
```

**注意**: Wails アプリの開発者ツールは起動が難しい。`console.log` は標準出力に出ない場合がある。

#### UI デバッグ表示

```svelte
<pre>Debug: body length = {response.body ? response.body.length : 0}</pre>
<pre>Debug: response keys = {Object.keys(response || {}).join(', ')}</pre>
```

実際の表示で確認するのが確実。

### 効果的でなかった方法

- ❌ Wails 開発者ツール（起動方法が不明確）
- ❌ ブラウザのようなインスペクター期待（Wails は WebView）

**教訓**: 
- バックエンド: `log.Printf` + ターミナル出力
- フロントエンド: UI に直接デバッグ情報を表示
- 両側から同時に確認するのが最速

---

## 6. フロントエンドビルドとバインディング生成

### ビルドの順序

```bash
# 1. フロントエンドビルド（Docker コンテナ内）
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm run build"

# 2. Wails ビルド（バインディング生成をスキップする場合）
~/go/bin/wails build -skipbindings -s

# -skipbindings: TypeScript バインディング生成をスキップ
# -s: フロントエンドビルドをスキップ（frontend/dist/ を使用）
```

### バインディング生成が必要なタイミング

以下を変更した場合は `-skipbindings` を**外す**：
- Handler の公開メソッドを追加・変更
- Input/Output 構造体を変更
- 新しい Handler を追加

```bash
# バインディングを再生成
~/go/bin/wails build -s  # -skipbindings を外す
```

生成されるファイル:
- `frontend/wailsjs/go/models.ts` - Go の型定義
- `frontend/wailsjs/go/presentation/*.js` - Handler のバインディング

**教訓**: 構造体やメソッドシグネチャを変更したら、必ずバインディングを再生成する。

---

## 7. 開発時とプロダクションビルドの違い

### 開発時

```bash
# 開発者ツール有効（デバッグ用）
~/go/bin/wails build -skipbindings -s -devtools
```

**注意**: `-devtools` を有効にすると App Store 審査には通らない（private API 使用）。

### プロダクション

```bash
# 開発者ツール無効
~/go/bin/wails build -skipbindings -s
```

**教訓**: 
- 開発中: `-devtools` で詳細なデバッグ
- リリース前: `-devtools` を外してビルド

---

## 8. WebView でのダイアログ制約

### 問題の症状

```javascript
// これらは Wails の WebView 環境では動作しない
const confirmed = confirm('削除しますか？');  // ❌ 何も表示されない
alert('完了しました');                        // ❌ 何も表示されない
```

ブラウザの標準 API である `alert()`, `confirm()`, `prompt()` は Wails の WebView 環境では**動作しない**。

### 原因

Wails は各プラットフォームのネイティブ WebView を使用している：
- macOS: WKWebView
- Windows: WebView2
- Linux: WebKit2GTK

これらの WebView は、セキュリティ上の理由やモーダルダイアログの制約により、標準の JavaScript ダイアログ API をサポートしていない、または動作が不安定。

### ✅ 解決策1: カスタム UI コンポーネント

Svelte/React/Vue などのコンポーネントでダイアログを実装する（推奨）：

```svelte
<!-- ConfirmDialog.svelte -->
<script>
  import Modal from './Modal.svelte';
  import Button from './Button.svelte';

  export let isOpen = false;
  export let title = '確認';
  export let message = '';
  export let onConfirm = () => {};
  export let onCancel = () => {};
</script>

<Modal {isOpen} {title} onClose={onCancel}>
  <div class="confirm-dialog">
    <p class="message">{message}</p>
    
    <div class="actions">
      <Button variant="secondary" on:click={onCancel}>
        キャンセル
      </Button>
      <Button variant="danger" on:click={onConfirm}>
        OK
      </Button>
    </div>
  </div>
</Modal>
```

使用例：

```svelte
<script>
  let showConfirm = false;
  let deleteTargetId = null;

  function handleDelete(id) {
    deleteTargetId = id;
    showConfirm = true;  // モーダルを表示
  }

  async function confirmDelete() {
    showConfirm = false;
    await deleteItem(deleteTargetId);
    deleteTargetId = null;
  }

  function cancelDelete() {
    showConfirm = false;
    deleteTargetId = null;
  }
</script>

<button on:click={() => handleDelete(item.id)}>削除</button>

<ConfirmDialog
  isOpen={showConfirm}
  title="削除の確認"
  message="このアイテムを削除してもよろしいですか？"
  onConfirm={confirmDelete}
  onCancel={cancelDelete}
/>
```

### ✅ 解決策2: Go 側でダイアログを表示（非推奨）

Wails v2 の `runtime` パッケージを使用する方法もあるが、以下の理由で推奨しない：
- UI と Go の結合が強くなる
- 非同期処理が複雑になる
- プラットフォーム依存の挙動

```go
// 参考：Go 側でダイアログを表示する場合（非推奨）
import "github.com/wailsapp/wails/v2/pkg/runtime"

func (h *Handler) DeleteWithConfirm(ctx context.Context, id string) error {
    selection, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
        Type:    runtime.QuestionDialog,
        Title:   "確認",
        Message: "削除しますか？",
        Buttons: []string{"削除", "キャンセル"},
    })
    if err != nil {
        return err
    }
    if selection == "キャンセル" {
        return nil
    }
    return h.delete(ctx, id)
}
```

### 効果的なパターン

**状態管理とモーダルの組み合わせ**：

```javascript
// Store でモーダル状態を管理
export const dialogStore = writable({
  isOpen: false,
  title: '',
  message: '',
  onConfirm: null,
  onCancel: null,
});

// 確認ダイアログをグローバルに使用
export function showConfirm(message, onConfirm) {
  dialogStore.set({
    isOpen: true,
    title: '確認',
    message,
    onConfirm,
    onCancel: () => dialogStore.update(s => ({ ...s, isOpen: false })),
  });
}
```

### デバッグ時の注意

確認ダイアログが表示されない場合のチェックリスト：

- [ ] `confirm()` や `alert()` を使っていないか？
- [ ] モーダルの `isOpen` 状態が正しく更新されているか？
- [ ] CSS の `z-index` でモーダルが他の要素に隠れていないか？
- [ ] イベントハンドラーが正しくバインドされているか？（`on:click|stopPropagation`）
- [ ] モーダルコンポーネントが DOM にレンダリングされているか？

**教訓**: 
- Wails アプリでは**カスタムダイアログコンポーネント**が必須
- ブラウザの標準ダイアログ API は使用できない
- UI フレームワークのモーダルコンポーネントを活用する

---

## まとめ

### チェックリスト

開発時に以下を確認すること：

- [ ] Handler の初期化は `NewApp()` 内で完了しているか？
- [ ] フロントエンドに渡すバイナリデータは `string` フィールドを追加したか？
- [ ] JSON フィールド名の大文字・小文字を正しく理解しているか？
- [ ] 構造体を変更したらバインディングを再生成したか？
- [ ] デバッグログを適切に配置しているか？
- [ ] UI でシンプルにテストできるモードがあるか？
- [ ] `alert()` や `confirm()` を使わずカスタムダイアログを実装したか？
- [ ] **フロントエンドに公開する構造体にすべて JSON タグを付けたか？** ← NEW

---

## 9. JSON タグの統一（ベストプラクティス）

### 問題

Wails でフロントエンドに公開される構造体の一部に JSON タグが付いていない場合、Go のデフォルトのフィールド名（PascalCase）がそのまま JSON フィールド名になる。これにより以下の問題が発生する：

1. **一貫性の欠如**: `model` 名前空間は camelCase、`service` 名前空間は PascalCase のように混在する
2. **フロントエンド開発者の混乱**: JavaScript/TypeScript では通常 camelCase を使用するが、PascalCase が混在する
3. **リファクタリングリスク**: Go のフィールド名を変更すると、JSON フィールド名も自動的に変わり、破壊的変更になる

### 症状

```go
// ❌ JSON タグなし
type HTTPResponse struct {
    StatusCode int              // JSON では "StatusCode"（PascalCase）
    Headers    map[string]string
    BodyString string
}
```

```javascript
// フロントエンド: 混在した命名規則
collection.id         // camelCase（model 名前空間）
response.StatusCode   // PascalCase（service 名前空間）← 不統一
```

### ✅ 解決策

**すべてのフロントエンド公開構造体に JSON タグを明示的に付ける**

```go
// ✅ JSON タグを明示
type HTTPResponse struct {
    StatusCode int               `json:"statusCode"`
    Headers    map[string]string `json:"headers"`
    Body       []byte            `json:"body"`
    BodyString string            `json:"bodyString"`
    DurationMs int64             `json:"durationMs"`
}

type ExtractionResult struct {
    JSONPath    string           `json:"jsonPath"`
    VariableKey string           `json:"variableKey"`
    Value       string           `json:"value"`
    Status      ExtractionStatus `json:"status"`
    Error       string           `json:"error"`
}

type RunResult struct {
    Entries     []RunEntry `json:"entries"`
    Summary     RunSummary `json:"summary"`
    CancelledAt *int       `json:"cancelledAt,omitempty"`
}
```

```javascript
// フロントエンド: 統一された camelCase
collection.id
response.statusCode    // ✅ すべて camelCase
response.bodyString
```

### ベストプラクティス

1. **すべて camelCase で統一する**: JavaScript/TypeScript の命名規則に従う
2. **`omitempty` を適切に使用する**: オプショナルフィールドには `json:"field,omitempty"` を付ける
3. **バインディングを再生成する**: 構造体を変更したら `wails build` で TypeScript 型定義を更新する

### バインディング再生成

構造体に JSON タグを追加したら、必ず Wails のバインディングを再生成する：

```bash
# フロントエンドビルド（Docker コンテナ内）
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm run build"

# Wails ビルド（バインディング再生成）
~/go/bin/wails build -s  # -skipbindings を外す
```

**教訓**: 
- フロントエンドに公開する構造体には**必ず JSON タグを付ける**
- 命名規則は **camelCase** で統一する
- 構造体変更後は**必ずバインディングを再生成**する

---

## さらなる参考資料

- Wails 公式ドキュメント: https://wails.io/docs/
- Wails GitHub Issues: よくある問題が議論されている
