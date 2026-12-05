#!/usr/bin/env bash
# 一键部署 tron-watcher 全量服务（主服务 + 扫链 + 备份 + 资金维护任务）到服务器并用 pm2 托管
#
# 用法（在本仓库根目录执行）：
#   ./deploy/deploy.sh
#
# 可覆盖的环境变量：
#   SSH_KEY      私钥路径（默认 /Users/masion/Downloads/sync-blockchain.pem）
#   REMOTE_HOST  服务器地址（默认 18.167.95.144）
#   REMOTE_USER  SSH 用户（默认 admin）
#   REMOTE_PORT  SSH 端口（默认 22）
#   REMOTE_DIR   远端部署目录（默认 /home/admin/tron-watcher）
set -euo pipefail

SSH_KEY="${SSH_KEY:-/Users/masion/Downloads/sync-blockchain.pem}"
REMOTE_HOST="${REMOTE_HOST:-18.167.95.144}"
REMOTE_USER="${REMOTE_USER:-admin}"
REMOTE_PORT="${REMOTE_PORT:-22}"
REMOTE_DIR="${REMOTE_DIR:-/home/admin/tron-watcher}"

cd "$(dirname "$0")/.."

SSH_TARGET="${REMOTE_USER}@${REMOTE_HOST}"
SSH_OPTS=(-i "${SSH_KEY}" -p "${REMOTE_PORT}")

echo "==> 1/5 编译 linux/amd64 版本"
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/tron-watcher ./cmd/tron-watcher
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/tron-mnemonic-backup ./cmd/tron-mnemonic-backup
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/bsc-mnemonic-backup ./cmd/bsc-mnemonic-backup
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/bsc-backup-block-sync ./cmd/bsc-backup-block-sync
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/tron-backup-block-sync ./cmd/tron-backup-block-sync
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/bsc-transfer-gas ./cmd/bsc-transfer-gas
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/bsc-usdt-pad-decimals ./cmd/bsc-usdt-pad-decimals

echo "==> 2/5 确认远端目录 ${REMOTE_DIR}"
ssh "${SSH_OPTS[@]}" "${SSH_TARGET}" "mkdir -p '${REMOTE_DIR}/logs' '${REMOTE_DIR}/configs' '${REMOTE_DIR}/web/templates'"

echo "==> 3/5 上传二进制 / 配置 / 前端模板 / pm2 配置"
# 先上传到临时文件再原子 mv，避免覆盖正在运行的二进制时报 "Text file busy"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/tron-watcher "${SSH_TARGET}:${REMOTE_DIR}/.tron-watcher.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/tron-mnemonic-backup "${SSH_TARGET}:${REMOTE_DIR}/.tron-mnemonic-backup.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/bsc-mnemonic-backup "${SSH_TARGET}:${REMOTE_DIR}/.bsc-mnemonic-backup.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/bsc-backup-block-sync "${SSH_TARGET}:${REMOTE_DIR}/.bsc-backup-block-sync.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/tron-backup-block-sync "${SSH_TARGET}:${REMOTE_DIR}/.tron-backup-block-sync.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/bsc-transfer-gas "${SSH_TARGET}:${REMOTE_DIR}/.bsc-transfer-gas.new"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" bin/bsc-usdt-pad-decimals "${SSH_TARGET}:${REMOTE_DIR}/.bsc-usdt-pad-decimals.new"
ssh "${SSH_OPTS[@]}" "${SSH_TARGET}" \
  "cd '${REMOTE_DIR}' && mv -f .tron-watcher.new tron-watcher && mv -f .tron-mnemonic-backup.new tron-mnemonic-backup && mv -f .bsc-mnemonic-backup.new bsc-mnemonic-backup && mv -f .bsc-backup-block-sync.new bsc-backup-block-sync && mv -f .tron-backup-block-sync.new tron-backup-block-sync && mv -f .bsc-transfer-gas.new bsc-transfer-gas && mv -f .bsc-usdt-pad-decimals.new bsc-usdt-pad-decimals && chmod +x tron-watcher tron-mnemonic-backup bsc-mnemonic-backup bsc-backup-block-sync tron-backup-block-sync bsc-transfer-gas bsc-usdt-pad-decimals && cp -f tron-mnemonic-backup .tron-mnemonic-backup-jinke.new && mv -f .tron-mnemonic-backup-jinke.new tron-mnemonic-backup-jinke && cp -f bsc-mnemonic-backup .bsc-mnemonic-backup-jinke.new && mv -f .bsc-mnemonic-backup-jinke.new bsc-mnemonic-backup-jinke && chmod +x tron-mnemonic-backup-jinke bsc-mnemonic-backup-jinke"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" configs/config.yaml "${SSH_TARGET}:${REMOTE_DIR}/configs/config.yaml"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" configs/tron-mnemonic-backup.yaml "${SSH_TARGET}:${REMOTE_DIR}/configs/tron-mnemonic-backup.yaml"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" configs/tron-mnemonic-backup-jinke.yaml "${SSH_TARGET}:${REMOTE_DIR}/configs/tron-mnemonic-backup-jinke.yaml"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" configs/bsc-mnemonic-backup.yaml "${SSH_TARGET}:${REMOTE_DIR}/configs/bsc-mnemonic-backup.yaml"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" configs/bsc-mnemonic-backup-jinke.yaml "${SSH_TARGET}:${REMOTE_DIR}/configs/bsc-mnemonic-backup-jinke.yaml"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" -r web/templates/. "${SSH_TARGET}:${REMOTE_DIR}/web/templates/"
scp -i "${SSH_KEY}" -P "${REMOTE_PORT}" deploy/ecosystem.config.js "${SSH_TARGET}:${REMOTE_DIR}/"

echo "==> 4/5 pm2 启动/重载并保存"
ssh "${SSH_OPTS[@]}" "${SSH_TARGET}" \
  "cd '${REMOTE_DIR}' && (pm2 startOrReload ecosystem.config.js || pm2 start ecosystem.config.js) && pm2 save"

echo "==> 5/5 部署完成"
ssh "${SSH_OPTS[@]}" "${SSH_TARGET}" "pm2 list"
echo "    查看日志： ssh -i ${SSH_KEY} ${SSH_TARGET} 'pm2 logs'"
