package infrastructure

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"tron_watcher/internal/config"
)

// TestLiveOrderEnergy 真实调用第三方发能量接口（会产生实际费用）。
//
// 默认跳过，设置 ENERGY_LIVE=1 才会执行，避免 CI 误触发付费下单。
//
// 运行示例：
//
//	# trxfee 发能 65000
//	ENERGY_LIVE=1 PROVIDER=trxfee ADDRESS=Txxxx go test -v ./infrastructure -run TestLiveOrderEnergy
//
//	# catfee 发能 130000
//	ENERGY_LIVE=1 PROVIDER=catfee ADDRESS=Txxxx AMOUNT=130000 go test -v ./infrastructure -run TestLiveOrderEnergy
//
// 服务商配置默认从 configs/config.yaml 读取，也可通过环境变量覆盖：
//
//	TRXFEE_URL / TRXFEE_X_API_KEY / TRXFEE_API_KEY
//	CATFEE_URL / CATFEE_API_KEY / CATFEE_API_SECRET
func TestLiveOrderEnergy(t *testing.T) {
	if os.Getenv("ENERGY_LIVE") == "" {
		t.Skip("set ENERGY_LIVE=1 to run live energy order test (will cost real money)")
	}

	providerName := strings.ToLower(strings.TrimSpace(os.Getenv("PROVIDER")))
	if providerName == "" {
		providerName = "trxfee"
	}

	receiveAddress := strings.TrimSpace(os.Getenv("ADDRESS"))
	if receiveAddress == "" {
		t.Fatal("ADDRESS is required, e.g. ADDRESS=Txxxx")
	}

	amount := 65000
	if v := strings.TrimSpace(os.Getenv("AMOUNT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			t.Fatalf("invalid AMOUNT: %s", v)
		}
		amount = n
	}

	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	var provider EnergyOrderProvider
	switch providerName {
	case "trxfee":
		url := envOr("TRXFEE_URL", cfg.Trxfee.URL)
		xAPIKey := envOr("TRXFEE_X_API_KEY", cfg.Trxfee.XAPIKey)
		apiKey := envOr("TRXFEE_API_KEY", cfg.Trxfee.APIKey)
		provider = NewTrxfeeClient(url, apiKey, "", xAPIKey)
	case "catfee":
		url := envOr("CATFEE_URL", cfg.Catfee.URL)
		apiKey := envOr("CATFEE_API_KEY", cfg.Catfee.APIKey)
		apiSecret := envOr("CATFEE_API_SECRET", cfg.Catfee.APISecret)
		provider = NewCatfeeSafeClient(url, apiKey, apiSecret)
	default:
		t.Fatalf("unknown provider: %s (use trxfee or catfee)", providerName)
	}

	if !provider.IsConfigured() {
		t.Fatalf("provider %s is not configured, check configs/config.yaml or env vars", providerName)
	}

	t.Logf("provider=%s address=%s amount=%d", provider.Name(), receiveAddress, amount)

	resp, err := provider.OrderEnergy(receiveAddress, amount)
	if err != nil {
		t.Fatalf("OrderEnergy error: %v\nresponse: %s", err, resp)
	}

	t.Logf("OrderEnergy success, response: %s", resp)
	fmt.Printf("\n=== %s OrderEnergy ===\n", provider.Name())
	fmt.Printf("address : %s\n", receiveAddress)
	fmt.Printf("amount  : %d\n", amount)
	fmt.Printf("response: %s\n\n", resp)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
