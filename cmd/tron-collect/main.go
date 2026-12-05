package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	gotronTx "github.com/fbsobreira/gotron-sdk/pkg/client/transaction"
	gotronKeys "github.com/fbsobreira/gotron-sdk/pkg/keys"
	"github.com/shopspring/decimal"
	"gopkg.in/yaml.v3"

	"tron_watcher/internal/hdwallet"
	"tron_watcher/internal/tron"
)

const (
	tronUSDTContractMainnet = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	defaultTronFeeLimitSun  = int64(30_000_000)
	usdtTokenPrecision      = int32(6)
	trxTokenPrecision       = int32(6)
)

type CollectConfig struct {
	Mnemonic             string `yaml:"mnemonic"`
	Destination          string `yaml:"destination"`
	RPCURL               string `yaml:"rpc_url"`
	USDTContract         string `yaml:"usdt_contract"`
	StartIndex           int    `yaml:"start_index"`
	EndIndex             int    `yaml:"end_index"`
	USDTThreshold        string `yaml:"usdt_threshold"`
	TRXThreshold         string `yaml:"trx_threshold"`
	TRXReserveSun        int64  `yaml:"trx_reserve_sun"`
	PreviewOnly          bool   `yaml:"preview_only"`
	SweepEnabled         bool   `yaml:"sweep_enabled"`
	SweepToken           string `yaml:"sweep_token"`
	MinRequestIntervalMS int    `yaml:"min_request_interval_ms"`
	SuccessSleepMS       int    `yaml:"success_sleep_ms"`
}

type runOpts struct {
	CfgPath        string
	Mnemonic       string
	Destination    string
	RPCURL         string
	StartIndex     int
	EndIndex       int
	USDTThreshold  string
	TRXThreshold   string
	TRXReserveSun  int64
	PreviewOnly    bool
	Execute        bool
	DryRun         bool
	Sweep          bool
	SweepToken     string
	SuccessSleepMS int
}

type candidate struct {
	Index         int
	Address       string
	AddressHex    string
	PrivateKeyHex string
	USDTBalance   decimal.Decimal
	TRXBalance    decimal.Decimal
}

type sweepResult struct {
	Index        int
	Address      string
	Token        string
	Amount       decimal.Decimal
	TxHash       string
	Status       string
	ErrorMessage string
}

func defaultCollectConfig() CollectConfig {
	return CollectConfig{
		StartIndex:           0,
		EndIndex:             5000,
		USDTThreshold:        "1",
		TRXThreshold:         "0",
		TRXReserveSun:        1_000_000,
		PreviewOnly:          true,
		SweepEnabled:         false,
		SweepToken:           "both",
		USDTContract:         tronUSDTContractMainnet,
		MinRequestIntervalMS: 10,
		SuccessSleepMS:       1000,
	}
}

func loadCollectConfig(path string) (CollectConfig, error) {
	cfg := defaultCollectConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read yaml: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse yaml: %w", err)
	}
	return cfg, nil
}

