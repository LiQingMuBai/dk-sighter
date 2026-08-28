-- Seed demo chart data: 2026-08-14 ~ 2026-08-16 (3 days)
-- energy_action_logs: ~22 rows/day, mix of 发能一次 (score=1) and 发能两次 (score=2), SUCCESS only
-- tron_activation_logs: 10 rows/day, SUCCESS only
-- bsc_gas_topup_logs: 12 rows/day, SUCCESS only

-- ---------------------------------------------------------------------------
-- DAY 1: 2026-08-14
-- ---------------------------------------------------------------------------

-- energy_action_logs (22 rows for 08-14, SUM(action_score) ~ 29)
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed14A01AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-001"}', NULL, '2026-08-14 08:12:03'),
('发能一次', 'TQSeed14A02AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-002"}', NULL, '2026-08-14 08:35:41'),
('发能两次', 'TQSeed14A03AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-003"}', NULL, '2026-08-14 09:01:17'),
('发能一次', 'TQSeed14A04AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-004"}', NULL, '2026-08-14 09:22:58'),
('发能一次', 'TQSeed14A05AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-005"}', NULL, '2026-08-14 09:48:33'),
('发能一次', 'TQSeed14A06AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-006"}', NULL, '2026-08-14 10:11:24'),
('发能两次', 'TQSeed14A07AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-007"}', NULL, '2026-08-14 10:38:09'),
('发能一次', 'TQSeed14A08AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-008"}', NULL, '2026-08-14 11:04:52'),
('发能一次', 'TQSeed14A09AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-009"}', NULL, '2026-08-14 11:29:40'),
('发能一次', 'TQSeed14A10AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-010"}', NULL, '2026-08-14 13:05:18'),
('发能两次', 'TQSeed14A11AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-011"}', NULL, '2026-08-14 13:32:05'),
('发能一次', 'TQSeed14A12AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-012"}', NULL, '2026-08-14 13:57:44'),
('发能一次', 'TQSeed14A13AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-013"}', NULL, '2026-08-14 14:21:33'),
('发能一次', 'TQSeed14A14AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-014"}', NULL, '2026-08-14 14:45:22'),
('发能两次', 'TQSeed14A15AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-015"}', NULL, '2026-08-14 15:09:11'),
('发能一次', 'TQSeed14A16AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-016"}', NULL, '2026-08-14 15:33:00'),
('发能一次', 'TQSeed14A17AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-017"}', NULL, '2026-08-14 15:58:48'),
('发能一次', 'TQSeed14A18AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-018"}', NULL, '2026-08-14 16:24:37'),
('发能两次', 'TQSeed14A19AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-019"}', NULL, '2026-08-14 16:49:26'),
('发能一次', 'TQSeed14A20AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-020"}', NULL, '2026-08-14 17:15:15'),
('发能一次', 'TQSeed14A21AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-021"}', NULL, '2026-08-14 17:41:03'),
('发能一次', 'TQSeed14A22AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E14-022"}', NULL, '2026-08-14 18:06:52');

-- tron_activation_logs (10 rows for 08-14)
INSERT INTO tron_activation_logs (job_id, address_base58, from_address_base58, amount_sun, txid, status, error_message, created_at) VALUES
('demo-0814', 'TQSeed14B01AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000001', 'SUCCESS', NULL, '2026-08-14 08:15:20'),
('demo-0814', 'TQSeed14B02AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000002', 'SUCCESS', NULL, '2026-08-14 08:41:33'),
('demo-0814', 'TQSeed14B03AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000003', 'SUCCESS', NULL, '2026-08-14 09:08:47'),
('demo-0814', 'TQSeed14B04AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000004', 'SUCCESS', NULL, '2026-08-14 09:34:01'),
('demo-0814', 'TQSeed14B05AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000005', 'SUCCESS', NULL, '2026-08-14 10:17:15'),
('demo-0814', 'TQSeed14B06AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000006', 'SUCCESS', NULL, '2026-08-14 11:22:28'),
('demo-0814', 'TQSeed14B07AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000007', 'SUCCESS', NULL, '2026-08-14 13:40:42'),
('demo-0814', 'TQSeed14B08AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000008', 'SUCCESS', NULL, '2026-08-14 14:55:56'),
('demo-0814', 'TQSeed14B09AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000009', 'SUCCESS', NULL, '2026-08-14 16:10:10'),
('demo-0814', 'TQSeed14B10AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x14a1000000000000000000000000000000000000000000000000000000000010', 'SUCCESS', NULL, '2026-08-14 17:28:23');

