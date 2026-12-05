package tron

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	defaultTronGridBaseURL = "https://api.trongrid.io"
	tronGridPageLimit      = 200
	tronGridMaxPages       = 10
)

// TRC20Transfer describes a single TRC20 transfer returned by the TronGrid
// account transfer index.
type TRC20Transfer struct {
	TxID            string
	BlockTimestamp  int64
	From            string
	To              string
	ContractAddress string
	Amount          decimal.Decimal
}

type tronGridTRC20Item struct {
	TransactionID string `json:"transaction_id"`
	TokenInfo     struct {
		Address  string `json:"address"`
		Symbol   string `json:"symbol"`
		Decimals int    `json:"decimals"`
	} `json:"token_info"`
	BlockTimestamp int64  `json:"block_timestamp"`
	From           string `json:"from"`
	To             string `json:"to"`
	Type           string `json:"type"`
	Value          string `json:"value"`
}

type tronGridTRC20Response struct {
	Data    []tronGridTRC20Item `json:"data"`
	Success bool                `json:"success"`
	Meta    struct {
		Fingerprint string `json:"fingerprint"`
	} `json:"meta"`
}

// ConfigureTronGrid enables the TronGrid account transfer index used to
// backfill recent USDT transfers.
func (c *Client) ConfigureTronGrid(baseURL, apiKey string) {
	if c == nil {
		return
	}
	c.tronGridBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	c.tronGridAPIKey = strings.TrimSpace(apiKey)
}

func (c *Client) TronGridConfigured() bool {
	if c == nil {
		return false
	}
	return strings.TrimSpace(c.tronGridBaseURL) != "" && strings.TrimSpace(c.tronGridAPIKey) != ""
}

// ListTRC20TransfersIn returns the incoming TRC20 transfers of the given
// address within [minTimestampMs, maxTimestampMs] from the TronGrid index.
func (c *Client) ListTRC20TransfersIn(ctx context.Context, addressBase58 string, minTimestampMs, maxTimestampMs int64) ([]TRC20Transfer, error) {
	if !c.TronGridConfigured() {
		return nil, fmt.Errorf("trongrid not configured")
	}
	addressBase58 = strings.TrimSpace(addressBase58)
	if addressBase58 == "" {
		return nil, fmt.Errorf("empty address")
	}

	contractAddress := ""
	if c.usdtContract != "" {
		if base58Addr, err := HexToBase58(c.usdtContract); err == nil {
			contractAddress = base58Addr
		}
	}

	transfers := make([]TRC20Transfer, 0)
	fingerprint := ""
	for page := 0; page < tronGridMaxPages; page++ {
		query := url.Values{}
		query.Set("limit", strconv.Itoa(tronGridPageLimit))
		query.Set("only_to", "true")
		if contractAddress != "" {
			query.Set("contract_address", contractAddress)
		}
		if minTimestampMs > 0 {
			query.Set("min_timestamp", strconv.FormatInt(minTimestampMs, 10))
		}
		if maxTimestampMs > 0 {
			query.Set("max_timestamp", strconv.FormatInt(maxTimestampMs, 10))
		}
		if fingerprint != "" {
			query.Set("fingerprint", fingerprint)
		}

		endpoint := fmt.Sprintf("%s/v1/accounts/%s/transactions/trc20?%s",
			c.tronGridBase(), url.PathEscape(addressBase58), query.Encode())

		body, err := c.tronGridGet(ctx, endpoint)
		if err != nil {
			return nil, err
		}

		var resp tronGridTRC20Response
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("decode trongrid trc20 transfers: %w; body=%s", err, string(body))
		}
		if !resp.Success && len(resp.Data) == 0 {
			return nil, fmt.Errorf("trongrid trc20 transfers failed: %s", string(body))
		}

		for _, item := range resp.Data {
			value, err := decimal.NewFromString(strings.TrimSpace(item.Value))
			if err != nil {
				continue
			}
			transfers = append(transfers, TRC20Transfer{
				TxID:            item.TransactionID,
				BlockTimestamp:  item.BlockTimestamp,
				From:            item.From,
				To:              item.To,
				ContractAddress: item.TokenInfo.Address,
				Amount:          value.Div(decimal.NewFromInt(usdtPrecision)),
			})
		}

		fingerprint = strings.TrimSpace(resp.Meta.Fingerprint)
		if fingerprint == "" || len(resp.Data) == 0 {
			break
		}
		if ctx.Err() != nil {
			return transfers, ctx.Err()
		}
	}

	return transfers, nil
}

// GetTransactionInfoFromTronGrid loads the transaction receipt from TronGrid,
// including the raw log array used to derive the same log index as the block
// scanner.
func (c *Client) GetTransactionInfoFromTronGrid(ctx context.Context, txID string) (*TransactionInfo, error) {
	if !c.TronGridConfigured() {
		return nil, fmt.Errorf("trongrid not configured")
	}
	txID = strings.TrimSpace(txID)
	if txID == "" {
		return nil, fmt.Errorf("empty tx id")
	}

	body, err := c.tronGridPost(ctx, "/wallet/gettransactioninfobyid", map[string]any{"value": txID})
	if err != nil {
		return nil, err
	}

	var info TransactionInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("decode trongrid tx info: %w; body=%s", err, string(body))
	}
	if isEmptyTransactionInfo(&info) {
		return nil, fmt.Errorf("trongrid tx info empty for tx %s", txID)
	}
	return &info, nil
}

func (c *Client) tronGridBase() string {
	if c.tronGridBaseURL == "" {
		return defaultTronGridBaseURL
	}
	return c.tronGridBaseURL
}

func (c *Client) tronGridGet(ctx context.Context, endpoint string) ([]byte, error) {
	if err := c.waitTurn(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build trongrid request: %w", err)
	}
	req.Header.Set("TRON-PRO-API-KEY", c.tronGridAPIKey)
	return c.tronGridDo(req)
}

func (c *Client) tronGridPost(ctx context.Context, path string, payload any) ([]byte, error) {
	if err := c.waitTurn(ctx); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal trongrid payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tronGridBase()+path, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("build trongrid request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("TRON-PRO-API-KEY", c.tronGridAPIKey)
	return c.tronGridDo(req)
}

func (c *Client) tronGridDo(req *http.Request) ([]byte, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("trongrid request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read trongrid response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("trongrid http %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}
