// usdt-balance-check：从数据库读取前 N 个监听地址（默认 200），逐个查询其当前
// USDT 余额（TRON TRC20 + BSC BEP20 两条链），每个地址查询完成后固定间隔 5s。
//
// 运行：
//
//	go run ./cmd/usdt-balance-check -config configs/config.yaml
//
// 该命令为只读：只查链上余额、只打印，不写库、不发任何交易。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/shopspring/decimal"

	"tron_watcher/internal/bsc"
	"tron_watcher/internal/config"
	"tron_watcher/internal/database"
	"tron_watcher/internal/repository"
	"tron_watcher/internal/tron"
)

const (
	// 默认每个链取前 200 个地址。
	defaultLimit = 200
	// 每个地址查询完成后的固定间隔。
	defaultQueryInterval = 2 * time.Second
	// 单次链上查询的超时。
	queryTimeout = 20 * time.Second
)

// watchAddr 是一条监听地址记录（TRON 为 base58，BSC 为 0x 小写）。
type watchAddr struct {
	ID      int64
	Address string
}

func main() {
	logger := log.New(os.Stderr, "[usdt-balance-check] ", log.LstdFlags)

	cfgPath := flag.String("config", defaultConfigPath(), "配置文件路径（默认 configs/config.yaml）")
	limit := flag.Int("limit", defaultLimit, "每条链取前多少个地址")
	interval := flag.Duration("interval", defaultQueryInterval, "每个地址查询完成后的间隔")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Fatalf("加载配置失败: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.NewMySQL(ctx, cfg.MySQL)
	if err != nil {
		logger.Fatalf("连接 MySQL 失败: %v", err)
	}
	defer db.Close()
	repo := repository.New(db)

	tronAddrs, err := loadTronAddresses(ctx, repo, *limit)
	if err != nil {
		logger.Fatalf("读取 TRON 地址失败: %v", err)
	}
	bscAddrs, err := loadBSCAddresses(ctx, repo, *limit)
	if err != nil {
		logger.Fatalf("读取 BSC 地址失败: %v", err)
	}

	tronClient := tron.NewClient(cfg.QuickNode.HTTPURL, cfg.QuickNode.WSSURL, cfg.QuickNode.USDT, cfg.QuickNodeMinRequestInterval())
	bscClient := bsc.NewClient(cfg.BSC.RPCHTTPURL, cfg.BSC.RPCWSSURL, cfg.BSC.USDTContract)
	bscClient.SetMinRequestInterval(cfg.BSCMinRequestInterval())

	logger.Printf("待查询：TRON %d 个 / BSC %d 个，每个地址间隔 %s", len(tronAddrs), len(bscAddrs), *interval)

	tronTotal := queryTronBalances(ctx, logger, tronClient, tronAddrs, *interval)
	bscTotal := queryBSCBalances(ctx, logger, bscClient, bscAddrs, *interval)

	logger.Printf("完成：TRON USDT 合计 %s，BSC USDT 合计 %s", tronTotal.StringFixed(6), bscTotal.StringFixed(6))
}

// loadTronAddresses 读取 watch_addresses 中前 limit 个启用地址（按 id 升序）。
func loadTronAddresses(ctx context.Context, repo *repository.DB, limit int) ([]watchAddr, error) {
	return loadWatchAddresses(ctx, repo,
		`SELECT id, address_base58 FROM watch_addresses WHERE status = 1 ORDER BY id ASC LIMIT ?`,
		"watch_addresses", limit)
}

// loadBSCAddresses 读取 bsc_watch_addresses 中前 limit 个启用地址（按 id 升序）。
func loadBSCAddresses(ctx context.Context, repo *repository.DB, limit int) ([]watchAddr, error) {
	return loadWatchAddresses(ctx, repo,
		`SELECT id, LOWER(address) FROM bsc_watch_addresses WHERE status = 1 ORDER BY id ASC LIMIT ?`,
		"bsc_watch_addresses", limit)
}

func loadWatchAddresses(ctx context.Context, repo *repository.DB, query, table string, limit int) ([]watchAddr, error) {
	rows, err := repo.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", table, err)
	}
	defer rows.Close()

	result := make([]watchAddr, 0, limit)
	for rows.Next() {
		var item watchAddr
		if err := rows.Scan(&item.ID, &item.Address); err != nil {
			return nil, fmt.Errorf("scan %s: %w", table, err)
		}
		item.Address = strings.TrimSpace(item.Address)
		if item.Address == "" {
			continue
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// queryTronBalances 逐个查询 TRON 地址的 TRC20-USDT 余额，每个地址查完间隔 interval。
func queryTronBalances(ctx context.Context, logger *log.Logger, client *tron.Client, addrs []watchAddr, interval time.Duration) decimal.Decimal {
	fmt.Println("========== TRON (TRC20-USDT) 余额 ==========")
	fmt.Printf("%-6s %-40s %20s\n", "INDEX", "ADDRESS", "USDT")

	total := decimal.Zero
	for i, item := range addrs {
		if !queryTronOne(ctx, logger, client, i+1, item, &total) {
			return total
		}
		if !sleepOrDone(ctx, interval) {
			logger.Printf("收到中断信号，停止（已查询 %d/%d）", i+1, len(addrs))
			return total
		}
	}
	fmt.Printf("%-6s %-40s %20s\n", "", "TOTAL", total.StringFixed(6))
	fmt.Println()
	return total
}

// queryTronOne 查询单个 TRON 地址；返回 false 表示 ctx 已取消需要终止。
func queryTronOne(ctx context.Context, logger *log.Logger, client *tron.Client, seq int, item watchAddr, total *decimal.Decimal) bool {
	hexAddr, err := tron.Base58ToHex(item.Address)
	if err != nil {
		logger.Printf("地址转换失败 id=%d addr=%s err=%v", item.ID, item.Address, err)
		fmt.Printf("%-6d %-40s %20s\n", seq, item.Address, "INVALID_ADDR")
		return ctx.Err() == nil
	}

	qctx, cancel := context.WithTimeout(ctx, queryTimeout)
	bal, err := client.GetUSDTBalance(qctx, hexAddr)
	cancel()
	if err != nil {
		logger.Printf("查 USDT 失败 id=%d addr=%s err=%v", item.ID, item.Address, err)
		fmt.Printf("%-6d %-40s %20s\n", seq, item.Address, "ERROR")
		return ctx.Err() == nil
	}

	*total = total.Add(bal)
	fmt.Printf("%-6d %-40s %20s\n", seq, item.Address, bal.StringFixed(6))
	return true
}

// queryBSCBalances 逐个查询 BSC 地址的 BEP20-USDT 余额，每个地址查完间隔 interval。
func queryBSCBalances(ctx context.Context, logger *log.Logger, client *bsc.Client, addrs []watchAddr, interval time.Duration) decimal.Decimal {
	fmt.Println("========== BSC (BEP20-USDT) 余额 ==========")
	fmt.Printf("%-6s %-40s %20s\n", "INDEX", "ADDRESS", "USDT")

	total := decimal.Zero
	for i, item := range addrs {
		if !queryBSCOne(ctx, logger, client, i+1, item, &total) {
			return total
		}
		if !sleepOrDone(ctx, interval) {
			logger.Printf("收到中断信号，停止（已查询 %d/%d）", i+1, len(addrs))
			return total
		}
	}
	fmt.Printf("%-6s %-40s %20s\n", "", "TOTAL", total.StringFixed(6))
	fmt.Println()
	return total
}

// queryBSCOne 查询单个 BSC 地址；返回 false 表示 ctx 已取消需要终止。
func queryBSCOne(ctx context.Context, logger *log.Logger, client *bsc.Client, seq int, item watchAddr, total *decimal.Decimal) bool {
	qctx, cancel := context.WithTimeout(ctx, queryTimeout)
	bal, err := client.GetUSDTBalance(qctx, item.Address)
	cancel()
	if err != nil {
		logger.Printf("查 USDT 失败 id=%d addr=%s err=%v", item.ID, item.Address, err)
		fmt.Printf("%-6d %-40s %20s\n", seq, item.Address, "ERROR")
		return ctx.Err() == nil
	}

	*total = total.Add(bal)
	fmt.Printf("%-6d %-40s %20s\n", seq, item.Address, bal.StringFixed(6))
	return true
}

// sleepOrDone 等待 d；ctx 取消时立即返回 false。
func sleepOrDone(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

func defaultConfigPath() string {
	for _, path := range []string{"configs/config.yaml", "config.yaml", "configs/config.example.yaml"} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "configs/config.yaml"
}
