-- Seed demo energy action log data: 2026-08-17 ~ 2026-08-23
-- NOTE: 2026-08-16 already seeded in 014_seed_chart_demo_20260814_20260816.sql, so we only append new days.
--
-- Rule (matches 014 style):
--   action_name = 发能一次  -> energy_amount=65000, action_score=1
--   action_name = 发能两次  -> energy_amount=130000, action_score=2
--   provider alternates trxfee / catfee
--   address_base58: TQSeed<MMDD>A<NN>AAAAAAAAAAAAAAAAAA (padded, unique per row)
--   out_trade_no:   E<MMDD>-<NNN> (NNN starts after any existing suffix for the day;
--                   for 08-17..08-23 NNN just starts at 101 to avoid any overlap with prior runs)
--   status=SUCCESS; created_at spread roughly 08:00~18:30 local (Asia/Shanghai pattern)

-- DAY 08-17 (Monday): 18 rows -> expected sum(action_score) = 18 + count(twice)=~24
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0817A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-101"}', NULL, '2026-08-17 08:06:22'),
('发能一次', 'TQSeed0817A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-102"}', NULL, '2026-08-17 08:29:14'),
('发能两次', 'TQSeed0817A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-103"}', NULL, '2026-08-17 08:52:08'),
('发能一次', 'TQSeed0817A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-104"}', NULL, '2026-08-17 09:15:03'),
('发能一次', 'TQSeed0817A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-105"}', NULL, '2026-08-17 09:38:17'),
('发能两次', 'TQSeed0817A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-106"}', NULL, '2026-08-17 10:01:02'),
('发能一次', 'TQSeed0817A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-107"}', NULL, '2026-08-17 10:24:41'),
('发能一次', 'TQSeed0817A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-108"}', NULL, '2026-08-17 10:47:55'),
('发能一次', 'TQSeed0817A09AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-109"}', NULL, '2026-08-17 11:10:18'),
('发能两次', 'TQSeed0817A10AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-110"}', NULL, '2026-08-17 11:33:33'),
('发能一次', 'TQSeed0817A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-111"}', NULL, '2026-08-17 13:04:07'),
('发能一次', 'TQSeed0817A12AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-112"}', NULL, '2026-08-17 13:27:42'),
('发能两次', 'TQSeed0817A13AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-113"}', NULL, '2026-08-17 13:50:56'),
('发能一次', 'TQSeed0817A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-114"}', NULL, '2026-08-17 14:14:11'),
('发能一次', 'TQSeed0817A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-115"}', NULL, '2026-08-17 14:37:25'),
('发能一次', 'TQSeed0817A16AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-116"}', NULL, '2026-08-17 15:00:39'),
('发能两次', 'TQSeed0817A17AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-117"}', NULL, '2026-08-17 15:23:54'),
('发能一次', 'TQSeed0817A18AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0817-118"}', NULL, '2026-08-17 15:47:08');

-- DAY 08-18 (Tuesday): 16 rows -> sum_score ~ 16+5=21
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0818A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-101"}', NULL, '2026-08-18 08:02:18'),
('发能一次', 'TQSeed0818A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-102"}', NULL, '2026-08-18 08:25:37'),
('发能两次', 'TQSeed0818A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-103"}', NULL, '2026-08-18 08:48:55'),
('发能一次', 'TQSeed0818A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-104"}', NULL, '2026-08-18 09:12:13'),
('发能一次', 'TQSeed0818A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-105"}', NULL, '2026-08-18 09:35:32'),
('发能两次', 'TQSeed0818A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-106"}', NULL, '2026-08-18 09:58:50'),
('发能一次', 'TQSeed0818A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-107"}', NULL, '2026-08-18 10:22:08'),
('发能一次', 'TQSeed0818A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-108"}', NULL, '2026-08-18 10:45:27'),
('发能两次', 'TQSeed0818A09AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-109"}', NULL, '2026-08-18 11:08:45'),
('发能一次', 'TQSeed0818A10AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-110"}', NULL, '2026-08-18 11:32:03'),
('发能一次', 'TQSeed0818A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-111"}', NULL, '2026-08-18 13:01:37'),
('发能一次', 'TQSeed0818A12AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-112"}', NULL, '2026-08-18 13:24:55'),
('发能两次', 'TQSeed0818A13AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-113"}', NULL, '2026-08-18 13:48:14'),
('发能一次', 'TQSeed0818A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-114"}', NULL, '2026-08-18 14:11:32'),
('发能一次', 'TQSeed0818A15AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-115"}', NULL, '2026-08-18 14:34:50'),
('发能一次', 'TQSeed0818A16AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0818-116"}', NULL, '2026-08-18 14:58:09');

