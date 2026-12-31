package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/robfig/cron/v3"
)

const benchmarkRunnerMaxWorkers = 4

// BenchmarkGalleryRunnerService periodically scans due benchmark tasks and executes them.
type BenchmarkGalleryRunnerService struct {
	taskRepo   BenchmarkTaskRepository
	gallerySvc *BenchmarkGalleryService
	cfg        *config.Config

	cron      *cron.Cron
	startOnce sync.Once
	stopOnce  sync.Once
}

func NewBenchmarkGalleryRunnerService(
	taskRepo BenchmarkTaskRepository,
	gallerySvc *BenchmarkGalleryService,
	cfg *config.Config,
) *BenchmarkGalleryRunnerService {
	return &BenchmarkGalleryRunnerService{
		taskRepo:   taskRepo,
		gallerySvc: gallerySvc,
		cfg:        cfg,
	}
}

// Start begins the cron ticker (every minute).
func (s *BenchmarkGalleryRunnerService) Start() {
	if s == nil {
		return
	}
	s.startOnce.Do(func() {
		loc := time.Local
		if s.cfg != nil {
			if parsed, err := time.LoadLocation(s.cfg.Timezone); err == nil && parsed != nil {
				loc = parsed
			}
		}

		c := cron.New(cron.WithParser(scheduledTestCronParser), cron.WithLocation(loc))
		_, err := c.AddFunc("* * * * *", func() { s.runDueTasks() })
		if err != nil {
			logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] not started (invalid schedule): %v", err)
			return
		}
		s.cron = c
		s.cron.Start()
		logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] started (tick=every minute)")
	})
}

// Stop gracefully shuts down the cron scheduler.
func (s *BenchmarkGalleryRunnerService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		if s.cron != nil {
			ctx := s.cron.Stop()
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
				logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] cron stop timed out")
			}
		}
	})
}

func (s *BenchmarkGalleryRunnerService) runDueTasks() {
	// Offset by 20s so we don't contend with scheduled_test_runner at :10.
	time.Sleep(20 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	tasks, err := s.taskRepo.ListDue(ctx, time.Now())
	if err != nil {
		logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] ListDue error: %v", err)
		return
	}
	if len(tasks) == 0 {
		return
	}

	logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] found %d due benchmark tasks", len(tasks))

	sem := make(chan struct{}, benchmarkRunnerMaxWorkers)
	var wg sync.WaitGroup

	for _, task := range tasks {
		sem <- struct{}{}
		wg.Add(1)
		go func(t *BenchmarkTask) {
			defer wg.Done()
			defer func() { <-sem }()
			res, execErr := s.gallerySvc.ExecuteTask(ctx, t)
			if execErr != nil {
				if errors.Is(execErr, ErrBenchmarkTaskRunning) {
					return
				}
				logger.LegacyPrintf("service.benchmark_runner", "[BenchmarkRunner] task=%d (%s) error: %v", t.ID, t.Name, execErr)
				return
			}
			logger.LegacyPrintf(
				"service.benchmark_runner",
				"[BenchmarkRunner] task=%d (%s) finished status=%s kind=%s bytes=%d latency=%dms",
				t.ID, t.Name, res.Status, res.ArtifactKind, res.ArtifactBytes, res.LatencyMs,
			)
		}(task)
	}

	wg.Wait()
}
