package service

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/sync/errgroup"

	"tron_watcher/internal/bsc"
	"tron_watcher/internal/repository"
)

const bscSyncKey = "bsc_scanner"
const bscBalanceWorkers = 10
const bscProgressLogInterval int64 = 10
const bscUSDTLogBatchBlocks uint64 = 20
const bscImmediateBalanceRefreshTimeout = 12 * time.Second

// bscHeadFreshWindow 是 websocket newHeads 推送块高的有效期：
// 在此窗口内扫描循环直接复用推送值（省掉一次 eth_blockNumber），
// 超窗（推送中断/静默）则回退到 HTTP 查询。
const bscHeadFreshWindow = 15 * time.Second

// bscTodayUSDTRepairChunkBlocks 是「当天回补」单次 eth_getLogs 覆盖的块区间。
// 由于按 topic2 过滤到单地址，返回集很小；但 QuickNode 把 eth_getLogs 限制在
// 10000 块区间内，因此取该上限以减少请求数。
const bscTodayUSDTRepairChunkBlocks uint64 = 10000

// bscTodayUSDTRepairTimeout 是单地址当天回补的整体超时。
const bscTodayUSDTRepairTimeout = 3 * time.Minute

type maxScanBlockResolver func(context.Context, int64) (int64, bool, error)

type bscImmediateBalanceRequest struct {
	address      string
	blockNumber  uint64
	triggerAsset string
	direction    string
	txHash       string
}

type BSCScanner struct {
	client                     *bsc.Client
	repo                       *repository.DB
	cache                      *BSCAddressCache
	notifier                   TransferNotifier
	syncKey                    string
	startBlock                 int64
	confirmations              int
	insertIfAbsent             bool
	logger                     *log.Logger
	maxScanBlock               maxScanBlockResolver
	skipToLatest               bool
	deferBalanceRefreshInCatch bool
	syncGapChain               string
	disableUSDTRepair          bool
	fastCatchUpThreshold       int64
	fastCatchUpActive          bool

	// disableOutboundBookkeeping 关闭支出（transfer out）落库；入账落库不受影响。
	disableOutboundBookkeeping bool
	// inboundRecordMinAmount 是入账记录的最小金额，>0 时小于该值的入账不落库（0 表示不限制）。
	inboundRecordMinAmount decimal.Decimal

	headMu     sync.Mutex
	headNumber uint64
	headAt     time.Time

	triggerCh chan struct{}
	runMu     sync.Mutex

	// usdtLogTransfers/usdtLogFrom/usdtLogTo 是跨多轮 scan 复用的 eth_getLogs 批量缓存，
	// 仅由 runMu 保护的 scan 内部访问（见 scan 的循环）。
	usdtLogTransfers map[uint64][]bsc.ERC20Transfer
	usdtLogFrom      uint64
	usdtLogTo        uint64

	immediateMu         sync.Mutex
	immediatePending    map[string]bscImmediateBalanceRequest
	immediateRefreshing map[string]struct{}

	// todayRepairRunning 是「当天回补」的单地址在途去重表，避免同一地址并发重复扫当天。
	todayRepairMu      sync.Mutex
	todayRepairRunning map[string]struct{}
}

func NewBSCScanner(client *bsc.Client, repo *repository.DB, cache *BSCAddressCache, notifier TransferNotifier, startBlock int64, confirmations int) *BSCScanner {
	return NewBSCScannerWithSyncKey(client, repo, cache, notifier, startBlock, confirmations, "", false)
}

func NewBSCScannerWithSyncKey(client *bsc.Client, repo *repository.DB, cache *BSCAddressCache, notifier TransferNotifier, startBlock int64, confirmations int, syncKeyOverride string, insertIfAbsent bool) *BSCScanner {
	if confirmations < 0 {
		confirmations = 0
	}
	syncKey := bscSyncKey
	if value := strings.TrimSpace(syncKeyOverride); value != "" {
		syncKey = value
	}
	return &BSCScanner{
		client:              client,
		repo:                repo,
		cache:               cache,
		notifier:            notifier,
		syncKey:             syncKey,
		startBlock:          startBlock,
		confirmations:       confirmations,
		insertIfAbsent:      insertIfAbsent,
		logger:              bscLogger(),
		skipToLatest:        true,
		triggerCh:           make(chan struct{}, 1),
		immediatePending:    make(map[string]bscImmediateBalanceRequest),
		immediateRefreshing: make(map[string]struct{}),

		todayRepairRunning: make(map[string]struct{}),
	}
}

func (s *BSCScanner) SetLogger(logger *log.Logger) {
	if s == nil || logger == nil {
		return
	}
	s.logger = logger
}

func (s *BSCScanner) SetMaxScanBlockResolver(resolver func(context.Context, int64) (int64, bool, error)) {
	if s == nil {
		return
	}
	s.maxScanBlock = resolver
}

func (s *BSCScanner) SetSkipToLatestOnLag(enabled bool) {
	if s == nil {
		return
	}
	s.skipToLatest = enabled
}

func (s *BSCScanner) SetDeferBalanceRefreshInCatchUp(enabled bool) {
	if s == nil {
		return
	}
	s.deferBalanceRefreshInCatch = enabled
}

func (s *BSCScanner) SetSyncGapChain(chain string) {
	if s == nil {
		return
	}
	s.syncGapChain = strings.TrimSpace(chain)
}

