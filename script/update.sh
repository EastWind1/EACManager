#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$ROOT_DIR/backend-java"
mvn -B versions:update-parent versions:update-properties versions:use-latest-releases \
    -DallowSnapshots=false -DgenerateBackupPoms=false

cd "$ROOT_DIR/backend-go"
go get -u ./...
go mod tidy

cd "$ROOT_DIR/frontend"
pnpm up

cd "$ROOT_DIR/test"
pnpm up

cd "$ROOT_DIR/ocr-server"
uv sync -U
