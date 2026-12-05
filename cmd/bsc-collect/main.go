package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/shopspring/decimal"
	"gopkg.in/yaml.v3"

	"tron_watcher/internal/bsc"
	"tron_watcher/internal/hdwallet"
)

const (
	bscUSDTContractMainnet = "0x55d398326f99059fF775485246999027B3197955"
	bscTokenPrecision      = int32(18)
)

type CollectConfig struct {
	Mnemonic             string `yaml:"mnemonic"`
	Destination          string `yaml:"destination"`
	RPCURL               string `yaml:"rpc_url"`
	USDTContract         string `yaml:"usdt_contract"`
	StartIndex           int    `yaml:"start_index"`
	EndIndex             int    `yaml:"end_index"`
	USDTThreshold        string `yaml:"usdt_threshold"`
	BNBThreshold         string `yaml:"bnb_threshold"`
	BNBReserveWei        string `yaml:"bnb_reserve_wei"`
	PreviewOnly          bool   `yaml:"preview_only"`
	SweepEnabled         bool   `yaml:"sweep_enabled"`
	SweepToken           string `yaml:"sweep_token"`
	MinRequestIntervalMS int    `yaml:"min_request_interval_ms"`
	SuccessSleepMS       int    `yaml:"success_sleep_ms"`
	GasPriceGwei         string `yaml:"gas_price_gwei"`
	GasLimitUSDT         uint64 `yaml:"gas_limit_usdt"`
	GasLimitBNB          uint64 `yaml:"gas_limit_bnb"`
}