func (s *BSCScanner) SetDisableUSDTRepair(disabled bool) {
	if s == nil {
		return
	}
	s.disableUSDTRepair = disabled
}

func (s *BSCScanner) SetFastCatchUpThreshold(threshold int64) {
	if s == nil {
		return
	}
	if threshold < 0 {
		threshold = 0
	}
	s.fastCatchUpThreshold = threshold
}

// SetDisableOutboundBookkeeping 关闭支出（transfer out）记录落库，入账不受影响。
func (s *BSCScanner) SetDisableOutboundBookkeeping(disable bool) {
	if s == nil {
		return
	}
	s.disableOutboundBookkeeping = disable
}

// SetInboundRecordMinAmount 设置入账记录的最小金额；>0 时仅落库金额 >= min 的入账。
func (s *BSCScanner) SetInboundRecordMinAmount(min decimal.Decimal) {
	if s == nil {
		return
	}
	s.inboundRecordMinAmount = min
}

func (s *BSCScanner) RefreshAllBalances(ctx context.Context) {
	addrs := s.cache.List()
	s.refreshBalances(ctx, addrs, true)
}

func (s *BSCScanner) RefreshAddresses(ctx context.Context, addresses []string) {
	normalized := make([]string, 0, len(addresses))
	seen := make(map[string]struct{}, len(addresses))
	for _, address := range addresses {
		address = strings.ToLower(strings.TrimSpace(address))
		if address == "" {
			continue
		}
		if _, ok := seen[address]; ok {
			continue
		}
		seen[address] = struct{}{}
		normalized = append(normalized, address)
	}
	s.refreshBalances(ctx, normalized, true)
	// 「更新余额」除刷新余额外，还要把当天缺失的 USDT 入账记录补上。
	s.syncTodayInboundUSDT(normalized)
}

func (s *BSCScanner) RefreshAllBalancesThrottled(ctx context.Context, perCallDelay time.Duration) {
	addresses := s.cache.List()
	for _, address := range addresses {
		select {
		case <-ctx.Done():
			return
		default:
		}

		address = strings.ToLower(strings.TrimSpace(address))
		if address == "" {
			continue
		}

		bnb, err := s.client.GetBNBBalance(ctx, address)
		if err != nil {
			s.logger.Printf("refresh bnb balance failed: %s err=%v", address, err)
		} else {
			_ = repository.UpsertBSCBalance(ctx, s.repo, address, "BNB", normalizeDecimal(bnb))
		}
		if perCallDelay > 0 {
			timer := time.NewTimer(perCallDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}

		usdt, err := s.client.GetUSDTBalance(ctx, address)
		if err != nil {
			s.logger.Printf("refresh usdt balance failed: %s err=%v", address, err)
		} else {
			currentDBBalance, balanceErr := s.getCurrentUSDTBalance(ctx, address)
			if balanceErr != nil {
				s.logger.Printf("load current bsc usdt balance failed: %s err=%v", address, balanceErr)
			}
			_ = repository.UpsertBSCBalance(ctx, s.repo, address, "USDT", normalizeDecimal(usdt))
			if balanceErr == nil {
				s.syncRecentUSDTTransfersIfNeeded(ctx, address, currentDBBalance, usdt)
			}
		}
		if perCallDelay > 0 {
			timer := time.NewTimer(perCallDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}
}

func (s *BSCScanner) Trigger() {
	select {
	case s.triggerCh <- struct{}{}:
	default:
	}
}

// TriggerWithHead 由 BSC websocket newHeads 订阅调用：记下推送的块高后再唤醒扫描循环。
// blockNumber 为 0 表示本次推送无法解析，仅做唤醒（扫描时回退到 HTTP 查询块高）。
func (s *BSCScanner) TriggerWithHead(blockNumber uint64) {
	if s == nil {
		return
	}
	if blockNumber > 0 {
		s.headMu.Lock()
		if blockNumber > s.headNumber {
			s.headNumber = blockNumber
			s.headAt = time.Now()
		}
		s.headMu.Unlock()
	}
	s.Trigger()
}

// latestHead 优先返回 websocket 推送且仍在有效期内的块高，避免每个块都发一次
// eth_blockNumber；推送缺失或过期时回退到 HTTP 查询。
func (s *BSCScanner) latestHead(ctx context.Context) (uint64, error) {
	s.headMu.Lock()
	head := s.headNumber
	at := s.headAt
	s.headMu.Unlock()

	if head > 0 && !at.IsZero() && time.Since(at) <= bscHeadFreshWindow {
		return head, nil
	}
	return s.client.BlockNumber(ctx)
}

// usdtLogCacheCovers 判断跨轮复用的 eth_getLogs 批量缓存是否覆盖目标块。
func (s *BSCScanner) usdtLogCacheCovers(blockNum uint64) bool {
	return s.usdtLogTransfers != nil && blockNum >= s.usdtLogFrom && blockNum <= s.usdtLogTo
}

func (s *BSCScanner) Run(ctx context.Context, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.Trigger()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			s.Trigger()
		case <-s.triggerCh:
			if err := s.scan(ctx); err != nil {
				s.logger.Printf("scan failed: %v", err)
			}
		}
	}
}

func (s *BSCScanner) RunTriggered(ctx context.Context) error {
	s.Trigger()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.triggerCh:
			if err := s.scan(ctx); err != nil {
				s.logger.Printf("scan failed: %v", err)
			}
		}
	}
}

