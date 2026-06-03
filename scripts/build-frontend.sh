#!/bin/bash
# Build frontend assets using Docker (no local Node.js required)
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo "Building frontend with Docker..."
docker run --rm \
  -v "$PROJECT_DIR/frontend:/app" \
  -w /app \
  node:22-alpine \
  sh -c "npm install && npm run build"

echo "Frontend build complete: frontend/dist/"
