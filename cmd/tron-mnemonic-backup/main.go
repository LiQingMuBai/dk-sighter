// Package main implements an incremental backup tool that copies
// watch_addresses and transfer_in_records from a source MySQL database into
// tron_watch_addresses and tron_transfer_in_records on a target MySQL database.
//
// Incremental strategy: use the auto-increment `id` column as the watermark.
// Each run copies rows with id > last_id, in ascending id order, in batches.
// Writes use INSERT ... ON DUPLICATE KEY UPDATE so the tool is idempotent and
// safe to re-run.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"
)

const (
	cursorTableName = "_tron_mnemonic_backup_cursor"

	// Source (production) TRON tables carry no chain prefix.
	srcWatchTable      = "watch_addresses"
	srcTransferInTable = "transfer_in_records"

	// Backup (target) tables carry the tron_ prefix.
	tgtWatchTable      = "tron_watch_addresses"
	tgtTransferInTable = "tron_transfer_in_records"

	cursorWatchKey      = "tron_watch_addresses"
	cursorTransferInKey = "tron_transfer_in_records"
)

type Config struct {
	SourceDSN           string   `yaml:"source_dsn"`
	TargetDSN           string   `yaml:"target_dsn"`
	MnemonicTags        []string `yaml:"mnemonic_tags"`
	AssetCodes          []string `yaml:"asset_codes"`
	MinAmount           string   `yaml:"min_amount"`
	Source              string   `yaml:"source"`
	BatchSize           int      `yaml:"batch_size"`
	PollIntervalSeconds int      `yaml:"poll_interval_seconds"`
	MaxOpenConns        int      `yaml:"max_open_conns"`
	MaxIdleConns        int      `yaml:"max_idle_conns"`
	ConnMaxLifetimeSec  int      `yaml:"conn_max_lifetime_seconds"`
	SessionTimeZone     string   `yaml:"session_time_zone"`
}

func (c Config) Normalize() Config {
	if c.BatchSize <= 0 {
		c.BatchSize = 1000
	}
	if c.MaxOpenConns <= 0 {
		c.MaxOpenConns = 10
	}
	if c.MaxIdleConns <= 0 {
		c.MaxIdleConns = 4
	}
	if c.ConnMaxLifetimeSec <= 0 {
		c.ConnMaxLifetimeSec = 3600
	}
	c.Source = strings.TrimSpace(c.Source)
	c.MinAmount = strings.TrimSpace(c.MinAmount)
	for i := range c.MnemonicTags {
		c.MnemonicTags[i] = strings.TrimSpace(c.MnemonicTags[i])
	}
	for i := range c.AssetCodes {
		c.AssetCodes[i] = strings.TrimSpace(c.AssetCodes[i])
	}
	return c
}

