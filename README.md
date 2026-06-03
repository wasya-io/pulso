# API Client

A native macOS API client built with Wails + Go + Svelte.

## Architecture

- **Backend (Go)**: HTTP request engine, collection management, authentication
- **Frontend (Svelte)**: UI built with Svelte + Vite
- **Runtime (Wails)**: Native macOS window with WebKit rendering

## Prerequisites

### Host (macOS)

- Go 1.21+
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### DevContainer (for frontend development)

- Node.js 22 (provided by the devcontainer image)

## Development Workflow

### 1. Frontend development (in devcontainer)

```bash
# Install dependencies
make frontend-install

# Start dev server (accessible at http://localhost:5173)
make frontend-dev
```

### 2. Run the app (on macOS host)

```bash
# Build frontend first (in devcontainer or with Node available)
make frontend-build

# Run the native app
make dev
```

### 3. Build for production

```bash
make build
```

The binary will be at `build/bin/api-client`.

## Project Structure

```
.
├── app.go              # Go backend logic (HTTP client engine)
├── main.go             # Wails app entry point
├── frontend/           # Svelte frontend
│   ├── src/
│   │   ├── App.svelte  # Main UI component
│   │   ├── main.js     # Entry point
│   │   └── style.css   # Global styles
│   └── package.json
├── build/              # Build configuration & assets
├── .devcontainer/      # DevContainer config for frontend dev
├── Makefile            # Development commands
└── wails.json          # Wails project config
```
