package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tyler-smith/go-bip39"
	"gopkg.in/yaml.v3"

	"tron_watcher/internal/hdwallet"
)

const (
	chainTRON        = "TRON"
	chainBSC         = "BSC/EVM"
	perChainMaxIndex = 5000
)

type KeyGenConfig struct {
	Mnemonic string `yaml:"mnemonic"`
	Mode     string `yaml:"mode"`

	Index    int    `yaml:"index"`
	Count    int    `yaml:"count"`
	Target   string `yaml:"target"`
	MaxIndex int    `yaml:"max_index"`

	Generate bool `yaml:"generate"`
	Words    int  `yaml:"words"`
}

func defaultKeyGenConfig() KeyGenConfig {
	return KeyGenConfig{
		Index:    -1,
		Count:    1,
		MaxIndex: 100000,
		Words:    12,
	}
}

func loadKeyGenConfig(path string) (KeyGenConfig, error) {
	cfg := defaultKeyGenConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read yaml: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse yaml: %w", err)
	}
	cfg.Mnemonic = normalizeMnemonic(cfg.Mnemonic)
	cfg.Target = strings.TrimSpace(cfg.Target)
	if cfg.Mode == "" {
		switch {
		case cfg.Target != "":
			cfg.Mode = "search"
		case cfg.Generate:
			cfg.Mode = "generate"
		case cfg.Index >= 0:
			cfg.Mode = "single"
		default:
			cfg.Mode = "batch"
		}
	}
	return cfg, nil
}

type RunOpts struct {
	CfgPath  string
	Mnemonic string
	Index    int
	Count    int
	Target   string
	MaxIndex int
	Generate bool
	Words    int
}

type runOptsMeta struct {
	cfgPathUsed    bool
	mnemonicSource string
}

func resolveRunOpts() (KeyGenConfig, runOptsMeta, error) {
	var opts RunOpts
	defaults := defaultKeyGenConfig()
	meta := runOptsMeta{}

	flag.StringVar(&opts.CfgPath, "config", "", "YAML 配置文件路径（优先级低于命令行显式传参）")
	flag.StringVar(&opts.Mnemonic, "mnemonic", "", "助记词（12 或 24 个单词，空格分隔）；不填则从 stdin 交互式读取，或使用 -generate 生成")
	flag.IntVar(&opts.Index, "index", defaults.Index, "要导出的单个钱包索引（从 0 开始）；-1 表示导出多个（见 -count），或启用 -target 搜索模式")
	flag.IntVar(&opts.Count, "count", defaults.Count, "当 -index=-1 且未设置 -target 时，批量导出的钱包数量（从 index=0 开始连续导出）")
	flag.BoolVar(&opts.Generate, "generate", false, "生成新的随机助记词，并同时导出对应的 TRON/BSC 地址与私钥")
	flag.IntVar(&opts.Words, "words", defaults.Words, "生成新助记词时的单词数：12（128bit）或 24（256bit），仅配合 -generate 使用")
	flag.StringVar(&opts.Target, "target", "", "目标地址（TRON base58 或 BSC/EVM 0x 格式）；匹配成功后显示对应私钥和索引")
	flag.IntVar(&opts.MaxIndex, "max-index", defaults.MaxIndex, "使用 -target 搜索时的最大扫描索引上限（含）")
	flag.Parse()

	cfg := defaults
	mnemonicFromYAML := false
	if strings.TrimSpace(opts.CfgPath) != "" {
		meta.cfgPathUsed = true
		fromYAML, err := loadKeyGenConfig(opts.CfgPath)
		if err != nil {
			return cfg, meta, err
		}
		cfg = fromYAML
		mnemonicFromYAML = strings.TrimSpace(cfg.Mnemonic) != ""
	}

	flagSet := map[string]bool{}
	flag.Visit(func(f *flag.Flag) {
		flagSet[f.Name] = true
	})

	if flagSet["mnemonic"] {
		cfg.Mnemonic = opts.Mnemonic
		meta.mnemonicSource = "cli flag"
	} else if mnemonicFromYAML {
		meta.mnemonicSource = "yaml (" + opts.CfgPath + ")"
	}

	if flagSet["index"] {
		cfg.Index = opts.Index
	}
	if flagSet["count"] {
		cfg.Count = opts.Count
	}
	if flagSet["target"] {
		cfg.Target = strings.TrimSpace(opts.Target)
	}
	if flagSet["max-index"] {
		cfg.MaxIndex = opts.MaxIndex
	}
	if flagSet["generate"] {
		cfg.Generate = opts.Generate
	}
	if flagSet["words"] {
		cfg.Words = opts.Words
	}

	switch strings.ToLower(strings.TrimSpace(cfg.Mode)) {
	case "search", "target":
		cfg.Mode = "search"
		if cfg.Target == "" {
			return cfg, meta, fmt.Errorf("mode=search 需要指定 target 地址")
		}
	case "generate", "new":
		cfg.Mode = "generate"
		cfg.Generate = true
	case "single":
		cfg.Mode = "single"
		if cfg.Index < 0 {
			return cfg, meta, fmt.Errorf("mode=single 需要指定 index >= 0")
		}
	case "batch", "export":
		cfg.Mode = "batch"
	default:
		if cfg.Target != "" {
			cfg.Mode = "search"
		} else if cfg.Generate {
			cfg.Mode = "generate"
		} else if cfg.Index >= 0 {
			cfg.Mode = "single"
		} else {
			cfg.Mode = "batch"
		}
	}

	return cfg, meta, nil
}