type watchRow struct {
	ID          int64
	Address     string
	Source      string
	WalletIndex sql.NullInt64
	MnemonicTag string
	Status      int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type transferRow struct {
	ID              int64
	TxHash          string
	BlockNumber     int64
	BlockTime       int64
	AssetCode       string
	ContractAddress sql.NullString
	WatchAddress    string
	FromAddress     string
	ToAddress       string
	Amount          string
	LogIndex        int
	Status          string
	CreatedAt       time.Time
}

func main() {
	configPath := flag.String("config", "configs/tron-mnemonic-backup.yaml", "path to yaml config")
	flag.Parse()

	logger := log.New(os.Stdout, "[tron-mnemonic-backup] ", log.LstdFlags|log.Lmsgprefix)

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	cfg = cfg.Normalize()

	if strings.TrimSpace(cfg.SourceDSN) == "" {
		log.Fatalf("source_dsn is required")
	}
	if strings.TrimSpace(cfg.TargetDSN) == "" {
		log.Fatalf("target_dsn is required")
	}
	if len(cfg.MnemonicTags) == 0 {
		log.Fatalf("mnemonic_tags must contain at least one tag (or explicitly understand the risk of full sync)")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Run the connectivity / table self-check first so the log clearly shows
	// whether the backup database is usable before any data is copied.
	if err := preflightCheck(ctx, logger, cfg); err != nil {
		log.Fatalf("preflight check failed: %v", err)
	}

	srcDB, err := openDB(ctx, cfg.SourceDSN, cfg)
	if err != nil {
		log.Fatalf("connect source mysql failed: %v", err)
	}
	defer srcDB.Close()

	tgtDB, err := openDB(ctx, cfg.TargetDSN, cfg)
	if err != nil {
		log.Fatalf("connect target mysql failed: %v", err)
	}
	defer tgtDB.Close()

	if err := ensureCursorTable(ctx, tgtDB); err != nil {
		log.Fatalf("ensure cursor table on target failed: %v", err)
	}

	printStartupBanner(logger, cfg)

	interval := time.Duration(cfg.PollIntervalSeconds) * time.Second
	for {
		watchCopied, watchMaxID, err := syncWatchAddresses(ctx, logger, srcDB, tgtDB, cfg)
		if err != nil {
			logger.Printf("sync watch_addresses failed: %v", err)
		} else {
			logger.Printf("watch_addresses round done: copied=%d new_watermark=%d", watchCopied, watchMaxID)
		}

		txCopied, txMaxID, err := syncTransferIn(ctx, logger, srcDB, tgtDB, cfg)
		if err != nil {
			logger.Printf("sync transfer_in_records failed: %v", err)
		} else {
			logger.Printf("transfer_in_records round done: copied=%d new_watermark=%d", txCopied, txMaxID)
		}

		if interval <= 0 {
			logger.Printf("poll_interval_seconds=0, single round finished, exiting")
			return
		}

		select {
		case <-ctx.Done():
			logger.Printf("received shutdown signal, exiting")
			return
		case <-time.After(interval):
		}
	}
}

func loadConfig(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal yaml: %w", err)
	}
	return cfg, nil
}

// preflightCheck verifies that both the source and the backup (target)
// databases are reachable and contain the tables this tool reads/writes,
// printing a prominent banner so operators can tell at a glance whether the
// backup database is usable. Returns an error when a critical check fails.
func preflightCheck(ctx context.Context, logger *log.Logger, cfg Config) error {
	sep := strings.Repeat("=", 72)
	logger.Println(sep)
	logger.Println("[启动自检] 开始测试数据库连接与库表是否存在 ……")

	srcErr := checkDatabase(ctx, logger, cfg, "源库(source)", cfg.SourceDSN, []string{srcWatchTable, srcTransferInTable})
	tgtErr := checkDatabase(ctx, logger, cfg, "备份数据库(target)", cfg.TargetDSN, []string{tgtWatchTable, tgtTransferInTable})

	logger.Println(sep)
	if tgtErr != nil {
		logger.Println("[启动自检] ✗✗✗ 备份数据库(target)测试失败，任务终止 ✗✗✗")
		return fmt.Errorf("backup database preflight failed: %w", tgtErr)
	}
	if srcErr != nil {
		logger.Println("[启动自检] ✗✗✗ 源数据库(source)测试失败，任务终止 ✗✗✗")
		return fmt.Errorf("source database preflight failed: %w", srcErr)
	}
	logger.Println("[启动自检] ✓✓✓ 备份数据库连接测试成功，可以开始备份 ✓✓✓")
	logger.Println(sep)
	return nil
}

// checkDatabase opens dsn, pings it and verifies that the given tables exist.
// Logs the outcome prominently and returns an error on any failure.
func checkDatabase(ctx context.Context, logger *log.Logger, cfg Config, label, dsn string, requiredTables []string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Printf("[启动自检] %s 打开连接失败: %v", label, err)
		return fmt.Errorf("open mysql: %w", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSec) * time.Second)

	if err := db.PingContext(ctx); err != nil {
		logger.Printf("[启动自检] %s 连接测试失败 ✗  DSN: %s  错误: %v", label, maskDSN(dsn), err)
		return fmt.Errorf("ping mysql: %w", err)
	}
	if strings.TrimSpace(cfg.SessionTimeZone) != "" {
		if _, err := db.ExecContext(ctx, "SET time_zone = ?", cfg.SessionTimeZone); err != nil {
			logger.Printf("[启动自检] %s 设置会话时区失败: %v", label, err)
			return fmt.Errorf("set time_zone: %w", err)
		}
	}

	var missing []string
	for _, table := range requiredTables {
		var count int
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
			table,
		).Scan(&count); err != nil {
			logger.Printf("[启动自检] %s 检查库表 %s 失败: %v", label, table, err)
			return fmt.Errorf("check table %s: %w", table, err)
		}
		if count == 0 {
			missing = append(missing, table)
		}
	}

	if len(missing) > 0 {
		logger.Printf("[启动自检] %s 连接成功，但缺少库表: %s  DSN: %s", label, strings.Join(missing, ", "), maskDSN(dsn))
		return fmt.Errorf("missing tables: %s", strings.Join(missing, ", "))
	}

	logger.Printf("[启动自检] %s 连接测试成功 ✓  库表齐全(%s)  DSN: %s",
		label, strings.Join(requiredTables, ", "), maskDSN(dsn))
	return nil
}

