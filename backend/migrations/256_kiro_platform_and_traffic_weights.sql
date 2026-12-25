-- Kiro 平台支持、多平台混用分组流量占用比例权重与 Kiro Credit 计量日志字段。
-- 所有语句保持幂等（ADD COLUMN IF NOT EXISTS / ON CONFLICT DO NOTHING）。
-- 注意：不添加或恢复 user_platform_quotas / composite_model_routes 的平台 CHECK 约束
-- （平台校验统一由 internal/domain/platforms.go 清单驱动，见 migration 242）。

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS platform_traffic_weights JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS kiro_cache_emulation_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS kiro_auto_sticky_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS kiro_sticky_session_ttl_seconds INTEGER NOT NULL DEFAULT 3600,
    ADD COLUMN IF NOT EXISTS kiro_cache_emulation_ratio DECIMAL(5,4) NOT NULL DEFAULT 1.0000,
    ADD COLUMN IF NOT EXISTS kiro_cache_emulation_mode VARCHAR(16) NOT NULL DEFAULT 'uniform',
    ADD COLUMN IF NOT EXISTS kiro_cache_creation_emulation_ratio DECIMAL(5,4) NOT NULL DEFAULT 1.0000,
    ADD COLUMN IF NOT EXISTS kiro_cache_read_emulation_ratio DECIMAL(5,4) NOT NULL DEFAULT 1.0000,
    ADD COLUMN IF NOT EXISTS kiro_endpoint_mode VARCHAR(8) NOT NULL DEFAULT 'krs';

ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS kiro_credits DECIMAL(20,8),
    ADD COLUMN IF NOT EXISTS kiro_billing_meta JSONB;

INSERT INTO settings (key, value, updated_at)
VALUES ('gateway_kiro_tokenizer', 'official', NOW())
ON CONFLICT (key) DO NOTHING;
