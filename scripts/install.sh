#!/usr/bin/env bash
# [Input] 仓库根目录、Go 工具链与可选 BUILD_DIR/INSTALL_DIR 环境变量。
# [Output] 构建 `vibe-switch` 二进制并复制到全局命令目录。
# [Pos] 本地安装脚本，服务于 Makefile 与手工升级流程。

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

BINARY_NAME="${BINARY_NAME:-vibe-switch}"
CMD_PATH="${CMD_PATH:-./cmd/vibe-switch}"
BUILD_DIR="${BUILD_DIR:-${ROOT_DIR}/bin}"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"
BIN_PATH="${BUILD_DIR}/${BINARY_NAME}"

mkdir -p "${BUILD_DIR}"
mkdir -p "${INSTALL_DIR}"

cd "${ROOT_DIR}"
go build -o "${BIN_PATH}" "${CMD_PATH}"
install -m 755 "${BIN_PATH}" "${INSTALL_DIR}/${BINARY_NAME}"

printf 'Installed %s to %s\n' "${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
