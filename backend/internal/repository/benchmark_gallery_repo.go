package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// --- Benchmark Task Repository ---

type benchmarkTaskRepository struct {
	db *sql.DB
}

func NewBenchmarkTaskRepository(db *sql.DB) service.BenchmarkTaskRepository {
	return &benchmarkTaskRepository{db: db}
}

const benchmarkTaskSelectCols = `
	t.id, t.name, t.account_id, COALESCE(a.name, ''), COALESCE(a.platform, ''),
	t.account_alias, t.model_id, t.reasoning_effort, t.prompt, t.output_type,
	t.cron_expression, t.enabled, t.is_public, t.max_results, t.sort_order,
	t.last_run_at, t.next_run_at, t.created_at, t.updated_at
`

func (r *benchmarkTaskRepository) Create(ctx context.Context, task *service.BenchmarkTask) (*service.BenchmarkTask, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO benchmark_tasks (
			name, account_id, account_alias, model_id, reasoning_effort, prompt,
			output_type, cron_expression, enabled, is_public, max_results, sort_order,
			next_run_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW())
		RETURNING id
	`,
		task.Name, task.AccountID, task.AccountAlias, task.ModelID, task.ReasoningEffort,
		task.Prompt, task.OutputType, task.CronExpression, task.Enabled, task.IsPublic,
		task.MaxResults, task.SortOrder, task.NextRunAt,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *benchmarkTaskRepository) GetByID(ctx context.Context, id int64) (*service.BenchmarkTask, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT `+benchmarkTaskSelectCols+`
		FROM benchmark_tasks t
		LEFT JOIN accounts a ON a.id = t.account_id
		WHERE t.id = $1
	`, id)
	return scanBenchmarkTask(row)
}

func (r *benchmarkTaskRepository) ListAll(ctx context.Context) ([]*service.BenchmarkTask, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+benchmarkTaskSelectCols+`
		FROM benchmark_tasks t
		LEFT JOIN accounts a ON a.id = t.account_id
		ORDER BY t.sort_order ASC, t.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanBenchmarkTasks(rows)
}

func (r *benchmarkTaskRepository) ListPublic(ctx context.Context) ([]*service.BenchmarkTask, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+benchmarkTaskSelectCols+`
		FROM benchmark_tasks t
		LEFT JOIN accounts a ON a.id = t.account_id
		WHERE t.is_public = TRUE
		ORDER BY t.sort_order ASC, t.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanBenchmarkTasks(rows)
}

func (r *benchmarkTaskRepository) ListDue(ctx context.Context, now time.Time) ([]*service.BenchmarkTask, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+benchmarkTaskSelectCols+`
		FROM benchmark_tasks t
		LEFT JOIN accounts a ON a.id = t.account_id
		WHERE t.enabled = TRUE AND t.next_run_at IS NOT NULL AND t.next_run_at <= $1
		ORDER BY t.next_run_at ASC
	`, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanBenchmarkTasks(rows)
}

func (r *benchmarkTaskRepository) Update(ctx context.Context, task *service.BenchmarkTask) (*service.BenchmarkTask, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE benchmark_tasks
		SET name = $2,
			account_id = $3,
			account_alias = $4,
			model_id = $5,
			reasoning_effort = $6,
			prompt = $7,
			output_type = $8,
			cron_expression = $9,
			enabled = $10,
			is_public = $11,
			max_results = $12,
			sort_order = $13,
			next_run_at = $14,
			updated_at = NOW()
		WHERE id = $1
	`,
		task.ID, task.Name, task.AccountID, task.AccountAlias, task.ModelID,
		task.ReasoningEffort, task.Prompt, task.OutputType, task.CronExpression,
		task.Enabled, task.IsPublic, task.MaxResults, task.SortOrder, task.NextRunAt,
	)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return nil, sql.ErrNoRows
	}
	return r.GetByID(ctx, task.ID)
}

func (r *benchmarkTaskRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM benchmark_tasks WHERE id = $1`, id)
	return err
}

func (r *benchmarkTaskRepository) UpdateAfterRun(ctx context.Context, id int64, lastRunAt time.Time, nextRunAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE benchmark_tasks
		SET last_run_at = $2, next_run_at = $3, updated_at = NOW()
		WHERE id = $1
	`, id, lastRunAt, nextRunAt)
	return err
}

func scanBenchmarkTask(row scannable) (*service.BenchmarkTask, error) {
	t := &service.BenchmarkTask{}
	if err := row.Scan(
		&t.ID, &t.Name, &t.AccountID, &t.AccountName, &t.AccountPlatform,
		&t.AccountAlias, &t.ModelID, &t.ReasoningEffort, &t.Prompt, &t.OutputType,
		&t.CronExpression, &t.Enabled, &t.IsPublic, &t.MaxResults, &t.SortOrder,
		&t.LastRunAt, &t.NextRunAt, &t.CreatedAt, &t.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return t, nil
}

func scanBenchmarkTasks(rows *sql.Rows) ([]*service.BenchmarkTask, error) {
	var tasks []*service.BenchmarkTask
	for rows.Next() {
		t, err := scanBenchmarkTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// --- Benchmark Result Repository ---

type benchmarkResultRepository struct {
	db *sql.DB
}

func NewBenchmarkResultRepository(db *sql.DB) service.BenchmarkResultRepository {
	return &benchmarkResultRepository{db: db}
}

const benchmarkResultFullCols = `
	id, task_id, status, response_text, rendered_html, artifact_kind, artifact_bytes,
	actual_model, input_tokens, output_tokens, reasoning_tokens,
	error_message, latency_ms, started_at, finished_at, created_at
`

const benchmarkResultBriefCols = `
	id, task_id, status, '', '', artifact_kind, artifact_bytes,
	actual_model, input_tokens, output_tokens, reasoning_tokens,
	error_message, latency_ms, started_at, finished_at, created_at
`

func (r *benchmarkResultRepository) Create(ctx context.Context, result *service.BenchmarkResult) (*service.BenchmarkResult, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO benchmark_results (
			task_id, status, response_text, rendered_html, artifact_kind, artifact_bytes,
			actual_model, input_tokens, output_tokens, reasoning_tokens,
			error_message, latency_ms, started_at, finished_at, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW())
		RETURNING `+benchmarkResultFullCols,
		result.TaskID, result.Status, result.ResponseText, result.RenderedHTML,
		result.ArtifactKind, result.ArtifactBytes, result.ActualModel,
		result.InputTokens, result.OutputTokens, result.ReasoningTokens,
		result.ErrorMessage, result.LatencyMs, result.StartedAt, result.FinishedAt,
	)
	return scanBenchmarkResult(row)
}

