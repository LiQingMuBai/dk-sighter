# 归集命令操作说明（bsc-collect / tron-collect）

> 🔒 **安全默认（绝对不会误发）**：**默认 = 只显示余额 / 预览候选列表，不进行任何正式归集**。必须显式写 `sweep_enabled: true`（YAML）或加 `-sweep` / `-execute`（CLI）才会真的发交易。
>
> ⚠️ **所有参数一律放在 YAML 配置文件中**，不推荐用命令行传 mnemonic / destination 等长参数。CLI 仅作为「临时覆盖个别字段」的高级用法，详见文末附录。

两个命令结构、操作步骤、参数语义**完全一致**，只在链相关字段上有区别：

| 维度 | tron-collect | bsc-collect |
|---|---|---|
| 归集代币 | **USDT（TRC20）+ TRX** | **USDT（BEP20）+ BNB** |
| BIP44 路径 | `m/44'/195'/0'/0/i` | `m/44'/60'/0'/0/i` |
| 目标地址格式 | `T` 开头 Base58 | `0x` 开头 hex |
| 默认扫描范围 | index 0 ~ 5000（共 5001 个钱包） | index 0 ~ 5000（共 5001 个钱包） |
| RPC 示例 | `https://api.trongrid.io` | `https://bsc-dataseed.binance.org` |
| 主程序路径 | `./cmd/tron-collect/main.go` | `./cmd/bsc-collect/main.go` |
| 配置模板 | `./configs/tron-collect.example.yaml` | `./configs/bsc-collect.example.yaml` |

---

## 0. 事前准备（两条命令都要）

```bash
cd /Users/masion/Documents/trae_projects/TronSight/tron_watcher
go build ./cmd/bsc-collect ./cmd/tron-collect
# 编译成功后根目录会出现 bsc-collect / tron-collect 两个可执行文件
```

---

## 1. 操作总流程（两步走，绝对安全）

```
Step 1 : sweep_enabled=false → 扫余额、预览候选列表（不发任何交易，纯 HTTP 查链）
Step 2 : 确认金额/地址 OK 后，sweep_enabled=true（或 CLI 加 -sweep）→ 真正归集
```

主流程三步：
```
① cp 配置模板（example.yaml → xxx.yaml）
② 编辑 xxx.yaml，填 mnemonic / destination / rpc_url / sweep_enabled 等
③ go run ./cmd/xxx-collect -config configs/xxx-collect.yaml
```

---

## 2. 最重要的开关：sweep_enabled（二选一，别写错）

| 入口 | 正式归集（会真的转账扣币） | 只显示余额（绝对安全，不发交易） |
|---|---|---|
| **YAML（首推，写最显眼的顶部）** | `sweep_enabled: true` | `sweep_enabled: false` |
| YAML（兼容老参数，含义反向） | `preview_only: false` | `preview_only: true` |
| **CLI（推荐临时覆盖，不改 yaml）** | `-sweep` 或 `-execute` | `-dry-run` 或 `-preview` |

> ⚠️ **规则**：
> - CLI 只能用四个里的**一个**（`-sweep`/`-execute`/`-dry-run`/`-preview`），同时传多个会直接报错退出，防止写反
> - YAML 里 `sweep_enabled` 和 `preview_only` 只能写**一个**（或都写但含义一致：`sweep_enabled: false` + `preview_only: true`），冲突直接报错
> - **什么都不写的默认行为 = sweep_enabled: false / preview_only: true = 只显示余额**，绝对安全，不会误发
> - 要真的归集必须**显式**写 `sweep_enabled: true` 或加 `-sweep`，没有任何其他途径会发交易

---

## 3. TRON 归集（USDT + TRX，扫 0 ~ 5000）

### 3.1 复制模板

```bash
cp configs/tron-collect.example.yaml configs/tron-collect.yaml
```

### 3.2 编辑 `configs/tron-collect.yaml`（下面整块直接复制修改 3 项即可）