type runOpts struct {
	CfgPath        string
	Mnemonic       string
	Destination    string
	RPCURL         string
	StartIndex     int
	EndIndex       int
	USDTThreshold  string
	BNBThreshold   string
	BNBReserveWei  string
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
	PrivateKeyHex string
	USDTBalance   decimal.Decimal
	BNBBalance    decimal.Decimal
	Nonce         uint64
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
		BNBThreshold:         "0",
		BNBReserveWei:        "2000000000000000",
		PreviewOnly:          true,
		SweepEnabled:         false,
		SweepToken:           "both",
		USDTContract:         bscUSDTContractMainnet,
		MinRequestIntervalMS: 21,
		GasLimitUSDT:         65000,
		GasLimitBNB:          31000,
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

	flag.StringVar(&opts.CfgPath, "config", "", "YAML 配置文件路径（推荐场景B方式，所有参数写 yaml）")
	flag.StringVar(&opts.Mnemonic, "mnemonic", "", "助记词（12/24 词），可覆盖 yaml")
	flag.StringVar(&opts.Destination, "destination", "", "归集目标地址（0x 开头），可覆盖 yaml")
	flag.StringVar(&opts.RPCURL, "rpc", "", "BSC RPC HTTP（如 https://bsc-dataseed.binance.org）")
	flag.IntVar(&opts.StartIndex, "start-index", 0, "起始索引（含），可覆盖 yaml（默认 0）")
	flag.IntVar(&opts.EndIndex, "end-index", 5000, "结束索引（含），可覆盖 yaml（默认 5000）")
	flag.StringVar(&opts.USDTThreshold, "usdt-threshold", "", "USDT 归集最小余额")
	flag.StringVar(&opts.BNBThreshold, "bnb-threshold", "", "BNB 归集最小余额")
	flag.StringVar(&opts.BNBReserveWei, "bnb-reserve-wei", "", "BNB 归集后预留的 WEI（1 BNB = 1e18 WEI），用于手续费")
	flag.BoolVar(&opts.PreviewOnly, "preview", false, "仅预览（不发交易），等价于 yaml preview_only=true 或 sweep_enabled=false")
	flag.BoolVar(&opts.Execute, "execute", false, "实际执行归集（= sweep_enabled=true），带上 -sweep / -execute 二选一都行")
	flag.BoolVar(&opts.Sweep, "sweep", false, "实际执行归集（= sweep_enabled=true），和 -execute 等价，和 -dry-run / -preview 互斥")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "仅显示余额，跳过实际归集（和 -preview 等价，和 -sweep / -execute 互斥）")
	flag.StringVar(&opts.SweepToken, "token", "", "归集哪种代币：usdt / bnb / both（默认 both）")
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
	if cfgUsed {
		yamlFileData, err := os.ReadFile(opts.CfgPath)
		if err == nil {
			hasSweepKey := strings.Contains(string(yamlFileData), "sweep_enabled:")
			hasPreviewKey := strings.Contains(string(yamlFileData), "preview_only:")
			if hasSweepKey && hasPreviewKey {
				conflict := !(cfg.SweepEnabled == false && cfg.PreviewOnly == true)
				if conflict {
					return cfg, fmt.Errorf("YAML 里同时写了 sweep_enabled 和 preview_only 且含义冲突；请二选一：sweep_enabled=true 表示正式归集，sweep_enabled=false/preview_only=true 表示只显示余额")
				}
			}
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
	if flagSet["bnb-threshold"] {
		cfg.BNBThreshold = opts.BNBThreshold
	}
	if flagSet["bnb-reserve-wei"] {
		cfg.BNBReserveWei = opts.BNBReserveWei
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
	case "usdt", "bnb", "bsc", "both", "all":
	default:
		return cfg, fmt.Errorf("sweep_token 必须是 usdt/bnb/both")
	}
	switch strings.ToLower(cfg.SweepToken) {
	case "bsc":
		cfg.SweepToken = "bnb"
	case "all":
		cfg.SweepToken = "both"
	}

	if strings.TrimSpace(cfg.Mnemonic) == "" {
		return cfg, fmt.Errorf("mnemonic 不能为空（在 yaml 或 cli 任一填即可）")
	}
	cfg.Destination = strings.TrimSpace(cfg.Destination)
	if cfg.Destination == "" {
		return cfg, fmt.Errorf("destination 归集目标地址不能为空")
	}
	if !common.IsHexAddress(cfg.Destination) {
		return cfg, fmt.Errorf("destination 不是有效的 BSC/ETH 地址（要 0x 开头）")
	}
	cfg.Destination = common.HexToAddress(cfg.Destination).Hex()
	if strings.TrimSpace(cfg.RPCURL) == "" {
		return cfg, fmt.Errorf("rpc_url 不能为空（例如 https://bsc-dataseed.binance.org）")
	}
	if strings.TrimSpace(cfg.USDTContract) == "" {
		cfg.USDTContract = bscUSDTContractMainnet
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
	if strings.TrimSpace(cfg.BNBReserveWei) == "" {
		cfg.BNBReserveWei = "0"
	}
	reserveWei, ok := new(big.Int).SetString(strings.TrimSpace(cfg.BNBReserveWei), 10)
	if !ok || reserveWei.Sign() < 0 {
		return cfg, fmt.Errorf("bnb_reserve_wei 必须是非负整数，单位 WEI")
	}
	if cfg.GasLimitUSDT == 0 {
		cfg.GasLimitUSDT = 65000
	}
	if cfg.GasLimitBNB == 0 {
		cfg.GasLimitBNB = 31000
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
	logger := log.New(os.Stderr, "[bsc-collect] ", log.LstdFlags)

	cfg, err := resolveConfig()
	if err != nil {
		logger.Fatalf("配置错误: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bscClient := bsc.NewClient(cfg.RPCURL, "", cfg.USDTContract)
	minInterval := time.Duration(cfg.MinRequestIntervalMS) * time.Millisecond
	if minInterval > 0 {
		bscClient.SetMinRequestInterval(minInterval)
	}

	usdtThreshold, err := decimal.NewFromString(strings.TrimSpace(cfg.USDTThreshold))
	if err != nil {
		logger.Fatalf("usdt_threshold 解析失败: %v", err)
	}
	bnbThreshold, err := decimal.NewFromString(strings.TrimSpace(cfg.BNBThreshold))
	if err != nil {
		logger.Fatalf("bnb_threshold 解析失败: %v", err)
	}
	var manualGasPrice *big.Int
	if g := strings.TrimSpace(cfg.GasPriceGwei); g != "" {
		gd, err := decimal.NewFromString(g)
		if err != nil {
			logger.Fatalf("gas_price_gwei 解析失败: %v", err)
		}
		manualGasPrice, err = decimalToTokenUnits(gd.Shift(9), 0)
		if err != nil {
			logger.Fatalf("gas_price_gwei 转换失败: %v", err)
		}
	}

	mnemonic := normalizeMnemonic(cfg.Mnemonic)

	sweepUSDT := cfg.SweepToken == "both" || strings.EqualFold(cfg.SweepToken, "usdt")
	sweepBNB := cfg.SweepToken == "both" || strings.EqualFold(cfg.SweepToken, "bnb")

	totalWallets := cfg.EndIndex - cfg.StartIndex + 1

	boxColW := 44
	q1 := []string{
		fmt.Sprintf("助记词         : %d 个单词", len(strings.Fields(mnemonic))),
		fmt.Sprintf("归集目标地址   : %s", truncateMiddle(cfg.Destination, 38)),
		fmt.Sprintf("RPC            : %s", truncateMiddle(cfg.RPCURL, 38)),
		fmt.Sprintf("USDT 合约      : %s", truncateMiddle(cfg.USDTContract, 38)),
	}
	var sweepCfg string
	if sweepBNB {
		sweepCfg = fmt.Sprintf("%s（USDT≥%s, BNB>0 全扫）", cfg.SweepToken, usdtThreshold.StringFixed(6))
	} else {
		sweepCfg = fmt.Sprintf("%s（USDT≥%s, BNB≥%s）", cfg.SweepToken, usdtThreshold.StringFixed(6), bnbThreshold.StringFixed(18))
	}
	q2 := []string{
		fmt.Sprintf("起始索引       : %d", cfg.StartIndex),
		fmt.Sprintf("结束索引       : %d", cfg.EndIndex),
		fmt.Sprintf("扫描钱包总数   : %d", totalWallets),
		fmt.Sprintf("归集币种       : %s", sweepCfg),
	}
	var gasPriceLine string
	if manualGasPrice != nil {
		gwei := new(big.Int).Div(manualGasPrice, big.NewInt(1_000_000_000))
		gasPriceLine = fmt.Sprintf("gas price      : 手动 %s wei (≈%s gwei)", manualGasPrice.String(), gwei.String())
	} else {
		gasPriceLine = "gas price      : 自动（从链上 RPC 获取）"
	}
	q3 := []string{
		gasPriceLine,
		fmt.Sprintf("gas limits     : usdt=%d, bnb=%d", cfg.GasLimitUSDT, cfg.GasLimitBNB),
		fmt.Sprintf("USDT 二次校验  : 广播前再查链（<1 就跳）"),
		fmt.Sprintf("节流间隔       : %d ms / 请求", cfg.MinRequestIntervalMS),
	}
	runMode := map[bool]string{true: "预览（不会发交易）", false: "实际执行（会广播交易）"}[cfg.PreviewOnly]
	sweepState := map[bool]string{true: "否（仅显示余额）", false: "是（真的归集）"}[cfg.PreviewOnly]
	previewBadge := map[bool]string{true: " [仅显示余额]", false: " [正式归集]"}[cfg.PreviewOnly]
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
		fmt.Sprintf("顺序           : 先 USDT → 再 BNB"),
		fmt.Sprintf("地址推导路径   : m/44'/60'/0'/0/i"),
	}
	q1 = alignKV(q1)
	q2 = alignKV(q2)
	q3 = alignKV(q3)
	q4 = alignKV(q4)
	for _, line := range render2x2Box("BSC-COLLECT  启动参数", boxColW, q1, q2, q3, q4) {
		logger.Print(line)
	}

	candidates, totalUSDT, totalBNB, err := buildCandidates(ctx, logger, bscClient, mnemonic, cfg.StartIndex, cfg.EndIndex, usdtThreshold, bnbThreshold, sweepUSDT, sweepBNB)
	if err != nil {
		logger.Fatalf("扫描候选地址失败: %v", err)
	}

	logger.Printf("扫描完成：候选钱包 %d 个 / 共 %d 个，总 USDT ≈ %s，总 BNB ≈ %s", len(candidates), totalWallets, totalUSDT.StringFixed(6), totalBNB.StringFixed(18))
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
	fmt.Printf("%-8s %-44s  %18s  %26s\n", "INDEX", "ADDRESS", "USDT_BAL", "BNB_BAL")
	for i := 0; i < limit; i++ {
		c := candidates[i]
		fmt.Printf("%-8d %-44s  %18s  %26s\n", c.Index, c.Address, c.USDTBalance.StringFixed(6), c.BNBBalance.StringFixed(18))
	}
	if len(candidates) > 30 {
		fmt.Printf("... 还有 %d 条候选地址未打印（总数 %d）\n", len(candidates)-30, len(candidates))
	}
	fmt.Println()

	if cfg.PreviewOnly {
		fmt.Println("========== BNB>0 或 USDT>0 地址及私钥（仅预览模式显示）==========")
		count := 0
		for _, c := range candidates {
			if c.BNBBalance.GreaterThan(decimal.Zero) || c.USDTBalance.GreaterThan(decimal.Zero) {
				count++
				fmt.Printf("%-8d addr=%s  usdt=%s  bnb=%s  privkey=%s\n",
					c.Index, c.Address,
					c.USDTBalance.StringFixed(6),
					c.BNBBalance.StringFixed(18),
					c.PrivateKeyHex)
			}
		}
		if count == 0 {
			fmt.Println("（无 BNB>0 或 USDT>0 的地址）")
		}
		fmt.Println()

		logger.Printf("仅显示余额模式结束。要真正归集，请在 yaml 设置 sweep_enabled=true（或 preview_only=false），或命令行追加 -sweep / -execute")
		return
	}

	chainID, err := bscClient.ChainID(ctx)
	if err != nil {
		logger.Fatalf("获取 chainID 失败: %v", err)
	}
	logger.Printf("chainID = %s，开始实际执行归集（共 %d 个候选钱包）...", chainID.String(), len(candidates))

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
		logger.Printf("[候选 %d/%d] index=%d addr=%s USDT=%s BNB=%s",
			i+1, len(candidates), cand.Index, cand.Address,
			cand.USDTBalance.StringFixed(6), cand.BNBBalance.StringFixed(18))

		wallet, err := hdwallet.DeriveBSCWallet(mnemonic, cand.Index)
		if err != nil {
			logger.Printf("派生私钥失败 index=%d err=%v，跳过该地址后续归集", cand.Index, err)
			failed += 2
			continue
		}
		privKey, err := crypto.HexToECDSA(strings.TrimPrefix(wallet.PrivateKeyHex, "0x"))
		if err != nil {
			logger.Printf("加载私钥失败 index=%d addr=%s err=%v，跳过", cand.Index, cand.Address, err)
			failed += 2
			continue
		}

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
				recheckBal, err := bscClient.GetUSDTBalance(recheckCtx, wallet.Address)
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
					gasPrice := manualGasPrice
					if gasPrice == nil {
						gpCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
						gp, err := bscClient.GasPrice(gpCtx)
						cancel()
						if err != nil {
							failed++
							logger.Printf("USDT 获取 gasPrice 失败: index=%d addr=%s err=%v", cand.Index, cand.Address, err)
							results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "FAILED", ErrorMessage: "gasPrice: " + err.Error()})
						} else {
							gasPrice = gp
						}
					}
					if gasPrice != nil {
						txHash, sendErr := sendUSDT(ctx, bscClient, privKey, wallet.Address, cfg.Destination, amount, chainID, cand.Nonce, gasPrice, cfg.GasLimitUSDT)
						if sendErr != nil {
							failed++
							logger.Printf("USDT 归集失败: index=%d addr=%s err=%v", cand.Index, cand.Address, sendErr)
							results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "FAILED", ErrorMessage: sendErr.Error()})
						} else {
							success++
							cand.Nonce++
							usdtActuallySent = true
							logger.Printf("USDT 归集成功: index=%d addr=%s amount=%s tx=%s%s", cand.Index, cand.Address, amount.StringFixed(6), txHash, sleepLogMsg(cfg.SuccessSleepMS))
							results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "USDT", Amount: amount, Status: "SUCCESS", TxHash: txHash})
							sleepIfRequired(cfg.SuccessSleepMS)
						}
					}
				}
			}
		}

		// ---- BNB 归集（后执行）----
		// 策略：BNB 余额 > 0 就尝试归集（不再本地提前跳过 gas 不足，由链决定成功或失败）
		// 注意：如果 USDT 已经归集成功过，就不再额外预留 USDT gas（已真实扣除），直接读最新链上 BNB 余额，再扣本笔 BNB 转账 gas 后剩余全发
		if sweepBNB {
			balanceWei := decimalBNBToWei(cand.BNBBalance)
			if usdtActuallySent {
				refCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				liveBal, err := bscClient.GetBNBBalance(refCtx, wallet.Address)
				cancel()
				if err != nil {
					failed++
					logger.Printf("BNB 归集前重查余额失败: index=%d addr=%s err=%v", cand.Index, cand.Address, err)
					results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "BNB", Amount: cand.BNBBalance, Status: "FAILED", ErrorMessage: "refresh bnb balance: " + err.Error()})
					continue
				}
				balanceWei = decimalBNBToWei(liveBal)
				logger.Printf("BNB 归集前重查余额（USDT 归集后）: index=%d addr=%s 扫描时=%sWEI 最新=%sWEI", cand.Index, cand.Address, decimalBNBToWei(cand.BNBBalance).String(), balanceWei.String())
			}
			if balanceWei.Sign() <= 0 {
				skipped++
				logger.Printf("BNB 跳过（余额为 0）: index=%d addr=%s 扫描时 BNB=%s", cand.Index, cand.Address, cand.BNBBalance.StringFixed(18))
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "BNB", Amount: cand.BNBBalance, Status: "SKIPPED", ErrorMessage: "BNB 余额为 0"})
				continue
			}

			// 获取 BNB 转账本身需要的 gasPrice（手动优先，否则自动取链上）
			gasPrice := manualGasPrice
			if gasPrice == nil {
				gpCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				gp, err := bscClient.GasPrice(gpCtx)
				cancel()
				if err != nil {
					failed++
					logger.Printf("BNB 获取 gasPrice 失败: index=%d addr=%s err=%v", cand.Index, cand.Address, err)
					results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "BNB", Amount: cand.BNBBalance, Status: "FAILED", ErrorMessage: "gasPrice: " + err.Error()})
					continue
				}
				gasPrice = gp
			}

			// 计算：可用余额 = 总余额 - BNB 本身转账 gas。若扣除后<=0，仍然尝试发送（由链返回失败而非本地跳过）
			bnbFee := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(cfg.GasLimitBNB))
			totalCost := new(big.Int).Set(bnbFee)
			realSendWei := new(big.Int).Sub(balanceWei, totalCost)
			if realSendWei.Sign() <= 0 {
				logger.Printf("BNB 余额不足覆盖 gas，仍尝试发送（由链决定结果）: index=%d addr=%s 余额=%sWEI  BNBgas=%sWEI", cand.Index, cand.Address, balanceWei.String(), bnbFee.String())
				realSendWei = new(big.Int).SetInt64(0)
			}

			txHash, sendErr := sendBNB(ctx, bscClient, privKey, wallet.Address, cfg.Destination, realSendWei, chainID, cand.Nonce, gasPrice, cfg.GasLimitBNB)
			if sendErr != nil {
				failed++
				logger.Printf("BNB 归集失败: index=%d addr=%s err=%v", cand.Index, cand.Address, sendErr)
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "BNB", Amount: weiToDecimal(realSendWei), Status: "FAILED", ErrorMessage: sendErr.Error()})
			} else {
				success++
				cand.Nonce++
				logger.Printf("BNB 归集成功: index=%d addr=%s amount=%s BNB tx=%s（余额=%sWEI, BNBgas=%sWEI, 合计gas=%sWEI）%s",
					cand.Index, cand.Address, weiToDecimal(realSendWei).StringFixed(18), txHash,
					balanceWei.String(), bnbFee.String(), totalCost.String(), sleepLogMsg(cfg.SuccessSleepMS))
				results = append(results, sweepResult{Index: cand.Index, Address: cand.Address, Token: "BNB", Amount: weiToDecimal(realSendWei), Status: "SUCCESS", TxHash: txHash})
				sleepIfRequired(cfg.SuccessSleepMS)
			}
		}
	}

	fmt.Println()
	fmt.Println("========== 执行结果（前 50 条）==========")
	fmt.Printf("%-8s %-44s  %-6s  %26s  %-8s  %-20s  %s\n", "INDEX", "ADDRESS", "TOKEN", "AMOUNT", "STATUS", "TX_HASH", "ERROR")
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
		amountStr := r.Amount.StringFixed(18)
		if strings.EqualFold(r.Token, "USDT") {
			amountStr = r.Amount.StringFixed(6)
		}
		fmt.Printf("%-8d %-44s  %-6s  %26s  %-8s  %-20s  %s\n", r.Index, r.Address, r.Token, amountStr, r.Status, tx, r.ErrorMessage)
	}
	if len(results) > 50 {
		fmt.Printf("... 还有 %d 条结果未打印（总数 %d）\n", len(results)-50, len(results))
	}

	logger.Printf("归集完成：成功 %d，跳过 %d，失败 %d（总候选 %d）", success, skipped, failed, len(candidates))
}