func (r *benchmarkResultRepository) GetByID(ctx context.Context, id int64) (*service.BenchmarkResult, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT `+benchmarkResultFullCols+`
		FROM benchmark_results
		WHERE id = $1
	`, id)
	return scanBenchmarkResult(row)
}

func (r *benchmarkResultRepository) GetPublicByID(ctx context.Context, id int64) (*service.BenchmarkResult, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT
			r.id, r.task_id, r.status, r.response_text, r.rendered_html, r.artifact_kind, r.artifact_bytes,
			r.actual_model, r.input_tokens, r.output_tokens, r.reasoning_tokens,
			r.error_message, r.latency_ms, r.started_at, r.finished_at, r.created_at
		FROM benchmark_results r
		INNER JOIN benchmark_tasks t ON t.id = r.task_id
		WHERE r.id = $1 AND t.is_public = TRUE
	`, id)
	return scanBenchmarkResult(row)
}

func (r *benchmarkResultRepository) ListByTaskID(ctx context.Context, taskID int64, limit int, includePayload bool) ([]*service.BenchmarkResult, error) {
	cols := benchmarkResultBriefCols
	if includePayload {
		cols = benchmarkResultFullCols
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+cols+`
		FROM benchmark_results
		WHERE task_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, taskID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanBenchmarkResults(rows)
}

func (r *benchmarkResultRepository) GetLatestByTaskIDs(ctx context.Context, taskIDs []int64) (map[int64]*service.BenchmarkResult, error) {
	out := make(map[int64]*service.BenchmarkResult)
	if len(taskIDs) == 0 {
		return out, nil
	}
	placeholders, args := buildInt64InClause(taskIDs, 1)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT DISTINCT ON (task_id) %s
		FROM benchmark_results
		WHERE task_id IN (%s)
		ORDER BY task_id, created_at DESC, id DESC
	`, benchmarkResultFullCols, placeholders), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	results, err := scanBenchmarkResults(rows)
	if err != nil {
		return nil, err
	}
	for _, res := range results {
		out[res.TaskID] = res
	}
	return out, nil
}

func (r *benchmarkResultRepository) ListBriefByTaskIDs(ctx context.Context, taskIDs []int64, perTaskLimit int) (map[int64][]*service.BenchmarkResult, error) {
	out := make(map[int64][]*service.BenchmarkResult)
	if len(taskIDs) == 0 || perTaskLimit <= 0 {
		return out, nil
	}
	placeholders, args := buildInt64InClause(taskIDs, 1)
	limitParam := fmt.Sprintf("$%d", len(args)+1)
	args = append(args, perTaskLimit)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT
			id, task_id, status, '', '', artifact_kind, artifact_bytes,
			actual_model, input_tokens, output_tokens, reasoning_tokens,
			error_message, latency_ms, started_at, finished_at, created_at
		FROM (
			SELECT *,
				ROW_NUMBER() OVER (PARTITION BY task_id ORDER BY created_at DESC, id DESC) AS rn
			FROM benchmark_results
			WHERE task_id IN (%s)
		) ranked
		WHERE rn <= %s
		ORDER BY task_id, created_at DESC, id DESC
	`, placeholders, limitParam), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	results, err := scanBenchmarkResults(rows)
	if err != nil {
		return nil, err
	}
	for _, res := range results {
		out[res.TaskID] = append(out[res.TaskID], res)
	}
	return out, nil
}

func (r *benchmarkResultRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM benchmark_results WHERE id = $1`, id)
	return err
}

func (r *benchmarkResultRepository) PruneOldResults(ctx context.Context, taskID int64, keepCount int) error {
	if keepCount <= 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM benchmark_results
		WHERE task_id = $1 AND id NOT IN (
			SELECT id FROM benchmark_results
			WHERE task_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		)
	`, taskID, keepCount)
	return err
}

func scanBenchmarkResult(row scannable) (*service.BenchmarkResult, error) {
	res := &service.BenchmarkResult{}
	if err := row.Scan(
		&res.ID, &res.TaskID, &res.Status, &res.ResponseText, &res.RenderedHTML,
		&res.ArtifactKind, &res.ArtifactBytes, &res.ActualModel,
		&res.InputTokens, &res.OutputTokens, &res.ReasoningTokens,
		&res.ErrorMessage, &res.LatencyMs, &res.StartedAt, &res.FinishedAt, &res.CreatedAt,
	); err != nil {
		return nil, err
	}
	return res, nil
}

func scanBenchmarkResults(rows *sql.Rows) ([]*service.BenchmarkResult, error) {
	var results []*service.BenchmarkResult
	for rows.Next() {
		res, err := scanBenchmarkResult(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

func buildInt64InClause(ids []int64, startIdx int) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", startIdx+i)
		args[i] = id
	}
	return strings.Join(placeholders, ", "), args
}
