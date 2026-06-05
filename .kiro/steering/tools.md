# 開発ツール情報

本プロジェクトで使用する開発ツールに関する情報と注意事項をまとめる。

---

## Wails CLI

### インストール状況

- **インストール先**: `~/go/bin/wails`
- **バージョン**: v2.12.0
- **インストール方法**: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### 重要な注意事項

#### PATH の確認が必須

`which wails` で見つからない場合でも、`~/go/bin/wails` に既にインストールされている可能性が高い。
以下のコマンドで確認すること：

```bash
~/go/bin/wails version
```

インストール済みの場合、このコマンドでバージョンが表示される。

#### コマンド実行方法

本プロジェクトでは `~/go/bin` を PATH に追加していないため、Wails コマンドは**フルパス**で実行する：

```bash
# 開発サーバー起動
~/go/bin/wails dev

# プロダクションビルド
~/go/bin/wails build

# バージョン確認
~/go/bin/wails version

# 医師による環境チェック（依存関係の確認）
~/go/bin/wails doctor
```

### ビルド戦略（Node.js 不要）

本プロジェクトでは、ホスト環境に Node.js をインストールせず、**Docker コンテナ内でフロントエンドをビルド**し、その成果物を Wails に組み込む戦略を採用している。

**通常は `make build` または `make restart` を使えばよい**（後述の「Make コマンド」セクション参照）。

手動で実行する場合は以下の通り：

```bash
# フロントエンドビルド（Docker コンテナ内）
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm run build"

# Wails ビルド（バインディング生成をスキップする場合）
~/go/bin/wails build -skipbindings -s

# バインディングを再生成する場合（ハンドラー・構造体変更時）
~/go/bin/wails build -s
```

生成されたアプリ: `build/bin/api-client.app`

#### アプリの起動

```bash
# make を使う場合（推奨）
make run

# 直接起動する場合
./build/bin/api-client.app/Contents/MacOS/api-client > /tmp/api-client.log 2>&1 &
```

---

## Make コマンド（推奨ビルド手順）

プロジェクトルートの `Makefile` に標準的なビルド・実行コマンドがまとめられている。
**基本的にはこれを使えばよい。**

### よく使うコマンド

```bash
make build                # 通常の変更時（フロント + Go）→ ビルド
make build-with-bindings  # Go のハンドラー / 構造体を変更した場合（バインディング再生成）
make run                  # アプリ起動（バックグラウンド、ログ → /tmp/api-client.log）
make restart              # ビルドして起動を一発で実行
make stop                 # 起動中のアプリを停止
make logs                 # /tmp/api-client.log を tail
make frontend             # フロントエンドのみ Docker でリビルド
make clean                # ビルド成果物を削除（build/bin, frontend/dist）
```

### どれを使うか

| 変更内容 | コマンド |
|----------|---------|
| Svelte / JS のみ変更 | `make build` |
| Go のロジック（ハンドラー以外）を変更 | `make build` |
| Go のハンドラーメソッド・Input/Output 構造体を変更 | `make build-with-bindings` |
| ビルドして即確認したい | `make restart` |

### 内部の動作

- `make build` = Docker でフロントエンドビルド → `wails build -skipbindings -s`
- `make build-with-bindings` = Docker でフロントエンドビルド → `wails build -s`（TypeScript バインディング再生成）
- `make run` = バイナリを直接起動してバックグラウンドで実行
- Wails は `$(HOME)/go/bin/wails` のフルパスで呼び出す（PATH 不要）

---

## Node.js / npm

### インストール確認

フロントエンド開発には Node.js と npm が必要。以下で確認：

```bash
node --version
npm --version
```

### フロントエンド依存関係

```bash
cd frontend
npm install
```

本プロジェクトでは既に `frontend/node_modules/` がインストール済み。

---

## Go ツール

### バージョン

Go 1.21 以上を推奨。

```bash
go version
```

### GOPATH

本環境では `GOPATH=/Users/missy/go` に設定されている。

Go でインストールしたツールは `$GOPATH/bin/` に配置される。