```yaml
# ========================================
#  最重要的开关（先 false，确认 OK 再改 true）
# ========================================
sweep_enabled: false
# preview_only: true    # 兼容老写法，和上面二选一；两个都写但含义冲突会直接报错

# ========================================
#  3 项必填
# ========================================
mnemonic: "word1 word2 word3 word4 word5 word6 word7 word8 word9 word10 word11 word12"
destination: "TQn9Y2khEsLJW1ChVWFMSMeRDow5KcbLSE"
rpc_url: "https://api.trongrid.io"

# ========================================
#  下面基本不用改（留默认即可）
# ========================================
start_index: 0
end_index:   5000

# USDT 最小归集金额（代码强制兜底 >= 1，即使用户写 0 也会被改成 1）
usdt_threshold: "1"
# TRX 门槛（实际逻辑：只要余额 > 0 就尝试归集，扣 fee 后剩余全发）
trx_threshold: "0"

# 归集代币范围：usdt / trx / both（默认 both）
sweep_token: "both"

# 每笔 RPC 请求的最小间隔（毫秒），节流防打爆
min_request_interval_ms: 10

# （一般不用改）USDT 合约地址，留空 = 主网 TRC20-USDT
# usdt_contract: "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
```

> 💡 **mnemonic 写法提示**：直接用上面的「单行双引号」最稳，不要用 YAML 的 `|` 多行块语法（容易因没缩进导致读取为空，出现交互式提示输入助记词）。

### 3.3 第一步：预览（只显示余额，不发交易）

```bash
go run ./cmd/tron-collect -config configs/tron-collect.yaml
```

启动时会打印 2×2 ASCII 四宫格参数框，**右下角第一行就是 `sweep_enabled: 否 [仅显示余额]`**，确认候选列表和总金额无误后再进入下一步。

### 3.4 第二步：真正归集（两种方式二选一）

**方式 A：改 YAML（不容易忘，推荐）** — 把 `sweep_enabled: false` 改成 `true`，再运行：

```bash
go run ./cmd/tron-collect -config configs/tron-collect.yaml
```

**方式 B：不改 YAML，只在 CLI 临时加开关（推荐，防漏改文件）** — YAML 保持 `false`，命令行加 `-sweep`：

```bash
go run ./cmd/tron-collect -config configs/tron-collect.yaml -sweep
```

---

## 4. BSC 归集（USDT + BNB，扫 0 ~ 5000）

### 4.1 复制模板

```bash
cp configs/bsc-collect.example.yaml configs/bsc-collect.yaml
```

### 4.2 编辑 `configs/bsc-collect.yaml`（下面整块直接复制修改 3 项即可）

```yaml
# ========================================
#  最重要的开关（先 false，确认 OK 再改 true）
# ========================================
sweep_enabled: false
# preview_only: true    # 兼容老写法，和上面二选一；两个都写但含义冲突会直接报错

# ========================================
#  3 项必填
# ========================================
mnemonic: "word1 word2 word3 word4 word5 word6 word7 word8 word9 word10 word11 word12"
destination: "0x7e5f4556d4046c3c4f87d8ee87309cdc0ef13507"
rpc_url: "https://bsc-dataseed.binance.org"

# ========================================
#  下面基本不用改（留默认即可）
# ========================================
start_index: 0
end_index:   5000

# USDT 最小归集金额（代码强制兜底 >= 1，即使用户写 0 也会被改成 1）
usdt_threshold: "1"
# BNB 门槛（实际逻辑：只要余额 > 0 就尝试归集，扣 gas 后剩余全发）
bnb_threshold: "0"

# 归集代币范围：usdt / bnb / bsc / both / all（默认 both）
sweep_token: "both"

# ---------- gas 相关（基本不用改）----------
# gas_price_gwei 留空 = 自动从链上 RPC 的 GasPrice 接口取
# gas_price_gwei: "3"
gas_limit_usdt: 65000
gas_limit_bnb:  21000

# 每笔 RPC 请求的最小间隔（毫秒），节流防打爆
min_request_interval_ms: 21

# （一般不用改）USDT 合约地址，留空 = 主网 BEP20-USDT
# usdt_contract: "0x55d398326f99059fF775485246999027B3197955"
```

### 4.3 第一步：预览（只显示余额，不发交易）

```bash
go run ./cmd/bsc-collect -config configs/bsc-collect.yaml
```

启动后看四宫格右下角 `sweep_enabled: 否 [仅显示余额]`，确认候选列表 OK。

### 4.4 第二步：真正归集（两种方式二选一）

```bash
# 方式 A：改 yaml 里 sweep_enabled: true
go run ./cmd/bsc-collect -config configs/bsc-collect.yaml

# 方式 B：不改 yaml，CLI 临时加 -sweep（推荐）
go run ./cmd/bsc-collect -config configs/bsc-collect.yaml -sweep
```