func buildCandidates(ctx context.Context, logger *log.Logger, client *bsc.Client, mnemonic string, start, end int, usdtThreshold, bnbThreshold decimal.Decimal, sweepUSDT, sweepBNB bool) ([]candidate, decimal.Decimal, decimal.Decimal, error) {
	total := end - start + 1
	logger.Printf("开始扫描 %d 个钱包余额，索引 %d ~ %d...", total, start, end)

	candidates := make([]candidate, 0)
	totalUSDT := decimal.Zero
	totalBNB := decimal.Zero

	for i := start; i <= end; i++ {
		select {
		case <-ctx.Done():
			return nil, decimal.Zero, decimal.Zero, ctx.Err()
		default:
		}

		if (i-start) > 0 && (i-start)%200 == 0 {
			logger.Printf("扫描进度: %d/%d，当前候选数 %d（USDT≈%s, BNB≈%s）", i-start+1, total, len(candidates), totalUSDT.StringFixed(6), totalBNB.StringFixed(18))
		}

		w, err := hdwallet.DeriveBSCWallet(mnemonic, i)
		if err != nil {
			logger.Printf("派生钱包失败 index=%d err=%v，跳过", i, err)
			continue
		}

		usdtBal, err := client.GetUSDTBalance(ctx, w.Address)
		if err != nil {
			logger.Printf("查 USDT 失败 index=%d addr=%s err=%v，跳过", i, w.Address, err)
			continue
		}
		bnbBal, err := client.GetBNBBalance(ctx, w.Address)
		if err != nil {
			logger.Printf("查 BNB 失败 index=%d addr=%s err=%v，跳过", i, w.Address, err)
			continue
		}
		nonce, err := client.LatestNonceAt(ctx, w.Address)
		if err != nil {
			logger.Printf("查 nonce 失败 index=%d addr=%s err=%v，使用 nonce=0", i, w.Address, err)
			nonce = 0
		}

		eligible := false
		if sweepUSDT && usdtBal.GreaterThan(usdtThreshold) {
			eligible = true
			totalUSDT = totalUSDT.Add(usdtBal)
		}
		if sweepBNB && bnbBal.GreaterThan(bnbThreshold) {
			eligible = true
			totalBNB = totalBNB.Add(bnbBal)
		}
		if eligible {
			candidates = append(candidates, candidate{
				Index:         i,
				Address:       strings.ToLower(w.Address),
				PrivateKeyHex: w.PrivateKeyHex,
				USDTBalance:   usdtBal,
				BNBBalance:    bnbBal,
				Nonce:         nonce,
			})
		}
	}
	return candidates, totalUSDT, totalBNB, nil
}

