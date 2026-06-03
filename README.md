# API Client

Wails + Go + Svelte で構築する macOS ネイティブ API クライアント。

## アーキテクチャ

- **バックエンド (Go)**: HTTP リクエストエンジン、コレクション管理、認証処理
- **フロントエンド (Svelte)**: Svelte + Vite による UI
- **ランタイム (Wails)**: WebKit 描画による macOS ネイティブウィンドウ

## 前提条件

### ホスト (macOS)

- Go 1.21 以上
- Docker
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### DevContainer（フロントエンド開発用）

- Node.js 22（devcontainer イメージに含まれる）

## 開発ワークフロー

### 1. ビルド＆実行（macOS ホスト上、Node.js 不要）

```bash
# Docker でフロントエンドをビルドしてアプリを起動
make dev

# ステップごとに実行する場合:
make frontend-docker   # Docker でフロントエンドをビルド
make dev               # アプリを起動
```

### 2. フロントエンド開発（devcontainer 内）

```bash
# 依存パッケージのインストール
make frontend-install

# 開発サーバーを起動（http://localhost:5173 でアクセス可能）
make frontend-dev
```

### 3. プロダクションビルド

```bash
make build
```

アプリバンドルは `build/bin/api-client.app` に出力されます。

## プロジェクト構成

```
.
├── app.go              # Go バックエンドロジック（HTTP クライアントエンジン）
├── main.go             # Wails アプリのエントリーポイント
├── frontend/           # Svelte フロントエンド
│   ├── src/
│   │   ├── App.svelte  # メイン UI コンポーネント
│   │   ├── main.js     # エントリーポイント
│   │   └── style.css   # グローバルスタイル
│   └── package.json
├── build/              # ビルド設定・アセット
├── .devcontainer/      # フロントエンド開発用 DevContainer 設定
├── .kiro/steering/     # ステアリングファイル（プロジェクト規約）
├── Makefile            # 開発コマンド
└── wails.json          # Wails プロジェクト設定
```