func resolveConfig() (CollectConfig, error) {
	defaults := defaultCollectConfig()
	var opts runOpts

	flag.StringVar(&opts.CfgPath, "config", "", "YAML 配置文件路径（推荐使用场景B方式，所有参数写 yaml）")
	flag.StringVar(&opts.Mnemonic, "mnemonic", "", "助记词（12/24 词），yaml 里没填时可用 cli 覆盖")
	flag.StringVar(&opts.Destination, "destination", "", "归集目标地址（T 开头 base58），可覆盖 yaml")
	flag.StringVar(&opts.RPCURL, "rpc", "", "TRON 节点 RPC HTTP（如 https://api.trongrid.io）")
	flag.IntVar(&opts.StartIndex, "start-index", 0, "起始索引（含），可覆盖 yaml（默认 0）")
	flag.IntVar(&opts.EndIndex, "end-index", 5000, "结束索引（含），可覆盖 yaml（默认 5000）")
	flag.StringVar(&opts.USDTThreshold, "usdt-threshold", "", "USDT 归集最小余额，低于此数跳过")
	flag.StringVar(&opts.TRXThreshold, "trx-threshold", "", "TRX 归集最小余额（单位 TRX），低于此数跳过")
	flag.Int64Var(&opts.TRXReserveSun, "trx-reserve-sun", -1, "TRX 归集后预留的 SUN（1 TRX = 1,000,000 SUN），用于手续费")
	flag.BoolVar(&opts.PreviewOnly, "preview", false, "仅预览（不发交易），等价于 yaml preview_only=true 或 sweep_enabled=false")
	flag.BoolVar(&opts.Execute, "execute", false, "实际执行归集（= sweep_enabled=true），带上 -sweep / -execute 二选一都行")
	flag.BoolVar(&opts.Sweep, "sweep", false, "实际执行归集（= sweep_enabled=true），和 -execute 等价，和 -dry-run / -preview 互斥")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "仅显示余额，跳过实际归集（和 -preview 等价，和 -sweep / -execute 互斥）")
	flag.StringVar(&opts.SweepToken, "token", "", "归集哪种代币：usdt / trx / both（默认 both）")
	flag.IntVar(&opts.SuccessSleepMS, "success-sleep-ms", -1, "SUCCESS 后停顿毫秒数（= 0 表示不停顿），可覆盖 yaml success_sleep_ms（默认 1000ms）")
	flag.Parse()

	cfg := defaults
	cfgUsed := false
	if strings.TrimSpace(opts.CfgPath) != "" {
		fromYAML, err := loadCollectConfig(opts.CfgPath)
		if err != nil {
			return cfg, err
		}
		cfg = fromYAML
		cfgUsed = true
	}

	flagSet := map[string]bool{}
	flag.Visit(func(f *flag.Flag) {
		flagSet[f.Name] = true
	})

	// -------------- 1. 判定最终「显示余额」还是「正式归集」：四组开关统一合并为 PreviewOnly 一个 bool --------------
	// 正向（执行）: -sweep / -execute           → PreviewOnly=false
	// 反向（预览）: -dry-run / -preview          → PreviewOnly=true
	// YAML 两种写法等价：sweep_enabled=true <=> preview_only=false；sweep_enabled=false <=> preview_only=true
	cliRunFlags := 0
	for _, name := range []string{"sweep", "execute", "dry-run", "preview"} {
		if flagSet[name] {
			cliRunFlags++
		}
	}
	if cliRunFlags > 1 {
		names := []string{}
		if flagSet["sweep"] {
			names = append(names, "-sweep")
		}
		if flagSet["execute"] {
			names = append(names, "-execute")
		}
		if flagSet["dry-run"] {
			names = append(names, "-dry-run")
		}
		if flagSet["preview"] {
			names = append(names, "-preview")
		}
		return cfg, fmt.Errorf("CLI 运行模式参数互斥，只能二选一：%s（执行类：-sweep/-execute；预览类：-dry-run/-preview）", strings.Join(names, " 和 "))
	}
	if flagSet["sweep"] {
		cfg.PreviewOnly = false
	}
	if flagSet["execute"] {
		cfg.PreviewOnly = false
	}
	if flagSet["dry-run"] {
		cfg.PreviewOnly = true
	}
	if flagSet["preview"] {
		cfg.PreviewOnly = true
	}

	// YAML 中 sweep_enabled 和 preview_only 同时写且冲突时，报错
	// （yaml 反序列化时 bool 默认为 false，所以需要 cfgUsed=true 才能认为是真的写过）
	if cfgUsed {
		yamlFileData, err := os.ReadFile(opts.CfgPath)
		if err == nil {
			hasSweepKey := strings.Contains(string(yamlFileData), "sweep_enabled:")
			hasPreviewKey := strings.Contains(string(yamlFileData), "preview_only:")
			if hasSweepKey && hasPreviewKey && (cfg.SweepEnabled == cfg.PreviewOnly) {
				// sweep_enabled=true => preview_only=false；冲突条件：两者都 true 或两者都 false（除了 sweep_enabled=false + preview_only=true 之外的组合都冲突）
				conflict := !(cfg.SweepEnabled == false && cfg.PreviewOnly == true)
				if conflict {
					return cfg, fmt.Errorf("YAML 里同时写了 sweep_enabled 和 preview_only 且含义冲突；请二选一：sweep_enabled=true 表示正式归集，sweep_enabled=false/preview_only=true 表示只显示余额")
				}
			}
			// 若用户只写了 sweep_enabled，映射到 PreviewOnly
			if hasSweepKey && !hasPreviewKey {
				cfg.PreviewOnly = !cfg.SweepEnabled
			}
		}
	}

	// 如果 CLI 和 YAML 都没显式写过运行模式 → 安全默认：只显示余额（PreviewOnly=true）
	if !cfgUsed && cliRunFlags == 0 {
		cfg.PreviewOnly = true
	}

	if flagSet["mnemonic"] {
		cfg.Mnemonic = opts.Mnemonic
	}
	if flagSet["destination"] {
		cfg.Destination = opts.Destination
	}
	if flagSet["rpc"] {
		cfg.RPCURL = opts.RPCURL
	}
	if flagSet["start-index"] {
		cfg.StartIndex = opts.StartIndex
	}
	if flagSet["end-index"] {
		cfg.EndIndex = opts.EndIndex
	}
	if flagSet["usdt-threshold"] {
		cfg.USDTThreshold = opts.USDTThreshold
	}
	if flagSet["trx-threshold"] {
		cfg.TRXThreshold = opts.TRXThreshold
	}
	if flagSet["trx-reserve-sun"] {
		cfg.TRXReserveSun = opts.TRXReserveSun
	}
	if flagSet["token"] {
		cfg.SweepToken = opts.SweepToken
	}
	if flagSet["success-sleep-ms"] {
		cfg.SuccessSleepMS = opts.SuccessSleepMS
	}

	if strings.TrimSpace(cfg.SweepToken) == "" {
		cfg.SweepToken = "both"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.SweepToken)) {
	case "usdt", "trx", "both", "all":
	default:
		return cfg, fmt.Errorf("sweep_token 必须是 usdt/trx/both")
	}
	if strings.ToLower(cfg.SweepToken) == "all" {
		cfg.SweepToken = "both"
	}

	if strings.TrimSpace(cfg.Mnemonic) == "" {
		return cfg, fmt.Errorf("mnemonic 不能为空（在 yaml 或 cli 任一填即可）")
	}
	if strings.TrimSpace(cfg.Destination) == "" {
		return cfg, fmt.Errorf("destination 归集目标地址不能为空")
	}
	if _, err := tron.Base58ToHex(cfg.Destination); err != nil {
		return cfg, fmt.Errorf("destination 不是有效的 TRON base58 地址: %w", err)
	}
	if strings.TrimSpace(cfg.RPCURL) == "" {
		return cfg, fmt.Errorf("rpc_url 不能为空（例如 https://api.trongrid.io）")
	}
	if cfg.StartIndex < 0 || cfg.EndIndex < 0 || cfg.StartIndex > cfg.EndIndex {
		return cfg, fmt.Errorf("start_index/end_index 不合法，必须 0 <= start <= end")
	}
	usdtThresholdVal, err := decimal.NewFromString(strings.TrimSpace(cfg.USDTThreshold))
	if err != nil {
		return cfg, fmt.Errorf("usdt_threshold 格式错误: %v", err)
	}
	if usdtThresholdVal.LessThan(decimal.NewFromInt(1)) {
		cfg.USDTThreshold = "1"
	}
	if strings.TrimSpace(cfg.USDTContract) == "" {
		cfg.USDTContract = tronUSDTContractMainnet
	}
	if cfg.TRXReserveSun < 0 {
		return cfg, fmt.Errorf("trx_reserve_sun 不能为负")
	}
	if cfg.MinRequestIntervalMS < 0 {
		return cfg, fmt.Errorf("min_request_interval_ms 不能为负")
	}
	if cfg.SuccessSleepMS < 0 {
		return cfg, fmt.Errorf("success_sleep_ms 不能为负（0 = 不停顿）")
	}
	return cfg, nil
}

