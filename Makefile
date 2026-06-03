.PHONY: dev build clean frontend-install frontend-build frontend-dev frontend-docker

# Build frontend via Docker then run the app (no local Node required)
dev: frontend-docker
	export PATH="$$PATH:$$(go env GOPATH)/bin" && wails dev -s -skipbindings

# Build production binary
build: frontend-docker
	export PATH="$$PATH:$$(go env GOPATH)/bin" && wails build -s -skipbindings

# Build frontend using Docker (no local Node.js required)
frontend-docker:
	./scripts/build-frontend.sh

# --- Run these inside devcontainer ---

# Install frontend dependencies
frontend-install:
	cd frontend && npm install

# Build frontend assets
frontend-build:
	cd frontend && npm run build

# Run frontend dev server (for browser-based development)
frontend-dev:
	cd frontend && npm run dev

# --- Utilities ---
clean:
	rm -rf build/bin frontend/dist frontend/node_modules