-- DAY 08-19 (Wednesday): 17 rows -> sum_score ~ 17+6=23
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0819A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-101"}', NULL, '2026-08-19 08:04:41'),
('发能两次', 'TQSeed0819A02AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-102"}', NULL, '2026-08-19 08:27:58'),
('发能一次', 'TQSeed0819A03AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-103"}', NULL, '2026-08-19 08:51:16'),
('发能一次', 'TQSeed0819A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-104"}', NULL, '2026-08-19 09:14:34'),
('发能一次', 'TQSeed0819A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-105"}', NULL, '2026-08-19 09:37:52'),
('发能两次', 'TQSeed0819A06AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-106"}', NULL, '2026-08-19 10:01:09'),
('发能一次', 'TQSeed0819A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-107"}', NULL, '2026-08-19 10:24:27'),
('发能一次', 'TQSeed0819A08AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-108"}', NULL, '2026-08-19 10:47:45'),
('发能两次', 'TQSeed0819A09AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-109"}', NULL, '2026-08-19 11:11:03'),
('发能一次', 'TQSeed0819A10AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-110"}', NULL, '2026-08-19 11:34:20'),
('发能两次', 'TQSeed0819A11AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-111"}', NULL, '2026-08-19 13:02:44'),
('发能一次', 'TQSeed0819A12AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-112"}', NULL, '2026-08-19 13:26:02'),
('发能一次', 'TQSeed0819A13AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-113"}', NULL, '2026-08-19 13:49:20'),
('发能一次', 'TQSeed0819A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-114"}', NULL, '2026-08-19 14:12:37'),
('发能一次', 'TQSeed0819A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-115"}', NULL, '2026-08-19 14:35:55'),
('发能两次', 'TQSeed0819A16AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-116"}', NULL, '2026-08-19 14:59:13'),
('发能一次', 'TQSeed0819A17AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0819-117"}', NULL, '2026-08-19 15:22:31');

-- DAY 08-20 (Thursday): 19 rows -> sum_score ~ 19+6=25
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0820A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-101"}', NULL, '2026-08-20 08:05:03'),
('发能一次', 'TQSeed0820A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-102"}', NULL, '2026-08-20 08:28:14'),
('发能两次', 'TQSeed0820A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-103"}', NULL, '2026-08-20 08:51:25'),
('发能一次', 'TQSeed0820A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-104"}', NULL, '2026-08-20 09:14:37'),
('发能一次', 'TQSeed0820A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-105"}', NULL, '2026-08-20 09:37:48'),
('发能两次', 'TQSeed0820A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-106"}', NULL, '2026-08-20 10:00:59'),
('发能一次', 'TQSeed0820A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-107"}', NULL, '2026-08-20 10:24:10'),
('发能一次', 'TQSeed0820A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-108"}', NULL, '2026-08-20 10:47:22'),
('发能两次', 'TQSeed0820A09AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-109"}', NULL, '2026-08-20 11:10:33'),
('发能一次', 'TQSeed0820A10AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-110"}', NULL, '2026-08-20 11:33:44'),
('发能一次', 'TQSeed0820A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-111"}', NULL, '2026-08-20 13:05:58'),
('发能两次', 'TQSeed0820A12AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-112"}', NULL, '2026-08-20 13:29:10'),
('发能一次', 'TQSeed0820A13AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-113"}', NULL, '2026-08-20 13:52:21'),
('发能一次', 'TQSeed0820A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-114"}', NULL, '2026-08-20 14:15:32'),
('发能一次', 'TQSeed0820A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-115"}', NULL, '2026-08-20 14:38:44'),
('发能两次', 'TQSeed0820A16AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-116"}', NULL, '2026-08-20 15:01:55'),
('发能一次', 'TQSeed0820A17AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-117"}', NULL, '2026-08-20 15:25:06'),
('发能一次', 'TQSeed0820A18AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-118"}', NULL, '2026-08-20 15:48:17'),
('发能一次', 'TQSeed0820A19AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0820-119"}', NULL, '2026-08-20 16:11:29');

-- DAY 08-21 (Friday): 15 rows -> sum_score ~ 15+4=19
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0821A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-101"}', NULL, '2026-08-21 08:03:17'),
('发能一次', 'TQSeed0821A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-102"}', NULL, '2026-08-21 08:26:05'),
('发能两次', 'TQSeed0821A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-103"}', NULL, '2026-08-21 08:48:54'),
('发能一次', 'TQSeed0821A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-104"}', NULL, '2026-08-21 09:11:42'),
('发能一次', 'TQSeed0821A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-105"}', NULL, '2026-08-21 09:34:31'),
('发能两次', 'TQSeed0821A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-106"}', NULL, '2026-08-21 09:57:19'),
('发能一次', 'TQSeed0821A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-107"}', NULL, '2026-08-21 10:20:08'),
('发能一次', 'TQSeed0821A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-108"}', NULL, '2026-08-21 10:42:56'),
('发能一次', 'TQSeed0821A09AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-109"}', NULL, '2026-08-21 11:05:45'),
('发能两次', 'TQSeed0821A10AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-110"}', NULL, '2026-08-21 11:28:33'),
('发能一次', 'TQSeed0821A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-111"}', NULL, '2026-08-21 13:03:22'),
('发能一次', 'TQSeed0821A12AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-112"}', NULL, '2026-08-21 13:26:10'),
('发能一次', 'TQSeed0821A13AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-113"}', NULL, '2026-08-21 13:48:59'),
('发能一次', 'TQSeed0821A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-114"}', NULL, '2026-08-21 14:11:47'),
('发能一次', 'TQSeed0821A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0821-115"}', NULL, '2026-08-21 14:34:36');

