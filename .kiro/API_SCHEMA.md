# API Client - Wails API Schema 定義

**作成日**: 2026-06-05  
**目的**: Go バックエンドと Svelte フロントエンド間の型定義を正確に把握し、大文字・小文字の違いによるバグを防ぐ

---

## 📋 重要な注意事項

### フィールド名の大文字・小文字ルール

Wails の JSON シリアライゼーションでは、以下のルールが適用される：

| レベル | 命名規則 | 例 |
|--------|----------|-----|
| **トップレベルフィールド** | camelCase | `response`, `error`, `collection` |
| **構造体内のフィールド** | PascalCase（Go の命名そのまま） | `StatusCode`, `Headers`, `BodyString` |

**例**:
```javascript
const result = await sendRequestAPI(input)
// トップレベル: camelCase
if (result.response) {
    // 構造体内: PascalCase
    const code = result.response.StatusCode
    const body = result.response.BodyString
}
```

### 既知の問題と回避策

#### 1. `[]byte` のシリアライゼーション問題

**問題**: Go の `[]byte` フィールドは JavaScript で空配列になる

**回避策**: `BodyString` フィールドを使用する

```typescript
// ❌ 使用不可
response.Body  // 空配列になる

// ✅ 使用可能
response.BodyString  // 文字列として取得できる
```

#### 2. Go 構造体フィールドと JSON フィールドの違い

**重要**: Go のコードでは構造体フィールドが `ID` (PascalCase) だが、JSON タグで `json:"id"` と指定されているため、**JavaScript では常に小文字の `id`** でアクセスする

```go
// Go バックエンド
type Collection struct {
    ID   string `json:"id"`   // JSON では "id" になる
    Name string `json:"name"`
}
```

```javascript
// JavaScript/TypeScript（正しい）
const collectionId = collection.id  // 小文字

// ❌ 間違い: 大文字ではアクセスできない
const collectionId = collection.ID  // undefined
```

---

## 🎯 API Handler 一覧

### CollectionHandler

| メソッド | Input | Output | 説明 |
|---------|-------|--------|------|
| `CreateCollection(name)` | `string` | `CreateCollectionOutput` | コレクション作成 |
| `ListCollections()` | なし | `ListCollectionsOutput` | コレクション一覧取得 |
| `GetCollection(collectionId)` | `string` | `GetCollectionOutput` | コレクション詳細取得 |
| `DeleteCollection(collectionId)` | `string` | `DeleteCollectionOutput` | コレクション削除 |
| `CreateFolder(collectionId, parentId, name)` | 3つの `string` | `CreateFolderOutput` | フォルダ作成 |
| `SaveRequest(input)` | `SaveRequestInput` | `SaveRequestOutput` | リクエスト保存 |
| `MoveNode(collectionId, nodeId, newParentId)` | 3つの `string` | `MoveNodeOutput` | ノード移動 |
| `ReorderNodes(collectionId, parentId, nodeIds)` | 2つの `string` + `[]string` | `ReorderNodesOutput` | ノード並び替え |

### RequestHandler

| メソッド | Input | Output | 説明 |
|---------|-------|--------|------|
| `SendRequest(input)` | `SendRequestInput` | `SendRequestOutput` | リクエスト送信 |
| `GenerateCurl(input)` | `GenerateCurlInput` | `GenerateCurlOutput` | curl コマンド生成 |

### EnvironmentHandler

| メソッド | Input | Output | 説明 |
|---------|-------|--------|------|
| `CreateEnvironment(input)` | `CreateEnvironmentInput` | `CreateEnvironmentOutput` | 環境作成 |
| `ListEnvironments()` | なし | `ListEnvironmentsOutput` | 環境一覧取得 |
| `GetEnvironment(environmentId)` | `string` | `GetEnvironmentOutput` | 環境詳細取得 |
| `GetActiveEnvironment()` | なし | `GetActiveEnvironmentOutput` | アクティブ環境取得 |
| `SetActiveEnvironment(environmentId)` | `string` | `SetActiveEnvironmentOutput` | アクティブ環境設定 |
| `UpdateEnvironment(input)` | `UpdateEnvironmentInput` | `UpdateEnvironmentOutput` | 環境更新 |
| `DeleteEnvironment(environmentId)` | `string` | `DeleteEnvironmentOutput` | 環境削除 |

### HistoryHandler

| メソッド | Input | Output | 説明 |
|---------|-------|--------|------|
| `ListHistory(offset, limit)` | `number`, `number` | `ListHistoryOutput` | 履歴一覧取得 |
| `GetHistoryEntry(historyId)` | `string` | `GetHistoryEntryOutput` | 履歴詳細取得 |

### RunnerHandler

| メソッド | Input | Output | 説明 |
|---------|-------|--------|------|
| `RunCollection(input)` | `RunCollectionInput` | `RunResult` | コレクション実行 |

