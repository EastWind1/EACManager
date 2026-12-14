#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
ENV_FILE="$ROOT_DIR/.env"
BUNDLE_DIR="$ROOT_DIR/dist"

if [[ ! -d "$BUNDLE_DIR" ]]; then
    echo "未找到部署包 $BUNDLE_DIR，请先执行 scripts/build.sh" >&2
    exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
    echo "未找到 $ENV_FILE，请先按 README 配置环境变量" >&2
    exit 1
fi

set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a

TS=$(date +"%Y%m%d_%H%M%S")

cd "$BUNDLE_DIR/backend-go"
tar -zcvf "./attachment_${TS}.tar.gz" ./attachment
docker exec eac-postgres pg_dump -U "${DB_USERNAME}" -d "${DB_NAME}" >"./pg_dump_${TS}.sql"