---

## 5. 归集规则（硬编码保证，不会变）

| 项目 | tron-collect | bsc-collect |
|---|---|---|
| **顺序** | 先 USDT → 后 TRX | 先 USDT → 后 BNB |
| **USDT 门槛** | 代码强制余额 **≥ 1**（广播前二次校验链上余额，< 1 直接跳过） | 同左 |
| **USDT 归集金额** | 二次校验时的链上余额（全部转走） | 同左 |
| **TRX / BNB 门槛** | 余额 **> 0** 就尝试 | 同左 |
| **TRX / BNB 实际发送** | 余额 −（USDT 若真的发过 fee 已在链上扣完） −（本笔 TRX/BNB 转账 fee 保守预留）= 剩余全部转走 | 余额 −（本笔 BNB 转账 gas 成本）= 剩余全部转走（USDT 已先执行且 fee 已链上扣除，不重复扣）|
| **零头跳过** | 扣完 fee 后 ≤ 0 → **SKIPPED**（写清余额和 fee 明细，不报错） | 同左 |
| **归集成功停顿** | 每真的广播成功一笔 → **停顿 1 秒**（给链确认、防 nonce 冲突）；SKIPPED / FAILED / 没进入归集 → 不停 | 同左 |
| **nonce** | 同一钱包内，USDT 成功后 TRX 用 `cand.Nonce++`，顺序不冲突 | 同左 |

---

## 6. 完整参数列表（以 yaml 字段为主）

> CLI flag 仅作为「临时覆盖同名字段」使用（优先级：CLI > YAML > 默认值）。主流程一律写 YAML。

### 6.1 两边都有

| yaml 字段 | 类型 | 默认值 | 说明 |
|---|---|---|---|
| `sweep_enabled` | bool | `false` | **true=正式归集，false=只显示余额**；可用 CLI `-sweep`/`-execute` 临时覆盖为 true，或 `-dry-run`/`-preview` 临时覆盖为 false |
| `preview_only` | bool | `true` | 兼容老参数，与 `sweep_enabled` 完全反向；两个都写且冲突直接报错 |
| `mnemonic` | string | 必填 | 12/24 词助记词，空格分隔；**强烈建议单行双引号**，不要用 `\|` 多行块（容易缩进空） |
| `destination` | string | 必填 | 归集目标钱包地址（TRON: T 开头；BSC: 0x 开头）|
| `rpc_url` | string | 必填 | 链 RPC HTTP；CLI 可用 `-rpc` 覆盖 |
| `usdt_contract` | string | 主网 USDT 合约 | 一般不用改；要测网填对应合约地址 |
| `start_index` | int | 0 | 起始索引（含）；CLI 可用 `-start-index` 覆盖 |
| `end_index` | int | 5000 | 结束索引（含），默认扫 5001 个钱包；CLI 可用 `-end-index` 覆盖 |
| `usdt_threshold` | string | `"1"` | USDT 最小归集余额；**代码兜底强制 ≥ 1**，写 0 自动改成 1 |
| `sweep_token` | string | `both` | `usdt` / `trx`(TRON) / `bnb` 或 `bsc`(BSC) / `both` / `all`；CLI 可用 `-token` 覆盖 |
| `min_request_interval_ms` | int | TRON=10, BSC=21 | 每笔 RPC 请求后的最小等待毫秒，节流防打爆 |

### 6.2 仅 TRON 有

| yaml 字段 | 类型 | 默认值 | 说明 |
|---|---|---|---|
| `trx_threshold` | string | `"0"` | TRX 最小余额阈值（实际逻辑是**只要余额 > 0 就归集**，扣 fee 后全部发走）|
| `trx_reserve_sun` | int64 | 1_000_000 | ⚠️ 保留字段，新逻辑不再生效（改为执行时动态扣 fee） |

### 6.3 仅 BSC 有

| yaml 字段 | 类型 | 默认值 | 说明 |
|---|---|---|---|
| `bnb_threshold` | string | `"0"` | BNB 最小余额阈值（实际逻辑是**只要余额 > 0 就归集**，扣 gas 后全部发走）|
| `bnb_reserve_wei` | string | `"2000000000000000"` (0.002 BNB) | ⚠️ 保留字段，新逻辑不再生效（改为执行时动态扣 gas）|
| `gas_price_gwei` | string | 空（自动） | 手动 gas 价格（Gwei 整数）；留空自动从链上 `GasPrice` RPC 取 |
| `gas_limit_usdt` | uint64 | 65000 | USDT BEP20 转账 gas limit |
| `gas_limit_bnb` | uint64 | 21000 | BNB 原生转账 gas limit |

