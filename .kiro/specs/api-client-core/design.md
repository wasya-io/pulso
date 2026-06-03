# 技術設計ドキュメント: api-client-core

## Overview

本ドキュメントは macOS ネイティブ API クライアントアプリケーションのコア機能に関する技術設計を定義する。Wails v2 + Go 1.23 + Svelte 3 を基盤とし、レイヤードアーキテクチャと CQRS（リポジトリレベル）を採用する。

主要な設計目標:
- **軽量・高速**: CGo 不要（Pure Go SQLite）、ネイティブ HTTP クライアント
- **チーム協業**: コレクション/環境変数を JSON で git 共有、シークレットはローカル SQLite に分離
- **テスタビリティ**: ドメイン層の純粋なビジネスロジックを外部依存なしでテスト可能
- **拡張性**: インターフェースベースの設計で永続化手段や HTTP クライアントの差し替えが容易
- **最小依存**: 明らかなデファクトスタンダード（SQLite ドライバ等）を除き、サードパーティパッケージに依存せず、可能な限り標準ライブラリのみで実装する

## Architecture

### システム全体図

```mermaid
graph TB
    subgraph Frontend["Svelte フロントエンド"]
        UI[Components]
        SVC[Services / Stores]
        API[API Layer - Wails Wrappers]
    end

    subgraph Backend["Go バックエンド"]
        PRES[Presentation - Wails Bindings]
        APP_CMD[Application - Commands]
        APP_QRY[Application - Queries]
        DOM[Domain - Models / Services]
        INFRA_HTTP[Infrastructure - HTTP Client]
        INFRA_JSON[Infrastructure - JSON Persistence]
        INFRA_SQL[Infrastructure - SQLite Persistence]
    end

    subgraph External["外部"]
        FS[ファイルシステム - JSON]
        DB[(SQLite DB)]
        TARGET[対象 API サーバー]
    end

    UI --> SVC --> API
    API -->|Wails Bridge| PRES
    PRES --> APP_CMD
    PRES --> APP_QRY
    APP_CMD --> DOM
    APP_QRY --> DOM
    INFRA_HTTP -.->|implements| DOM
    INFRA_JSON -.->|implements| DOM
    INFRA_SQL -.->|implements| DOM
    INFRA_HTTP --> TARGET
    INFRA_JSON --> FS
    INFRA_SQL --> DB
```

### レイヤー構成（Go バックエンド）

```
internal/
├── presentation/           # Wails バインディング
│   ├── collection_handler.go
│   ├── request_handler.go
│   ├── environment_handler.go
│   ├── history_handler.go
│   └── runner_handler.go
├── application/
│   ├── command/            # 書き込みユースケース
│   │   ├── collection_commands.go
│   │   ├── request_commands.go
│   │   ├── environment_commands.go
│   │   └── history_commands.go
│   └── query/             # 読み取りユースケース
│       ├── collection_queries.go
│       ├── environment_queries.go
│       └── history_queries.go
├── domain/
│   ├── model/             # エンティティ・値オブジェクト
│   │   ├── collection.go
│   │   ├── request.go
│   │   ├── environment.go
│   │   ├── variable.go
│   │   ├── history.go
│   │   └── test_assertion.go
│   ├── repository/        # リポジトリインターフェース
│   │   ├── collection_query.go
│   │   ├── collection_command.go
│   │   ├── environment_query.go
│   │   ├── environment_command.go
│   │   ├── history_query.go
│   │   └── history_command.go
│   └── service/           # ドメインサービス
│       ├── variable_resolver.go
│       ├── request_engine.go
│       ├── test_runner.go
│       ├── collection_runner.go
│       └── curl_generator.go
└── infrastructure/
    ├── http/              # HTTP クライアント実装
    │   └── client.go
    ├── persistence/       # リポジトリ実装
    │   ├── json_collection_repo.go
    │   ├── json_environment_repo.go
    │   ├── sqlite_history_repo.go
    │   └── sqlite_secret_repo.go
    └── sqlite/            # DB 接続・マイグレーション
        ├── connection.go
        └── migrations/
            └── *.sql
```

### レイヤー構成（Svelte フロントエンド）

```
frontend/src/
├── components/
│   ├── common/            # Button, Input, Modal, Tree, etc.
│   └── features/
│       ├── collection/    # コレクションツリー、フォルダ管理
│       ├── request/       # リクエストエディタ、レスポンスビュー
│       ├── environment/   # 環境変数管理
│       ├── history/       # 履歴一覧・詳細
│       └── runner/        # コレクションランナーUI
├── services/
│   ├── stores/
│   │   ├── collectionStore.js
│   │   ├── requestStore.js
│   │   ├── environmentStore.js
│   │   └── historyStore.js
│   └── usecases/
│       ├── sendRequest.js
│       ├── runCollection.js
│       └── variableCompletion.js
└── api/
    ├── collection.js
    ├── request.js
    ├── environment.js
    ├── history.js
    └── runner.js
```

