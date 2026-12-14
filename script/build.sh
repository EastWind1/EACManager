#!/bin/bash
set -euo pipefail

# 设置目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
OCR_DIR="$ROOT_DIR/ocr-server"
BACKEND_JAVA_DIR="$ROOT_DIR/backend-java"
BACKEND_GO_DIR="$ROOT_DIR/backend-go"
FRONTEND_DIR="$ROOT_DIR/frontend"
DEPLOY_SRC_DIR="$ROOT_DIR/deploy"
BUNDLE_DIR="$ROOT_DIR/dist"
BUNDLE_HTML="$BUNDLE_DIR/frontend/html"
BUNDLE_CONF="$BUNDLE_DIR/frontend/conf"
BUNDLE_DATABASE="$BUNDLE_DIR/database"


# 打包 Java 后端
echo "[1/4] 打包 Java 后端..."
cd "$BACKEND_JAVA_DIR"
mvn clean package

# 打包 Go 后端
echo "[2/4] 打包 Go 后端..."
cd "$BACKEND_GO_DIR"
export GOOS=linux GOARCH=amd64 CGO_ENABLED=0
go vet ./...
go test ./...
go build -ldflags="-s -w" -o target/backend-go cmd/main.go

# 打包前端
echo "[3/4] 打包前端..."
cd "$FRONTEND_DIR"
vp i
vpr build

# 组装部署包
echo "[4/4] 组装部署包..."
rm -rf "$BUNDLE_DIR"
mkdir -p "$BUNDLE_DIR" "$BUNDLE_DATABASE" "$BUNDLE_CONF" "$BUNDLE_HTML"

# 拷贝 deploy 配置、 SQL 脚本
if [[ -f "$DEPLOY_SRC_DIR/.env" ]]; then
    cp "$DEPLOY_SRC_DIR/.env" "$BUNDLE_DIR/.env"
else
    echo "提示：$DEPLOY_SRC_DIR/.env 不存在，部署前请按 README 配置环境变量" >&2
fi
cp "$DEPLOY_SRC_DIR/compose.yml" "$DEPLOY_SRC_DIR/compose-java.yml" "$BUNDLE_DIR/"
cp "$DEPLOY_SRC_DIR/Caddyfile" "$BUNDLE_CONF/Caddyfile"
cp "$ROOT_DIR/database/"*.sql "$BUNDLE_DATABASE/"

# 拷贝 Java 交付物
mkdir -p "$BUNDLE_DIR/backend-java"
find "$BACKEND_JAVA_DIR/target" -maxdepth 1 -name "*.jar" -type f \
    -exec java -Djarmode=tools -jar {} extract --destination "$BUNDLE_DIR/backend-java" \;

# 拷贝 Go 交付物
mkdir -p "$BUNDLE_DIR/backend-go"
cp -r "$BACKEND_GO_DIR/target"/* "$BUNDLE_DIR/backend-go/"
chmod +x "$BUNDLE_DIR/backend-go/backend-go"

# 拷贝 OCR 服务源码
mkdir -p "$BUNDLE_DIR/ocr-server"
cp "$OCR_DIR/Dockerfile" "$OCR_DIR/pyproject.toml" "$OCR_DIR/uv.lock" "$BUNDLE_DIR/ocr-server/"
cp -r "$OCR_DIR/src" "$BUNDLE_DIR/ocr-server/src"

# 拷贝前端交付物
cp -r "$FRONTEND_DIR/dist"/* "$BUNDLE_HTML/"

echo "构建和拷贝完成：$BUNDLE_DIR"
