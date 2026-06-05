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

#### フロントエンドビルド（Docker コンテナ内）

```bash
docker run --rm -v "$(pwd)/frontend:/app" -w /app node:22-alpine sh -c "npm install && npm run build"
```

これにより `frontend/dist/` にビルド済みアセットが生成される。

#### Wails ビルド（フロントエンドスキップ）

フロントエンドを既にビルド済みの場合、Wails ビルド時にフロントエンドビルドをスキップする：

```bash
~/go/bin/wails build -skipbindings -s
```

- `-skipbindings`: TypeScript バインディング生成をスキップ（既に生成済みの場合）
- `-s`: フロントエンドビルドをスキップ（`frontend/dist/` を使用）

生成されたアプリ: `build/bin/api-client.app`

#### アプリの起動

```bash
open build/bin/api-client.app
```

#### PATH に追加する場合（オプション）

ユーザーが `wails` コマンドを短く実行したい場合は、`~/.zshrc` に以下を追加してもらう：

```bash
export PATH="$HOME/go/bin:$PATH"
```

その後、`source ~/.zshrc` を実行するか、ターミナルを再起動する。

**エージェントは PATH の変更をユーザーに強制しないこと。** フルパスでの実行が本プロジェクトの標準である。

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