func searchTargetAddress(logger *log.Logger, mnemonic, targetAddr string, maxIndex int) (bool, string, int, hdwallet.DerivedWallet, hdwallet.DerivedWallet, error) {
	normalized := strings.TrimSpace(targetAddr)
	lower := strings.ToLower(normalized)

	var matchTron, matchBSC bool
	switch {
	case strings.HasPrefix(lower, "0x"):
		matchBSC = true
	case strings.HasPrefix(normalized, "T"):
		matchTron = true
	default:
		matchTron = true
		matchBSC = true
	}

	tronLimit := maxIndex
	if matchTron && tronLimit > perChainMaxIndex {
		tronLimit = perChainMaxIndex
	}
	bscLimit := maxIndex
	if matchBSC && bscLimit > perChainMaxIndex {
		bscLimit = perChainMaxIndex
	}

	logger.Printf("开始搜索目标地址 %s", normalized)
	if matchTron {
		logger.Printf("  - TRON 路径 m/44'/195'/0'/0/i，扫描范围 index 0 ~ %d", tronLimit)
	}
	if matchBSC {
		logger.Printf("  - BSC/EVM 路径 m/44'/60'/0'/0/i，扫描范围 index 0 ~ %d", bscLimit)
	}

	reportEvery := 1000

	if matchTron {
		logger.Printf("[TRON] 开始扫描（上限 %d）...", tronLimit)
		for i := 0; i <= tronLimit; i++ {
			if i > 0 && i%reportEvery == 0 {
				logger.Printf("[TRON] 已扫描到 index=%d / %d，暂未匹配...", i, tronLimit)
			}
			tronW, err := hdwallet.DeriveTronWallet(mnemonic, i)
			if err != nil {
				return false, "", 0, hdwallet.DerivedWallet{}, hdwallet.DerivedWallet{}, fmt.Errorf("derive tron index=%d: %w", i, err)
			}
			if tronW.Address == normalized || tronW.AddressHex == normalized {
				bscW2, err := hdwallet.DeriveBSCWallet(mnemonic, i)
				if err != nil {
					return false, "", 0, hdwallet.DerivedWallet{}, hdwallet.DerivedWallet{}, fmt.Errorf("derive bsc index=%d: %w", i, err)
				}
				return true, chainTRON, i, tronW, bscW2, nil
			}
		}
		if tronLimit >= perChainMaxIndex {
			logger.Printf("[TRON] 已达到单链上限 index=%d，未匹配，放弃 TRON 链搜索", perChainMaxIndex)
		} else {
			logger.Printf("[TRON] 扫描完 index 0 ~ %d，未匹配", tronLimit)
		}
	}

	if matchBSC {
		logger.Printf("[BSC/EVM] 开始扫描（上限 %d）...", bscLimit)
		for i := 0; i <= bscLimit; i++ {
			if i > 0 && i%reportEvery == 0 {
				logger.Printf("[BSC/EVM] 已扫描到 index=%d / %d，暂未匹配...", i, bscLimit)
			}
			bscW, err := hdwallet.DeriveBSCWallet(mnemonic, i)
			if err != nil {
				return false, "", 0, hdwallet.DerivedWallet{}, hdwallet.DerivedWallet{}, fmt.Errorf("derive bsc index=%d: %w", i, err)
			}
			if strings.ToLower(bscW.Address) == lower {
				tronW, err := hdwallet.DeriveTronWallet(mnemonic, i)
				if err != nil {
					return false, "", 0, hdwallet.DerivedWallet{}, hdwallet.DerivedWallet{}, fmt.Errorf("derive tron index=%d: %w", i, err)
				}
				return true, chainBSC, i, tronW, bscW, nil
			}
		}
		if bscLimit >= perChainMaxIndex {
			logger.Printf("[BSC/EVM] 已达到单链上限 index=%d，未匹配，放弃 BSC 链搜索", perChainMaxIndex)
		} else {
			logger.Printf("[BSC/EVM] 扫描完 index 0 ~ %d，未匹配", bscLimit)
		}
	}

	return false, "", 0, hdwallet.DerivedWallet{}, hdwallet.DerivedWallet{}, nil
}