func main() {
	logger := log.New(os.Stderr, "[tron-collect] ", log.LstdFlags)

	cfg, err := resolveConfig()
	if err != nil {
		logger.Fatalf("配置错误: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	minInterval := time.Duration(cfg.MinRequestIntervalMS) * time.Millisecond
	if minInterval <= 0 {
		minInterval = 10 * time.Millisecond
	}
	tronClient := tron.NewClient(cfg.RPCURL, "", cfg.USDTContract, minInterval)

	usdtThreshold, err := decimal.NewFromString(strings.TrimSpace(cfg.USDTThreshold))
	if err != nil {
		logger.Fatalf("usdt_threshold 解析失败: %v", err)
	}
	trxThreshold, err := decimal.NewFromString(strings.TrimSpace(cfg.TRXThreshold))
	if err != nil {
		logger.Fatalf("trx_threshold 解析失败: %v", err)
	}

	mnemonic := normalizeMnemonic(cfg.Mnemonic)

	sweepUSDT := cfg.SweepToken == "both" || strings.EqualFold(cfg.SweepToken, "usdt")
	sweepTRX := cfg.SweepToken == "both" || strings.EqualFold(cfg.SweepToken, "trx")

	boxColW := 42
	q1 := []string{
		fmt.Sprintf("助记词         : %d 个单词", len(strings.Fields(mnemonic))),
		fmt.Sprintf("归集目标地址   : %s", truncateMiddle(cfg.Destination, 36)),
		fmt.Sprintf("RPC            : %s", truncateMiddle(cfg.RPCURL, 36)),
		fmt.Sprintf("USDT 合约      : %s", truncateMiddle(cfg.USDTContract, 36)),
	}
	totalWallets := cfg.EndIndex - cfg.StartIndex + 1
	var sweepCfg string
	if sweepTRX {
		sweepCfg = fmt.Sprintf("%s（USDT≥%s, TRX>0 全扫）", cfg.SweepToken, usdtThreshold.StringFixed(6))
	} else {
		sweepCfg = fmt.Sprintf("%s（USDT≥%s, TRX≥%s）", cfg.SweepToken, usdtThreshold.StringFixed(6), trxThreshold.StringFixed(6))
	}
	q2 := []string{
		fmt.Sprintf("起始索引       : %d", cfg.StartIndex),
		fmt.Sprintf("结束索引       : %d", cfg.EndIndex),
		fmt.Sprintf("扫描钱包总数   : %d", totalWallets),
		fmt.Sprintf("归集币种       : %s", sweepCfg),
	}
	runMode := map[bool]string{true: "预览（不会发交易）", false: "实际执行（会广播交易）"}[cfg.PreviewOnly]
	sweepState := map[bool]string{true: "否（仅显示余额）", false: "是（真的归集）"}[cfg.PreviewOnly]
	previewBadge := map[bool]string{true: " [仅显示余额]", false: " [正式归集]"}[cfg.PreviewOnly]
	q3 := []string{
		fmt.Sprintf("USDT 二次校验  : 广播前再查链（<1 就跳）"),
		fmt.Sprintf("USDT fee_limit : %s TRX (%d SUN)", sunToTRX(defaultTronFeeLimitSun).StringFixed(6), defaultTronFeeLimitSun),
		fmt.Sprintf("TRX fee 预留   : 1.000000 TRX (1_000_000 SUN)"),
		fmt.Sprintf("节流间隔       : %d ms / 请求", cfg.MinRequestIntervalMS),
	}
	var sleepDesc string
	if cfg.SuccessSleepMS <= 0 {
		sleepDesc = "0 ms（不停顿）"
	} else if cfg.SuccessSleepMS%1000 == 0 {
		sleepDesc = fmt.Sprintf("%d s / 笔", cfg.SuccessSleepMS/1000)
	} else {
		sleepDesc = fmt.Sprintf("%d ms / 笔", cfg.SuccessSleepMS)
	}
	q4 := []string{
		fmt.Sprintf("sweep_enabled  : %s", sweepState),
		fmt.Sprintf("运行模式       : %s%s", runMode, previewBadge),
		fmt.Sprintf("SUCCESS 停顿   : %s（仅归集成功时）", sleepDesc),
		fmt.Sprintf("顺序           : 先 USDT → 再 TRX"),
		fmt.Sprintf("地址推导路径   : m/44'/195'/0'/0/i"),
	}
	q1 = alignKV(q1)
	q2 = alignKV(q2)
	q3 = alignKV(q3)
	q4 = alignKV(q4)
	for _, line := range render2x2Box("TRON-COLLECT  启动参数", boxColW, q1, q2, q3, q4) {
		logger.Print(line)
	}

	candidates, totalUSDT, totalTRX, err := buildCandidates(ctx, logger, tronClient, mnemonic, cfg.StartIndex, cfg.EndIndex, usdtThreshold, trxThreshold, sweepUSDT, sweepTRX)
	if err != nil {
		logger.Fatalf("扫描候选地址失败: %v", err)
	}

	logger.Printf("扫描完成：候选钱包 %d 个 / 共 %d 个，总 USDT ≈ %s，总 TRX ≈ %s", len(candidates), cfg.EndIndex-cfg.StartIndex+1, totalUSDT.StringFixed(6), totalTRX.StringFixed(6))
	if len(candidates) == 0 {
		logger.Printf("没有满足阈值的钱包，直接退出")
		return
	}

	fmt.Println()
	fmt.Println("========== PREVIEW 候选列表（前 30 条预览）==========")
	limit := len(candidates)
	if limit > 30 {
		limit = 30
	}
	fmt.Printf("%-8s %-36s  %18s  %18s\n", "INDEX", "ADDRESS", "USDT_BAL", "TRX_BAL")
	for i := 0; i < limit; i++ {
		c := candidates[i]
		fmt.Printf("%-8d %-36s  %18s  %18s\n", c.Index, c.Address, c.USDTBalance.StringFixed(6), c.TRXBalance.StringFixed(6))
	}
	if len(candidates) > 30 {
		fmt.Printf("... 还有 %d 条候选地址未打印（总数 %d）\n", len(candidates)-30, len(candidates))
	}
	fmt.Println()

	if cfg.PreviewOnly {
		fmt.Println("========== USDT > 1 地址及私钥（仅预览模式显示）==========")
		usdtCount := 0
		for _, c := range candidates {
			if c.USDTBalance.GreaterThan(decimal.NewFromInt(1)) {
				usdtCount++
				fmt.Printf("%-8d addr=%s  usdt=%s  privkey=%s\n", c.Index, c.Address, c.USDTBalance.StringFixed(6), c.PrivateKeyHex)
			}
		}
		if usdtCount == 0 {
			fmt.Println("（无 USDT > 1 的地址")
		}
		fmt.Println()
		logger.Printf("仅显示余额模式结束。要真正归集，请在 yaml 设置 sweep_enabled=true（或 preview_only=false），或命令行追加 -sweep / -execute")
		return
	}

	logger.Printf("开始实际执行归集（共 %d 个候选钱包）...", len(candidates))
	results := make([]sweepResult, 0, len(candidates)*2)
	success := 0
	skipped := 0
	failed := 0

	for i, cand := range candidates {
		select {
		case <-ctx.Done():
			logger.Printf("收到中断信号，停止：已处理 %d/%d 个候选", i, len(candidates))
			break
		default:
		}

		// --- 当前候选钱包总览（不管成功/失败/跳过都会打印这一行，方便对照看）---
		logger.Printf("[候选 %d/%d] index=%d addr=%s USDT=%s TRX=%s",
			i+1, len(candidates), cand.Index, cand.Address,
			cand.USDTBalance.StringFixed(6), cand.TRXBalance.StringFixed(6))

		usdtFeeBurnedSun := int64(0)
		usdtActuallySent := false

		// ---- USDT 归集（先执行）----
		if sweepUSDT && cand.USDTBalance.GreaterThan(usdtThreshold) {
			amount := cand.USDTBalance
			if amount.IsZero() {
				skipped++
				logger.Printf("USDT 跳过（余额为 0）: index=%d addr=%s 扫描时=%s", cand.Index, cand.Address, amount.StringFixed(6))
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "SKIPPED", ErrorMessage: "余额为 0"})
			} else {
				recheckCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				recheckBal, err := tronClient.GetUSDTBalance(recheckCtx, cand.AddressHex)
				cancel()
				if err != nil {
					failed++
					logger.Printf("USDT 再次校验余额失败: index=%d addr=%s err=%v", cand.Index, cand.Address, err)
					results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "FAILED", ErrorMessage: "recheck usdt balance: " + err.Error()})
				} else if recheckBal.LessThan(decimal.NewFromInt(1)) {
					skipped++
					logger.Printf("USDT 跳过（再次校验发现余额 < 1，扫描时为 %s 当前为 %s）: index=%d addr=%s", amount.StringFixed(6), recheckBal.StringFixed(6), cand.Index, cand.Address)
					results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: recheckBal, Status: "SKIPPED", ErrorMessage: fmt.Sprintf("二次校验余额 %.6f < 1", recheckBal.InexactFloat64())})
				} else {
					amount = recheckBal
					txHash, sendErr := sendUSDT(ctx, tronClient, mnemonic, cand.Index, cand.AddressHex, cfg.Destination, amount)
					if sendErr != nil {
						failed++
						logger.Printf("USDT 归集失败: index=%d addr=%s err=%v", cand.Index, cand.Address, sendErr)
						results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "FAILED", ErrorMessage: sendErr.Error()})
					} else {
						success++
						usdtActuallySent = true
						usdtFeeBurnedSun = defaultTronFeeLimitSun
						logger.Printf("USDT 归集成功: index=%d addr=%s amount=%s tx=%s（最坏 fee 消耗上限 ≈ %s TRX）%s", cand.Index, cand.Address, amount.StringFixed(6), txHash, sunToTRX(usdtFeeBurnedSun).StringFixed(6), sleepLogMsg(cfg.SuccessSleepMS))
						results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "SUCCESS", TxHash: txHash})
						sleepIfRequired(cfg.SuccessSleepMS)
					}
				}
			}
		}

		// ---- TRX 归集（后执行）----
		// 策略：TRX 余额 > 0.001 TRX（1000 SUN）才尝试归集。
		// 注意：如果 USDT 已经归集成功过（哪怕实际上只 burn 了几百 SUN 也按上限 30 SUN 预估了），就不再额外预留 USDT fee，
		//       直接读取当前链上最新 TRX 余额，再扣本笔 TRX 转账保守 fee，剩余全发。
		if sweepTRX {
			// 如果 USDT 发生过实际转账，再读一次最新 TRX 余额（包含真实 burn 的 fee）
			balanceSun := decimalTRXToSun(cand.TRXBalance)
			if usdtActuallySent {
				refCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				liveBal, err := tronClient.GetAccountTRXBalance(refCtx, cand.AddressHex)
				cancel()
				if err != nil {
					failed++
					logger.Printf("TRX 归集前重查余额失败: index=%d addr=%s err=%v", cand.Index, cand.Address, err)
					results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "TRX", Amount: cand.TRXBalance, Status: "FAILED", ErrorMessage: "refresh trx balance: " + err.Error()})
					continue
				}
				balanceSun = decimalTRXToSun(liveBal)
				logger.Printf("TRX 归集前重查余额（USDT 归集后）: index=%d addr=%s 扫描时=%dSUN 最新=%dSUN", cand.Index, cand.Address, decimalTRXToSun(cand.TRXBalance), balanceSun)
			}
			if balanceSun <= 1000 {
				skipped++
				logger.Printf("TRX 跳过（余额 ≤ 0.001 TRX）: index=%d addr=%s 当前=%dSUN（%.6f TRX）", cand.Index, cand.Address, balanceSun, sunToTRX(balanceSun).InexactFloat64())
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "TRX", Amount: cand.TRXBalance, Status: "SKIPPED", ErrorMessage: fmt.Sprintf("余额 %.6f TRX ≤ 0.001 TRX 门槛", sunToTRX(balanceSun).InexactFloat64())})
				continue
			}

			// 不预留 TRX fee（依赖地址的 Bandwidth / 免费额度）
			trxTxFeeReserve := int64(0)
			totalCostSun := trxTxFeeReserve
			realSendSun := balanceSun - totalCostSun
			if realSendSun <= 0 {
				skipped++
				logger.Printf("TRX 跳过（余额不足）: index=%d addr=%s 余额=%dSUN", cand.Index, cand.Address, balanceSun)
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "TRX", Amount: cand.TRXBalance, Status: "SKIPPED", ErrorMessage: fmt.Sprintf("余额 %d SUN = 0", balanceSun)})
				continue
			}

			realSendTRX := sunToTRX(realSendSun)
			txHash, sendErr := sendTRX(ctx, tronClient, mnemonic, cand.Index, cand.AddressHex, cfg.Destination, realSendSun)
			if sendErr != nil {
				failed++
				logger.Printf("TRX 归集失败: index=%d addr=%s err=%v", cand.Index, cand.Address, sendErr)
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "TRX", Amount: realSendTRX, Status: "FAILED", ErrorMessage: sendErr.Error()})
			} else {
				success++
				logger.Printf("TRX 归集成功: index=%d addr=%s amount=%s tx=%s（余额=%dSUN, TRXtxFeeReserve=%dSUN, 合计fee=%dSUN）%s",
					cand.Index, cand.Address, realSendTRX.StringFixed(6), txHash,
					balanceSun, trxTxFeeReserve, totalCostSun, sleepLogMsg(cfg.SuccessSleepMS))
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "TRX", Amount: realSendTRX, Status: "SUCCESS", TxHash: txHash})
				sleepIfRequired(cfg.SuccessSleepMS)
			}
		}
	}

	fmt.Println()
	fmt.Println("========== 执行结果（前 50 条）==========")
	fmt.Printf("%-8s %-36s  %-6s  %18s  %-8s  %-20s  %s\n", "INDEX", "ADDRESS", "TOKEN", "AMOUNT", "STATUS", "TX_HASH", "ERROR")
	limit = len(results)
	if limit > 50 {
		limit = 50
	}
	for i := 0; i < limit; i++ {
		r := results[i]
		tx := r.TxHash
		if len(tx) > 18 {
			tx = tx[:8] + "..." + tx[len(tx)-8:]
		}
		fmt.Printf("%-8d %-36s  %-6s  %18s  %-8s  %-20s  %s\n", r.Index, r.Address, r.Token, r.Amount.StringFixed(6), r.Status, tx, r.ErrorMessage)
	}
	if len(results) > 50 {
		fmt.Printf("... 还有 %d 条结果未打印（总数 %d）\n", len(results)-50, len(results))
	}

	logger.Printf("归集完成：成功 %d，跳过 %d，失败 %d（总候选 %d）", success, skipped, failed, len(candidates))
}