func (s *BSCScanner) scan(ctx context.Context) error {
	s.runMu.Lock()
	defer s.runMu.Unlock()

	lastBlock, exists, err := s.repo.GetLastBlock(ctx, s.syncKey)
	if err != nil {
		return err
	}

	if !exists {
		latest, err := s.client.BlockNumber(ctx)
		if err != nil {
			return err
		}
		latestInt := int64(latest)
		if latestInt < 0 {
			return nil
		}
		if s.confirmations > 0 && latestInt > int64(s.confirmations) {
			latestInt = latestInt - int64(s.confirmations)
		}

		initial := latestInt
		if s.startBlock > 0 {
			initial = s.startBlock
			if initial > latestInt {
				initial = latestInt
			}
		}
		if err := s.repo.SaveLastBlock(ctx, s.syncKey, initial); err != nil {
			return err
		}

		addrs := s.cache.List()
		if len(addrs) > 0 {
			s.logger.Printf("scanner state: head=%d db_last=<none> start_block=%d", latestInt, initial)
			s.logger.Printf("scanner initialized: start_block=%d latest=%d addresses=%d", initial, latestInt, len(addrs))
			s.refreshBalances(ctx, addrs, true)
		} else {
			s.logger.Printf("scanner state: head=%d db_last=<none> start_block=%d", latestInt, initial)
			s.logger.Printf("scanner initialized: start_block=%d latest=%d addresses=0", initial, latestInt)
		}
		return nil
	}

	latest, err := s.latestHead(ctx)
	if err != nil {
		return err
	}
	latestInt := int64(latest)
	if latestInt < 0 {
		return nil
	}
	if s.confirmations > 0 && latestInt > int64(s.confirmations) {
		latestInt = latestInt - int64(s.confirmations)
	}

	// 跟随链头时预留一个批次窗口的落后量：这样每轮扫描的 eth_getLogs 都能取满一个
	// bscUSDTLogBatchBlocks 块窗口，并被后续多轮 scan 复用，把 getLogs 从「每块一次」
	// 降到「每 batch 块一次」。该落后量是固定偏移（不随轮次累积），scan_lag 仍等于
	// 单轮推进的块数；批次窗口仍以真实链头 latestInt 封顶（见下方 batchTo）。
	headTarget := latestInt - int64(bscUSDTLogBatchBlocks-1)
	if headTarget < 0 {
		headTarget = 0
	}

	scanTarget := headTarget
	if s.maxScanBlock != nil {
		resolvedTarget, ok, err := s.maxScanBlock(ctx, headTarget)
		if err != nil {
			return err
		}
		if !ok {
			s.logger.Printf("scanner waiting for external scan target: head=%d db_last=%d", latestInt, lastBlock)
			return nil
		}
		if resolvedTarget < 0 {
			resolvedTarget = 0
		}
		if resolvedTarget < scanTarget {
			scanTarget = resolvedTarget
		}
	}

	scanLag := scanTarget - lastBlock
	if scanLag < 0 {
		scanLag = 0
	}
	if s.maxScanBlock != nil {
		s.logger.Printf("scanner state: head=%d target=%d db_last=%d scan_lag=%d", latestInt, scanTarget, lastBlock, scanLag)
	} else {
		s.logger.Printf("scanner state: head=%d db_last=%d scan_lag=%d", latestInt, lastBlock, scanLag)
	}
	fastCatchUp := s.fastCatchUpThreshold > 0 && scanLag > s.fastCatchUpThreshold
	if fastCatchUp != s.fastCatchUpActive {
		s.fastCatchUpActive = fastCatchUp
		if fastCatchUp {
			s.logger.Printf("scanner fast catch-up mode enabled: scan_lag=%d threshold=%d", scanLag, s.fastCatchUpThreshold)
		} else {
			s.logger.Printf("scanner fast catch-up mode disabled: scan_lag=%d threshold=%d", scanLag, s.fastCatchUpThreshold)
		}
	}
	if scanTarget <= lastBlock {
		return nil
	}
	if s.skipToLatest && shouldSkipToLatestBlock(lastBlock, scanTarget) {
		if err := s.recordSkippedGap(ctx, lastBlock+1, scanTarget); err != nil {
			return err
		}
		s.logger.Printf("scanner lag too large, skip to latest block: db_last=%d latest=%d lag=%d threshold=%d", lastBlock, scanTarget, scanTarget-lastBlock, maxAllowedSyncLagBlocks)
		if err := s.repo.SaveLastBlock(ctx, s.syncKey, scanTarget); err != nil {
			return err
		}
		return nil
	}
	if lastBlock < scanTarget {
		s.logger.Printf("scanner catching up: from=%d to=%d", lastBlock+1, scanTarget)
	}

	currentBlock := lastBlock
	progressBaseBlock := lastBlock
	deferBalanceRefresh := s.deferBalanceRefreshInCatch && scanTarget > lastBlock
	deferredRefresh := make(map[string]struct{})
	if deferBalanceRefresh {
		s.logger.Printf("scanner deferred balance refresh enabled: from=%d to=%d", lastBlock+1, scanTarget)
	}
	for currentBlock < scanTarget {
		latestDBBlock, changed, err := resolveSyncCursor(ctx, currentBlock, func(runCtx context.Context) (int64, bool, error) {
			return s.repo.GetLastBlock(runCtx, s.syncKey)
		})
		if err != nil {
			return err
		}
		if changed {
			s.logger.Printf("scanner sync cursor updated from mysql: old=%d new=%d", currentBlock, latestDBBlock)
			currentBlock = latestDBBlock
			progressBaseBlock = latestDBBlock
			if currentBlock >= scanTarget {
				break
			}
			if s.skipToLatest && shouldSkipToLatestBlock(currentBlock, scanTarget) {
				if err := s.recordSkippedGap(ctx, currentBlock+1, scanTarget); err != nil {
					return err
				}
				s.logger.Printf("scanner lag too large after mysql cursor update, skip to latest block: db_last=%d latest=%d lag=%d threshold=%d", currentBlock, scanTarget, scanTarget-currentBlock, maxAllowedSyncLagBlocks)
				if err := s.repo.SaveLastBlock(ctx, s.syncKey, scanTarget); err != nil {
					return err
				}
				break
			}
		}

		blockNum := currentBlock + 1
		if !s.usdtLogCacheCovers(uint64(blockNum)) {
			// 批量窗口按链上头高封顶（而不是本轮 scanTarget），这样单块推进的
			// backup 扫链也能复用同一批日志，把 eth_getLogs 降到每 20 块一次。
			batchTo := uint64(latestInt)
			if uint64(blockNum)+bscUSDTLogBatchBlocks-1 < batchTo {
				batchTo = uint64(blockNum) + bscUSDTLogBatchBlocks - 1
			}
			batchTransfers, err := s.client.GetUSDTTransfersByRange(ctx, uint64(blockNum), batchTo)
			if err != nil {
				return err
			}
			s.usdtLogTransfers = groupBSCTransfersByBlock(batchTransfers)
			s.usdtLogFrom = uint64(blockNum)
			s.usdtLogTo = batchTo
			s.logger.Printf("scanner usdt log batch fetched: from=%d to=%d transfers=%d", s.usdtLogFrom, s.usdtLogTo, len(batchTransfers))
		}
		hitAddresses, err := s.scanBlock(ctx, uint64(blockNum), s.usdtLogTransfers[uint64(blockNum)], !deferBalanceRefresh)
		if err != nil {
			return err
		}
		if deferBalanceRefresh {
			for _, addr := range hitAddresses {
				addr = strings.ToLower(strings.TrimSpace(addr))
				if addr == "" {
					continue
				}
				deferredRefresh[addr] = struct{}{}
			}
		}
		if err := s.repo.SaveLastBlock(ctx, s.syncKey, blockNum); err != nil {
			return err
		}
		currentBlock = blockNum
		processed := currentBlock - progressBaseBlock
		if processed%bscProgressLogInterval == 0 || currentBlock == scanTarget {
			s.logger.Printf("scanner progress: current=%d target=%d processed=%d remaining=%d", currentBlock, scanTarget, processed, scanTarget-currentBlock)
		}
	}
	if deferBalanceRefresh && len(deferredRefresh) > 0 {
		addrs := make([]string, 0, len(deferredRefresh))
		for addr := range deferredRefresh {
			addrs = append(addrs, addr)
		}
		s.logger.Printf("scanner deferred balance refresh start: addresses=%d", len(addrs))
		s.refreshBalances(ctx, addrs, false)
	}

	return nil
}