### 設計判断

| 判断項目 | 選択 | 理由 |
|---------|------|------|
| SQLite ドライバ | `modernc.org/sqlite` | CGo 不要の Pure Go 実装。デファクトスタンダード |
| JSONPath 実装 | 自前実装（`domain/service/jsonpath/`） | RFC 9535 の必要最小限サブセットを実装。外部依存を避ける |
| UUID 生成 | `crypto/rand` + 自前フォーマット | Go 標準ライブラリのみで UUID v4 を生成可能 |
| HTTP クライアント | `net/http`（標準ライブラリ） | Go 標準で十分な機能を提供 |
| JSON 処理 | `encoding/json`（標準ライブラリ） | Go 標準で十分 |
| Base64 エンコード | `encoding/base64`（標準ライブラリ） | Go 標準 |
| テストフレームワーク | `testing`（標準ライブラリ） | サードパーティアサーションライブラリは使用しない |
| PBT | `testing/quick` または自前ジェネレータ | 標準ライブラリの範囲で PBT を実施。不足する場合のみ `pgregory.net/rapid` を検討 |
| フロントエンドテスト | Vitest + Testing Library | Svelte エコシステムのデファクトスタンダード |

### サードパーティ依存方針

バックエンド（Go）においては以下の方針を適用する：

1. **許可されるサードパーティ依存**: アーキテクチャ上不可避なデファクトスタンダードのみ
   - `modernc.org/sqlite` — Pure Go SQLite ドライバ（代替手段なし）
   - `github.com/wailsapp/wails/v2` — アプリケーションフレームワーク（プロジェクト基盤）
2. **禁止**: 標準ライブラリで実現可能な機能に対する利便性目的のサードパーティ依存
   - ❌ UUID ライブラリ（`crypto/rand` で生成可能）
   - ❌ アサーションライブラリ（`testing` パッケージで十分）
   - ❌ HTTP ユーティリティ（`net/http` で十分）
   - ❌ JSON ユーティリティ（`encoding/json` で十分）
3. **判断基準**: 「標準ライブラリで実装した場合に著しく品質が低下する、またはバグリスクが高い」場合のみ例外的にサードパーティを検討する

## Components and Interfaces

### ドメインサービス

#### VariableResolver

Variable プレースホルダの解析と解決を担うドメインサービス。

```go
// domain/service/variable_resolver.go
type VariableResolver struct{}

type ResolveContext struct {
    EnvironmentVars map[string]string
    CollectionVars  map[string]string
    FolderVars      []map[string]string // index 0 = 最上位フォルダ
    RequestVars     map[string]string
    RuntimeVars     map[string]string   // プリリクエストから抽出された値
}

type ResolveResult struct {
    ResolvedText string
    Errors       []ResolveError
}

type ResolveError struct {
    VariableName string
    Offset       int
    Kind         ResolveErrorKind // Undefined, Unclosed, CircularRef
}

func (r *VariableResolver) Resolve(template string, ctx ResolveContext) ResolveResult
func (r *VariableResolver) Parse(template string) ([]Token, error)
func (r *VariableResolver) ExtractVariableNames(template string) ([]string, error)
```

#### RequestEngine

HTTP リクエストの送信とレスポンスの受信を担うドメインサービス。

```go
// domain/service/request_engine.go
type RequestEngine struct {
    httpClient   HTTPClient         // infrastructure 層のインターフェース
    resolver     *VariableResolver
    testRunner   *TestRunner
}

type SendRequestInput struct {
    Request       *model.Request
    ResolveCtx    ResolveContext
    PreRequests   []*model.PreRequestRef
}

type SendRequestOutput struct {
    Response      *model.Response
    TestResult    *model.TestResult
    Extractions   []ExtractionResult
    PreReqResults []PreReqResult
    Error         *RequestError
}

func (e *RequestEngine) Send(ctx context.Context, input SendRequestInput) SendRequestOutput
func (e *RequestEngine) GenerateCurl(req *model.Request, resolveCtx ResolveContext) (string, error)
```

#### TestRunner

レスポンスに対するテストアサーションを実行するドメインサービス。