func buildCandidates(ctx context.Context, logger *log.Logger, client *tron.Client, mnemonic string, start, end int, usdtThreshold, trxThreshold decimal.Decimal, sweepUSDT, sweepTRX bool) ([]candidate, decimal.Decimal, decimal.Decimal, error) {
	total := end - start + 1
	logger.Printf("开始扫描 %d 个钱包余额，索引 %d ~ %d...", total, start, end)

	candidates := make([]candidate, 0)
	totalUSDT := decimal.Zero
	totalTRX := decimal.Zero

	for i := start; i <= end; i++ {
		select {
		case <-ctx.Done():
			return nil, decimal.Zero, decimal.Zero, ctx.Err()
		default:
		}

		if (i-start) > 0 && (i-start)%200 == 0 {
			logger.Printf("扫描进度: %d/%d，当前候选数 %d（USDT≈%s, TRX≈%s）", i-start+1, total, len(candidates), totalUSDT.StringFixed(6), totalTRX.StringFixed(6))
		}

		w, err := hdwallet.DeriveTronWallet(mnemonic, i)
		if err != nil {
			logger.Printf("派生钱包失败 index=%d err=%v，跳过", i, err)
			continue
		}

		usdtBal, err := client.GetUSDTBalance(ctx, w.AddressHex)
		if err != nil {
			logger.Printf("查 USDT 失败 index=%d addr=%s err=%v，跳过", i, w.Address, err)
			continue
		}
		_, trxBal, err := client.GetAccountState(ctx, w.AddressHex)
		if err != nil {
			logger.Printf("查 TRX 失败 index=%d addr=%s err=%v，跳过", i, w.Address, err)
			continue
		}

		eligible := false
		if sweepUSDT && usdtBal.GreaterThan(usdtThreshold) {
			eligible = true
			totalUSDT = totalUSDT.Add(usdtBal)
		}
		if sweepTRX {
			sun := decimalTRXToSun(trxBal)
			// TRX 余额 > 0.001 TRX（1000 SUN）才入候选，具体 fee 扣除在发送前再算
			if sun > 1000 {
				eligible = true
				totalTRX = totalTRX.Add(trxBal)
			}
		}
		if eligible {
			candidates = append(candidates, candidate{
				Index:         i,
				Address:       w.Address,
				AddressHex:    w.AddressHex,
				PrivateKeyHex: w.PrivateKeyHex,
				USDTBalance:   usdtBal,
				TRXBalance:    trxBal,
			})
		}
	}
	return candidates, totalUSDT, totalTRX, nil
}