-- bsc_gas_topup_logs (12 rows for 08-14)
INSERT INTO bsc_gas_topup_logs (address, from_address, amount_bnb, current_bnb, current_usdt, tx_hash, key_source, status, response_body, error_message, created_at) VALUES
('0xseed14c01aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '12.50', '0xbsc1400000000000000000000000000000000000000000000000000000000001', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_01"}', NULL, '2026-08-14 08:20:11'),
('0xseed14c02aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '25.10', '0xbsc1400000000000000000000000000000000000000000000000000000000002', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_02"}', NULL, '2026-08-14 08:50:29'),
('0xseed14c03aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '10.05', '0xbsc1400000000000000000000000000000000000000000000000000000000003', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_03"}', NULL, '2026-08-14 09:15:44'),
('0xseed14c04aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '18.22', '0xbsc1400000000000000000000000000000000000000000000000000000000004', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_04"}', NULL, '2026-08-14 09:44:58'),
('0xseed14c05aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '30.00', '0xbsc1400000000000000000000000000000000000000000000000000000000005', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_05"}', NULL, '2026-08-14 10:26:13'),
('0xseed14c06aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '15.50', '0xbsc1400000000000000000000000000000000000000000000000000000000006', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_06"}', NULL, '2026-08-14 11:18:27'),
('0xseed14c07aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '22.11', '0xbsc1400000000000000000000000000000000000000000000000000000000007', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_07"}', NULL, '2026-08-14 13:11:41'),
('0xseed14c08aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '41.60', '0xbsc1400000000000000000000000000000000000000000000000000000000008', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_08"}', NULL, '2026-08-14 14:02:55'),
('0xseed14c09aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '11.11', '0xbsc1400000000000000000000000000000000000000000000000000000000009', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_09"}', NULL, '2026-08-14 15:17:10'),
('0xseed14c10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '16.88', '0xbsc1400000000000000000000000000000000000000000000000000000000010', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_10"}', NULL, '2026-08-14 16:05:24'),
('0xseed14c11aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '29.99', '0xbsc1400000000000000000000000000000000000000000000000000000000011', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_11"}', NULL, '2026-08-14 17:02:38'),
('0xseed14c12aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '35.75', '0xbsc1400000000000000000000000000000000000000000000000000000000012', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0814_12"}', NULL, '2026-08-14 17:50:52');

-- ---------------------------------------------------------------------------
-- DAY 2: 2026-08-15
-- ---------------------------------------------------------------------------