```go
// domain/service/test_runner.go
type TestRunner struct{}

type AssertionResult struct {
    Name     string
    Status   AssertionStatus // Pass, Fail, Skip
    Expected string
    Actual   string
    Error    string
}

type TestResult struct {
    Assertions []AssertionResult
    Summary    TestSummary // TotalCount, PassCount, FailCount, SkipCount
}

func (t *TestRunner) Run(response *model.Response, assertions []model.Assertion) TestResult
```

#### CollectionRunner

フォルダ内のリクエストを順番に連続実行するドメインサービス。

```go
// domain/service/collection_runner.go
type CollectionRunner struct {
    engine   *RequestEngine
    resolver *VariableResolver
}

type RunOptions struct {
    StopOnError bool
}

type RunResult struct {
    Entries      []RunEntry
    Summary      RunSummary // Total, Success, Failed, Skipped, TotalDuration
    CancelledAt  *int       // キャンセル時のインデックス
}

type RunEntry struct {
    RequestID   string
    RequestName string
    Status      RunStatus // Success, Failed, Skipped
    StatusCode  int
    Duration    int64
    TestResult  *TestResult
    Error       string
}

func (r *CollectionRunner) Run(ctx context.Context, requests []*model.Request, resolveCtx ResolveContext, opts RunOptions) RunResult
```

### リポジトリインターフェース

```go
// domain/repository/collection_query.go
type CollectionQueryRepository interface {
    FindByID(ctx context.Context, id string) (*model.Collection, error)
    ListAll(ctx context.Context) ([]model.CollectionSummary, error)
}

// domain/repository/collection_command.go
type CollectionCommandRepository interface {
    Save(ctx context.Context, collection *model.Collection) error
    Delete(ctx context.Context, id string) error
}

// domain/repository/environment_query.go
type EnvironmentQueryRepository interface {
    FindByID(ctx context.Context, id string) (*model.Environment, error)
    ListAll(ctx context.Context) ([]model.EnvironmentSummary, error)
    GetActiveEnvironment(ctx context.Context) (*model.Environment, error)
}

// domain/repository/environment_command.go
type EnvironmentCommandRepository interface {
    Save(ctx context.Context, env *model.Environment) error
    Delete(ctx context.Context, id string) error
    SetActive(ctx context.Context, id string) error
}

// domain/repository/secret_command.go
type SecretCommandRepository interface {
    SaveSecret(ctx context.Context, envID string, key string, value string) error
    DeleteSecret(ctx context.Context, envID string, key string) error
}

// domain/repository/secret_query.go
type SecretQueryRepository interface {
    GetSecret(ctx context.Context, envID string, key string) (string, error)
    ListSecrets(ctx context.Context, envID string) (map[string]string, error)
}

// domain/repository/history_query.go
type HistoryQueryRepository interface {
    FindByID(ctx context.Context, id string) (*model.HistoryEntry, error)
    List(ctx context.Context, offset int, limit int) ([]model.HistorySummary, error)
    Count(ctx context.Context) (int, error)
}

// domain/repository/history_command.go
type HistoryCommandRepository interface {
    Save(ctx context.Context, entry *model.HistoryEntry) error
    DeleteOldest(ctx context.Context, keepCount int) error
}
```

### インフラストラクチャ インターフェース

```go
// domain/service/http_client.go (ドメイン層に定義するポートインターフェース)
type HTTPClient interface {
    Do(ctx context.Context, req *model.HTTPRequest) (*model.HTTPResponse, error)
}
```

## Data Models

### Collection（JSON 永続化）

```go
// domain/model/collection.go
type Collection struct {
    ID          string    `json:"id"`          // UUID v4
    Name        string    `json:"name"`        // 1〜128文字
    Variables   []Variable `json:"variables"`
    RootNodes   []Node    `json:"nodes"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
}

type Node struct {
    ID        string     `json:"id"`        // UUID v4
    Name      string     `json:"name"`
    Type      NodeType   `json:"type"`      // "folder" | "request"
    Variables []Variable `json:"variables"` // Folder スコープ変数
    Children  []Node     `json:"children"`  // Folder の場合のみ
    Request   *Request   `json:"request"`   // Request の場合のみ
    SortOrder int        `json:"sortOrder"`
}

type NodeType string