---

## 7. 常见报错排查

| 现象 | 原因 | 解决 |
|---|---|---|
| 启动就报「CLI 运行模式参数互斥，只能二选一」| 同时传了 `-sweep -preview` 之类冲突 flag | 只保留一个（执行类 `-sweep`/`-execute` 二选一；预览类 `-dry-run`/`-preview` 二选一）|
| 启动就报「YAML 里同时写了 sweep_enabled 和 preview_only 且含义冲突」| 比如写了 `sweep_enabled: true` + `preview_only: true`（互相矛盾）| 删一个，或改成一致的（`sweep_enabled: false` + `preview_only: true`）|
| 运行时出现「请输入助记词：」交互式提示（YAML 明明写了 mnemonic） | YAML 用 `mnemonic: \|` 多行块但内容**没缩进**，导致读到空字符串 | 把助记词改成**单行双引号**写法：`mnemonic: "w1 w2 ... w12"` |
| 启动就报「destination 不是有效的 BSC/ETH 地址」或 TRON 地址非法 | 格式写错 | TRON 必须 `T` 开头 34 位 Base58；BSC 必须 `0x` 开头 40 位 hex |
| 候选很多但所有候选都 USDT SKIPPED 「二次校验余额 < 1」 | 预览时余额快照刚好有 ≥ 1，但真实执行时这段时间被转出了 | 正常情况，不扣 gas，只是没发 |
| 候选很多但 TRX/BNB 都 SKIPPED「扣除 fee 后无剩余」| 钱包里只有 dust（比如 0.00001 BNB），不够付 gas | 正常情况，不要管 |
| 启动后很久卡在扫余额阶段（TRON > 3 分钟 / BSC > 15 分钟） | `end_index` 太大或 RPC 慢 | 每 200 个地址会打一次进度日志，耐心等；或改小 end_index 先小范围试 |

---

## 8. 建议的实际操作顺序

```
1. 小范围试跑：start_index=0 end_index=99 sweep_enabled=false → 看候选结构是否正常
2. 全范围预览：start_index=0 end_index=5000 sweep_enabled=false → 记录总金额
3. 正式归集：sweep_enabled=true（或加 -sweep）→ 运行，日志里每笔 SUCCESS 都有 tx hash
4. 完成后保存 sweep 完成的那行汇总「成功 X / 跳过 Y / 失败 Z」备查
```

---

---

## 附录 A：全 CLI 模式（高级用法，不推荐）

> 💡 **不推荐日常使用**：CLI 传 mnemonic 容易出现在 shell history / ps 进程列表，且长参数容易抄错。主流程一律走上面第 3、4 节的 YAML 方式。这里仅作为「脚本化临时调用」的参考。

```bash
# ============================================================
# TRON：只显示余额（0~99 这 100 个地址）
# ============================================================
go run ./cmd/tron-collect \
  -mnemonic "word1 word2 ... word12" \
  -destination TQn9Y2khEsLJW1ChVWFMSMeRDow5KcbLSE \
  -rpc https://api.trongrid.io \
  -start-index 0 -end-index 99 \
  -token both \
  -dry-run

# ============================================================
# TRON：真正归集
# ============================================================
go run ./cmd/tron-collect \
  -mnemonic "word1 word2 ... word12" \
  -destination TQn9Y2khEsLJW1ChVWFMSMeRDow5KcbLSE \
  -rpc https://api.trongrid.io \
  -sweep

# ============================================================
# BSC：只显示余额
# ============================================================
go run ./cmd/bsc-collect \
  -mnemonic "word1 word2 ... word12" \
  -destination 0x7e5f4556d4046c3c4f87d8ee87309cdc0ef13507 \
  -rpc https://bsc-dataseed.binance.org \
  -dry-run

# ============================================================
# BSC：真正归集
# ============================================================
go run ./cmd/bsc-collect \
  -mnemonic "word1 word2 ... word12" \
  -destination 0x7e5f4556d4046c3c4f87d8ee87309cdc0ef13507 \
  -rpc https://bsc-dataseed.binance.org \
  -sweep
```