-- energy_action_logs (23 rows for 08-15, SUM(action_score) ~ 30)
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed15A01AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-001"}', NULL, '2026-08-15 08:03:14'),
('发能两次', 'TQSeed15A02AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-002"}', NULL, '2026-08-15 08:27:29'),
('发能一次', 'TQSeed15A03AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-003"}', NULL, '2026-08-15 08:51:44'),
('发能一次', 'TQSeed15A04AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-004"}', NULL, '2026-08-15 09:14:58'),
('发能一次', 'TQSeed15A05AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-005"}', NULL, '2026-08-15 09:38:13'),
('发能两次', 'TQSeed15A06AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-006"}', NULL, '2026-08-15 10:01:27'),
('发能一次', 'TQSeed15A07AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-007"}', NULL, '2026-08-15 10:24:42'),
('发能一次', 'TQSeed15A08AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-008"}', NULL, '2026-08-15 10:49:57'),
('发能一次', 'TQSeed15A09AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-009"}', NULL, '2026-08-15 11:13:11'),
('发能两次', 'TQSeed15A10AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-010"}', NULL, '2026-08-15 11:36:26'),
('发能一次', 'TQSeed15A11AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-011"}', NULL, '2026-08-15 13:08:40'),
('发能一次', 'TQSeed15A12AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-012"}', NULL, '2026-08-15 13:31:55'),
('发能一次', 'TQSeed15A13AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-013"}', NULL, '2026-08-15 13:55:09'),
('发能两次', 'TQSeed15A14AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-014"}', NULL, '2026-08-15 14:18:24'),
('发能一次', 'TQSeed15A15AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-015"}', NULL, '2026-08-15 14:42:38'),
('发能一次', 'TQSeed15A16AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-016"}', NULL, '2026-08-15 15:05:53'),
('发能一次', 'TQSeed15A17AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-017"}', NULL, '2026-08-15 15:29:07'),
('发能两次', 'TQSeed15A18AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-018"}', NULL, '2026-08-15 15:52:22'),
('发能一次', 'TQSeed15A19AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-019"}', NULL, '2026-08-15 16:16:36'),
('发能一次', 'TQSeed15A20AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-020"}', NULL, '2026-08-15 16:39:51'),
('发能一次', 'TQSeed15A21AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-021"}', NULL, '2026-08-15 17:03:05'),
('发能两次', 'TQSeed15A22AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-022"}', NULL, '2026-08-15 17:26:20'),
('发能一次', 'TQSeed15A23AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E15-023"}', NULL, '2026-08-15 17:50:34');

-- tron_activation_logs (10 rows for 08-15)
INSERT INTO tron_activation_logs (job_id, address_base58, from_address_base58, amount_sun, txid, status, error_message, created_at) VALUES
('demo-0815', 'TQSeed15B01AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000001', 'SUCCESS', NULL, '2026-08-15 08:10:08'),
('demo-0815', 'TQSeed15B02AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000002', 'SUCCESS', NULL, '2026-08-15 08:45:22'),
('demo-0815', 'TQSeed15B03AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000003', 'SUCCESS', NULL, '2026-08-15 09:21:36'),
('demo-0815', 'TQSeed15B04AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000004', 'SUCCESS', NULL, '2026-08-15 10:08:50'),
('demo-0815', 'TQSeed15B05AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000005', 'SUCCESS', NULL, '2026-08-15 11:15:04'),
('demo-0815', 'TQSeed15B06AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000006', 'SUCCESS', NULL, '2026-08-15 12:28:18'),
('demo-0815', 'TQSeed15B07AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000007', 'SUCCESS', NULL, '2026-08-15 13:44:32'),
('demo-0815', 'TQSeed15B08AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000008', 'SUCCESS', NULL, '2026-08-15 15:02:46'),
('demo-0815', 'TQSeed15B09AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000009', 'SUCCESS', NULL, '2026-08-15 16:18:59'),
('demo-0815', 'TQSeed15B10AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x15a1000000000000000000000000000000000000000000000000000000000010', 'SUCCESS', NULL, '2026-08-15 17:35:13');