func (s *BSCScanner) recordSkippedGap(ctx context.Context, fromBlock, toBlock int64) error {
	if s == nil || s.repo == nil || strings.TrimSpace(s.syncGapChain) == "" {
		return nil
	}
	if toBlock < fromBlock {
		return nil
	}
	if err := s.repo.CreateSyncGap(ctx, s.syncGapChain, s.syncKey, fromBlock, toBlock); err != nil {
		return err
	}
	s.logger.Printf("scanner skip gap recorded: sync_key=%s chain=%s from=%d to=%d", s.syncKey, s.syncGapChain, fromBlock, toBlock)
	return nil
}

func (s *BSCScanner) scanBlock(ctx context.Context, blockNum uint64, usdtTransfers []bsc.ERC20Transfer, refreshBalances bool) ([]string, error) {
	hit := make(map[string]struct{})

	usdtContract := s.client.USDTContract()
	for _, transfer := range usdtTransfers {
		from := strings.ToLower(strings.TrimSpace(transfer.From))
		to := strings.ToLower(strings.TrimSpace(transfer.To))
		hitFrom := from != "" && s.cache.Has(from)
		hitTo := to != "" && s.cache.Has(to)

		usdtAmount := decimal.NewFromBigInt(transfer.Value, 0).Div(decimal.NewFromInt(1_000_000_000_000_000_000))

		if !hitFrom && !hitTo {
			continue
		}

		amount := usdtAmount
		baseRecord := repository.TransferRecord{
			TxHash:      transfer.TxHash,
			BlockNumber: int64(blockNum),
			BlockTime:   s.resolveBlockTimestamp(blockNum),
			AssetCode:   "USDT",
			ContractAddress: sql.NullString{
				String: usdtContract,
				Valid:  usdtContract != "",
			},
			FromAddress: from,
			ToAddress:   to,
			Amount:      amount,
			LogIndex:    int(transfer.LogIndex),
			Status:      "CONFIRMED",
		}
		if hitFrom {
			record := baseRecord
			record.WatchAddress = from
			if s.insertTransferOut(ctx, record) {
				s.triggerImmediateBalanceRefresh(from, blockNum, "USDT", "OUT", transfer.TxHash)
			}
		}
		if hitTo {
			record := baseRecord
			record.WatchAddress = to
			if s.insertTransferIn(ctx, record) {
				s.triggerImmediateBalanceRefresh(to, blockNum, "USDT", "IN", transfer.TxHash)
			}
		}

		if hitFrom {
			hit[from] = struct{}{}
		}
		if hitTo {
			hit[to] = struct{}{}
		}
	}

	if len(hit) == 0 {
		return nil, nil
	}

	addrs := make([]string, 0, len(hit))
	for addr := range hit {
		addrs = append(addrs, addr)
	}

	s.logger.Printf("block matched: number=%d addresses=%d", blockNum, len(addrs))
	if refreshBalances {
		s.refreshBalances(ctx, addrs, false)
	}
	return addrs, nil
}