---

## 📦 データモデル定義

### Core Models (`model` namespace)

#### Collection

```typescript
interface Collection {
  id: string                 // コレクションID
  name: string               // コレクション名
  variables: Variable[]      // コレクション変数
  nodes: Node[]              // ルートノード
  createdAt: any             // 作成日時 (Go の time.Time)
  updatedAt: any             // 更新日時 (Go の time.Time)
}
```

#### Node

```typescript
interface Node {
  id: string                 // ノードID
  name: string               // ノード名
  type: string               // ノードタイプ: "folder" | "request"
  variables: Variable[]      // ノード変数
  children: Node[]           // 子ノード（フォルダの場合）
  request?: Request          // リクエスト（リクエストノードの場合）
  sortOrder: number          // 表示順序
}
```

#### Request

```typescript
interface Request {
  id: string                 // リクエストID
  name: string               // リクエスト名
  method: string             // HTTP メソッド: "GET" | "POST" | "PUT" | "PATCH" | "DELETE" | "HEAD" | "OPTIONS"
  url: string                // リクエストURL
  headers: KeyValue[]        // ヘッダー
  queryParams: KeyValue[]    // クエリパラメータ
  body?: RequestBody         // リクエストボディ
  auth?: AuthConfig          // 認証設定
  variables: Variable[]      // リクエスト変数
  tests: Assertion[]         // テスト（アサーション）
  preRequests: PreRequestRef[] // 事前リクエスト
  extractions: ExtractionRule[] // 変数抽出ルール
  timeoutMs: number          // タイムアウト（ミリ秒）
}
```

#### KeyValue

```typescript
interface KeyValue {
  key: string                // キー
  value: string              // 値
  enabled: boolean           // 有効/無効
}
```

**使用箇所**: Headers, Query Params

#### RequestBody

```typescript
interface RequestBody {
  contentType: string        // Content-Type: "application/json" | "application/xml" | "text/plain" など
  content: string            // ボディの内容
}
```

#### AuthConfig

```typescript
interface AuthConfig {
  type: string               // 認証タイプ: "none" | "bearer" | "basic"
  token: string              // Bearer Token（type が "bearer" の場合）
  username: string           // ユーザー名（type が "basic" の場合）
  password: string           // パスワード（type が "basic" の場合）
}
```

#### Variable

```typescript
interface Variable {
  key: string                // 変数名
  value: string              // 変数値
  isSecret: boolean          // シークレット変数かどうか
  scope: string              // スコープ: "environment" | "collection" | "folder" | "request"
}
```

#### Environment

```typescript
interface Environment {
  id: string                 // 環境ID
  name: string               // 環境名
  variables: Variable[]      // 環境変数
  isActive: boolean          // アクティブかどうか
  createdAt: any             // 作成日時
  updatedAt: any             // 更新日時
}
```

#### Assertion (Test)

```typescript
interface Assertion {
  name: string               // テスト名
  target: string             // テスト対象: "status" | "header" | "body"
  expression: string         // JSONPath 式（body の場合）またはヘッダー名（header の場合）
  operator: string           // 比較演算子: "equals" | "contains" | "matches" | "greaterThan" | "lessThan"
  expected: string           // 期待値
}
```

#### PreRequestRef

```typescript
interface PreRequestRef {
  collectionId: string       // 事前リクエストのコレクションID
  nodeId: string             // 事前リクエストのノードID
}
```

#### ExtractionRule

```typescript
interface ExtractionRule {
  jsonPath: string           // JSONPath 式
  variableKey: string        // 抽出した値を格納する変数名
  scope: string              // 変数のスコープ: "request" | "folder" | "collection"
  persistent: boolean        // 永続化するかどうか
}
```

#### AppError

```typescript
interface AppError {
  code: string               // エラーコード
  message: string            // エラーメッセージ
  details?: any              // エラー詳細（任意）
}
```

#### HistoryEntry

```typescript
interface HistoryEntry {
  id: string                 // 履歴ID
  request: HistoryRequest    // リクエスト情報
  response: HistoryResponse  // レスポンス情報
  testResult?: TestResult    // テスト結果
  timestamp: any             // 実行日時
}
```

#### HistoryRequest

```typescript
interface HistoryRequest {
  method: string             // HTTP メソッド
  url: string                // リクエストURL
  headers: KeyValue[]        // ヘッダー
  body: string               // ボディ
}
```

#### HistoryResponse

```typescript
interface HistoryResponse {
  statusCode: number         // ステータスコード
  headers: KeyValue[]        // レスポンスヘッダー
  body: string               // レスポンスボディ
  durationMs: number         // 実行時間（ミリ秒）
}
```

#### HistorySummary