-- bsc_gas_topup_logs (12 rows for 08-15)
INSERT INTO bsc_gas_topup_logs (address, from_address, amount_bnb, current_bnb, current_usdt, tx_hash, key_source, status, response_body, error_message, created_at) VALUES
('0xseed15c01aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '10.12', '0xbsc1500000000000000000000000000000000000000000000000000000000001', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_01"}', NULL, '2026-08-15 08:18:06'),
('0xseed15c02aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '24.30', '0xbsc15000000000000000000000000000000000000000000000000000000000002', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_02"}', NULL, '2026-08-15 08:56:21'),
('0xseed15c03aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '14.80', '0xbsc15000000000000000000000000000000000000000000000000000000000003', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_03"}', NULL, '2026-08-15 09:32:35'),
('0xseed15c04aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '38.00', '0xbsc15000000000000000000000000000000000000000000000000000000000004', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_04"}', NULL, '2026-08-15 10:18:49'),
('0xseed15c05aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '12.50', '0xbsc15000000000000000000000000000000000000000000000000000000000005', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_05"}', NULL, '2026-08-15 11:07:03'),
('0xseed15c06aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '21.17', '0xbsc15000000000000000000000000000000000000000000000000000000000006', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_06"}', NULL, '2026-08-15 12:03:17'),
('0xseed15c07aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '15.66', '0xbsc15000000000000000000000000000000000000000000000000000000000007', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_07"}', NULL, '2026-08-15 13:22:31'),
('0xseed15c08aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '33.44', '0xbsc15000000000000000000000000000000000000000000000000000000000008', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_08"}', NULL, '2026-08-15 14:38:45'),
('0xseed15c09aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '10.01', '0xbsc15000000000000000000000000000000000000000000000000000000000009', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_09"}', NULL, '2026-08-15 15:54:59'),
('0xseed15c10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '17.90', '0xbsc15000000000000000000000000000000000000000000000000000000000010', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_10"}', NULL, '2026-08-15 16:42:13'),
('0xseed15c11aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '40.50', '0xbsc15000000000000000000000000000000000000000000000000000000000011', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_11"}', NULL, '2026-08-15 17:18:27'),
('0xseed15c12aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '28.75', '0xbsc15000000000000000000000000000000000000000000000000000000000012', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0815_12"}', NULL, '2026-08-15 17:58:41');

-- ---------------------------------------------------------------------------
-- DAY 3: 2026-08-16 (昨天)
-- ---------------------------------------------------------------------------

-- energy_action_logs (24 rows for 08-16, SUM(action_score) ~ 31)
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed16A01AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-001"}', NULL, '2026-08-16 08:05:11'),
('发能一次', 'TQSeed16A02AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-002"}', NULL, '2026-08-16 08:28:26'),
('发能两次', 'TQSeed16A03AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-003"}', NULL, '2026-08-16 08:51:40'),
('发能一次', 'TQSeed16A04AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-004"}', NULL, '2026-08-16 09:14:55'),
('发能一次', 'TQSeed16A05AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-005"}', NULL, '2026-08-16 09:38:09'),
('发能两次', 'TQSeed16A06AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-006"}', NULL, '2026-08-16 10:01:23'),
('发能一次', 'TQSeed16A07AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-007"}', NULL, '2026-08-16 10:24:38'),
('发能一次', 'TQSeed16A08AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-008"}', NULL, '2026-08-16 10:47:52'),
('发能两次', 'TQSeed16A09AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-009"}', NULL, '2026-08-16 11:11:07'),
('发能一次', 'TQSeed16A10AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-010"}', NULL, '2026-08-16 11:34:21'),
('发能一次', 'TQSeed16A11AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-011"}', NULL, '2026-08-16 13:06:35'),
('发能两次', 'TQSeed16A12AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-012"}', NULL, '2026-08-16 13:29:50'),
('发能一次', 'TQSeed16A13AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-013"}', NULL, '2026-08-16 13:53:04'),
('发能一次', 'TQSeed16A14AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-014"}', NULL, '2026-08-16 14:16:19'),
('发能两次', 'TQSeed16A15AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-015"}', NULL, '2026-08-16 14:40:33'),
('发能一次', 'TQSeed16A16AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-016"}', NULL, '2026-08-16 15:03:47'),
('发能一次', 'TQSeed16A17AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-017"}', NULL, '2026-08-16 15:27:02'),
('发能一次', 'TQSeed16A18AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-018"}', NULL, '2026-08-16 15:50:16'),
('发能两次', 'TQSeed16A19AAAAAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-019"}', NULL, '2026-08-16 16:13:30'),
('发能一次', 'TQSeed16A20AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-020"}', NULL, '2026-08-16 16:37:45'),
('发能一次', 'TQSeed16A21AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-021"}', NULL, '2026-08-16 16:59:59'),
('发能一次', 'TQSeed16A22AAAAAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-022"}', NULL, '2026-08-16 17:23:14'),
('发能两次', 'TQSeed16A23AAAAAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-023"}', NULL, '2026-08-16 17:46:28'),
('发能一次', 'TQSeed16A24AAAAAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E16-024"}', NULL, '2026-08-16 18:09:42');

