-- 全模型大会员（Composite 托管订阅）差异化消耗权重、高危平台专项占比上限与分平台用量追踪
-- groups.quota_weights: 按平台/模型模式叠加的消耗权重倍率数组（JSONB）
-- groups.platform_sub_limits: 按平台家族设置的窗口占比硬上限（JSONB，比例 ∈ (0, 1]）
-- user_subscriptions.platform_usage: 订阅在各平台家族上的 5h/日/周/月累计用量（JSONB）

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS quota_weights JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS platform_sub_limits JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE user_subscriptions
    ADD COLUMN IF NOT EXISTS platform_usage JSONB NOT NULL DEFAULT '{}'::jsonb;
