#!/usr/bin/env bash
# 在开发机构建包含 Vue 页面的 Linux 二进制，服务器无需 Node/Go。
set -euo pipefail
ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
output="${1:-dist-linux/adn-report}"
source "$ROOT_DIR/scripts/node_env.sh"
adn_setup_node

# goenv can leave the interactive shell's older GOROOT in the build environment.
unset GOROOT
go_command=(go)
required_go="$(awk '$1 == "go" {print $2; exit}' go.mod)"
if command -v goenv >/dev/null 2>&1 && goenv prefix "$required_go" >/dev/null 2>&1; then
    export GOENV_VERSION="$required_go"
    go_command=(goenv exec go)
fi
go_version="$("${go_command[@]}" env GOVERSION)"
compiler_version="$("${go_command[@]}" tool compile -V)"
printf '使用 Go %s（%s）\n' "${go_version#go}" "$compiler_version"

export GOCACHE="$ROOT_DIR/.cache/go-build"
"${NPM:-npm}" --prefix web ci --cache "$ROOT_DIR/.cache/npm"
"${NPM:-npm}" --prefix web run build
mkdir -p -- "$(dirname -- "$output")"
CGO_ENABLED=0 GOOS=linux GOARCH="${GOARCH:-amd64}" "${go_command[@]}" build -o "$output" .
printf '已生成 %s（包含 Vue 页面）。\n' "$output"