```typescript
interface HistorySummary {
  id: string                 // 履歴ID
  method: string             // HTTP メソッド
  url: string                // リクエストURL
  statusCode: number         // ステータスコード
  durationMs: number         // 実行時間（ミリ秒）
  timestamp: any             // 実行日時
  testSummary: string        // テスト結果サマリー（文字列）
}
```

---

### Service Models (`service` namespace)

**✅ すべて camelCase に統一されています**（JSON タグで明示）

#### HTTPResponse

```typescript
interface HTTPResponse {
  statusCode: number         // ステータスコード
  headers: Record<string, string> // ヘッダー（オブジェクト形式）
  body: number[]             // ❌ 使用不可: 空配列になる
  bodyString: string         // ✅ 使用可能: レスポンスボディ（文字列）
  durationMs: number         // 実行時間（ミリ秒）
}
```

#### TestResult

```typescript
interface TestResult {
  assertions: AssertionResult[] // テスト結果の配列
  summary: TestSummary          // テスト結果サマリー
}
```

#### AssertionResult

```typescript
interface AssertionResult {
  name: string               // テスト名
  status: string             // テスト結果: "pass" | "fail" | "skip"
  expected: string           // 期待値
  actual: string             // 実際の値
  error?: string             // エラーメッセージ（失敗時）
}
```

#### TestSummary

```typescript
interface TestSummary {
  totalCount: number         // 総テスト数
  passCount: number          // 成功数
  failCount: number          // 失敗数
  skipCount: number          // スキップ数
}
```

#### ExtractionResult

```typescript
interface ExtractionResult {
  jsonPath: string           // JSONPath 式
  variableKey: string        // 変数名
  value: string              // 抽出された値
  status: string             // ステータス: "success" | "error"
  error: string              // エラーメッセージ
}
```

#### PreReqResult

```typescript
interface PreReqResult {
  collectionId: string       // コレクションID
  nodeId: string             // ノードID
  requestName: string        // リクエスト名
  success: boolean           // 成功フラグ
  error: string              // エラーメッセージ
  runtimeVars: Record<string, string> // 実行時変数
}
```

#### ResolveContext

```typescript
interface ResolveContext {
  environmentVars: Record<string, string>   // 環境変数
  collectionVars: Record<string, string>    // コレクション変数
  folderVars: any[]                         // フォルダ変数（配列）
  requestVars: Record<string, string>       // リクエスト変数
  runtimeVars: Record<string, string>       // 実行時変数
}
```

#### RunResult

```typescript
interface RunResult {
  entries: RunEntry[]        // 実行結果エントリ
  summary: RunSummary        // 実行結果サマリー
  cancelledAt?: number       // キャンセル時刻（オプション）
}
```

#### RunEntry

```typescript
interface RunEntry {
  requestId: string          // リクエストID
  requestName: string        // リクエスト名
  status: string             // ステータス: "success" | "error" | "skipped"
  statusCode: number         // HTTP ステータスコード
  duration: number           // 実行時間（ミリ秒）
  testResult?: TestResult    // テスト結果
  error: string              // エラーメッセージ
}
```

#### RunSummary

```typescript
interface RunSummary {
  total: number              // 総リクエスト数
  success: number            // 成功数
  failed: number             // 失敗数
  skipped: number            // スキップ数
  totalDuration: number      // 総実行時間（ミリ秒）
}
```

---

### Repository Models (`repository` namespace)

#### CollectionSummary

```typescript
interface CollectionSummary {
  id: string                 // コレクションID
  name: string               // コレクション名
  nodeCount: number          // ノード数
}
```

#### EnvironmentSummary

```typescript
interface EnvironmentSummary {
  id: string                 // 環境ID
  name: string               // 環境名
  isActive: boolean          // アクティブかどうか
}
```

---

## 🔄 Input/Output 定義

### Command Inputs/Outputs (`command` namespace)

#### SendRequestInput

```typescript
interface SendRequestInput {
  collectionId: string       // コレクションID（空文字列可: クイックリクエスト）
  nodeId: string             // ノードID（空文字列可: クイックリクエスト）
  request: Request           // リクエスト設定
}
```

#### SendRequestOutput

