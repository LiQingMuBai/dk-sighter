// pm2 进程配置：tron-watcher 主服务 + 扫链 + 备份 + 资金维护任务
// 部署目录：/home/admin/tron-watcher
// 服务器上使用：
//   cd /home/admin/tron-watcher
//   pm2 startOrReload ecosystem.config.js
//   pm2 save
module.exports = {
  apps: [
    {
      name: 'tron-watcher',
      // 主服务：Web 管理后台 / API（:8080）+ 地址缓存
      // 页面模板按 cwd 相对路径 ./web/templates 加载，故 cwd 必须是部署目录
      script: './tron-watcher',
      args: '-config ./configs/config.yaml',
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/tron-watcher.out.log',
      error_file: './logs/tron-watcher.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'tron-mnemonic-backup',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './tron-mnemonic-backup',
      args: '-config ./configs/tron-mnemonic-backup.yaml',
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      // 启动自检失败（如备份库不可用）会退出，10s 后再重试，避免刷屏
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/tron-mnemonic-backup.out.log',
      error_file: './logs/tron-mnemonic-backup.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'bsc-mnemonic-backup',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './bsc-mnemonic-backup',
      args: '-config ./configs/bsc-mnemonic-backup.yaml',
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      // 启动自检失败（如备份库不可用）会退出，10s 后再重试，避免刷屏
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/bsc-mnemonic-backup.out.log',
      error_file: './logs/bsc-mnemonic-backup.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'bsc-mnemonic-backup-jinke',
      // 使用独立的二进制副本（由 deploy.sh 生成），原因同上：避免与
      // bsc-mnemonic-backup 共用同一可执行文件路径被 pm2 误判为同一 app。
      script: './bsc-mnemonic-backup-jinke',
      args: '-config ./configs/bsc-mnemonic-backup-jinke.yaml',
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      // 启动自检失败（如备份库不可用）会退出，10s 后再重试，避免刷屏
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/bsc-mnemonic-backup-jinke.out.log',
      error_file: './logs/bsc-mnemonic-backup-jinke.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'tron-mnemonic-backup-jinke',
      // 使用独立的二进制副本（由 deploy.sh 生成）：pm2 的 getProcessIdByName 除按
      // name 匹配外，还会按可执行文件路径匹配，若与 tron-mnemonic-backup 共用同一
      // 路径会被误判为同一 app 并互相覆盖，故此处必须使用独立路径。
      script: './tron-mnemonic-backup-jinke',
      args: '-config ./configs/tron-mnemonic-backup-jinke.yaml',
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      // 启动自检失败（如备份库不可用）会退出，10s 后再重试，避免刷屏
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/tron-mnemonic-backup-jinke.out.log',
      error_file: './logs/tron-mnemonic-backup-jinke.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'bsc-backup-block-sync',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './bsc-backup-block-sync',
      // 不传 -config：默认读取 ./configs/config.yaml（与主服务共用配置）
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/bsc-backup-block-sync.out.log',
      error_file: './logs/bsc-backup-block-sync.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'tron-backup-block-sync',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './tron-backup-block-sync',
      // 不传 -config：默认读取 ./configs/config.yaml（与主服务共用配置）
      cwd: __dirname,
      interpreter: 'none',
      autorestart: true,
      restart_delay: 10000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/tron-backup-block-sync.out.log',
      error_file: './logs/tron-backup-block-sync.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'bsc-transfer-gas',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './bsc-transfer-gas',
      // 不传 -config：默认读取 ./configs/config.yaml（与主服务共用配置）
      // 私钥来自 ./configs/config.yaml 的 bsc.gas_transfer_private_key
      // 规则：仅对 USDT > 10 且 BNB <= 0.001 的活跃地址补 0.001 BNB
      cwd: __dirname,
      interpreter: 'none',
      // 该任务遍历完全部活跃地址即退出（缓存新鲜且余额低于阈值的地址直接跳过链上查询），
      // autorestart 让 pm2 在 30 分钟后开启下一轮
      autorestart: true,
      restart_delay: 1800000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/bsc-transfer-gas.out.log',
      error_file: './logs/bsc-transfer-gas.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
    {
      name: 'bsc-usdt-pad-decimals',
      // 与 ecosystem.config.js 同目录下的 linux 可执行文件
      script: './bsc-usdt-pad-decimals',
      // 不传 -config：默认读取 ./configs/config.yaml（与主服务共用配置）
      // 私钥来自 ./configs/config.yaml 的 bsc.gas_transfer_private_key
      // 规则：活跃地址 USDT >= 100 且小数位超过 4 位时，用该私钥地址补差额，向上取整到 4 位小数
      args: '-preview-only=false -min-usdt 100',
      cwd: __dirname,
      interpreter: 'none',
      // 该任务遍历完全部活跃地址即退出（缓存新鲜且余额低于阈值的地址直接跳过链上查询），
      // autorestart 让 pm2 在 30 分钟后自动开启下一轮
      autorestart: true,
      restart_delay: 1800000,
      max_restarts: 100,
      kill_timeout: 5000,
      merge_logs: true,
      time: true,
      out_file: './logs/bsc-usdt-pad-decimals.out.log',
      error_file: './logs/bsc-usdt-pad-decimals.err.log',
      env: {
        TZ: 'Asia/Shanghai',
      },
    },
  ],
};