const (
    NodeTypeFolder  NodeType = "folder"
    NodeTypeRequest NodeType = "request"
)
```

### Request

```go
// domain/model/request.go
type Request struct {
    ID              string            `json:"id"`
    Name            string            `json:"name"`
    Method          HTTPMethod        `json:"method"`
    URL             string            `json:"url"`             // 最大2048文字
    Headers         []KeyValue        `json:"headers"`         // 最大50個
    QueryParams     []KeyValue        `json:"queryParams"`     // 最大50個
    Body            *RequestBody      `json:"body"`
    Auth            *AuthConfig       `json:"auth"`
    Variables       []Variable        `json:"variables"`       // Request スコープ変数
    Tests           []Assertion       `json:"tests"`
    PreRequests     []PreRequestRef   `json:"preRequests"`     // 最大20件
    Extractions     []ExtractionRule  `json:"extractions"`     // 最大20件
    TimeoutMs       int               `json:"timeoutMs"`       // デフォルト30000
}

type HTTPMethod string

const (
    MethodGET     HTTPMethod = "GET"
    MethodPOST    HTTPMethod = "POST"
    MethodPUT     HTTPMethod = "PUT"
    MethodPATCH   HTTPMethod = "PATCH"
    MethodDELETE  HTTPMethod = "DELETE"
    MethodHEAD    HTTPMethod = "HEAD"
    MethodOPTIONS HTTPMethod = "OPTIONS"
)

type KeyValue struct {
    Key     string `json:"key"`
    Value   string `json:"value"`
    Enabled bool   `json:"enabled"`
}

type RequestBody struct {
    ContentType ContentType `json:"contentType"`
    Content     string      `json:"content"`
}

type ContentType string

const (
    ContentTypeJSON      ContentType = "application/json"
    ContentTypeForm      ContentType = "application/x-www-form-urlencoded"
    ContentTypePlain     ContentType = "text/plain"
    ContentTypeBinary    ContentType = "application/octet-stream"
)

type AuthConfig struct {
    Type     AuthType `json:"type"`     // "none" | "bearer" | "basic"
    Token    string   `json:"token"`    // Bearer Token
    Username string   `json:"username"` // Basic Auth
    Password string   `json:"password"` // Basic Auth
}

type AuthType string

const (
    AuthTypeNone   AuthType = "none"
    AuthTypeBearer AuthType = "bearer"
    AuthTypeBasic  AuthType = "basic"
)

type PreRequestRef struct {
    CollectionID string `json:"collectionId"`
    NodeID       string `json:"nodeId"`
}

type ExtractionRule struct {
    JSONPath    string          `json:"jsonPath"`
    VariableKey string          `json:"variableKey"`
    Scope       VariableScope   `json:"scope"`
    Persistent  bool            `json:"persistent"`
}
```

### Variable

```go
// domain/model/variable.go
type Variable struct {
    Key      string        `json:"key"`      // 英数字・_・- のみ、1〜128文字
    Value    string        `json:"value"`
    IsSecret bool          `json:"isSecret"`
    Scope    VariableScope `json:"scope"`
}

type VariableScope string

const (
    ScopeEnvironment VariableScope = "environment"
    ScopeCollection  VariableScope = "collection"
    ScopeFolder      VariableScope = "folder"
    ScopeRequest     VariableScope = "request"
)
```

### Environment（JSON + SQLite ハイブリッド）

```go
// domain/model/environment.go
type Environment struct {
    ID        string     `json:"id"`        // UUID v4
    Name      string     `json:"name"`      // ユニーク
    Variables []Variable `json:"variables"` // IsSecret=false のみ JSON に保存
    IsActive  bool       `json:"isActive"`
    CreatedAt time.Time  `json:"createdAt"`
    UpdatedAt time.Time  `json:"updatedAt"`
}
```

### History（SQLite 永続化）

```go
// domain/model/history.go
type HistoryEntry struct {
    ID          string          `json:"id"`          // UUID v4
    Request     HistoryRequest  `json:"request"`
    Response    HistoryResponse `json:"response"`
    TestResult  *TestResult     `json:"testResult"`
    Timestamp   time.Time       `json:"timestamp"`
}

type HistoryRequest struct {
    Method  HTTPMethod `json:"method"`
    URL     string     `json:"url"`
    Headers []KeyValue `json:"headers"`
    Body    string     `json:"body"`
}

type HistoryResponse struct {
    StatusCode int        `json:"statusCode"`
    Headers    []KeyValue `json:"headers"`
    Body       string     `json:"body"`
    DurationMs int64      `json:"durationMs"`
}