func openDB(ctx context.Context, dsn string, cfg Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSec) * time.Second)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	if strings.TrimSpace(cfg.SessionTimeZone) != "" {
		if _, err := db.ExecContext(ctx, "SET time_zone = ?", cfg.SessionTimeZone); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("set time_zone: %w", err)
		}
	}
	return db, nil
}

// ensureCursorTable creates the watermark table on the target database if needed.
// The cursor table is keyed by table name, storing the last copied id.
func ensureCursorTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			table_name VARCHAR(128) NOT NULL PRIMARY KEY,
			last_id BIGINT NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`, cursorTableName))
	return err
}

// sqlExecutor is the minimal SQL interface shared by *sql.DB and *sql.Tx.
type sqlExecutor interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func getCursor(ctx context.Context, exec sqlExecutor, tableKey string) (int64, error) {
	var lastID int64
	err := exec.QueryRowContext(ctx,
		fmt.Sprintf("SELECT last_id FROM %s WHERE table_name = ?", cursorTableName),
		tableKey,
	).Scan(&lastID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return lastID, nil
}

func saveCursor(ctx context.Context, exec sqlExecutor, tableKey string, lastID int64) error {
	_, err := exec.ExecContext(ctx, fmt.Sprintf(`
		INSERT INTO %s (table_name, last_id) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE last_id = VALUES(last_id), updated_at = CURRENT_TIMESTAMP
	`, cursorTableName), tableKey, lastID)
	return err
}

func placeholders(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = "?"
	}
	return strings.Join(parts, ",")
}

// syncWatchAddresses copies source watch_addresses rows whose mnemonic_tag is in
// cfg.MnemonicTags and id > cursor into the target tron_watch_addresses table.
// Uses id as the incremental watermark.
func syncWatchAddresses(ctx context.Context, logger *log.Logger, src, tgt *sql.DB, cfg Config) (int, int64, error) {
	lastID, err := getCursor(ctx, tgt, cursorWatchKey)
	if err != nil {
		return 0, lastID, fmt.Errorf("get watch cursor: %w", err)
	}

	where := []string{"w.id > ?", "w.mnemonic_tag IN (" + placeholders(len(cfg.MnemonicTags)) + ")"}
	args := []any{lastID}
	for _, tag := range cfg.MnemonicTags {
		args = append(args, tag)
	}
	if cfg.Source != "" {
		where = append(where, "w.source = ?")
		args = append(args, cfg.Source)
	}

	query := fmt.Sprintf(`
		SELECT w.id, w.address_base58, w.source, w.wallet_index, w.mnemonic_tag, w.status, w.created_at, w.updated_at
		FROM %s w
		WHERE %s
		ORDER BY w.id ASC
		LIMIT ?
	`, srcWatchTable, strings.Join(where, " AND "))
	args = append(args, cfg.BatchSize)

	rows, err := src.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, lastID, fmt.Errorf("query source watch addresses: %w", err)
	}
	defer rows.Close()

	var records []watchRow
	for rows.Next() {
		var r watchRow
		if err := rows.Scan(&r.ID, &r.Address, &r.Source, &r.WalletIndex, &r.MnemonicTag, &r.Status, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return 0, lastID, fmt.Errorf("scan watch row: %w", err)
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return 0, lastID, fmt.Errorf("iterate watch rows: %w", err)
	}
	if len(records) == 0 {
		return 0, lastID, nil
	}

	tx, err := tgt.BeginTx(ctx, nil)
	if err != nil {
		return 0, lastID, fmt.Errorf("begin target tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, fmt.Sprintf(`
		INSERT INTO %s (id, address_base58, source, wallet_index, mnemonic_tag, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			address_base58 = VALUES(address_base58),
			source = VALUES(source),
			wallet_index = VALUES(wallet_index),
			mnemonic_tag = VALUES(mnemonic_tag),
			status = VALUES(status),
			updated_at = VALUES(updated_at)
	`, tgtWatchTable))
	if err != nil {
		return 0, lastID, fmt.Errorf("prepare watch insert: %w", err)
	}
	defer stmt.Close()

	var maxID int64
	for _, r := range records {
		var walletIndex any
		if r.WalletIndex.Valid {
			walletIndex = r.WalletIndex.Int64
		}
		if _, err := stmt.ExecContext(ctx, r.ID, r.Address, r.Source, walletIndex, r.MnemonicTag, r.Status, r.CreatedAt, r.UpdatedAt); err != nil {
			return 0, lastID, fmt.Errorf("insert watch id=%d: %w", r.ID, err)
		}
		if r.ID > maxID {
			maxID = r.ID
		}
	}

	if err := saveCursor(ctx, tx, cursorWatchKey, maxID); err != nil {
		return 0, lastID, fmt.Errorf("save watch cursor: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, lastID, fmt.Errorf("commit target tx: %w", err)
	}
	return len(records), maxID, nil
}

// syncTransferIn copies source transfer_in_records rows, filtered by joining to
// the source watch_addresses table on watch_address so only records belonging to
// the configured mnemonic_tags are copied, into the target
// tron_transfer_in_records table. Uses the transfer table's id as the
// incremental watermark.
func syncTransferIn(ctx context.Context, logger *log.Logger, src, tgt *sql.DB, cfg Config) (int, int64, error) {
	lastID, err := getCursor(ctx, tgt, cursorTransferInKey)
	if err != nil {
		return 0, lastID, fmt.Errorf("get transfer cursor: %w", err)
	}

	where := []string{"t.id > ?", "w.mnemonic_tag IN (" + placeholders(len(cfg.MnemonicTags)) + ")"}
	args := []any{lastID}
	for _, tag := range cfg.MnemonicTags {
		args = append(args, tag)
	}
	if cfg.Source != "" {
		where = append(where, "w.source = ?")
		args = append(args, cfg.Source)
	}
	if len(cfg.AssetCodes) > 0 {
		where = append(where, "t.asset_code IN ("+placeholders(len(cfg.AssetCodes))+")")
		for _, code := range cfg.AssetCodes {
			args = append(args, code)
		}
	}
	if cfg.MinAmount != "" {
		where = append(where, "t.amount > ?")
		args = append(args, cfg.MinAmount)
	}

	// Join to the source watch_addresses table to filter by mnemonic_tag.
	query := fmt.Sprintf(`
		SELECT t.id, t.tx_hash, t.block_number, t.block_time, t.asset_code,
		       t.contract_address, t.watch_address, t.from_address, t.to_address,
		       t.amount, t.log_index, t.status, t.created_at
		FROM %s t
		INNER JOIN %s w ON w.address_base58 = t.watch_address
		WHERE %s
		ORDER BY t.id ASC
		LIMIT ?
	`, srcTransferInTable, srcWatchTable, strings.Join(where, " AND "))
	args = append(args, cfg.BatchSize)

	rows, err := src.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, lastID, fmt.Errorf("query source transfer in records: %w", err)
	}
	defer rows.Close()

	var records []transferRow
	for rows.Next() {
		var r transferRow
		if err := rows.Scan(&r.ID, &r.TxHash, &r.BlockNumber, &r.BlockTime, &r.AssetCode,
			&r.ContractAddress, &r.WatchAddress, &r.FromAddress, &r.ToAddress,
			&r.Amount, &r.LogIndex, &r.Status, &r.CreatedAt); err != nil {
			return 0, lastID, fmt.Errorf("scan transfer row: %w", err)
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return 0, lastID, fmt.Errorf("iterate transfer rows: %w", err)
	}
	if len(records) == 0 {
		return 0, lastID, nil
	}

	tx, err := tgt.BeginTx(ctx, nil)
	if err != nil {
		return 0, lastID, fmt.Errorf("begin target tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, fmt.Sprintf(`
		INSERT INTO %s (
			id, tx_hash, block_number, block_time, asset_code, contract_address,
			watch_address, from_address, to_address, amount, log_index, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			block_number = VALUES(block_number),
			block_time = VALUES(block_time),
			asset_code = VALUES(asset_code),
			contract_address = VALUES(contract_address),
			watch_address = VALUES(watch_address),
			from_address = VALUES(from_address),
			to_address = VALUES(to_address),
			amount = VALUES(amount),
			log_index = VALUES(log_index),
			status = VALUES(status)
	`, tgtTransferInTable))
	if err != nil {
		return 0, lastID, fmt.Errorf("prepare transfer insert: %w", err)
	}
	defer stmt.Close()

	var maxID int64
	for _, r := range records {
		var contract any
		if r.ContractAddress.Valid {
			contract = r.ContractAddress.String
		}
		if _, err := stmt.ExecContext(ctx,
			r.ID, r.TxHash, r.BlockNumber, r.BlockTime, r.AssetCode, contract,
			r.WatchAddress, r.FromAddress, r.ToAddress, r.Amount, r.LogIndex, r.Status, r.CreatedAt,
		); err != nil {
			return 0, lastID, fmt.Errorf("insert transfer id=%d: %w", r.ID, err)
		}
		if r.ID > maxID {
			maxID = r.ID
		}
	}

	if err := saveCursor(ctx, tx, cursorTransferInKey, maxID); err != nil {
		return 0, lastID, fmt.Errorf("save transfer cursor: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, lastID, fmt.Errorf("commit target tx: %w", err)
	}
	return len(records), maxID, nil
}

func printStartupBanner(logger *log.Logger, cfg Config) {
	tagsBytes, _ := json.Marshal(cfg.MnemonicTags)
	assetCodesStr := "(any)"
	if len(cfg.AssetCodes) > 0 {
		assetCodesStr = strings.Join(cfg.AssetCodes, ",")
	}
	minAmountStr := "(none)"
	if cfg.MinAmount != "" {
		minAmountStr = cfg.MinAmount
	}
	sourceStr := cfg.Source
	if sourceStr == "" {
		sourceStr = "(any)"
	}
	pollStr := "single-shot"
	if cfg.PollIntervalSeconds > 0 {
		pollStr = fmt.Sprintf("%ds", cfg.PollIntervalSeconds)
	}

	width := 56
	line := func(label, value string) string {
		return fmt.Sprintf("│ %-22s│ %-30s│", label, truncateVisual(value, 30))
	}

	logger.Println(strings.Repeat("─", width))
	logger.Println(line("source_dsn", maskDSN(cfg.SourceDSN)))
	logger.Println(line("target_dsn", maskDSN(cfg.TargetDSN)))
	logger.Println(line("mnemonic_tags", string(tagsBytes)))
	logger.Println(line("asset_codes", assetCodesStr))
	logger.Println(line("min_amount", minAmountStr))
	logger.Println(line("source", sourceStr))
	logger.Println(line("batch_size", fmt.Sprintf("%d", cfg.BatchSize)))
	logger.Println(line("poll_interval", pollStr))
	logger.Println(strings.Repeat("─", width))
}

func truncateVisual(s string, maxVisual int) string {
	if maxVisual <= 0 {
		return ""
	}
	count := 0
	var b strings.Builder
	for _, r := range s {
		w := 1
		if r > 0x7F {
			w = 2
		}
		if count+w > maxVisual {
			b.WriteString("…")
			break
		}
		b.WriteRune(r)
		count += w
	}
	return b.String()
}

func maskDSN(dsn string) string {
	at := strings.LastIndex(dsn, "@")
	if at < 0 {
		return dsn
	}
	schemePart := dsn[at:]
	userPass := dsn[:at]
	if idx := strings.Index(userPass, ":"); idx >= 0 {
		user := userPass[:idx]
		return user + ":***" + schemePart
	}
	return userPass + schemePart
}
