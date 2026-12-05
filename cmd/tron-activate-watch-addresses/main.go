package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/shopspring/decimal"

	"tron_watcher/internal/config"
	"tron_watcher/internal/database"
	"tron_watcher/internal/repository"
	"tron_watcher/internal/service"
	"tron_watcher/internal/tron"
)

const (
	activateDelay = 5 * time.Second
	// activateAmountTRX is the TRX amount transferred to each address for activation.
	activateAmountTRX = 1
	// activateFeeAllowanceTRX reserves extra TRX per activation for bandwidth/energy burn.
	activateFeeAllowanceTRX = 0.3
)

type activationTarget struct {
	id      int64
	address string
}

func main() {
	service.SetupCmdLogger("tron-activate-watch-addresses")

	cfgPath := os.Getenv("TRON_WATCHER_CONFIG")
	if cfgPath == "" {
		cfgPath = defaultConfigPath()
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
	tronClient := tron.NewClient(cfg.QuickNode.HTTPURL, cfg.QuickNode.WSSURL, cfg.QuickNode.USDT, cfg.QuickNodeMinRequestInterval())

	activatorPrivateKeys := make([]string, 0, len(cfg.TronActivator.PrivateKeys)+1)
	if key := strings.TrimSpace(cfg.TronActivator.PrivateKey); key != "" {
		activatorPrivateKeys = append(activatorPrivateKeys, key)
	}
	activatorPrivateKeys = append(activatorPrivateKeys, cfg.TronActivator.PrivateKeys...)

	queueSize := cfg.TronActivator.QueueSize
	if queueSize <= 0 {
		queueSize = 64
	}

	activator, err := service.NewTronAddressActivatorWithPrivateKeys(tronClient, repo, activatorPrivateKeys, queueSize)
	if err != nil {
		log.Fatalf("init tron activator failed: %v", err)
	}

	addresses, err := repo.LoadActiveAddressesUpTo100(ctx)
	if err != nil {
		log.Fatalf("load watch addresses failed: %v", err)
	}
	if len(addresses) == 0 {
		log.Printf("no active watch addresses found")
		return
	}
	sort.Slice(addresses, func(i, j int) bool {
		return addresses[i].ID < addresses[j].ID
	})

	log.Printf("loaded %d active watch addresses", len(addresses))

	threshold := decimal.NewFromInt(activateAmountTRX)
	perTxCost := decimal.NewFromFloat(activateAmountTRX + activateFeeAllowanceTRX)

	// Phase 1: collect addresses whose TRX balance is below the activation threshold.
	targets := make([]activationTarget, 0, len(addresses))
	skipCount := 0
	failCount := 0

	for _, item := range addresses {
		select {
		case <-ctx.Done():
			log.Printf("context canceled, stop processing")
			return
		default:
		}

		address := item.AddressBase58
		addressHex, err := tron.Base58ToHex(address)
		if err != nil {
			failCount++
			log.Printf("convert address to hex failed: address=%s err=%v", address, err)
			continue
		}

		balanceCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_, trxBalance, err := tronClient.GetAccountState(balanceCtx, addressHex)
		cancel()
		if err != nil {
			failCount++
			log.Printf("query trx balance failed: address=%s err=%v", address, err)
			continue
		}

		if trxBalance.GreaterThanOrEqual(threshold) {
			skipCount++
			log.Printf("skip activate: address=%s trx_balance=%s >= %s", address, trxBalance.String(), threshold.String())
			continue
		}

		targets = append(targets, activationTarget{id: item.ID, address: address})
	}

	log.Printf("scan finished: total=%d pending=%d skipped=%d failed=%d", len(addresses), len(targets), skipCount, failCount)
	if len(targets) == 0 {
		log.Printf("no address needs activation")
		return
	}

	// Phase 2: before dispatching, verify the dispatcher accounts hold enough TRX.
	if err := checkDispatcherBalance(ctx, tronClient, activator, targets, perTxCost); err != nil {
		log.Printf("dispatcher balance check failed, activation aborted: %v", err)
		return
	}

	// Phase 3: dispatch activation TRX to each pending address.
	successCount := 0
	for i, target := range targets {
		select {
		case <-ctx.Done():
			log.Printf("context canceled, stop processing")
			return
		default:
		}

		activateCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		txID, err := activator.ActivateByRecordID(activateCtx, target.id, target.address)
		cancel()
		if err != nil {
			failCount++
			log.Printf("activate address failed: id=%d address=%s err=%v", target.id, target.address, err)
			continue
		}

		successCount++
		log.Printf("activate address success: id=%d address=%s txid=%s", target.id, target.address, txID)

		if i < len(targets)-1 {
			timer := time.NewTimer(activateDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				log.Printf("context canceled during success delay, stop processing")
				return
			case <-timer.C:
			}
		}
	}

	log.Printf("activation finished: total=%d pending=%d success=%d skipped=%d failed=%d", len(addresses), len(targets), successCount, skipCount, failCount)
}

// checkDispatcherBalance verifies every dispatcher signer holds enough TRX to cover
// the activation transfers assigned to it before any transaction is broadcast.
func checkDispatcherBalance(ctx context.Context, tronClient *tron.Client, activator *service.TronAddressActivator, targets []activationTarget, perTxCost decimal.Decimal) error {
	signers := activator.SignerAddresses()
	if len(signers) == 0 {
		return fmt.Errorf("no dispatcher signer configured")
	}

	requiredBySigner := make([]decimal.Decimal, len(signers))
	for _, target := range targets {
		idx, err := activator.SignerIndexByRecordID(target.id)
		if err != nil {
			return fmt.Errorf("resolve dispatcher for id=%d: %w", target.id, err)
		}
		requiredBySigner[idx] = requiredBySigner[idx].Add(perTxCost)
	}

	log.Printf("dispatcher pre-flight: pending=%d signers=%d per_tx=%s TRX", len(targets), len(signers), perTxCost.String())
	for i, signer := range signers {
		required := requiredBySigner[i]
		if required.IsZero() {
			log.Printf("dispatcher[%d] address=%s no activation assigned, skip balance check", i, signer)
			continue
		}

		addressHex, err := tron.Base58ToHex(signer)
		if err != nil {
			return fmt.Errorf("convert dispatcher address=%s to hex: %w", signer, err)
		}

		balanceCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_, balance, err := tronClient.GetAccountState(balanceCtx, addressHex)
		cancel()
		if err != nil {
			return fmt.Errorf("query dispatcher balance address=%s: %w", signer, err)
		}

		log.Printf("dispatcher[%d] address=%s balance=%s TRX required=%s TRX", i, signer, balance.String(), required.String())
		if balance.LessThan(required) {
			return fmt.Errorf("insufficient trx: dispatcher[%d] address=%s balance=%s TRX < required=%s TRX", i, signer, balance.String(), required.String())
		}
	}
	return nil
}

func defaultConfigPath() string {
	candidates := []string{
		"configs/config.yaml",
		"config.yaml",
		//"configs/config.example.yaml",
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return "configs/config.example.yaml"
}
