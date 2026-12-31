package service

import (
	"context"
	"time"
)

const (
	BenchmarkOutputTypeAuto = "auto"
	BenchmarkOutputTypeHTML = "html"
	BenchmarkOutputTypeSVG  = "svg"

	BenchmarkArtifactHTML = "html"
	BenchmarkArtifactSVG  = "svg"
	BenchmarkArtifactText = "text"

	BenchmarkStatusSuccess = "success"
	BenchmarkStatusFailed  = "failed"
)

// BenchmarkTask defines a scheduled visual/HTML/SVG benchmark task bound to an account.
type BenchmarkTask struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	AccountID       int64      `json:"account_id"`
	AccountName     string     `json:"account_name,omitempty"`
	AccountPlatform string     `json:"account_platform,omitempty"`
	AccountAlias    string     `json:"account_alias"`
	ModelID         string     `json:"model_id"`
	ReasoningEffort string     `json:"reasoning_effort"`
	Prompt          string     `json:"prompt"`
	OutputType      string     `json:"output_type"`
	CronExpression  string     `json:"cron_expression"`
	Enabled         bool       `json:"enabled"`
	IsPublic        bool       `json:"is_public"`
	MaxResults      int        `json:"max_results"`
	SortOrder       int        `json:"sort_order"`
	LastRunAt       *time.Time `json:"last_run_at"`
	NextRunAt       *time.Time `json:"next_run_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// BenchmarkResult stores a single execution output and extracted HTML/SVG artifact.
type BenchmarkResult struct {
	ID               int64     `json:"id"`
	TaskID           int64     `json:"task_id"`
	Status           string    `json:"status"`
	ResponseText     string    `json:"response_text,omitempty"`
	RenderedHTML     string    `json:"rendered_html,omitempty"`
	ArtifactKind     string    `json:"artifact_kind"`
	ArtifactBytes    int       `json:"artifact_bytes"`
	ActualModel      string    `json:"actual_model"`
	InputTokens      int       `json:"input_tokens"`
	OutputTokens     int       `json:"output_tokens"`
	ReasoningTokens  int       `json:"reasoning_tokens"`
	ErrorMessage     string    `json:"error_message,omitempty"`
	LatencyMs        int64     `json:"latency_ms"`
	StartedAt        time.Time `json:"started_at"`
	FinishedAt       time.Time `json:"finished_at"`
	CreatedAt        time.Time `json:"created_at"`
}

// PublicBenchmarkTask is the sanitized public representation of a benchmark task.
type PublicBenchmarkTask struct {
	ID              int64                   `json:"id"`
	Name            string                  `json:"name"`
	AccountAlias    string                  `json:"account_alias"`
	AccountPlatform string                  `json:"account_platform,omitempty"`
	ModelID         string                  `json:"model_id"`
	ReasoningEffort string                  `json:"reasoning_effort"`
	Prompt          string                  `json:"prompt"`
	OutputType      string                  `json:"output_type"`
	CronExpression  string                  `json:"cron_expression"`
	SortOrder       int                     `json:"sort_order"`
	LastRunAt       *time.Time              `json:"last_run_at"`
	NextRunAt       *time.Time              `json:"next_run_at"`
	LatestResult    *PublicBenchmarkResult  `json:"latest_result,omitempty"`
	RecentHistory   []*PublicBenchmarkBrief `json:"recent_history,omitempty"`
}

// PublicBenchmarkBrief is a lightweight timeline entry without the full HTML payload.
type PublicBenchmarkBrief struct {
	ID              int64     `json:"id"`
	TaskID          int64     `json:"task_id"`
	Status          string    `json:"status"`
	ArtifactKind    string    `json:"artifact_kind"`
	ArtifactBytes   int       `json:"artifact_bytes"`
	ActualModel     string    `json:"actual_model"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	ReasoningTokens int       `json:"reasoning_tokens"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	LatencyMs       int64     `json:"latency_ms"`
	CreatedAt       time.Time `json:"created_at"`
}

// PublicBenchmarkResult is the full sanitized public result including rendered HTML/SVG.
type PublicBenchmarkResult struct {
	ID              int64     `json:"id"`
	TaskID          int64     `json:"task_id"`
	Status          string    `json:"status"`
	RenderedHTML    string    `json:"rendered_html"`
	ResponseText    string    `json:"response_text,omitempty"`
	ArtifactKind    string    `json:"artifact_kind"`
	ArtifactBytes   int       `json:"artifact_bytes"`
	ActualModel     string    `json:"actual_model"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	ReasoningTokens int       `json:"reasoning_tokens"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	LatencyMs       int64     `json:"latency_ms"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// BenchmarkTaskRepository defines persistence for benchmark tasks.
type BenchmarkTaskRepository interface {
	Create(ctx context.Context, task *BenchmarkTask) (*BenchmarkTask, error)
	GetByID(ctx context.Context, id int64) (*BenchmarkTask, error)
	ListAll(ctx context.Context) ([]*BenchmarkTask, error)
	ListPublic(ctx context.Context) ([]*BenchmarkTask, error)
	ListDue(ctx context.Context, now time.Time) ([]*BenchmarkTask, error)
	Update(ctx context.Context, task *BenchmarkTask) (*BenchmarkTask, error)
	Delete(ctx context.Context, id int64) error
	UpdateAfterRun(ctx context.Context, id int64, lastRunAt time.Time, nextRunAt time.Time) error
}

// BenchmarkResultRepository defines persistence for benchmark results.
type BenchmarkResultRepository interface {
	Create(ctx context.Context, result *BenchmarkResult) (*BenchmarkResult, error)
	GetByID(ctx context.Context, id int64) (*BenchmarkResult, error)
	GetPublicByID(ctx context.Context, id int64) (*BenchmarkResult, error)
	ListByTaskID(ctx context.Context, taskID int64, limit int, includePayload bool) ([]*BenchmarkResult, error)
	GetLatestByTaskIDs(ctx context.Context, taskIDs []int64) (map[int64]*BenchmarkResult, error)
	ListBriefByTaskIDs(ctx context.Context, taskIDs []int64, perTaskLimit int) (map[int64][]*BenchmarkResult, error)
	Delete(ctx context.Context, id int64) error
	PruneOldResults(ctx context.Context, taskID int64, keepCount int) error
}