func main() {
	logger := log.New(os.Stderr, "[key-gen] ", log.LstdFlags)

	cfg, meta, err := resolveRunOpts()
	if err != nil {
		logger.Fatalf("resolve config failed: %v", err)
	}

	logger.Printf("运行模式 = %s", cfg.Mode)
	if meta.cfgPathUsed {
		logger.Printf("已加载 YAML 配置")
	}
	if cfg.Target != "" {
		logger.Printf("目标地址 = %s", cfg.Target)
	}
	if cfg.Generate {
		logger.Printf("生成新助记词（%d 词）", cfg.Words)
	} else if meta.mnemonicSource != "" {
		wordCount := len(strings.Fields(cfg.Mnemonic))
		logger.Printf("助记词来源 = %s，共 %d 个单词", meta.mnemonicSource, wordCount)
		if wordCount != 12 && wordCount != 24 {
			logger.Printf("警告：检测到 %d 个单词，不是标准的 12 或 24 词，请检查 YAML 中 mnemonic 的缩进/格式", wordCount)
		}
	} else {
		logger.Printf("未发现助记词来源（yaml/cli 都为空），将进入交互式输入模式")
		logger.Printf("  提示：如果 yaml 已填，可能原因：1)多行写法 | 后面内容没有缩进；2)字段名写错；3)字符串中有注释")
	}

	if strings.TrimSpace(cfg.Target) != "" && cfg.Generate {
		logger.Fatalf("target 和 generate 不能同时使用")
	}

	mnemonic, err := resolveMnemonic(cfg.Mnemonic, cfg.Generate, cfg.Words)
	if err != nil {
		logger.Fatalf("resolve mnemonic failed: %v", err)
	}
	if !bip39.IsMnemonicValid(strings.Join(strings.Fields(mnemonic), " ")) {
		logger.Fatalf("invalid mnemonic")
	}

	switch cfg.Mode {
	case "search":
		found, chain, walletIdx, tronW, bscW, err := searchTargetAddress(logger, mnemonic, cfg.Target, cfg.MaxIndex)
		if err != nil {
			logger.Fatalf("search target address failed: %v", err)
		}
		if !found {
			logger.Fatalf("未在 index 0 ~ %d 范围内找到匹配目标地址 %s 的钱包（仅检查标准 BIP44 路径 m/44'/195'/0'/0/i 和 m/44'/60'/0'/0/i，每条链单链上限=%d）", cfg.MaxIndex, cfg.Target, perChainMaxIndex)
		}
		fmt.Println("========== Target Matched ==========")
		fmt.Printf("Target Address : %s\n", cfg.Target)
		fmt.Printf("Chain          : %s\n", chain)
		fmt.Printf("Wallet Index   : %d\n", walletIdx)
		fmt.Println()
		printWalletPair(walletIdx, tronW, bscW)
		return

	case "generate":
		fmt.Println("========== New Mnemonic (请妥善保存) ==========")
		fmt.Println(mnemonic)
		fmt.Println()
		fallthrough
	case "single":
		idx := cfg.Index
		if idx < 0 {
			idx = 0
		}
		tronWallet, err := hdwallet.DeriveTronWallet(mnemonic, idx)
		if err != nil {
			logger.Fatalf("derive tron wallet index=%d failed: %v", idx, err)
		}
		bscWallet, err := hdwallet.DeriveBSCWallet(mnemonic, idx)
		if err != nil {
			logger.Fatalf("derive bsc wallet index=%d failed: %v", idx, err)
		}
		printWalletPair(idx, tronWallet, bscWallet)
		return

	case "batch":
		if cfg.Mode == "batch" {
			fmt.Println("========== Mnemonic ==========")
			fmt.Println(mnemonic)
			fmt.Println()
		}
		if cfg.Count <= 0 {
			logger.Fatalf("count must be positive, got %d", cfg.Count)
		}
		fmt.Printf("========== Derived %d wallets (index 0 ~ %d) ==========\n", cfg.Count, cfg.Count-1)
		fmt.Println()
		for i := 0; i < cfg.Count; i++ {
			tronWallet, err := hdwallet.DeriveTronWallet(mnemonic, i)
			if err != nil {
				logger.Fatalf("derive tron wallet index=%d failed: %v", i, err)
			}
			bscWallet, err := hdwallet.DeriveBSCWallet(mnemonic, i)
			if err != nil {
				logger.Fatalf("derive bsc wallet index=%d failed: %v", i, err)
			}
			printWalletPair(i, tronWallet, bscWallet)
		}
	}
}