func (s *BSCScanner) triggerImmediateBalanceRefresh(address string, blockNum uint64, triggerAsset, direction, txHash string) {
	if s == nil || s.client == nil || s.repo == nil {
		return
	}
	address = strings.ToLower(strings.TrimSpace(address))
	if address == "" {
		return
	}

	req := bscImmediateBalanceRequest{
		address:      address,
		blockNumber:  blockNum,
		triggerAsset: strings.ToUpper(strings.TrimSpace(triggerAsset)),
		direction:    strings.ToUpper(strings.TrimSpace(direction)),
		txHash:       strings.TrimSpace(txHash),
	}

	s.immediateMu.Lock()
	s.immediatePending[address] = req
	if _, running := s.immediateRefreshing[address]; running {
		s.immediateMu.Unlock()
		return
	}
	s.immediateRefreshing[address] = struct{}{}
	s.immediateMu.Unlock()

	go s.runImmediateBalanceRefreshLoop(address)
}

func (s *BSCScanner) runImmediateBalanceRefreshLoop(address string) {
	for {
		req, ok := s.takeImmediateBalanceRefresh(address)
		if !ok {
			return
		}

		s.logger.Printf("transfer matched -> immediate balance refresh: address=%s trigger_asset=%s direction=%s tx=%s block=%d refresh_assets=BNB,USDT source=onchain",
			req.address, req.triggerAsset, req.direction, req.txHash, req.blockNumber)

		refreshCtx, cancel := context.WithTimeout(context.Background(), bscImmediateBalanceRefreshTimeout)
		s.refreshAddressBalances(refreshCtx, req.address, false)
		cancel()
	}
}

func (s *BSCScanner) takeImmediateBalanceRefresh(address string) (bscImmediateBalanceRequest, bool) {
	s.immediateMu.Lock()
	defer s.immediateMu.Unlock()

	req, ok := s.immediatePending[address]
	if !ok {
		delete(s.immediateRefreshing, address)
		return bscImmediateBalanceRequest{}, false
	}
	delete(s.immediatePending, address)
	return req, true
}

func (s *BSCScanner) insertTransferIn(ctx context.Context, record repository.TransferRecord) bool {
	if s.inboundRecordMinAmount.Sign() > 0 && record.Amount.LessThan(s.inboundRecordMinAmount) {
		return false
	}
	if s.insertIfAbsent {
		inserted, err := s.repo.InsertBSCTransferInIfAbsent(ctx, record)
		if err != nil {
			s.logger.Printf("insert transfer in failed: tx=%s asset=%s err=%v", record.TxHash, record.AssetCode, err)
			return false
		}
		if !inserted {
			s.logger.Printf("duplicate transfer in skipped: tx=%s asset=%s watch_address=%s log_index=%d", record.TxHash, record.AssetCode, record.WatchAddress, record.LogIndex)
			return false
		}
		if s.notifier != nil {
			s.notifier.NotifyTransfer(ctx, "bsc", "IN", record)
		}
		return true
	}
	if err := s.repo.InsertBSCTransferIn(ctx, record); err != nil {
		s.logger.Printf("insert transfer in failed: tx=%s asset=%s err=%v", record.TxHash, record.AssetCode, err)
		return false
	}
	if s.notifier != nil {
		s.notifier.NotifyTransfer(ctx, "bsc", "IN", record)
	}
	return true
}

func (s *BSCScanner) insertTransferOut(ctx context.Context, record repository.TransferRecord) bool {
	if s.disableOutboundBookkeeping {
		return false
	}
	if s.insertIfAbsent {
		inserted, err := s.repo.InsertBSCTransferOutIfAbsent(ctx, record)
		if err != nil {
			s.logger.Printf("insert transfer out failed: tx=%s asset=%s err=%v", record.TxHash, record.AssetCode, err)
			return false
		}
		if !inserted {
			s.logger.Printf("duplicate transfer out skipped: tx=%s asset=%s watch_address=%s log_index=%d", record.TxHash, record.AssetCode, record.WatchAddress, record.LogIndex)
			return false
		}
		if s.notifier != nil {
			s.notifier.NotifyTransfer(ctx, "bsc", "OUT", record)
		}
		return true
	}
	if err := s.repo.InsertBSCTransferOut(ctx, record); err != nil {
		s.logger.Printf("insert transfer out failed: tx=%s asset=%s err=%v", record.TxHash, record.AssetCode, err)
		return false
	}
	if s.notifier != nil {
		s.notifier.NotifyTransfer(ctx, "bsc", "OUT", record)
	}
	return true
}