func sendUSDT(ctx context.Context, client *tron.Client, mnemonic string, index int, ownerHex, destination string, amount decimal.Decimal) (string, error) {
	wallet, err := hdwallet.DeriveTronWallet(mnemonic, index)
	if err != nil {
		return "", fmt.Errorf("derive: %w", err)
	}
	if wallet.AddressHex != ownerHex {
		return "", fmt.Errorf("派生地址不一致")
	}
	amountUnits, err := decimalToTokenUnits(amount, usdtTokenPrecision)
	if err != nil {
		return "", fmt.Errorf("amount to units: %w", err)
	}
	unsignedJSON, err := client.CreateUSDTTransferTransaction(ctx, wallet.AddressHex, destination, amountUnits, defaultTronFeeLimitSun)
	if err != nil {
		return "", fmt.Errorf("create usdt tx: %w", err)
	}
	return signAndBroadcast(client, ctx, unsignedJSON, wallet.PrivateKeyHex)
}

func sendTRX(ctx context.Context, client *tron.Client, mnemonic string, index int, ownerHex, destination string, amountSun int64) (string, error) {
	if amountSun <= 0 {
		return "", fmt.Errorf("amountSun must be positive")
	}
	wallet, err := hdwallet.DeriveTronWallet(mnemonic, index)
	if err != nil {
		return "", fmt.Errorf("derive: %w", err)
	}
	if wallet.AddressHex != ownerHex {
		return "", fmt.Errorf("派生地址不一致")
	}
	unsignedJSON, err := client.CreateTRXTransferTransaction(ctx, wallet.AddressHex, destination, amountSun)
	if err != nil {
		return "", fmt.Errorf("create trx tx: %w", err)
	}
	return signAndBroadcast(client, ctx, unsignedJSON, wallet.PrivateKeyHex)
}