func sendUSDT(ctx context.Context, client *bsc.Client, privKey *ecdsa.PrivateKey, from, destination string, amount decimal.Decimal, chainID *big.Int, nonce uint64, gasPrice *big.Int, gasLimit uint64) (string, error) {
	amountUnits, err := decimalToTokenUnits(amount, bscTokenPrecision)
	if err != nil {
		return "", fmt.Errorf("amount to units: %w", err)
	}
	data, err := buildERC20TransferData(destination, amountUnits)
	if err != nil {
		return "", fmt.Errorf("build transfer data: %w", err)
	}
	tokenAddress := common.HexToAddress(client.USDTContract())
	tx := ethTypes.NewTx(&ethTypes.LegacyTx{
		Nonce:    nonce,
		To:       &tokenAddress,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     data,
	})
	signed, err := ethTypes.SignTx(tx, ethTypes.NewEIP155Signer(chainID), privKey)
	if err != nil {
		return "", fmt.Errorf("sign usdt tx: %w", err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("marshal signed usdt tx: %w", err)
	}
	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return client.SendRawTransaction(sendCtx, hex.EncodeToString(raw))
}

func sendBNB(ctx context.Context, client *bsc.Client, privKey *ecdsa.PrivateKey, from, destination string, amountWei *big.Int, chainID *big.Int, nonce uint64, gasPrice *big.Int, gasLimit uint64) (string, error) {
	if amountWei == nil || amountWei.Sign() < 0 {
		return "", fmt.Errorf("amountWei must be non-negative")
	}
	to := common.HexToAddress(destination)
	tx := ethTypes.NewTx(&ethTypes.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    amountWei,
		Gas:      gasLimit,
		GasPrice: gasPrice,
	})
	signed, err := ethTypes.SignTx(tx, ethTypes.NewEIP155Signer(chainID), privKey)
	if err != nil {
		return "", fmt.Errorf("sign bnb tx: %w", err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("marshal signed bnb tx: %w", err)
	}
	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return client.SendRawTransaction(sendCtx, hex.EncodeToString(raw))
}

func buildERC20TransferData(destination string, amount *big.Int) ([]byte, error) {
	if !common.IsHexAddress(destination) {
		return nil, fmt.Errorf("invalid bsc destination")
	}
	if amount == nil || amount.Sign() <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	selector := crypto.Keccak256([]byte("transfer(address,uint256)"))[:4]
	data := make([]byte, 0, 4+32+32)
	data = append(data, selector...)
	data = append(data, common.LeftPadBytes(common.HexToAddress(destination).Bytes(), 32)...)
	data = append(data, common.LeftPadBytes(amount.Bytes(), 32)...)
	return data, nil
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

func decimalBNBToWei(d decimal.Decimal) *big.Int {
	v, err := decimalToTokenUnits(d, bscTokenPrecision)
	if err != nil {
		return new(big.Int)
	}
	return v
}

func weiToDecimal(wei *big.Int) decimal.Decimal {
	if wei == nil {
		return decimal.Zero
	}
	return decimal.NewFromBigInt(wei, -bscTokenPrecision)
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

	// fitVisual 将字符串按视觉宽度截断到不超过 w，末尾超了用 … 代替末尾宽字符或字节
	fitVisual := func(s string, w int) string {
		if displayWidth(s) <= w {
			return s
		}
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

	maxF := func(a, b int) int {
		if a > b {
			return a
		}
		return b
	}
	rows := maxF(len(q1), len(q2))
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
	rows2 := maxF(len(q3), len(q4))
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

// padRightCenteredVisual 按**视觉宽度**将 s 居中到总宽度 w（左右补空格）
func padRightCenteredVisual(s string, w int) string {
	cur := displayWidth(s)
	if cur >= w {
		return s
	}
	left := (w - cur) / 2
	right := w - cur - left
	return repeatRune(' ', left) + s + repeatRune(' ', right)
}

// padRightCentered（保留旧签名，兼容可能的旧调用；已改成视觉宽实现）
func padRightCentered(s string, w int) string {
	return padRightCenteredVisual(s, w)
}