// resolveBlockTimestamp 取块头时间戳（毫秒）。用于命中地址转账记录的 BlockTime，
// 失败时回退到当前时间。
func (s *BSCScanner) resolveBlockTimestamp(blockNumber uint64) int64 {
	if s == nil || s.client == nil || blockNumber == 0 {
		return time.Now().UnixMilli()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ts, err := s.client.GetBlockTimestamp(ctx, blockNumber)
	if err != nil || ts == 0 {
		if err != nil {
			s.logger.Printf("block timestamp fetch failed: number=%d err=%v", blockNumber, err)
		}
		return time.Now().UnixMilli()
	}
	return int64(ts) * 1000
}

func (s *BSCScanner) refreshBalances(ctx context.Context, addresses []string, includeZero bool) {
	if len(addresses) == 0 {
		return
	}

	workers := bscBalanceWorkers
	if workers > len(addresses) {
		workers = len(addresses)
	}

	addressCh := make(chan string, len(addresses))
	group, groupCtx := errgroup.WithContext(ctx)
	for i := 0; i < workers; i++ {
		group.Go(func() error {
			for {
				select {
				case <-groupCtx.Done():
					return groupCtx.Err()
				case address, ok := <-addressCh:
					if !ok {
						return nil
					}
					s.refreshAddressBalances(groupCtx, address, includeZero)
				}
			}
		})
	}

	for _, address := range addresses {
		address = strings.ToLower(strings.TrimSpace(address))
		if address == "" {
			continue
		}
		addressCh <- address
	}
	close(addressCh)

	if err := group.Wait(); err != nil && err != context.Canceled {
		s.logger.Printf("refresh balances failed: %v", err)
	}
}

func (s *BSCScanner) refreshAddressBalances(ctx context.Context, address string, includeZero bool) {
	currentBalancesLoaded := true
	currentBNB, currentUSDT, err := s.getCurrentBSCBalances(ctx, address)
	if err != nil {
		s.logger.Printf("load current bsc balances failed: %s err=%v", address, err)
		currentBNB = decimal.Zero
		currentUSDT = decimal.Zero
		currentBalancesLoaded = false
	}

	bnb, err := s.client.GetBNBBalance(ctx, address)
	if err != nil {
		s.logger.Printf("refresh bnb balance failed: %s err=%v", address, err)
	} else {
		if !bnb.Equal(currentBNB) {
			if err := repository.UpsertBSCBalance(ctx, s.repo, address, "BNB", normalizeDecimal(bnb)); err != nil {
				s.logger.Printf("update bnb balance failed: %s old=%s new=%s err=%v", address, currentBNB.String(), bnb.String(), err)
			} else {
				s.logger.Printf("bnb balance updated: address=%s old=%s new=%s source=onchain", address, currentBNB.String(), bnb.String())
			}
		}
	}

	usdt, err := s.client.GetUSDTBalance(ctx, address)
	if err != nil {
		s.logger.Printf("refresh usdt balance failed: %s err=%v", address, err)
	} else {
		if !usdt.Equal(currentUSDT) {
			if err := repository.UpsertBSCBalance(ctx, s.repo, address, "USDT", normalizeDecimal(usdt)); err != nil {
				s.logger.Printf("update usdt balance failed: %s old=%s new=%s err=%v", address, currentUSDT.String(), usdt.String(), err)
			} else {
				s.logger.Printf("usdt balance updated: address=%s old=%s new=%s source=onchain", address, currentUSDT.String(), usdt.String())
			}
		}
		if currentBalancesLoaded {
			s.syncRecentUSDTTransfersIfNeeded(ctx, address, currentUSDT, usdt)
		}
	}
}

func (s *BSCScanner) getCurrentBSCBalances(ctx context.Context, address string) (decimal.Decimal, decimal.Decimal, error) {
	address = strings.ToLower(strings.TrimSpace(address))
	if address == "" {
		return decimal.Zero, decimal.Zero, fmt.Errorf("empty address")
	}
	record, ok, err := repository.GetBSCDashboardRecordByAddress(ctx, s.repo, address)
	if err == nil && ok && record != nil {
		var bnb, usdt decimal.Decimal
		if v := strings.TrimSpace(record.BNB); v != "" {
			if parsed, perr := decimal.NewFromString(v); perr == nil {
				bnb = parsed
			}
		}
		if v := strings.TrimSpace(record.USDT); v != "" {
			if parsed, perr := decimal.NewFromString(v); perr == nil {
				usdt = parsed
			}
		}
		return usdt, bnb, nil
	}

	if s.client == nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("bsc client is nil")
	}
	bnb, err := s.client.GetBNBBalance(ctx, address)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("rpc get bnb balance: %w", err)
	}
	usdt, err := s.client.GetUSDTBalance(ctx, address)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("rpc get usdt balance: %w", err)
	}
	return usdt, bnb, nil
}

