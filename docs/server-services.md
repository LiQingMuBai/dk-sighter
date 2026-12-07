# 服务器运行服务清单

> 本文档说明生产服务器上 **必须常驻运行** 的服务。
> 这些服务由 pm2 托管，任何一个掉线都会导致扫链、通知、备份或资金维护功能中断，需保证长期 `online`。

## 环境信息

| 项 | 值 |
| --- | --- |
| 服务器 | `18.167.95.144`（用户 `admin`，SSH Key `sync-blockchain.pem`，Debian 13） |
| 部署目录 | `/home/admin/tron-watcher` |
| 进程管理 | pm2（配置：`deploy/ecosystem.config.js`） |
| 主配置 | `./configs/config.yaml` |
| 日志目录 | `./logs/<服务名>.out.log` / `<服务名>.err.log` |

## 服务清单

| # | pm2 名称 | 类型 | 作用 | 配置文件 |
| --- | --- | --- | --- | --- |
| 1 | `tron-watcher` | 常驻 | 主服务：提供 Web 管理后台 / API（`:8080`）与地址缓存。本机已关闭其自身的扫块（`watcher/bsc.disable_block_sync=true`），实际扫块由下面两个 backup 任务承担。 | `configs/config.yaml` |
| 2 | `bsc-backup-block-sync` | 常驻 | **BSC 扫链**：顺序扫描每个区块（永不跳块）；命中监控地址且为入账 USDT 且金额 ≥ 1 时，直接写入入账记录表并刷新余额；不写支出记录。 | `configs/config.yaml` |
| 3 | `tron-backup-block-sync` | 常驻 | **TRON 扫链**：扫描 TRX / USDT 转账，写入转账记录并触发匹配地址的延迟余额刷新。 | `configs/config.yaml` |
| 4 | `tron-mnemonic-backup` | 常驻 | **TRON 增量备份**：把源库 `watch_addresses` / `transfer_in_records` 增量同步到备份库（`id` 水位 + `ON DUPLICATE KEY UPDATE`，可重复执行）。 | `configs/tron-mnemonic-backup.yaml` |
| 5 | `bsc-mnemonic-backup` | 常驻 | **BSC 增量备份**：把 `bsc_watch_addresses` / `bsc_transfer_in_records`（按 `mnemonic_tag` 过滤）增量同步到备份库。 | `configs/bsc-mnemonic-backup.yaml` |
| 6 | `bsc-transfer-gas` | 循环任务 | **补手续费**：遍历活跃地址，对 `USDT > 10` 且 `BNB ≤ 0.001` 的地址补 `0.001 BNB`；跑完一轮自动退出，由 pm2 拉起下一轮（间隔 30 分钟）。先查 USDT，不达标不再查 BNB；`bsc_asset_balances` 缓存 6 小时内且 USDT ≤ 10 的地址直接跳过链上查询。 | `configs/config.yaml` |
| 7 | `bsc-usdt-pad-decimals` | 循环任务 | **USDT 小数位补齐**：对 `USDT ≥ 100` 且小数位 > 4 的地址补差额，将余额向上取整到 4 位小数；跑完一轮退出，pm2 每隔 30 分钟拉起下一轮。同样按缓存（6 小时窗口，USDT < 100 直接跳过）做前置粗筛。 | `configs/config.yaml` |
| 8 | `tron-mnemonic-backup-jinke` | 常驻 | **TRON 增量备份（金科专用）**：同上，但目标库为 `43.199.94.88/jinke`；使用独立二进制副本 `tron-mnemonic-backup-jinke`。 | `configs/tron-mnemonic-backup-jinke.yaml` |
| 9 | `bsc-mnemonic-backup-jinke` | 常驻 | **BSC 增量备份（金科专用）**：同上，但目标库为 `43.199.94.88/jinke`；使用独立二进制副本 `bsc-mnemonic-backup-jinke`。 | `configs/bsc-mnemonic-backup-jinke.yaml` |

## 关键说明

- **扫块模式**：两个 `*-backup-block-sync` 均为「gap-first」——优先修复主扫链跳过的区块区间；当主游标缺失或过期超过阈值时进入 **takeover 模式**接管扫链。本机主扫链已关闭，因此实际由这两个 backup 任务持续扫块。
- **RPC 请求控制**：`bsc-transfer-gas` / `bsc-usdt-pad-decimals` 以 `bsc_asset_balances` 做前置粗筛（6 小时新鲜窗口，超窗口的地址仍回源链上），并把链上查询结果回写缓存，避免对上万个无余额地址反复调用 `eth_call` / `eth_getBalance`；`bsc-transfer-gas` 另外先查 USDT、不达标就不查 BNB。
- **重启自启**：服务器已执行 `pm2 startup systemd -u admin --hp /home/admin` 并 `pm2 save`，进程列表持久化在 `/home/admin/.pm2/dump.pm2`，重启后自动 `resurrect`。
- **备份库依赖**：`tron-mnemonic-backup` / `bsc-mnemonic-backup` 的目标库为内网 `172.31.10.197:3306`（`mr_egg` / `pampas`）；该库不可达时启动自检失败，pm2 每 10s 重试一次。`*-jinke` 变体走公网 `43.199.94.88:3306`，不受影响。

## 常用运维命令

```bash
cd /home/admin/tron-watcher

pm2 list                                  # 查看所有服务状态
pm2 logs bsc-backup-block-sync --lines 100  # 查看某个服务日志
pm2 restart bsc-backup-block-sync         # 重启单个服务
pm2 startOrReload ecosystem.config.js && pm2 save  # 重载全部并保存进程列表
```

本地发布（在仓库根目录）：

```bash
./deploy/deploy.sh   # 编译并上传二进制 / 配置，随后 pm2 重载
```
