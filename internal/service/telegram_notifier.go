package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"tron_watcher/internal/config"
	"tron_watcher/internal/repository"
)

type telegramMsg struct {
	chatID string
	text   string
	chain  string
	hash   string
}

type TelegramNotifier struct {
	enabled    bool
	baseURL    string
	token      string
	chatID     string
	timeout    time.Duration
	httpClient *http.Client
	logger     *log.Logger
	minAmount  decimal.Decimal

	queue chan telegramMsg

	mu       sync.Mutex
	recent   map[string]time.Time
	retain   time.Duration
	cleanN   int
	cleanCnt int
}

func NewTelegramNotifier(cfg config.TelegramConfig) *TelegramNotifier {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	queueSize := cfg.QueueSize
	if queueSize <= 0 {
		queueSize = 256
	}
	baseURL := strings.TrimSpace(cfg.APIBaseURL)
	if baseURL == "" {
		baseURL = "https://api.telegram.org"
	}

	enabled := cfg.Enabled
	if strings.TrimSpace(cfg.BotToken) == "" || strings.TrimSpace(cfg.ChatID) == "" {
		enabled = false
	}
	minAmount, err := decimal.NewFromString(strings.TrimSpace(cfg.MinAmount))
	if err != nil || minAmount.IsNegative() {
		minAmount = decimal.NewFromInt(1)
	}

	return &TelegramNotifier{
		enabled:   enabled,
		baseURL:   strings.TrimRight(baseURL, "/"),
		token:     strings.TrimSpace(cfg.BotToken),
		chatID:    strings.TrimSpace(cfg.ChatID),
		timeout:   timeout,
		minAmount: minAmount,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		logger: tronLogger(),
		queue:  make(chan telegramMsg, queueSize),
		recent: make(map[string]time.Time),
		retain: 10 * time.Minute,
		cleanN: 256,
	}
}

func (n *TelegramNotifier) SetLogger(logger *log.Logger) {
	if n == nil || logger == nil {
		return
	}
	n.logger = logger
}

func (n *TelegramNotifier) NotifyTransfer(ctx context.Context, chain string, direction string, record repository.TransferRecord) {
	if !n.enabled {
		return
	}
	if record.TxHash == "" || record.AssetCode == "" || record.WatchAddress == "" {
		return
	}
	if record.Amount.Cmp(n.minAmount) <= 0 {
		return
	}

	key := fmt.Sprintf("%s|%s|%s|%s|%s|%d", chain, direction, record.TxHash, record.AssetCode, record.WatchAddress, record.LogIndex)
	now := time.Now()

	n.mu.Lock()
	if last, ok := n.recent[key]; ok && now.Sub(last) < n.retain {
		n.mu.Unlock()
		return
	}
	n.recent[key] = now
	n.cleanCnt++
	needClean := n.cleanCnt >= n.cleanN
	if needClean {
		n.cleanCnt = 0
	}
	n.mu.Unlock()

	if needClean {
		n.clean(now)
	}

	text := n.format(chain, direction, record)
	msg := telegramMsg{
		chatID: n.chatID,
		text:   text,
		chain:  strings.ToLower(chain),
		hash:   record.TxHash,
	}
	select {
	case n.queue <- msg:
	default:
		n.logger.Printf("telegram queue full, drop message: chain=%s dir=%s tx=%s", chain, direction, record.TxHash)
	}
}

func (n *TelegramNotifier) Run(ctx context.Context) error {
	if !n.enabled {
		<-ctx.Done()
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg := <-n.queue:
			n.send(ctx, msg)
		}
	}
}

func formatTransferText(chain string, direction string, record repository.TransferRecord) string {
	t := time.UnixMilli(record.BlockTime).In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
	return fmt.Sprintf(
		"[%s] %s %s\naddr=%s\nasset=%s amount=%s\nfrom=%s\nto=%s\nblock=%d time=%s\nhash=%s",
		strings.ToUpper(chain),
		strings.ToUpper(direction),
		record.Status,
		record.WatchAddress,
		record.AssetCode,
		record.Amount.String(),
		record.FromAddress,
		record.ToAddress,
		record.BlockNumber,
		t,
		record.TxHash,
	)
}

func (n *TelegramNotifier) format(chain string, direction string, record repository.TransferRecord) string {
	t := time.UnixMilli(record.BlockTime).In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
	status := record.Status
	if status == "" {
		status = "SUCCESS"
	}
	return fmt.Sprintf(
		"<b>[%s] %s %s</b>\n"+
			"<code>addr=%s</code>\n"+
			"asset=<b>%s</b> amount=<b>%s</b>\n"+
			"from=<code>%s</code>\n"+
			"to=<code>%s</code>\n"+
			"block=%d time=%s\n"+
			"hash=<code>%s</code>",
		strings.ToUpper(chain),
		strings.ToUpper(direction),
		status,
		record.WatchAddress,
		record.AssetCode,
		record.Amount.String(),
		record.FromAddress,
		record.ToAddress,
		record.BlockNumber,
		t,
		record.TxHash,
	)
}

func txExplorerURL(chain string, hash string) string {
	switch strings.ToLower(chain) {
	case "bsc":
		return "https://bscscan.com/tx/" + hash
	default:
		return "https://tronscan.org/#/transaction/" + hash
	}
}

func (n *TelegramNotifier) send(ctx context.Context, msg telegramMsg) {
	var replyMarkup map[string]any
	if msg.chain != "" && msg.hash != "" {
		replyMarkup = map[string]any{
			"inline_keyboard": [][]map[string]any{
				{
					{
						"text": "查看交易",
						"url":  txExplorerURL(msg.chain, msg.hash),
					},
				},
			},
		}
	}
	n.postMessage(ctx, msg.chatID, msg.text, replyMarkup)
}

func (n *TelegramNotifier) postMessage(ctx context.Context, chatID string, text string, replyMarkup map[string]any) {
	reqBody := map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "HTML",
	}
	if replyMarkup != nil {
		reqBody["reply_markup"] = replyMarkup
	}
	data, _ := json.Marshal(reqBody)

	url := fmt.Sprintf("%s/bot%s/sendMessage", n.baseURL, n.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		n.logger.Printf("telegram send build request failed: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		n.logger.Printf("telegram send failed: chat_id=%s err=%v", chatID, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		n.logger.Printf("telegram send non-2xx: chat_id=%s status=%s", chatID, resp.Status)
	}
}

func (n *TelegramNotifier) clean(now time.Time) {
	cutoff := now.Add(-n.retain)
	n.mu.Lock()
	for k, t := range n.recent {
		if t.Before(cutoff) {
			delete(n.recent, k)
		}
	}
	n.mu.Unlock()
}