func signAndBroadcast(client *tron.Client, ctx context.Context, unsignedJSON []byte, privKeyHex string) (string, error) {
	privateKeyBytes, err := hex.DecodeString(strings.TrimSpace(strings.TrimPrefix(privKeyHex, "0x")))
	if err != nil {
		return "", fmt.Errorf("decode private key: %w", err)
	}
	privateKey, err := gotronKeys.GetPrivateKeyFromBytes(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("load tron private key: %w", err)
	}
	tx, err := gotronTx.FromJSON(unsignedJSON)
	if err != nil {
		return "", fmt.Errorf("decode unsigned transaction: %w", err)
	}
	signedTx, err := gotronTx.SignTransaction(tx, privateKey)
	if err != nil {
		return "", fmt.Errorf("sign tron transaction: %w", err)
	}
	signedJSON, err := buildSignedTronTransactionJSON(unsignedJSON, signedTx.GetSignature())
	if err != nil {
		return "", fmt.Errorf("encode signed tron transaction: %w", err)
	}
	return client.BroadcastTransactionJSON(ctx, signedJSON)
}

func buildSignedTronTransactionJSON(unsignedJSON []byte, signatures [][]byte) ([]byte, error) {
	var payload map[string]any
	if err := json.Unmarshal(unsignedJSON, &payload); err != nil {
		return nil, fmt.Errorf("decode unsigned json: %w", err)
	}
	encodedSignatures := make([]string, 0, len(signatures))
	for _, sig := range signatures {
		if len(sig) == 0 {
			continue
		}
		encodedSignatures = append(encodedSignatures, hex.EncodeToString(sig))
	}
	if len(encodedSignatures) == 0 {
		return nil, fmt.Errorf("missing signature")
	}
	payload["signature"] = encodedSignatures
	return json.Marshal(payload)
}