type HistorySummary struct {
    ID          string     `json:"id"`
    Method      HTTPMethod `json:"method"`
    URL         string     `json:"url"`
    StatusCode  int        `json:"statusCode"`
    DurationMs  int64      `json:"durationMs"`
    Timestamp   time.Time  `json:"timestamp"`
    TestSummary string     `json:"testSummary"` // e.g. "3/5"
}
```

### Test Assertion

```go
// domain/model/test_assertion.go
type Assertion struct {
    Name       string         `json:"name"`
    Target     AssertTarget   `json:"target"`     // "status" | "header" | "jsonpath"
    Expression string         `json:"expression"` // ヘッダー名 or JSONPath 式
    Operator   CompareOp      `json:"operator"`   // eq, neq, gt, lt, gte, lte
    Expected   string         `json:"expected"`
}

type AssertTarget string

const (
    TargetStatus   AssertTarget = "status"
    TargetHeader   AssertTarget = "header"
    TargetJSONPath AssertTarget = "jsonpath"
)

type CompareOp string

const (
    OpEq  CompareOp = "eq"
    OpNeq CompareOp = "neq"
    OpGt  CompareOp = "gt"
    OpLt  CompareOp = "lt"
    OpGte CompareOp = "gte"
    OpLte CompareOp = "lte"
)

type AssertionStatus string

const (
    AssertPass AssertionStatus = "pass"
    AssertFail AssertionStatus = "fail"
    AssertSkip AssertionStatus = "skip"
)
```

### SQLite スキーマ

```sql
-- histories テーブル
CREATE TABLE IF NOT EXISTS histories (
    id          TEXT PRIMARY KEY,
    method      TEXT NOT NULL,
    url         TEXT NOT NULL,
    req_headers TEXT NOT NULL,  -- JSON
    req_body    TEXT,
    status_code INTEGER NOT NULL,
    res_headers TEXT NOT NULL,  -- JSON
    res_body    TEXT,
    duration_ms INTEGER NOT NULL,
    test_result TEXT,           -- JSON (nullable)
    timestamp   TEXT NOT NULL   -- ISO 8601
);

CREATE INDEX IF NOT EXISTS idx_histories_timestamp ON histories(timestamp DESC);

-- secrets テーブル
CREATE TABLE IF NOT EXISTS secrets (
    environment_id TEXT NOT NULL,
    key            TEXT NOT NULL,
    value          TEXT NOT NULL,
    PRIMARY KEY (environment_id, key)
);