```typescript
interface SendRequestOutput {
  response?: HTTPResponse    // ⚠️ camelCase: レスポンス（HTTPResponse は PascalCase）
  testResult?: TestResult    // ⚠️ camelCase: テスト結果
  extractions: ExtractionResult[] // ⚠️ camelCase: 変数抽出結果
  preReqResults: PreReqResult[]   // ⚠️ camelCase: 事前リクエスト結果
  historyId: string          // ⚠️ camelCase: 履歴ID
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### SaveRequestInput

```typescript
interface SaveRequestInput {
  collectionId: string       // コレクションID
  parentId: string           // 親ノードID（ルートの場合は空文字列）
  name: string               // リクエスト名
  request: Request           // リクエスト設定
}
```

#### SaveRequestOutput

```typescript
interface SaveRequestOutput {
  node?: Node                // ⚠️ camelCase: 作成されたノード
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### CreateCollectionOutput

```typescript
interface CreateCollectionOutput {
  collection?: Collection    // ⚠️ camelCase: 作成されたコレクション
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### DeleteCollectionOutput

```typescript
interface DeleteCollectionOutput {
  success: boolean           // 成功フラグ
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### CreateFolderOutput

```typescript
interface CreateFolderOutput {
  node?: Node                // ⚠️ camelCase: 作成されたノード
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### CreateEnvironmentInput

```typescript
interface CreateEnvironmentInput {
  name: string               // 環境名
  variables: Variable[]      // 環境変数
}
```

#### CreateEnvironmentOutput

```typescript
interface CreateEnvironmentOutput {
  environment?: Environment  // ⚠️ camelCase: 作成された環境
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### UpdateEnvironmentInput

```typescript
interface UpdateEnvironmentInput {
  environmentId: string      // 環境ID
  name: string               // 環境名
  variables: Variable[]      // 環境変数
}
```

#### UpdateEnvironmentOutput

```typescript
interface UpdateEnvironmentOutput {
  environment?: Environment  // ⚠️ camelCase: 更新された環境
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### GenerateCurlInput

```typescript
interface GenerateCurlInput {
  collectionId: string       // コレクションID
  nodeId: string             // ノードID
  request: Request           // リクエスト設定
}
```

#### GenerateCurlOutput

```typescript
interface GenerateCurlOutput {
  curlCommand: string        // 生成された curl コマンド
  error?: AppError           // ⚠️ camelCase: エラー
}
```

---

### Query Inputs/Outputs (`query` namespace)

#### ListCollectionsOutput

```typescript
interface ListCollectionsOutput {
  collections: CollectionSummary[] // コレクション一覧
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### GetCollectionOutput

```typescript
interface GetCollectionOutput {
  collection?: Collection    // ⚠️ camelCase: コレクション
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### ListEnvironmentsOutput

```typescript
interface ListEnvironmentsOutput {
  environments: EnvironmentSummary[] // 環境一覧
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### GetEnvironmentOutput

```typescript
interface GetEnvironmentOutput {
  environment?: Environment  // ⚠️ camelCase: 環境
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### GetActiveEnvironmentOutput

```typescript
interface GetActiveEnvironmentOutput {
  environment?: Environment  // ⚠️ camelCase: アクティブ環境
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### ListHistoryOutput

```typescript
interface ListHistoryOutput {
  entries: HistorySummary[]  // 履歴一覧
  totalCount: number         // 総件数
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### GetHistoryEntryOutput

```typescript
interface GetHistoryEntryOutput {
  entry?: HistoryEntry       // ⚠️ camelCase: 履歴エントリ
  error?: AppError           // ⚠️ camelCase: エラー
}
```

#### ListVariablesForScopeInput

```typescript
interface ListVariablesForScopeInput {
  collectionId: string       // コレクションID
  nodeId: string             // ノードID
}
```

#### VariableWithScope

```typescript
interface VariableWithScope {
  key: string                // 変数名
  value: string              // 変数値
  scope: string              // スコープ: "environment" | "collection" | "folder" | "request"
}
```

#### ListVariablesForScopeOutput

```typescript
interface ListVariablesForScopeOutput {
  variables: VariableWithScope[] // 変数一覧
  error?: AppError           // ⚠️ camelCase: エラー
}
```

---

## 💡 実装時のベストプラクティス

### 1. フィールドアクセスのパターン

```javascript
// ✅ 正しい: すべて camelCase
const status = result.response.statusCode
const body = result.response.bodyString
const duration = result.response.durationMs
```

### 2. エラーハンドリング

```javascript
const result = await sendRequestAPI(input)

// トップレベルの error は camelCase
if (result.error) {
  console.error('Error:', result.error.message)
  return
}

// response は存在する場合のみアクセス
if (result.response) {
  console.log('Status:', result.response.StatusCode)
  console.log('Body:', result.response.BodyString)
}
```

### 3. ID フィールドの安全なアクセス

```javascript
// ✅ 正しい: 常に小文字
const collectionId = collection.id

// ❌ 間違い: 大文字ではない
const collectionId = collection.ID  // undefined になる
```

### 4. Headers のアクセス

```typescript
// HTTPResponse.headers は Record<string, string>（camelCase）
const contentType = response.headers['Content-Type']

// KeyValue[] の場合
const headers: KeyValue[] = request.headers.filter(h => h.enabled)
```

---

## 📚 参考資料

- **自動生成ファイル**: `frontend/wailsjs/go/models.ts`
- **Wails ドキュメント**: https://wails.io/docs/
- **落とし穴ガイド**: `.kiro/steering/wails-gotchas.md`

---

**最終更新**: 2026-06-05
