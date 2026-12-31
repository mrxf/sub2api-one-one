-- Benchmark Gallery: scheduled visual/HTML/SVG capability monitoring (e.g. Pelican test)
-- Independent from scheduled_test_plans (connectivity probe).

CREATE TABLE IF NOT EXISTS benchmark_tasks (
    id              BIGSERIAL    PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    account_id      BIGINT       NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    account_alias   VARCHAR(128) NOT NULL,
    model_id        VARCHAR(128) NOT NULL,
    reasoning_effort VARCHAR(32) NOT NULL DEFAULT '',
    prompt          TEXT         NOT NULL,
    output_type     VARCHAR(16)  NOT NULL DEFAULT 'auto',
    cron_expression VARCHAR(64)  NOT NULL DEFAULT '0 */8 * * *',
    enabled         BOOLEAN      NOT NULL DEFAULT TRUE,
    is_public       BOOLEAN      NOT NULL DEFAULT TRUE,
    max_results     INT          NOT NULL DEFAULT 30,
    sort_order      INT          NOT NULL DEFAULT 0,
    last_run_at     TIMESTAMPTZ,
    next_run_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_benchmark_tasks_due
    ON benchmark_tasks (enabled, next_run_at)
    WHERE enabled = TRUE;

CREATE INDEX IF NOT EXISTS idx_benchmark_tasks_public
    ON benchmark_tasks (is_public, sort_order, id DESC)
    WHERE is_public = TRUE;

CREATE INDEX IF NOT EXISTS idx_benchmark_tasks_account_id
    ON benchmark_tasks (account_id);

CREATE TABLE IF NOT EXISTS benchmark_results (
    id                BIGSERIAL    PRIMARY KEY,
    task_id           BIGINT       NOT NULL REFERENCES benchmark_tasks(id) ON DELETE CASCADE,
    status            VARCHAR(16)  NOT NULL,
    response_text     TEXT         NOT NULL DEFAULT '',
    rendered_html     TEXT         NOT NULL DEFAULT '',
    artifact_kind     VARCHAR(16)  NOT NULL DEFAULT 'text',
    artifact_bytes    INT          NOT NULL DEFAULT 0,
    actual_model      VARCHAR(128) NOT NULL DEFAULT '',
    input_tokens      INT          NOT NULL DEFAULT 0,
    output_tokens     INT          NOT NULL DEFAULT 0,
    reasoning_tokens  INT          NOT NULL DEFAULT 0,
    error_message     TEXT         NOT NULL DEFAULT '',
    latency_ms        BIGINT       NOT NULL DEFAULT 0,
    started_at        TIMESTAMPTZ  NOT NULL,
    finished_at       TIMESTAMPTZ  NOT NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_benchmark_results_task_created
    ON benchmark_results (task_id, created_at DESC);
