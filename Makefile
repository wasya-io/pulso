WAILS := $(HOME)/go/bin/wails

.PHONY: build build-with-bindings run restart frontend frontend-install frontend-build frontend-dev clean

# フロントエンド + アプリ全体をビルド（通常の変更時）
build: frontend
	$(WAILS) build -skipbindings -s

# Go の構造体・ハンドラーを変更した場合はバインディングも再生成
build-with-bindings: frontend
	$(WAILS) build -s

# アプリを起動（ログは /tmp/api-client.log に出力）
run:
	./build/bin/api-client.app/Contents/MacOS/api-client > /tmp/api-client.log 2>&1 &
	@echo "Started. Logs: /tmp/api-client.log"
	@echo "Stop with: make stop"

# ビルドして起動
restart: build run

# フロントエンドのみ Docker でビルド
frontend:
	docker run --rm \
	  -v "$(PWD)/frontend:/app" \
	  -w /app \
	  node:22-alpine \
	  sh -c "npm run build"

# --- ユーティリティ ---

# ログを tail する
logs:
	tail -f /tmp/api-client.log

# アプリを停止
stop:
	pkill -f "api-client.app/Contents/MacOS/api-client" || true

# フロントエンド依存関係のインストール（Docker コンテナ内）
frontend-install:
	docker run --rm \
	  -v "$(PWD)/frontend:/app" \
	  -w /app \
	  node:22-alpine \
	  sh -c "npm install"

# ビルド成果物を削除
clean:
	rm -rf build/bin frontend/dist
