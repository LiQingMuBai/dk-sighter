// Package main 扫描 BSC（币安链）上的活跃地址：若某个地址的 USDT 余额 >= 阈值，
// 且小数位超过保留位数，则用 gas_transfer_private_key 对应的地址补一笔差额，
// 把余额向上取整到只保留指定小数位（默认 4 位）。
// 例：余额 100.00021 -> 目标 100.0003 -> 补 0.00009。
package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"database/sql"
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

	"github.com/ethereum/go-ethereum/common"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/shopspring/decimal"

	"tron_watcher/internal/bsc"
	"tron_watcher/internal/config"
	"tron_watcher/internal/database"
	"tron_watcher/internal/repository"
	"tron_watcher/internal/service"
)

const (
	defaultPrivateKeyFile = "configs/bsc_gas_private_key.txt"
	bscTokenPrecision     = int32(18)
	// 补齐后保留的小数位数
	keepDecimals = 4
	// 相邻两笔补齐转账之间的间隔
	transferDelay = 10 * time.Second
	// balanceCacheFreshWindow bounds how long a cached balance may skip on-chain
	// lookups; older entries always fall back to the RPC so balance changes are
	// picked up within the window.
	balanceCacheFreshWindow = 6 * time.Hour
)

var defaultMinUSDTBalance = decimal.RequireFromString("100")

type bscWatchAddress struct {
	ID      int64
	Address string
	// CachedUSDT / CacheUpdatedAt come from bsc_asset_balances and are used as a
	// pre-filter so addresses with no balance are not queried on-chain again.
	CachedUSDT     sql.NullString
	CacheUpdatedAt sql.NullTime
}

// freshCachedUSDT returns the cached USDT balance when it is still inside the
// freshness window. ok=false means the caller must query the chain.
func freshCachedUSDT(item bscWatchAddress, window time.Duration) (decimal.Decimal, bool) {
	if !item.CachedUSDT.Valid || !item.CacheUpdatedAt.Valid {
		return decimal.Zero, false
	}
	if window > 0 && time.Since(item.CacheUpdatedAt.Time) > window {
		return decimal.Zero, false
	}
	value, err := decimal.NewFromString(strings.TrimSpace(item.CachedUSDT.String))
	if err != nil {
		return decimal.Zero, false
	}
	return value, true
}

