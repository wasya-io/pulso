# アーキテクチャ方針

本プロジェクトでは **レイヤードアーキテクチャ** と **CQRS（リポジトリレベル）** を採用する。
目的はビジネスロジックと外部境界の分離によるテスタビリティの確保である。

---

## 基本原則

- 依存の方向は **外側 → 内側** の一方向に厳密に守る（DIP: 依存性逆転の原則）
- 内側のレイヤーが外側のレイヤーに依存してはならない
- レイヤー間の境界は **インターフェース（抽象）** で定義し、実装は外側のレイヤーに置く
- 各レイヤーの責任を明確に分離し、単体テストが容易な構造を維持する

---

## Go バックエンド レイヤー構成

```
internal/
├── presentation/     # Wails バインディング（UI との境界）
│   └── handler.go    # Wails に Bind する struct / メソッド
├── application/      # ユースケース / アプリケーションサービス
│   ├── command/      # Write 操作（CQRS: Command 側）
│   └── query/        # Read 操作（CQRS: Query 側）
├── domain/           # ビジネスロジック / エンティティ / ドメインサービス
│   ├── model/        # エンティティ・値オブジェクト
│   └── repository/   # リポジトリインターフェース定義
└── infrastructure/   # 外部通信・永続化の実装
    ├── http/         # HTTP クライアント実装
    ├── persistence/  # SQLite リポジトリ実装
    └── sqlite/       # DB 接続・マイグレーション
```

### 各レイヤーの責務

| レイヤー | 責務 | 依存先 |
|---------|------|--------|
| **presentation** | Wails バインディング、リクエスト/レスポンスの変換 | application |
| **application** | ユースケースの実行、トランザクション境界 | domain |
| **domain** | ビジネスルール、エンティティ、リポジトリインターフェース | なし（最内層） |
| **infrastructure** | 外部システムとの通信、リポジトリ実装 | domain（インターフェースを実装） |

### CQRS ルール（Go）

- データアクセスは **QueryRepository**（読み取り専用）と **CommandRepository**（書き込み専用）に分離する
- QueryRepository: 表示用に最適化された読み取り専用メソッドを提供する
- CommandRepository: 作成・更新・削除の操作を提供する
- インターフェースは `domain/repository/` に定義し、実装は `infrastructure/persistence/` に置く
- Read モデルと Write モデルで同じ型を共有してよいが、リポジトリのインターフェースは必ず分離する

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
```

---

## Svelte フロントエンド レイヤー構成

```
frontend/src/
├── components/       # UI コンポーネント（表示層）
│   ├── common/       # 汎用 UI パーツ
│   └── features/     # 機能単位のコンポーネント
├── services/         # ビジネスロジック・状態管理
│   ├── stores/       # Svelte Store（アプリ状態）
│   └── usecases/     # ユースケースロジック
└── api/              # Wails バインディング呼び出し（外部境界）
    └── wails.js      # Wails Go 関数のラッパー
```

### 各レイヤーの責務

| レイヤー | 責務 | 依存先 |
|---------|------|--------|
| **components** | UI 表示・ユーザー入力の受付 | services |
| **services** | 状態管理・ビジネスロジック・ユースケース | api |
| **api** | Wails バインディングの呼び出し（外部境界の抽象化） | なし（最外層だが抽象で隠蔽） |

### フロントエンド ルール

- コンポーネントは Wails バインディングを直接呼び出さない。必ず `services/` 経由でアクセスする
- `api/` レイヤーは Wails の自動生成コード（`wailsjs/`）をラップし、型変換やエラーハンドリングを一元化する
- 状態管理は Svelte Store を使用する
- コンポーネントはできる限り Presentational（表示専用）と Container（ロジック接続）に分ける

---

## 永続化

- **データベース**: SQLite（`modernc.org/sqlite` — Pure Go 実装、CGo 不要）
- **保存先**: OS のアプリデータディレクトリ（macOS: `~/Library/Application Support/api-client/`）
- **マイグレーション**: Go コード内で embed したSQL マイグレーションファイルにより管理する
- **保存対象**: リクエストコレクション、環境変数設定、リクエスト履歴

---

## テスト方針

- **domain 層**: 外部依存なしで純粋にユニットテスト可能
- **application 層**: リポジトリインターフェースを mock してテスト
- **infrastructure 層**: インメモリ SQLite または テスト用 DB ファイルで統合テスト
- **presentation 層**: Wails のバインディングを通した E2E レベルのテスト
- **フロントエンド**: `api/` レイヤーを mock してコンポーネント・サービスを個別テスト
