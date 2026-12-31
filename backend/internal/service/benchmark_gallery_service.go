package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	benchmarkDefaultCron       = "0 */8 * * *"
	benchmarkDefaultMaxResults = 30
	benchmarkMaxAllowedResults = 200
	benchmarkRunTimeout        = 3 * time.Minute
	benchmarkHistoryLimit      = 24
)

var (
	ErrBenchmarkTaskNotFound   = errors.New("benchmark task not found")
	ErrBenchmarkResultNotFound = errors.New("benchmark result not found")
	ErrBenchmarkTaskRunning    = errors.New("benchmark task is already running")
)

// BenchmarkGalleryService manages benchmark tasks, manual/scheduled runs, and public gallery queries.
type BenchmarkGalleryService struct {
	taskRepo       BenchmarkTaskRepository
	resultRepo     BenchmarkResultRepository
	accountTestSvc *AccountTestService

	runningMu sync.Mutex
	running   map[int64]struct{}
}

func NewBenchmarkGalleryService(
	taskRepo BenchmarkTaskRepository,
	resultRepo BenchmarkResultRepository,
	accountTestSvc *AccountTestService,
) *BenchmarkGalleryService {
	return &BenchmarkGalleryService{
		taskRepo:       taskRepo,
		resultRepo:     resultRepo,
		accountTestSvc: accountTestSvc,
		running:        make(map[int64]struct{}),
	}
}

func (s *BenchmarkGalleryService) CreateTask(ctx context.Context, task *BenchmarkTask) (*BenchmarkTask, error) {
	if err := normalizeAndValidateBenchmarkTask(task); err != nil {
		return nil, err
	}
	nextRun, err := computeNextRun(task.CronExpression, time.Now())
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}
	task.NextRunAt = &nextRun
	return s.taskRepo.Create(ctx, task)
}