func main() {
	service.SetupCmdLogger("bsc-usdt-pad-decimals")

	cfgPath := os.Getenv("TRON_WATCHER_CONFIG")
	if cfgPath == "" {
		cfgPath = defaultConfigPath()
	}

	privateKeyFile := flag.String("private-key-file", defaultPrivateKeyFile, "path to BSC funding private key file")
	minUSDTFlag := flag.String("min-usdt", defaultMinUSDTBalance.String(), "only pad addresses whose USDT balance is greater than or equal to this value")
	previewOnly := flag.Bool("preview-only", true, "only print padding plan without sending transactions")
	flag.Parse()

	minUSDTBalance, err := decimal.NewFromString(strings.TrimSpace(*minUSDTFlag))
	if err != nil {
		log.Fatalf("parse min-usdt failed: %v", err)
	}
	if !minUSDTBalance.IsPositive() {
		log.Fatalf("min-usdt must be positive")
	}
	if keepDecimals < 0 || int32(keepDecimals) > bscTokenPrecision {
		log.Fatalf("invalid keep decimals: %d", keepDecimals)
	}

	// 补齐步长：1 个最小保留单位，例如保留 4 位时 step=10^14（0.0001 USDT）
	stepUnits := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(bscTokenPrecision)-int64(keepDecimals)), nil)
	minUSDTUnits, err := decimalToTokenUnits(minUSDTBalance, bscTokenPrecision)
	if err != nil {
		log.Fatalf("convert min-usdt failed: %v", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.NewMySQL(ctx, cfg.MySQL)
	if err != nil {
		log.Fatalf("connect mysql failed: %v", err)
	}
	defer db.Close()

	repo := repository.New(db)
	bscClient := bsc.NewClient(cfg.BSC.RPCHTTPURL, cfg.BSC.RPCWSSURL, cfg.BSC.USDTContract)
	bscClient.SetMinRequestInterval(cfg.BSCMinRequestInterval())

	privateKey, fromAddress, keySource, err := resolveBSCPrivateKey(cfg.BSC.GasTransferPrivateKey, *privateKeyFile)
	if err != nil {
		log.Fatalf("load bsc private key failed: %v", err)
	}

	addresses, err := loadActiveBSCWatchAddresses(ctx, repo)
	if err != nil {
		log.Fatalf("load bsc watch addresses failed: %v", err)
	}
	if len(addresses) == 0 {
		log.Printf("no active bsc watch addresses found")
		return
	}

	log.Printf("bsc usdt pad decimals started: from=%s key_source=%s min_usdt=%s keep_decimals=%d candidates=%d preview_only=%t cache_window=%s",
		fromAddress, keySource, minUSDTBalance.String(), keepDecimals, len(addresses), *previewOnly, balanceCacheFreshWindow)

	var chainID *big.Int
	if !*previewOnly {
		chainIDCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		chainID, err = bscClient.ChainID(chainIDCtx)
		cancel()
		if err != nil {
			log.Fatalf("load bsc chain id failed: %v", err)
		}
	}

	successCount := 0
	skipCount := 0
	failCount := 0
	planCount := 0
	cacheSkipCount := 0

	for _, item := range addresses {
		select {
		case <-ctx.Done():
			log.Printf("context canceled, stop processing")
			return
		default:
		}

		// Cache pre-filter: a fresh cached balance below the threshold cannot need
		// padding, so skip the on-chain lookup entirely.
		if cachedUSDT, ok := freshCachedUSDT(item, balanceCacheFreshWindow); ok && cachedUSDT.LessThan(minUSDTBalance) {
			cacheSkipCount++
			continue
		}

		usdtCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		balanceUnits, err := bscClient.GetUSDTBalanceUnits(usdtCtx, item.Address)
		cancel()
		if err != nil {
			failCount++
			log.Printf("query usdt balance failed: id=%d address=%s err=%v", item.ID, item.Address, err)
			continue
		}

		balance := decimal.NewFromBigInt(balanceUnits, -bscTokenPrecision)
		if !*previewOnly {
			_ = repository.UpsertBSCBalance(ctx, repo, item.Address, "USDT", balance.String())
		}

		if balanceUnits.Cmp(minUSDTUnits) < 0 {
			skipCount++
			log.Printf("skip usdt pad: id=%d address=%s usdt=%s < min_usdt=%s", item.ID, item.Address, balance.String(), minUSDTBalance.String())
			continue
		}

		remainder := new(big.Int).Mod(balanceUnits, stepUnits)
		if remainder.Sign() == 0 {
			skipCount++
			log.Printf("skip usdt pad: id=%d address=%s usdt=%s already kept %d decimals", item.ID, item.Address, balance.String(), keepDecimals)
			continue
		}

		if strings.EqualFold(item.Address, fromAddress) {
			skipCount++
			log.Printf("skip usdt pad: id=%d address=%s is the funding address itself", item.ID, item.Address)
			continue
		}

		padUnits := new(big.Int).Sub(stepUnits, remainder)
		targetUnits := new(big.Int).Add(balanceUnits, padUnits)
		padAmount := decimal.NewFromBigInt(padUnits, -bscTokenPrecision)
		targetBalance := decimal.NewFromBigInt(targetUnits, -bscTokenPrecision)

		if *previewOnly {
			planCount++
			log.Printf("bsc usdt pad preview: id=%d address=%s usdt=%s pad=%s target=%s", item.ID, item.Address, balance.String(), padAmount.String(), targetBalance.String())
			continue
		}

		transferCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		txHash, err := sendUSDT(transferCtx, bscClient, privateKey, fromAddress, item.Address, padUnits, chainID)
		cancel()
		if err != nil {
			failCount++
			log.Printf("pad usdt failed: id=%d address=%s usdt=%s pad=%s err=%v", item.ID, item.Address, balance.String(), padAmount.String(), err)
			_ = insertBSCUSDTPadLog(ctx, repo, item.Address, fromAddress, padAmount.String(), balance.String(), targetBalance.String(), "", keySource, "FAILED", map[string]any{
				"id":            item.ID,
				"from_address":  fromAddress,
				"current_usdt":  balance.String(),
				"target_usdt":   targetBalance.String(),
				"pad_usdt":      padAmount.String(),
				"keep_decimals": keepDecimals,
				"key_source":    keySource,
				"error_message": err.Error(),
			}, err.Error())
		} else {
			successCount++
			log.Printf("pad usdt success: id=%d address=%s usdt=%s pad=%s target=%s tx_hash=%s", item.ID, item.Address, balance.String(), padAmount.String(), targetBalance.String(), txHash)
			_ = insertBSCUSDTPadLog(ctx, repo, item.Address, fromAddress, padAmount.String(), balance.String(), targetBalance.String(), txHash, keySource, "SUCCESS", map[string]any{
				"id":            item.ID,
				"from_address":  fromAddress,
				"current_usdt":  balance.String(),
				"target_usdt":   targetBalance.String(),
				"pad_usdt":      padAmount.String(),
				"keep_decimals": keepDecimals,
				"tx_hash":       txHash,
				"key_source":    keySource,
			}, "")
		}

		timer := time.NewTimer(transferDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			log.Printf("context canceled during transfer delay, stop processing")
			return
		case <-timer.C:
		}
	}

	if *previewOnly {
		log.Printf("bsc usdt pad preview finished: total=%d planned=%d skipped=%d failed=%d cache_skipped=%d", len(addresses), planCount, skipCount, failCount, cacheSkipCount)
		return
	}
	log.Printf("bsc usdt pad decimals finished: total=%d success=%d skipped=%d failed=%d cache_skipped=%d", len(addresses), successCount, skipCount, failCount, cacheSkipCount)
}

func sendUSDT(ctx context.Context, client *bsc.Client, privateKey *ecdsa.PrivateKey, fromAddress string, toAddress string, amountUnits *big.Int, chainID *big.Int) (string, error) {
	if client == nil {
		return "", fmt.Errorf("bsc client is required")
	}
	if amountUnits == nil || amountUnits.Sign() <= 0 {
		return "", fmt.Errorf("amount must be positive")
	}

	tokenBalanceUnits, err := client.GetUSDTBalanceUnits(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("get funding usdt balance: %w", err)
	}
	if tokenBalanceUnits.Cmp(amountUnits) < 0 {
		return "", fmt.Errorf("funding usdt balance insufficient: have=%s need=%s",
			decimal.NewFromBigInt(tokenBalanceUnits, -bscTokenPrecision).String(),
			decimal.NewFromBigInt(amountUnits, -bscTokenPrecision).String())
	}

	bnbBalance, err := client.GetBNBBalance(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("get funding bnb balance: %w", err)
	}

	gasPrice, err := client.GasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("get gas price: %w", err)
	}
	nonce, err := client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("get nonce: %w", err)
	}

	data, err := buildERC20TransferData(toAddress, amountUnits)
	if err != nil {
		return "", fmt.Errorf("build transfer data: %w", err)
	}
	callObj := map[string]any{
		"from": fromAddress,
		"to":   client.USDTContract(),
		"data": "0x" + hex.EncodeToString(data),
	}
	gasLimit, err := client.EstimateGas(ctx, callObj)
	if err != nil {
		return "", fmt.Errorf("estimate gas: %w", err)
	}
	gasLimit = gasLimit + gasLimit/5 + 5_000

	bnbBalanceWei, err := decimalToTokenUnits(bnbBalance, bscTokenPrecision)
	if err != nil {
		return "", fmt.Errorf("convert bnb balance: %w", err)
	}
	estimatedFeeWei := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))
	if bnbBalanceWei.Cmp(estimatedFeeWei) < 0 {
		return "", fmt.Errorf("funding bnb balance insufficient for gas: have_wei=%s need_wei=%s", bnbBalanceWei.String(), estimatedFeeWei.String())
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
	signedTx, err := ethTypes.SignTx(tx, ethTypes.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", fmt.Errorf("sign bsc tx: %w", err)
	}
	rawTx, err := signedTx.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("marshal bsc tx: %w", err)
	}
	return client.SendRawTransaction(ctx, hex.EncodeToString(rawTx))
}