func normalizeMnemonic(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}

func decimalToTokenUnits(amount decimal.Decimal, scale int32) (*big.Int, error) {
	if amount.IsNegative() {
		return nil, fmt.Errorf("amount must be >= 0")
	}
	scaled := amount.Shift(scale).Truncate(0)
	value := new(big.Int)
	if _, ok := value.SetString(scaled.StringFixed(0), 10); !ok {
		return nil, fmt.Errorf("convert decimal to token units failed")
	}
	return value, nil
}

func decimalTRXToSun(d decimal.Decimal) int64 {
	s := d.Shift(trxTokenPrecision).Truncate(0)
	bigInt := s.BigInt()
	if bigInt.IsInt64() {
		return bigInt.Int64()
	}
	if bigInt.Sign() < 0 {
		return 0
	}
	return 1 << 62
}

func sunToTRX(sun int64) decimal.Decimal {
	return decimal.NewFromInt(sun).Shift(-trxTokenPrecision)
}

func truncateMiddle(s string, max int) string {
	if len(s) <= max || max <= 5 {
		return s
	}
	head := (max - 3) / 2
	tail := max - 3 - head
	return s[:head] + "..." + s[len(s)-tail:]
}

func padRight(s string, w int) string {
	runes := []rune(s)
	if len(runes) >= w {
		return s
	}
	pad := make([]byte, w-len(runes))
	for i := range pad {
		pad[i] = ' '
	}
	return s + string(pad)
}

// displayWidth 返回字符串的视觉估算宽度：CJK/全角 = 2，其余 = 1。
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		if isWideRune(r) {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// isWideRune 判别是否是视觉上占 2 列的宽字符（CJK 汉字/全角标点/日文/韩文等）。
func isWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F:
		return true
	case r >= 0x2E80 && r <= 0x9FFF:
		return true
	case r >= 0xA000 && r <= 0xA4CF:
		return true
	case r >= 0xAC00 && r <= 0xD7A3:
		return true
	case r >= 0xF900 && r <= 0xFAFF:
		return true
	case r >= 0xFE30 && r <= 0xFE4F:
		return true
	case r >= 0xFF00 && r <= 0xFF60:
		return true
	case r >= 0xFFE0 && r <= 0xFFE6:
		return true
	case r >= 0x20000 && r <= 0x2FFFD:
		return true
	case r >= 0x30000 && r <= 0x3FFFD:
		return true
	}
	return false
}

// padRightVisual 按视觉宽度右补空格（宽字符算 2），对齐到总宽度 w（视觉宽度）。
func padRightVisual(s string, w int) string {
	cur := displayWidth(s)
	if cur >= w {
		return s
	}
	return s + repeatRune(' ', w-cur)
}

