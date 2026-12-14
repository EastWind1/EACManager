#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="$SCRIPT_DIR/.env"

if [[ ! -f "$ENV_FILE" ]]; then
    echo "未找到 $ENV_FILE，请先按 README 配置环境变量" >&2
    exit 1
fi

# get_cfg KEY [DEFAULT]
# 优先级：环境变量 > .env > 默认值
get_cfg() {
    local key="$1"
    local default="${2:-}"
    local val

    if [[ -n "${!key:-}" ]]; then
        val="${!key}"
    else
        val=$(grep -m1 "^${key}=" "$ENV_FILE" | cut -d= -f2- | tr -d '\r')
        val="${val:-$default}"
    fi

    echo "$val"
}

TS=$(date +"%Y%m%d_%H%M%S")

tar -zcvf "./attachment_${TS}.tar.gz" $SCRIPT_DIR/backend-go/attachment
docker exec eac-postgres pg_dump -U "$(get_cfg DB_USERNAME)" -d "$( get_cfg DB_NAME)" >"./pg_dump_${TS}.sql"