func loadActiveBSCWatchAddresses(ctx context.Context, repo *repository.DB) ([]bscWatchAddress, error) {
	rows, err := repo.QueryContext(ctx, `
		SELECT a.id, LOWER(a.address), b.balance, b.updated_at
		FROM bsc_watch_addresses a
		LEFT JOIN bsc_asset_balances b
			ON b.address = LOWER(a.address) AND b.asset_code = 'USDT'
		WHERE a.status = 1
		ORDER BY a.id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query bsc_watch_addresses: %w", err)
	}
	defer rows.Close()

	result := make([]bscWatchAddress, 0)
	for rows.Next() {
		var item bscWatchAddress
		if err := rows.Scan(&item.ID, &item.Address, &item.CachedUSDT, &item.CacheUpdatedAt); err != nil {
			return nil, fmt.Errorf("scan bsc_watch_address: %w", err)
		}
		item.Address = strings.ToLower(strings.TrimSpace(item.Address))
		if item.Address == "" {
			continue
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func resolveBSCPrivateKey(configValue string, path string) (*ecdsa.PrivateKey, string, string, error) {
	if strings.TrimSpace(configValue) != "" {
		privateKey, fromAddress, err := parseBSCPrivateKey(configValue)
		if err != nil {
			return nil, "", "", fmt.Errorf("parse bsc private key from config: %w", err)
		}
		return privateKey, fromAddress, "config.bsc.gas_transfer_private_key", nil
	}

	privateKey, fromAddress, err := loadBSCPrivateKeyFromFile(path)
	if err != nil {
		return nil, "", "", err
	}
	return privateKey, fromAddress, path, nil
}

func loadBSCPrivateKeyFromFile(path string) (*ecdsa.PrivateKey, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("open private key file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		privateKey, fromAddress, err := parseBSCPrivateKey(line)
		if err != nil {
			return nil, "", fmt.Errorf("parse private key: %w", err)
		}
		return privateKey, fromAddress, nil
	}
	if err := scanner.Err(); err != nil {
		return nil, "", fmt.Errorf("read private key file: %w", err)
	}
	return nil, "", fmt.Errorf("no private key found in file")
}

func parseBSCPrivateKey(value string) (*ecdsa.PrivateKey, string, error) {
	keyHex := strings.TrimSpace(strings.TrimPrefix(value, "0x"))
	if keyHex == "" {
		return nil, "", fmt.Errorf("empty private key")
	}
	privateKey, err := crypto.HexToECDSA(keyHex)
	if err != nil {
		return nil, "", err
	}
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()
	return privateKey, strings.ToLower(fromAddress), nil
}

func insertBSCUSDTPadLog(ctx context.Context, repo *repository.DB, address string, fromAddress string, amountUSDT string, currentUSDT string, targetUSDT string, txHash string, keySource string, status string, payload map[string]any, errMessage string) error {
	if repo == nil {
		return nil
	}
	body, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		body = []byte(fmt.Sprintf(`{"marshal_error":%q}`, marshalErr.Error()))
	}
	return repo.InsertBSCUSDTPadLog(ctx, repository.BSCUSDTPadLog{
		Address:      strings.ToLower(strings.TrimSpace(address)),
		FromAddress:  strings.ToLower(strings.TrimSpace(fromAddress)),
		AmountUSDT:   strings.TrimSpace(amountUSDT),
		CurrentUSDT:  strings.TrimSpace(currentUSDT),
		TargetUSDT:   strings.TrimSpace(targetUSDT),
		TxHash:       strings.TrimSpace(txHash),
		KeySource:    strings.TrimSpace(keySource),
		Status:       strings.ToUpper(strings.TrimSpace(status)),
		ResponseBody: string(body),
		ErrorMessage: strings.TrimSpace(errMessage),
	})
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

func decimalToTokenUnits(amount decimal.Decimal, decimals int32) (*big.Int, error) {
	if decimals < 0 {
		return nil, fmt.Errorf("invalid decimals")
	}
	if amount.IsNegative() {
		return nil, fmt.Errorf("amount must be positive")
	}
	scale := decimal.NewFromInt(1).Shift(decimals)
	value := amount.Mul(scale)
	if !value.Equal(value.Truncate(0)) {
		return nil, fmt.Errorf("amount has too many decimal places")
	}
	return value.BigInt(), nil
}

func defaultConfigPath() string {
	candidates := []string{
		"configs/config.yaml",
		"config.yaml",
		"configs/config.example.yaml",
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return "configs/config.example.yaml"
}