// alignKV 将 "key: value" 行按最长 key 的视觉宽度对齐冒号；找不到冒号的行原样保留。
func alignKV(lines []string) []string {
	type kv struct {
		k, v string
		has  bool
	}
	parsed := make([]kv, 0, len(lines))
	maxKW := 0
	for _, line := range lines {
		idx := strings.Index(line, ":")
		if idx < 0 {
			parsed = append(parsed, kv{line, "", false})
			continue
		}
		k := strings.TrimRight(line[:idx], " ")
		v := strings.TrimLeft(line[idx+1:], " ")
		kw := displayWidth(k)
		if kw > maxKW {
			maxKW = kw
		}
		parsed = append(parsed, kv{k, v, true})
	}
	out := make([]string, len(lines))
	for i, p := range parsed {
		if !p.has {
			out[i] = p.k
			continue
		}
		out[i] = padRightVisual(p.k, maxKW) + " : " + p.v
	}
	return out
}

// render2x2Box 渲染一个 2x2 ASCII 信息框：
//
//	标题居中（横跨两列）
//	q1=左上, q2=右上, q3=左下, q4=右下
//	列宽 colW 指「单元格内容区域」的**视觉宽度**（CJK/全角按 2 算）；
//	每行所有单元格统一按视觉宽度补空格 + 溢出截断，保证右边框线是笔直竖线。
func render2x2Box(title string, colW int, q1, q2, q3, q4 []string) []string {
	innerW := colW + 2 // 每单元格：1 空格 + colW 视觉 + 1 空格
	out := make([]string, 0, 24)
	totalInnerW := innerW*2 + 1 // 2 个单元格 + 中间 1 条 │

	// fitVisual 将字符串按视觉宽度截断到不超过 w，末尾超了用 「…」 代替末尾宽字符或字节
	fitVisual := func(s string, w int) string {
		if displayWidth(s) <= w {
			return s
		}
		// 贪心地从左往右加 rune，直到再加就超 w-1（留 1 给省略号）
		runes := []rune(s)
		acc := ""
		accW := 0
		for _, r := range runes {
			rw := 1
			if isWideRune(r) {
				rw = 2
			}
			if accW+rw > w-1 {
				break
			}
			acc += string(r)
			accW += rw
		}
		// 省略号占 1 视觉宽
		return acc + "…"
	}
	// cell = 1 空格 + (内容 fit 到 colW) 再按视觉右补 colW 空格 + 1 空格
	cell := func(s string) string {
		return " " + padRightVisual(fitVisual(s, colW), colW) + " "
	}
	// drawLine: 左 cell + │ + 右 cell，外面再套 │
	lineCells := func(l, r string) string {
		return "│" + cell(l) + "│" + cell(r) + "│"
	}

	// 顶部边框：┌─────┬─────┐
	hLine := repeatRune('─', innerW)
	out = append(out, "┌"+hLine+"┬"+hLine+"┐")
	// 标题行：整行横跨总视觉宽度 totalInnerW = innerW*2 + 1
	titleCell := " " + padRightCenteredVisual(fitVisual(title, totalInnerW-2), totalInnerW-2) + " "
	out = append(out, "│"+titleCell+"│")
	// 标题 → 上半部分的分隔条：├─────┼─────┤
	sep := "├" + hLine + "┼" + hLine + "┤"
	out = append(out, sep)

	max := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}
	rows := max(len(q1), len(q2))
	for i := 0; i < rows; i++ {
		l, r := "", ""
		if i < len(q1) {
			l = q1[i]
		}
		if i < len(q2) {
			r = q2[i]
		}
		out = append(out, lineCells(l, r))
	}
	rows2 := max(len(q3), len(q4))
	if rows2 > 0 {
		out = append(out, sep)
		for i := 0; i < rows2; i++ {
			l, r := "", ""
			if i < len(q3) {
				l = q3[i]
			}
			if i < len(q4) {
				r = q4[i]
			}
			out = append(out, lineCells(l, r))
		}
	}
	// 底部：└─────┴─────┘
	out = append(out, "└"+hLine+"┴"+hLine+"┘")
	return out
}

// sleepIfRequired 只有 SUCCESS 后调用：ms > 0 才真正 sleep，否则直接返回。
func sleepIfRequired(ms int) {
	if ms <= 0 {
		return
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

// sleepLogMsg 生成 SUCCESS 后日志末尾的停顿说明；ms <= 0 返回空字符串（不打印停顿）。
func sleepLogMsg(ms int) string {
	if ms <= 0 {
		return ""
	}
	if ms%1000 == 0 {
		return fmt.Sprintf(" → 停顿 %ds", ms/1000)
	}
	return fmt.Sprintf(" → 停顿 %d ms", ms)
}

func repeatRune(r rune, n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]rune, n)
	for i := range b {
		b[i] = r
	}
	return string(b)
}

// padRightCenteredVisual 按**视觉宽度**将 s 居中到总宽度 w（左右补空格）；
// 超宽时原样返回（调用方应先用 fitVisual 做截断）。
func padRightCenteredVisual(s string, w int) string {
	cur := displayWidth(s)
	if cur >= w {
		return s
	}
	left := (w - cur) / 2
	right := w - cur - left
	return repeatRune(' ', left) + s + repeatRune(' ', right)
}

// padRightCentered（保留旧签名，供其他可能的旧调用使用；已改成视觉宽实现）
func padRightCentered(s string, w int) string {
	return padRightCenteredVisual(s, w)
}