func (s *BSCScanner) getCurrentUSDTBalance(ctx context.Context, address string) (decimal.Decimal, error) {
	address = strings.ToLower(strings.TrimSpace(address))
	if address == "" {
		return decimal.Zero, fmt.Errorf("empty address")
	}
	record, ok, err := repository.GetBSCDashboardRecordByAddress(ctx, s.repo, address)
	if err == nil && ok && record != nil {
		if value, perr := decimal.NewFromString(strings.TrimSpace(record.USDT)); perr == nil {
			return value, nil
		}
	}
	if s.client == nil {
		return decimal.Zero, fmt.Errorf("bsc client is nil")
	}
	return s.client.GetUSDTBalance(ctx, address)
}

func (s *BSCScanner) syncRecentUSDTTransfersIfNeeded(ctx context.Context, address string, currentDBBalance, latestBalance decimal.Decimal) {
	if latestBalance.Sub(currentDBBalance).Abs().LessThanOrEqual(usdtTransferRepairThreshold) {
		return
	}
	if s.disableUSDTRepair {
		return
	}
	if s.fastCatchUpActive {
		return
	}

	insertedIn, insertedOut, err := s.syncRecentBSCUSDTTransfers(ctx, address, time.Now().Add(-5*time.Minute))
	if err != nil {
		s.logger.Printf("repair bsc usdt transfers failed: address=%s old_balance=%s new_balance=%s err=%v", address, currentDBBalance.String(), latestBalance.String(), err)
		return
	}
	s.logger.Printf("repair bsc usdt transfers done: address=%s old_balance=%s new_balance=%s inserted_in=%d inserted_out=%d",
		address, currentDBBalance.String(), latestBalance.String(), insertedIn, insertedOut)
}

func (s *BSCScanner) syncRecentBSCUSDTTransfers(ctx context.Context, watchAddress string, since time.Time) (int, int, error) {
	headBlock, err := s.client.BlockNumber(ctx)
	if err != nil {
		return 0, 0, err
	}

	watchAddress = strings.ToLower(strings.TrimSpace(watchAddress))
	insertedIn := 0
	insertedOut := 0
	fromBlock, blockTimes, err := s.findRecentBSCBlockWindow(ctx, headBlock, since)
	if err != nil {
		return insertedIn, insertedOut, err
	}
	transfers, err := s.client.GetUSDTTransfersByRange(ctx, fromBlock, headBlock)
	if err != nil {
		return insertedIn, insertedOut, err
	}
	for _, transfer := range transfers {
		blockTimestamp, ok := blockTimes[transfer.BlockNumber]
		if !ok || blockTimestamp.Before(since) {
			continue
		}

		matchFrom := strings.EqualFold(strings.TrimSpace(transfer.From), watchAddress)
		matchTo := strings.EqualFold(strings.TrimSpace(transfer.To), watchAddress)
		if !matchFrom && !matchTo {
			continue
		}

		amount := decimal.NewFromBigInt(transfer.Value, 0).Div(decimal.NewFromInt(1_000_000_000_000_000_000))
		record := repository.TransferRecord{
			TxHash:      transfer.TxHash,
			BlockNumber: int64(transfer.BlockNumber),
			BlockTime:   blockTimestamp.UnixMilli(),
			AssetCode:   "USDT",
			ContractAddress: sql.NullString{
				String: s.client.USDTContract(),
				Valid:  s.client.USDTContract() != "",
			},
			WatchAddress: watchAddress,
			FromAddress:  strings.ToLower(strings.TrimSpace(transfer.From)),
			ToAddress:    strings.ToLower(strings.TrimSpace(transfer.To)),
			Amount:       amount,
			LogIndex:     int(transfer.LogIndex),
			Status:       "CONFIRMED",
		}

		if matchFrom {
			inserted, err := s.repo.InsertBSCTransferOutIfAbsent(ctx, record)
			if err != nil {
				s.logger.Printf("insert bsc transfer out failed during repair sync: address=%s tx=%s err=%v", watchAddress, transfer.TxHash, err)
			} else if inserted {
				insertedOut++
			}
		}
		if matchTo {
			inserted, err := s.repo.InsertBSCTransferInIfAbsent(ctx, record)
			if err != nil {
				s.logger.Printf("insert bsc transfer in failed during repair sync: address=%s tx=%s err=%v", watchAddress, transfer.TxHash, err)
			} else if inserted {
				insertedIn++
			}
		}
	}

	return insertedIn, insertedOut, nil
}

// syncTodayInboundUSDT 在手动「更新余额」后异步回补当天（00:00 → 现在）的 USDT 入账记录。
// 这是显式的用户操作，因此不受 disableUSDTRepair（自动回补开关）影响。
// 单地址在途时只保留一次，避免并发重复扫链。
func (s *BSCScanner) syncTodayInboundUSDT(addresses []string) {
	for _, address := range addresses {
		address = strings.ToLower(strings.TrimSpace(address))
		if address == "" {
			continue
		}
		if !s.tryStartTodayRepair(address) {
			s.logger.Printf("skip today bsc usdt repair: address=%s reason=repair_inflight", address)
			continue
		}
		go func(addr string) {
			defer s.finishTodayRepair(addr)

			ctx, cancel := context.WithTimeout(context.Background(), bscTodayUSDTRepairTimeout)
			defer cancel()

			insertedIn, err := s.syncTodayBSCUSDTTransfersIn(ctx, addr)
			if err != nil {
				s.logger.Printf("repair today bsc usdt transfers failed: address=%s err=%v", addr, err)
				return
			}
			s.logger.Printf("repair today bsc usdt transfers done: address=%s inserted_in=%d", addr, insertedIn)
		}(address)
	}
}