func (s *BenchmarkGalleryService) GetTask(ctx context.Context, id int64) (*BenchmarkTask, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBenchmarkTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

func (s *BenchmarkGalleryService) ListTasks(ctx context.Context) ([]*BenchmarkTask, error) {
	return s.taskRepo.ListAll(ctx)
}

func (s *BenchmarkGalleryService) UpdateTask(ctx context.Context, task *BenchmarkTask) (*BenchmarkTask, error) {
	if err := normalizeAndValidateBenchmarkTask(task); err != nil {
		return nil, err
	}
	nextRun, err := computeNextRun(task.CronExpression, time.Now())
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}
	task.NextRunAt = &nextRun

	updated, err := s.taskRepo.Update(ctx, task)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBenchmarkTaskNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (s *BenchmarkGalleryService) DeleteTask(ctx context.Context, id int64) error {
	return s.taskRepo.Delete(ctx, id)
}

func (s *BenchmarkGalleryService) ListTaskResults(ctx context.Context, taskID int64, limit int, includePayload bool) ([]*BenchmarkResult, error) {
	if limit <= 0 {
		limit = benchmarkDefaultMaxResults
	}
	if limit > benchmarkMaxAllowedResults {
		limit = benchmarkMaxAllowedResults
	}
	return s.resultRepo.ListByTaskID(ctx, taskID, limit, includePayload)
}

func (s *BenchmarkGalleryService) DeleteResult(ctx context.Context, resultID int64) error {
	return s.resultRepo.Delete(ctx, resultID)
}

// RunTaskNow executes a benchmark task immediately and persists the result.
func (s *BenchmarkGalleryService) RunTaskNow(ctx context.Context, taskID int64) (*BenchmarkResult, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return s.ExecuteTask(ctx, task)
}

// ExecuteTask runs a single benchmark task with per-task re-entrancy protection.
func (s *BenchmarkGalleryService) ExecuteTask(ctx context.Context, task *BenchmarkTask) (*BenchmarkResult, error) {
	if s.accountTestSvc == nil {
		return nil, errors.New("account test service is not configured")
	}
	if !s.tryAcquireTask(task.ID) {
		return nil, ErrBenchmarkTaskRunning
	}
	defer s.releaseTask(task.ID)

	runCtx, cancel := context.WithTimeout(ctx, benchmarkRunTimeout)
	defer cancel()

	runOut, err := s.accountTestSvc.RunBenchmarkBackground(
		runCtx,
		task.AccountID,
		task.ModelID,
		task.Prompt,
		task.ReasoningEffort,
	)
	if err != nil {
		return nil, err
	}

	renderedHTML := ""
	artifactKind := BenchmarkArtifactText
	artifactBytes := 0
	if runOut.Status == BenchmarkStatusSuccess && strings.TrimSpace(runOut.ResponseText) != "" {
		renderedHTML, artifactKind, artifactBytes = ExtractBenchmarkArtifact(runOut.ResponseText, task.OutputType)
	}

	actualModel := strings.TrimSpace(runOut.ActualModel)
	if actualModel == "" {
		actualModel = task.ModelID
	}

	res := &BenchmarkResult{
		TaskID:          task.ID,
		Status:          runOut.Status,
		ResponseText:    runOut.ResponseText,
		RenderedHTML:    renderedHTML,
		ArtifactKind:    artifactKind,
		ArtifactBytes:   artifactBytes,
		ActualModel:     actualModel,
		InputTokens:     runOut.InputTokens,
		OutputTokens:    runOut.OutputTokens,
		ReasoningTokens: runOut.ReasoningTokens,
		ErrorMessage:    runOut.ErrorMessage,
		LatencyMs:       runOut.LatencyMs,
		StartedAt:       runOut.StartedAt,
		FinishedAt:      runOut.FinishedAt,
	}

	saved, err := s.resultRepo.Create(ctx, res)
	if err != nil {
		return nil, err
	}
	if task.MaxResults > 0 {
		_ = s.resultRepo.PruneOldResults(ctx, task.ID, task.MaxResults)
	}

	nextRun, cronErr := computeNextRun(task.CronExpression, time.Now())
	if cronErr == nil {
		_ = s.taskRepo.UpdateAfterRun(ctx, task.ID, time.Now(), nextRun)
	}

	return saved, nil
}

// ListPublicGallery returns all public benchmark tasks along with their latest full result
// and recent history summaries (without sensitive account details).
func (s *BenchmarkGalleryService) ListPublicGallery(ctx context.Context) ([]*PublicBenchmarkTask, error) {
	tasks, err := s.taskRepo.ListPublic(ctx)
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return []*PublicBenchmarkTask{}, nil
	}

	taskIDs := make([]int64, 0, len(tasks))
	for _, t := range tasks {
		taskIDs = append(taskIDs, t.ID)
	}

	latestMap, err := s.resultRepo.GetLatestByTaskIDs(ctx, taskIDs)
	if err != nil {
		return nil, err
	}
	historyMap, err := s.resultRepo.ListBriefByTaskIDs(ctx, taskIDs, benchmarkHistoryLimit)
	if err != nil {
		return nil, err
	}

	out := make([]*PublicBenchmarkTask, 0, len(tasks))
	for _, t := range tasks {
		item := &PublicBenchmarkTask{
			ID:              t.ID,
			Name:            t.Name,
			AccountAlias:    t.AccountAlias,
			AccountPlatform: t.AccountPlatform,
			ModelID:         t.ModelID,
			ReasoningEffort: t.ReasoningEffort,
			Prompt:          t.Prompt,
			OutputType:      t.OutputType,
			CronExpression:  t.CronExpression,
			SortOrder:       t.SortOrder,
			LastRunAt:       t.LastRunAt,
			NextRunAt:       t.NextRunAt,
		}
		if latest, ok := latestMap[t.ID]; ok && latest != nil {
			item.LatestResult = toPublicBenchmarkResult(latest)
		}
		if briefs, ok := historyMap[t.ID]; ok && len(briefs) > 0 {
			item.RecentHistory = make([]*PublicBenchmarkBrief, 0, len(briefs))
			for _, b := range briefs {
				item.RecentHistory = append(item.RecentHistory, toPublicBenchmarkBrief(b))
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// GetPublicResult returns a single public benchmark result (including rendered_html) by ID.
func (s *BenchmarkGalleryService) GetPublicResult(ctx context.Context, resultID int64) (*PublicBenchmarkResult, error) {
	res, err := s.resultRepo.GetPublicByID(ctx, resultID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBenchmarkResultNotFound
		}
		return nil, err
	}
	return toPublicBenchmarkResult(res), nil
}

// ListPublicTaskResults returns the brief timeline for a single public task.
func (s *BenchmarkGalleryService) ListPublicTaskResults(ctx context.Context, taskID int64, limit int) ([]*PublicBenchmarkBrief, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if !task.IsPublic {
		return nil, ErrBenchmarkTaskNotFound
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	results, err := s.resultRepo.ListByTaskID(ctx, taskID, limit, false)
	if err != nil {
		return nil, err
	}
	briefs := make([]*PublicBenchmarkBrief, 0, len(results))
	for _, r := range results {
		briefs = append(briefs, toPublicBenchmarkBrief(r))
	}
	return briefs, nil
}

func (s *BenchmarkGalleryService) tryAcquireTask(taskID int64) bool {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	if _, exists := s.running[taskID]; exists {
		return false
	}
	s.running[taskID] = struct{}{}
	return true
}

func (s *BenchmarkGalleryService) releaseTask(taskID int64) {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	delete(s.running, taskID)
}

func normalizeAndValidateBenchmarkTask(task *BenchmarkTask) error {
	task.Name = strings.TrimSpace(task.Name)
	task.AccountAlias = strings.TrimSpace(task.AccountAlias)
	task.ModelID = strings.TrimSpace(task.ModelID)
	task.ReasoningEffort = strings.ToLower(strings.TrimSpace(task.ReasoningEffort))
	task.Prompt = strings.TrimSpace(task.Prompt)
	task.OutputType = strings.ToLower(strings.TrimSpace(task.OutputType))
	task.CronExpression = strings.TrimSpace(task.CronExpression)

	if task.Name == "" {
		return errors.New("name is required")
	}
	if task.AccountID <= 0 {
		return errors.New("account_id is required")
	}
	if task.AccountAlias == "" {
		return errors.New("account_alias is required")
	}
	if task.ModelID == "" {
		return errors.New("model_id is required")
	}
	if task.Prompt == "" {
		return errors.New("prompt is required")
	}
	if task.CronExpression == "" {
		task.CronExpression = benchmarkDefaultCron
	}
	switch task.OutputType {
	case "", BenchmarkOutputTypeAuto:
		task.OutputType = BenchmarkOutputTypeAuto
	case BenchmarkOutputTypeHTML, BenchmarkOutputTypeSVG:
	default:
		return fmt.Errorf("invalid output_type: %s", task.OutputType)
	}
	switch task.ReasoningEffort {
	case "", "none", "minimal", "low", "medium", "high", "xhigh":
	default:
		return fmt.Errorf("invalid reasoning_effort: %s", task.ReasoningEffort)
	}
	if task.MaxResults <= 0 {
		task.MaxResults = benchmarkDefaultMaxResults
	}
	if task.MaxResults > benchmarkMaxAllowedResults {
		task.MaxResults = benchmarkMaxAllowedResults
	}
	return nil
}

func toPublicBenchmarkResult(r *BenchmarkResult) *PublicBenchmarkResult {
	return &PublicBenchmarkResult{
		ID:              r.ID,
		TaskID:          r.TaskID,
		Status:          r.Status,
		RenderedHTML:    r.RenderedHTML,
		ResponseText:    r.ResponseText,
		ArtifactKind:    r.ArtifactKind,
		ArtifactBytes:   r.ArtifactBytes,
		ActualModel:     r.ActualModel,
		InputTokens:     r.InputTokens,
		OutputTokens:    r.OutputTokens,
		ReasoningTokens: r.ReasoningTokens,
		ErrorMessage:    r.ErrorMessage,
		LatencyMs:       r.LatencyMs,
		StartedAt:       r.StartedAt,
		FinishedAt:      r.FinishedAt,
		CreatedAt:       r.CreatedAt,
	}
}

func toPublicBenchmarkBrief(r *BenchmarkResult) *PublicBenchmarkBrief {
	return &PublicBenchmarkBrief{
		ID:              r.ID,
		TaskID:          r.TaskID,
		Status:          r.Status,
		ArtifactKind:    r.ArtifactKind,
		ArtifactBytes:   r.ArtifactBytes,
		ActualModel:     r.ActualModel,
		InputTokens:     r.InputTokens,
		OutputTokens:    r.OutputTokens,
		ReasoningTokens: r.ReasoningTokens,
		ErrorMessage:    r.ErrorMessage,
		LatencyMs:       r.LatencyMs,
		CreatedAt:       r.CreatedAt,
	}
}