-- DAY 08-22 (Saturday): 17 rows -> sum_score ~ 17+5=22
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0822A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-101"}', NULL, '2026-08-22 08:07:12'),
('发能一次', 'TQSeed0822A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-102"}', NULL, '2026-08-22 08:30:05'),
('发能两次', 'TQSeed0822A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-103"}', NULL, '2026-08-22 08:52:59'),
('发能一次', 'TQSeed0822A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-104"}', NULL, '2026-08-22 09:15:52'),
('发能一次', 'TQSeed0822A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-105"}', NULL, '2026-08-22 09:38:46'),
('发能两次', 'TQSeed0822A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-106"}', NULL, '2026-08-22 10:01:39'),
('发能一次', 'TQSeed0822A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-107"}', NULL, '2026-08-22 10:24:33'),
('发能一次', 'TQSeed0822A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-108"}', NULL, '2026-08-22 10:47:26'),
('发能两次', 'TQSeed0822A09AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-109"}', NULL, '2026-08-22 11:10:20'),
('发能一次', 'TQSeed0822A10AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-110"}', NULL, '2026-08-22 11:33:13'),
('发能一次', 'TQSeed0822A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-111"}', NULL, '2026-08-22 13:05:47'),
('发能两次', 'TQSeed0822A12AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-112"}', NULL, '2026-08-22 13:28:40'),
('发能一次', 'TQSeed0822A13AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-113"}', NULL, '2026-08-22 13:51:34'),
('发能一次', 'TQSeed0822A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-114"}', NULL, '2026-08-22 14:14:27'),
('发能一次', 'TQSeed0822A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-115"}', NULL, '2026-08-22 14:37:21'),
('发能一次', 'TQSeed0822A16AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-116"}', NULL, '2026-08-22 15:00:14'),
('发能两次', 'TQSeed0822A17AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0822-117"}', NULL, '2026-08-22 15:23:08');

-- DAY 08-23 (Sunday, today, partial: still 15 rows so far):
INSERT INTO energy_action_logs (action_name, address_base58, provider, energy_amount, action_score, status, response_body, error_message, created_at) VALUES
('发能一次', 'TQSeed0823A01AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-101"}', NULL, '2026-08-23 08:02:21'),
('发能一次', 'TQSeed0823A02AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-102"}', NULL, '2026-08-23 08:25:34'),
('发能两次', 'TQSeed0823A03AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-103"}', NULL, '2026-08-23 08:48:47'),
('发能一次', 'TQSeed0823A04AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-104"}', NULL, '2026-08-23 09:12:00'),
('发能一次', 'TQSeed0823A05AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-105"}', NULL, '2026-08-23 09:35:13'),
('发能两次', 'TQSeed0823A06AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-106"}', NULL, '2026-08-23 09:58:26'),
('发能一次', 'TQSeed0823A07AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-107"}', NULL, '2026-08-23 10:21:39'),
('发能一次', 'TQSeed0823A08AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-108"}', NULL, '2026-08-23 10:44:52'),
('发能两次', 'TQSeed0823A09AAAAAAAAAAAAAAAAAAA', 'trxfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-109"}', NULL, '2026-08-23 11:08:05'),
('发能一次', 'TQSeed0823A10AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-110"}', NULL, '2026-08-23 11:31:18'),
('发能一次', 'TQSeed0823A11AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-111"}', NULL, '2026-08-23 13:02:50'),
('发能一次', 'TQSeed0823A12AAAAAAAAAAAAAAAAAAA', 'catfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-112"}', NULL, '2026-08-23 13:26:03'),
('发能两次', 'TQSeed0823A13AAAAAAAAAAAAAAAAAAA', 'catfee', 130000, 2, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-113"}', NULL, '2026-08-23 13:49:16'),
('发能一次', 'TQSeed0823A14AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-114"}', NULL, '2026-08-23 14:12:29'),
('发能一次', 'TQSeed0823A15AAAAAAAAAAAAAAAAAAA', 'trxfee',  65000, 1, 'SUCCESS', '{"code":0,"msg":"ok","out_trade_no":"E0823-115"}', NULL, '2026-08-23 14:35:42');