-- app_state テーブル
CREATE TABLE IF NOT EXISTS app_state (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
```

## Correctness Properties

*プロパティとは、システムの全ての有効な実行において真であるべき特性・振る舞い、すなわちシステムが何をすべきかについての形式的な記述である。プロパティは人間が読める仕様と機械検証可能な正しさ保証の橋渡しとなる。*

### Property 1: Collection JSON ラウンドトリップ

*任意の*有効な Collection オブジェクトに対して、JSON にシリアライズしてからデシリアライズした結果は元のオブジェクトと等価である。

**Validates: Requirements 1.7**

### Property 2: ツリー操作後の構造不変条件

*任意の*有効なツリー構造と*任意の*有効な操作（ノード追加、移動、並び替え）に対して、操作後のツリーは以下の不変条件を満たす: 全ノードが単一の親を持ち、循環参照が存在せず、ノードの総数は操作に応じて正しく増減し、最大ネスト深度50を超過しない。

**Validates: Requirements 1.2, 1.4, 1.5, 1.6, 1.9**

### Property 3: 無効なツリー操作の状態不変性

*任意の*有効なツリー構造に対して、無効な操作（存在しない親ノードへの追加、深度超過の移動）を行った場合、ツリーの状態は操作前と完全に同一である。

**Validates: Requirements 1.3, 1.9**

### Property 4: Variable スコープ優先順位

*任意の*変数定義セット（Environment, Collection, Folder 階層, Request）において同一キー名の Variable が複数スコープに存在する場合、Variable_Resolver は最も狭いスコープの値を返す。Folder 内では最もリクエストに近い（深い）Folder の値を優先する。

**Validates: Requirements 3.5, 3.6**

### Property 5: Variable テンプレートのラウンドトリップ

*任意の*有効なテンプレート文字列に対して、パース（プレースホルダ抽出）してトークン列を生成し、それを再結合した結果は元のテンプレート文字列と等しい。

**Validates: Requirements 8.1, 8.5**

### Property 6: Variable の完全解決

*任意の*テンプレート文字列と*任意の*変数セット（テンプレート内の全プレースホルダに対応する変数が定義済み）に対して、解決後のテキストには `{{...}}` パターンが一切含まれない。

**Validates: Requirements 8.2, 8.4**

### Property 7: ネストされたプレースホルダの段階的解決

*任意の*深度 1〜5 のネストされたプレースホルダに対して、Variable_Resolver は内側から順に解決し、全階層の変数が定義されている場合は最終結果が完全に解決された文字列となる。

**Validates: Requirements 8.3**

### Property 8: 未閉じプレースホルダのエラー位置

*任意の*テキスト内の*任意の*位置に `{{` で始まるが `}}` で閉じられていないパターンが存在する場合、Variable_Resolver はその `{{` のテキスト先頭からの文字オフセット位置を含むエラーを返す。

**Validates: Requirements 8.6**

### Property 9: 未定義 Variable の部分解決

*任意の*テンプレートにおいて定義済みと未定義の変数が混在する場合、Variable_Resolver は定義済みの変数のみを解決し、未定義の変数はプレースホルダ `{{name}}` の形式のまま保持する。

**Validates: Requirements 8.7, 3.8**

### Property 10: Variable 循環参照の検出

*任意の*変数グラフにおいて循環参照（A→B→...→A）が存在する場合、Variable_Resolver は循環に関与する全ての Variable 名を含むエラーを返し、解決処理を中断する。

**Validates: Requirements 8.8**

### Property 11: Secret Variable の JSON 除外

*任意の* Environment において、IsSecret=true の Variable は JSON シリアライズ出力に含まれず、IsSecret=false の Variable は JSON に含まれる。

**Validates: Requirements 3.11, 3.12**

### Property 12: URL バリデーション

*任意の*文字列に対して、スキームが http または https であり且つホスト名が空でない場合のみ有効な URL として受理され、それ以外は無効として拒否される。

**Validates: Requirements 2.8**

### Property 13: タイムアウト値バリデーション

*任意の*整数値に対して、1〜300000 の範囲内は有効なタイムアウト値として受理され、範囲外は拒否される。

**Validates: Requirements 2.7**

### Property 14: Bearer Token ヘッダー生成

*任意の*非空トークン文字列に対して、生成される Authorization ヘッダーは `Bearer ` + トークン文字列と等しい。

**Validates: Requirements 4.1**

### Property 15: Basic Auth ヘッダー生成（Base64 ラウンドトリップ）

*任意の*ユーザー名とパスワードの組に対して、生成される Authorization ヘッダーの Base64 部分をデコードすると `username:password` 形式の元の値に戻る。

**Validates: Requirements 4.2**

### Property 16: テスト比較演算の正しさ

*任意の*二つの数値 a, b に対して、比較演算子 eq/neq/gt/lt/gte/lte の結果は数学的な同値/不等/大小関係と一致する。

**Validates: Requirements 5.4**

### Property 17: テストアサーションのヘッダー名照合（大文字小文字不区別）

*任意の*レスポンスヘッダー名とアサーション内のヘッダー名において、大文字小文字のみが異なる場合でも同一ヘッダーとして照合される。

**Validates: Requirements 5.2**

### Property 18: 非JSON レスポンスでの部分アサーション実行

*任意の*非 JSON レスポンスボディに対して、ステータスコードとヘッダーに対するアサーションは正常に実行され、JSONPath ベースのアサーションはスキップとして記録される。

**Validates: Requirements 5.7**

### Property 19: テスト結果サマリーの整合性

*任意の*アサーション結果リストに対して、サマリーの PassCount + FailCount + SkipCount は TotalCount と等しく、FailCount > 0 の場合のみ総合結果が不合格となる。

**Validates: Requirements 5.5**

### Property 20: 履歴保存・取得のラウンドトリップ

*任意の*有効な HistoryEntry に対して、保存した後に ID で取得した結果は元のエントリと等価である。

**Validates: Requirements 6.6**

### Property 21: 履歴のタイムスタンプ降順

*任意の*履歴エントリ群を保存した後、一覧取得の結果はタイムスタンプの降順（最新が先頭）でソートされている。

**Validates: Requirements 6.3**

### Property 22: 履歴の保持上限

*任意の*件数の履歴を保存した後、データベース内の履歴件数は常に 10,000 件以下であり、超過分は最古のエントリから削除される。

**Validates: Requirements 6.5**

### Property 23: CollectionRunner のツリー走査順実行

*任意の*ツリー構造のフォルダ（サブフォルダを含む）に対して、CollectionRunner は深さ優先走査順（ツリー表示順）でリクエストを実行する。

**Validates: Requirements 9.1, 9.6**

### Property 24: CollectionRunner のサマリー整合性

*任意の*実行結果リストに対して、Success + Failed + Skipped は合計実行数と等しく、TotalDuration は各リクエストの応答時間の合計以上である。

**Validates: Requirements 9.3**

### Property 25: CollectionRunner のデフォルト継続動作

*任意の*リクエストリスト中の*任意の*位置でリクエストが失敗（ネットワークエラーまたは変数解決失敗）した場合、StopOnError=false（デフォルト）では後続の全リクエストが実行される。

**Validates: Requirements 9.4, 9.9**

### Property 26: CollectionRunner のエラー時停止動作

*任意の*リクエストリスト中の*任意の*位置でリクエストが失敗し StopOnError=true の場合、失敗位置以降のリクエストは全てスキップとして記録される。

**Validates: Requirements 9.5**

### Property 27: プリリクエストの循環参照検出

*任意の*プリリクエスト参照グラフにおいて循環（A→B→...→A）が存在する場合、実行開始前にエラーが返される。

**Validates: Requirements 10.8**

### Property 28: プリリクエスト失敗時の本体中止

*任意の*プリリクエストチェーンにおいて*任意の*位置でエラーが発生した場合、本体リクエストの送信は中止され、失敗したプリリクエストの情報が結果に含まれる。

**Validates: Requirements 10.5**

### Property 29: プリリクエスト値抽出の伝播

*任意の*プリリクエストのレスポンスから JSONPath で抽出された値は、後続のリクエスト（他のプリリクエストおよび本体リクエスト）の Variable 解決で利用可能になる。

**Validates: Requirements 10.6**

### Property 30: curl コマンドのシェルエスケープ

*任意の*文字列（シングルクォート含む）に対して、シェルエスケープ処理後の文字列を zsh/bash が解釈すると元の文字列に戻る。

**Validates: Requirements 13.4**

### Property 31: curl コマンドの全要素包含

*任意の*リクエスト定義（メソッド、URL、ヘッダー、ボディ、認証設定を含む）から生成される curl コマンドには、定義された全要素に対応するフラグ（-X, -H, -d / --data-binary）が含まれる。

**Validates: Requirements 13.1, 13.3**

### Property 32: Variable キー名バリデーション

*任意の*文字列に対して、英数字・アンダースコア・ハイフンのみで構成される 1〜128 文字の文字列のみが有効なキー名として受理され、それ以外は拒否される。

**Validates: Requirements 3.3**

### Property 33: Variable 補完候補のフィルタリング

*任意の*変数名リストとフィルタ文字列に対して、補完候補には前方一致（大文字小文字不区別）する変数のみが含まれ、一致しない変数は含まれない。

**Validates: Requirements 11.4**

### Property 34: 抽出ルール実行時のJSON値型変換

*任意の*JSON値に対して、スカラー値（文字列・数値・真偽値・null）は文字列に変換され、配列またはオブジェクトはJSON文字列に変換されてVariableにセットされる。

**Validates: Requirements 12.3**

### Property 35: 抽出ルールのパス不一致時の既存値保持

*任意の*レスポンスに対して JSONPath 式に該当する値が存在しない場合、既存の同名 Variable の値は変更されない。

**Validates: Requirements 12.7**

## Error Handling

### エラー分類

| カテゴリ | エラー種別 | 対応方針 |
|---------|----------|---------|
| バリデーション | URL 無効、Variable 名無効、深度超過 | 即座にエラーを返し操作を拒否 |
| 解決エラー | Variable 未定義、循環参照、未閉じプレースホルダ | エラー詳細（変数名、位置）を返し操作を中止 |
| ネットワーク | タイムアウト、DNS 解決失敗、接続拒否、TLS 失敗 | エラー種別を分類して返却 |
| 永続化 | JSON パースエラー、DB 接続失敗、書き込み失敗 | 原因と対象を含むエラーを返却、データ状態を維持 |
| 実行時 | プリリクエスト失敗、テスト不合格 | コンテキストに応じて中止または継続 |

### エラー型定義

```go
// domain/model/errors.go
type AppError struct {
    Code    ErrorCode `json:"code"`
    Message string    `json:"message"`
    Details any       `json:"details,omitempty"`
}

type ErrorCode string

const (
    // バリデーション
    ErrInvalidURL          ErrorCode = "INVALID_URL"
    ErrInvalidVariableKey  ErrorCode = "INVALID_VARIABLE_KEY"
    ErrDepthExceeded       ErrorCode = "DEPTH_EXCEEDED"
    ErrNodeNotFound        ErrorCode = "NODE_NOT_FOUND"
    ErrDuplicateName       ErrorCode = "DUPLICATE_NAME"
    ErrLimitExceeded       ErrorCode = "LIMIT_EXCEEDED"

    // Variable 解決
    ErrVariableUndefined   ErrorCode = "VARIABLE_UNDEFINED"
    ErrCircularReference   ErrorCode = "CIRCULAR_REFERENCE"
    ErrUnclosedPlaceholder ErrorCode = "UNCLOSED_PLACEHOLDER"

    // ネットワーク
    ErrTimeout             ErrorCode = "TIMEOUT"
    ErrDNSResolution       ErrorCode = "DNS_RESOLUTION"
    ErrConnectionRefused   ErrorCode = "CONNECTION_REFUSED"
    ErrTLSHandshake        ErrorCode = "TLS_HANDSHAKE"

    // 永続化
    ErrJSONParse           ErrorCode = "JSON_PARSE"
    ErrDBConnection        ErrorCode = "DB_CONNECTION"
    ErrFileWrite           ErrorCode = "FILE_WRITE"

    // 認証
    ErrEmptyToken          ErrorCode = "EMPTY_TOKEN"
    ErrEmptyCredentials    ErrorCode = "EMPTY_CREDENTIALS"

    // 実行
    ErrPreRequestFailed    ErrorCode = "PRE_REQUEST_FAILED"
    ErrRefNotFound         ErrorCode = "REF_NOT_FOUND"
)
```

### エラーハンドリング方針

1. **ドメイン層**: エラーは `AppError` 型で返す。Go の `error` インターフェースを実装する
2. **アプリケーション層**: ドメインエラーをそのまま上位に伝播。トランザクション境界でロールバック
3. **プレゼンテーション層**: `AppError` を JSON にシリアライズしてフロントエンドに返す
4. **フロントエンド**: エラーコードに基づいて適切な UI メッセージを表示

### 回復戦略

- **永続化エラー**: 書き込み失敗時はメモリ上のデータを維持し、再試行可能な状態を保つ
- **ネットワークエラー**: エラー詳細を表示し、ユーザーが再実行可能にする
- **DB 起動失敗**: アプリケーション起動を中止し、エラー内容を表示する
- **CollectionRunner 内のエラー**: デフォルトは継続、StopOnError 有効時は停止

## Testing Strategy

### テスト方針

本プロジェクトでは**ユニットテスト**と**プロパティベーステスト（PBT）**の二本立てで品質を確保する。

- **ユニットテスト**: 具体的な入出力例、エッジケース、エラー条件の検証
- **プロパティベーステスト**: ドメインロジックの普遍的な性質を任意の入力で検証
- **統合テスト**: SQLite 永続化、HTTP 通信のインテグレーションポイント

### PBT 設定

- **ライブラリ**: `testing/quick`（Go 標準ライブラリ）を基本とし、不足する場合は自前ジェネレータで補完する
- **反復回数**: 各プロパティテストにつき最低 100 回
- **タグ形式**: `// Feature: api-client-core, Property {N}: {title}`

### テスト対象と手法の対応

| コンポーネント | テスト手法 | 対象プロパティ |
|-------------|----------|-------------|
| VariableResolver | PBT + Unit | Property 4〜10, 32 |
| Collection ツリー操作 | PBT + Unit | Property 1〜3 |
| TestRunner | PBT + Unit | Property 16〜19 |
| RequestEngine（認証ヘッダー） | PBT | Property 14, 15 |
| RequestEngine（バリデーション） | PBT + Unit | Property 12, 13 |
| CurlGenerator | PBT + Unit | Property 30, 31 |
| HistoryStore | PBT + Integration | Property 20〜22 |
| CollectionRunner | PBT + Unit | Property 23〜26 |
| PreRequest 実行 | PBT + Unit | Property 27〜29 |
| Environment 永続化 | PBT + Unit | Property 11 |
| Variable 補完 | PBT + Unit | Property 33 |
| 値抽出 | PBT + Unit | Property 34, 35 |

### テスト優先順位

1. **最優先**: VariableResolver（Property 4〜10） — 全コンポーネントの基盤
2. **高優先**: TestRunner（Property 16〜19）、Collection ツリー操作（Property 1〜3）
3. **中優先**: CurlGenerator（Property 30, 31）、認証ヘッダー生成（Property 14, 15）
4. **通常**: CollectionRunner（Property 23〜26）、履歴管理（Property 20〜22）

### フロントエンドテスト

- **フレームワーク**: Vitest + @testing-library/svelte
- **対象**: services 層のユースケースロジック、Store の状態管理
- **モック**: `api/` レイヤーをモック化し、Wails バインディングに依存しないテスト
- **Variable 補完ロジック**: フィルタリングの PBT を Vitest + fast-check で実施

