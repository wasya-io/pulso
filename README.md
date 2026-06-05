# API Client

macOS ネイティブ API クライアントアプリケーション

## 概要

Wails + Go + Svelte で構築された、軽量でクラウド不要の API クライアント。チーム開発での利用を想定し、コレクションやリクエスト定義は JSON 形式で git 管理可能。

## 技術スタック

- **フレームワーク**: Wails v2
- **バックエンド**: Go 1.21+
- **フロントエンド**: Svelte
- **データベース**: SQLite (modernc.org/sqlite - Pure Go実装)
- **アーキテクチャ**: レイヤードアーキテクチャ + CQRS

## 主な機能

### コア機能（実装済み）
- ✅ **コレクション管理**: ツリー構造でのリクエスト整理
- ✅ **環境変数管理**: dev/staging/prod 等の環境切替
- ✅ **Variable 解決**: スコープ優先順位に基づく `{{variable}}` 解決
- ✅ **リクエスト送信**: HTTP クライアント (GET/POST/PUT/PATCH/DELETE/HEAD/OPTIONS)
- ✅ **認証**: Bearer Token / Basic Auth
- ✅ **レスポンステスト**: ステータス、ヘッダー、JSONPath アサーション
- ✅ **プリリクエスト**: 前処理リクエストの自動実行
- ✅ **コレクションランナー**: フォルダ内リクエストの連続実行
- ✅ **履歴管理**: リクエスト/レスポンス履歴の保存・検索
- ✅ **curl コマンド生成**: リクエストから curl コマンドを生成

### アーキテクチャ

```
internal/
├── domain/              # ビジネスロジック層
│   ├── model/           # エンティティ・値オブジェクト
│   ├── repository/      # リポジトリインターフェース
│   └── service/         # ドメインサービス
├── application/         # アプリケーション層
│   ├── command/         # Write操作（CQRS）
│   └── query/           # Read操作（CQRS）
├── infrastructure/      # インフラ層
│   ├── http/            # HTTPクライアント実装
│   ├── persistence/     # 永続化実装
│   └── sqlite/          # SQLite接続・マイグレーション
└── presentation/        # プレゼンテーション層
    └── *_handler.go     # Wails バインディング

frontend/src/
├── api/                 # Wails バインディング ラッパー
├── services/
│   ├── stores/          # Svelte Store（状態管理）
│   └── usecases/        # ユースケースロジック
└── components/          # UI コンポーネント
```

## セットアップ

### 前提条件

- Go 1.21 以上
- Node.js 16 以上
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

### 開発サーバー起動

```bash
# 依存関係のインストール
go mod download
cd frontend && npm install && cd ..

# 開発サーバー起動
wails dev
```

### ビルド

```bash
# プロダクションビルド
wails build

# 成果物
build/bin/api-client.app
```

## テスト

```bash
# 全テスト実行
go test ./internal/... -v

# カバレッジ付き
go test ./internal/... -cover

# 特定パッケージのテスト
go test ./internal/domain/service/... -v
```

**テスト結果（現在）:**
- ✅ 全テスト合格
- ✅ Domain層: 81.6% カバレッジ
- ✅ JSONPath: 95.5% カバレッジ
- ✅ Persistence層: 79.3% カバレッジ

## データ保存場所

- **コレクション・環境変数**: `./collections/`, `./environments/` (JSON、git管理可能)
- **Secret変数・履歴**: `~/Library/Application Support/api-client/` (SQLite)

## プロジェクト規約

- ドキュメント・コメントは日本語で記述
- コードの識別子は英語
- レイヤードアーキテクチャに従い、依存の方向は外側→内側（DIP）
- リポジトリはCQRSで分離（QueryRepository / CommandRepository）

## 開発状況

**実装進捗: 95%（20/21タスク完了）**

- [x] ドメイン層・インフラ層の完全実装
- [x] アプリケーション層・プレゼンテーション層の実装
- [x] フロントエンドの基礎実装（API層、Store層、基本UI）
- [ ] Wails dev/build での動作確認

## Wails開発の次のステップ

1. Wails CLI をインストール:
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

2. フロントエンドの依存関係をインストール:
   ```bash
   cd frontend && npm install
   ```

3. 開発サーバーを起動:
   ```bash
   wails dev
   ```

## ライセンス

MIT
