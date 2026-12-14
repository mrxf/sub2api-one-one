-- 托管席位 5 小时滚动窗口限额与隐藏 USD 展示开关
-- groups.five_hour_limit_usd: 分组级 5 小时滚动窗口限额（USD，NULL 表示不限制）
-- groups.hide_usd_quota: 是否对用户侧隐藏底层 USD 额度，仅展示百分比与重置倒计时
-- user_subscriptions.five_hour_window_start: 5 小时窗口起点（首次有效请求精确激活，到期后由下次请求重新计时）
-- user_subscriptions.five_hour_usage_usd: 当前 5 小时窗口累计用量（USD）

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS five_hour_limit_usd DECIMAL(20, 8) DEFAULT NULL,
    ADD COLUMN IF NOT EXISTS hide_usd_quota BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE user_subscriptions
    ADD COLUMN IF NOT EXISTS five_hour_window_start TIMESTAMPTZ DEFAULT NULL,
    ADD COLUMN IF NOT EXISTS five_hour_usage_usd DECIMAL(20, 10) NOT NULL DEFAULT 0;