-- tron_activation_logs (10 rows for 08-16)
INSERT INTO tron_activation_logs (job_id, address_base58, from_address_base58, amount_sun, txid, status, error_message, created_at) VALUES
('demo-0816', 'TQSeed16B01AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000001', 'SUCCESS', NULL, '2026-08-16 08:12:00'),
('demo-0816', 'TQSeed16B02AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000002', 'SUCCESS', NULL, '2026-08-16 08:49:15'),
('demo-0816', 'TQSeed16B03AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000003', 'SUCCESS', NULL, '2026-08-16 09:25:29'),
('demo-0816', 'TQSeed16B04AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000004', 'SUCCESS', NULL, '2026-08-16 10:11:43'),
('demo-0816', 'TQSeed16B05AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000005', 'SUCCESS', NULL, '2026-08-16 11:17:57'),
('demo-0816', 'TQSeed16B06AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000006', 'SUCCESS', NULL, '2026-08-16 12:30:11'),
('demo-0816', 'TQSeed16B07AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000007', 'SUCCESS', NULL, '2026-08-16 13:47:25'),
('demo-0816', 'TQSeed16B08AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000008', 'SUCCESS', NULL, '2026-08-16 15:05:39'),
('demo-0816', 'TQSeed16B09AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000009', 'SUCCESS', NULL, '2026-08-16 16:21:53'),
('demo-0816', 'TQSeed16B10AAAAAAAAAAAAAAAAAAAAAA', 'TFundFromAddr0000000000000000001', 1000000, '0x16a1000000000000000000000000000000000000000000000000000000000010', 'SUCCESS', NULL, '2026-08-16 17:38:07');

-- bsc_gas_topup_logs (12 rows for 08-16)
INSERT INTO bsc_gas_topup_logs (address, from_address, amount_bnb, current_bnb, current_usdt, tx_hash, key_source, status, response_body, error_message, created_at) VALUES
('0xseed16c01aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '11.99', '0xbsc1600000000000000000000000000000000000000000000000000000000001', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_01"}', NULL, '2026-08-16 08:15:03'),
('0xseed16c02aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '23.45', '0xbsc16000000000000000000000000000000000000000000000000000000000002', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_02"}', NULL, '2026-08-16 08:53:18'),
('0xseed16c03aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '13.80', '0xbsc16000000000000000000000000000000000000000000000000000000000003', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_03"}', NULL, '2026-08-16 09:29:32'),
('0xseed16c04aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '12.00', '0xbsc16000000000000000000000000000000000000000000000000000000000004', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_04"}', NULL, '2026-08-16 10:15:46'),
('0xseed16c05aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '39.50', '0xbsc16000000000000000000000000000000000000000000000000000000000005', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_05"}', NULL, '2026-08-16 11:04:00'),
('0xseed16c06aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '20.22', '0xbsc16000000000000000000000000000000000000000000000000000000000006', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_06"}', NULL, '2026-08-16 12:00:14'),
('0xseed16c07aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '16.05', '0xbsc16000000000000000000000000000000000000000000000000000000000007', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_07"}', NULL, '2026-08-16 13:19:28'),
('0xseed16c08aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0003', '32.10', '0xbsc16000000000000000000000000000000000000000000000000000000000008', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_08"}', NULL, '2026-08-16 14:35:42'),
('0xseed16c09aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0000', '10.50', '0xbsc16000000000000000000000000000000000000000000000000000000000009', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_09"}', NULL, '2026-08-16 15:51:56'),
('0xseed16c10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0002', '19.05', '0xbsc16000000000000000000000000000000000000000000000000000000000010', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_10"}', NULL, '2026-08-16 16:39:10'),
('0xseed16c11aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0001', '27.80', '0xbsc16000000000000000000000000000000000000000000000000000000000011', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_11"}', NULL, '2026-08-16 17:15:24'),
('0xseed16c12aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0xgasfundaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '0.001000000000000000', '0.0004', '42.00', '0xbsc16000000000000000000000000000000000000000000000000000000000012', 'hd_sweep', 'SUCCESS', '{"kind":"seed_0816_12"}', NULL, '2026-08-16 17:55:38');