func resolveMnemonic(cliMnemonic string, genNew bool, words int) (string, error) {
	if genNew {
		var entropyBits int
		switch words {
		case 12:
			entropyBits = 128
		case 24:
			entropyBits = 256
		default:
			return "", fmt.Errorf("words must be 12 or 24, got %d", words)
		}
		entropy := make([]byte, entropyBits/8)
		if _, err := rand.Read(entropy); err != nil {
			return "", fmt.Errorf("rand entropy: %w", err)
		}
		m, err := bip39.NewMnemonic(entropy)
		if err != nil {
			return "", fmt.Errorf("new mnemonic: %w", err)
		}
		return m, nil
	}

	if strings.TrimSpace(cliMnemonic) != "" {
		return normalizeMnemonic(cliMnemonic), nil
	}

	fmt.Fprint(os.Stderr, "请输入助记词（12 或 24 个单词，以空格分隔），然后按回车：\n> ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read stdin: %w", err)
	}
	return normalizeMnemonic(line), nil
}

func normalizeMnemonic(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}

func printWalletPair(index int, tronWallet, bscWallet hdwallet.DerivedWallet) {
	tronPriv, _ := hex.DecodeString(tronWallet.PrivateKeyHex)
	bscPriv, _ := hex.DecodeString(bscWallet.PrivateKeyHex)
	tronPrivWIF := fmt.Sprintf("%064x", tronPriv)
	bscPrivWIF := fmt.Sprintf("%064x", bscPriv)

	fmt.Printf("--- Index %d ---\n", index)
	fmt.Printf("[TRON]\n")
	fmt.Printf("  Address      : %s\n", tronWallet.Address)
	fmt.Printf("  Address Hex  : %s\n", tronWallet.AddressHex)
	fmt.Printf("  Private Key  : %s\n", tronPrivWIF)
	fmt.Printf("[BSC / EVM]\n")
	fmt.Printf("  Address      : %s\n", bscWallet.Address)
	fmt.Printf("  Private Key  : 0x%s\n", bscPrivWIF)
	fmt.Println()
}
