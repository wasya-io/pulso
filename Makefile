.PHONY: dev build clean frontend-install frontend-build

# Run the full app (requires frontend to be built first)
# Run this on the host (macOS) after building frontend in devcontainer
dev:
	export PATH="$$PATH:$$(go env GOPATH)/bin" && wails dev

# Build production binary
build:
	export PATH="$$PATH:$$(go env GOPATH)/bin" && wails build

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
