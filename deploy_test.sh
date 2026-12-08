#!/usr/bin/env bash
set -euo pipefail

# Match the deployment conventions used by ../MCP/deploy_test.sh.
ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"
REMOTE="root@172.16.3.34"
REMOTE_DIR="/data/adn-report-ai"
BUILD_DIR="$ROOT_DIR/.cache/deploy"
STAGE=false
SYNC_CONFIG=false
for argument in "$@"; do
    case "$argument" in
        --stage) STAGE=true ;;
        --sync-config) SYNC_CONFIG=true ;;
        *) echo "用法：$0 [--stage] [--sync-config]" >&2; exit 2 ;;
    esac
done
SSH=(ssh -o BatchMode=yes -o ConnectTimeout=10)
SCP=(scp -o BatchMode=yes -o ConnectTimeout=10)
mkdir -p "$BUILD_DIR"
chmod 700 "$BUILD_DIR"
echo "构建 Vue 与 Linux amd64 程序..."
GOARCH=amd64 bash "$ROOT_DIR/scripts/build-linux.sh" "$BUILD_DIR/adn-report"

REMOTE_CONFIG="$("${SSH[@]}" "$REMOTE" "if test -f '$REMOTE_DIR/etc/config.yaml'; then echo true; else echo false; fi")"
if [[ "$REMOTE_CONFIG" == false || "$SYNC_CONFIG" == true ]]; then
    install -m 600 "$ROOT_DIR/etc/config.yaml" "$BUILD_DIR/config.yaml"
fi

"${SSH[@]}" "$REMOTE" "mkdir -p '$REMOTE_DIR/.staging' '$REMOTE_DIR/etc' '$REMOTE_DIR/data/csv' /data/log/go/adt-go/adn-report-ai; chmod 700 '$REMOTE_DIR/.staging' '$REMOTE_DIR/etc' '$REMOTE_DIR/data' '$REMOTE_DIR/data/csv' /data/log/go/adt-go/adn-report-ai"
"${SCP[@]}" "$BUILD_DIR/adn-report" "$REMOTE:$REMOTE_DIR/.staging/adn-report"
"${SCP[@]}" deploy/adn-report-ai.service deploy/activate.sh "$REMOTE:$REMOTE_DIR/.staging/"
if [[ "$REMOTE_CONFIG" == false || "$SYNC_CONFIG" == true ]]; then
    "${SCP[@]}" "$BUILD_DIR/config.yaml" "$REMOTE:$REMOTE_DIR/.staging/config.yaml"
fi
"${SSH[@]}" "$REMOTE" "bash '$REMOTE_DIR/.staging/activate.sh' '$STAGE' '$SYNC_CONFIG'"