func (s *BSCScanner) tryStartTodayRepair(address string) bool {
	s.todayRepairMu.Lock()
	defer s.todayRepairMu.Unlock()
	if _, exists := s.todayRepairRunning[address]; exists {
		return false
	}
	s.todayRepairRunning[address] = struct{}{}
	return true
}

func (s *BSCScanner) finishTodayRepair(address string) {
	s.todayRepairMu.Lock()
	defer s.todayRepairMu.Unlock()
	delete(s.todayRepairRunning, address)
}

// syncTodayBSCUSDTTransfersIn 回补当天 00:00 → 现在的 USDT 入账记录。
// 先用二分查块把「当天 00:00」换算成块高，再按 bscTodayUSDTRepairChunkBlocks
// 分块用 topic2 只取收款地址为该地址的日志，最后以 (tx_hash, asset, log_index)
// 幂等写入入账表，重复记录会被忽略。
func (s *BSCScanner) syncTodayBSCUSDTTransfersIn(ctx context.Context, watchAddress string) (int, error) {
	watchAddress = strings.ToLower(strings.TrimSpace(watchAddress))
	if watchAddress == "" {
		return 0, fmt.Errorf("empty address")
	}

	headBlock, err := s.client.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	fromBlock, err := s.client.BlockNumberAtOrAfter(ctx, headBlock, todayStartMillis()/1000)
	if err != nil {
		return 0, err
	}
	if fromBlock > headBlock {
		return 0, nil
	}

	blockTimes := make(map[uint64]time.Time)
	insertedIn := 0
	for from := fromBlock; from <= headBlock; {
		to := from + bscTodayUSDTRepairChunkBlocks - 1
		if to > headBlock {
			to = headBlock
		}

		transfers, err := s.client.GetUSDTInboundTransfersByRange(ctx, watchAddress, from, to)
		if err != nil {
			return insertedIn, err
		}
		for _, transfer := range transfers {
			if !strings.EqualFold(strings.TrimSpace(transfer.To), watchAddress) {
				continue
			}

			blockTime, ok := blockTimes[transfer.BlockNumber]
			if !ok {
				timestamp, err := s.client.GetBlockTimestamp(ctx, transfer.BlockNumber)
				if err != nil {
					s.logger.Printf("load bsc block timestamp failed during today repair: address=%s block=%d err=%v", watchAddress, transfer.BlockNumber, err)
					continue
				}
				blockTime = time.Unix(int64(timestamp), 0)
				blockTimes[transfer.BlockNumber] = blockTime
			}

			amount := decimal.NewFromBigInt(transfer.Value, 0).Div(decimal.NewFromInt(1_000_000_000_000_000_000))
			record := repository.TransferRecord{
				TxHash:      transfer.TxHash,
				BlockNumber: int64(transfer.BlockNumber),
				BlockTime:   blockTime.UnixMilli(),
				AssetCode:   "USDT",
				ContractAddress: sql.NullString{
					String: s.client.USDTContract(),
					Valid:  s.client.USDTContract() != "",
				},
				WatchAddress: watchAddress,
				FromAddress:  strings.ToLower(strings.TrimSpace(transfer.From)),
				ToAddress:    strings.ToLower(strings.TrimSpace(transfer.To)),
				Amount:       amount,
				LogIndex:     int(transfer.LogIndex),
				Status:       "CONFIRMED",
			}

			inserted, err := s.repo.InsertBSCTransferInIfAbsent(ctx, record)
			if err != nil {
				s.logger.Printf("insert bsc transfer in failed during today repair: address=%s tx=%s err=%v", watchAddress, transfer.TxHash, err)
				continue
			}
			if inserted {
				insertedIn++
			}
		}

		if to >= headBlock {
			break
		}
		from = to + 1
	}

	return insertedIn, nil
}

func (s *BSCScanner) findRecentBSCBlockWindow(ctx context.Context, headBlock uint64, since time.Time) (uint64, map[uint64]time.Time, error) {
	blockTimes := make(map[uint64]time.Time)
	fromBlock := headBlock
	for blockNum := headBlock; ; blockNum-- {
		select {
		case <-ctx.Done():
			return 0, nil, ctx.Err()
		default:
		}

		block, err := s.client.GetBlockByNumber(ctx, blockNum)
		if err != nil {
			return 0, nil, err
		}
		blockTime := time.Unix(int64(block.Timestamp), 0)
		blockTimes[blockNum] = blockTime
		fromBlock = blockNum
		if blockTime.Before(since) || blockNum == 0 {
			break
		}
	}
	return fromBlock, blockTimes, nil
}

func groupBSCTransfersByBlock(transfers []bsc.ERC20Transfer) map[uint64][]bsc.ERC20Transfer {
	grouped := make(map[uint64][]bsc.ERC20Transfer)
	for _, transfer := range transfers {
		grouped[transfer.BlockNumber] = append(grouped[transfer.BlockNumber], transfer)
	}
	return grouped
}

func normalizeDecimal(v decimal.Decimal) string {
	return v.String()
}
