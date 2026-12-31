package admin

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// BenchmarkGalleryHandler handles admin CRUD and manual execution for Benchmark Gallery tasks.
type BenchmarkGalleryHandler struct {
	gallerySvc *service.BenchmarkGalleryService
}

func NewBenchmarkGalleryHandler(gallerySvc *service.BenchmarkGalleryService) *BenchmarkGalleryHandler {
	return &BenchmarkGalleryHandler{gallerySvc: gallerySvc}
}

type createBenchmarkTaskRequest struct {
	Name            string `json:"name" binding:"required"`
	AccountID       int64  `json:"account_id" binding:"required"`
	AccountAlias    string `json:"account_alias" binding:"required"`
	ModelID         string `json:"model_id" binding:"required"`
	ReasoningEffort string `json:"reasoning_effort"`
	Prompt          string `json:"prompt" binding:"required"`
	OutputType      string `json:"output_type"`
	CronExpression  string `json:"cron_expression"`
	Enabled         *bool  `json:"enabled"`
	IsPublic        *bool  `json:"is_public"`
	MaxResults      int    `json:"max_results"`
	SortOrder       int    `json:"sort_order"`
}

type updateBenchmarkTaskRequest struct {
	Name            *string `json:"name"`
	AccountID       *int64  `json:"account_id"`
	AccountAlias    *string `json:"account_alias"`
	ModelID         *string `json:"model_id"`
	ReasoningEffort *string `json:"reasoning_effort"`
	Prompt          *string `json:"prompt"`
	OutputType      *string `json:"output_type"`
	CronExpression  *string `json:"cron_expression"`
	Enabled         *bool   `json:"enabled"`
	IsPublic        *bool   `json:"is_public"`
	MaxResults      *int    `json:"max_results"`
	SortOrder       *int    `json:"sort_order"`
}

// ListTasks GET /api/v1/admin/benchmarks/tasks
func (h *BenchmarkGalleryHandler) ListTasks(c *gin.Context) {
	tasks, err := h.gallerySvc.ListTasks(c.Request.Context())
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if tasks == nil {
		tasks = []*service.BenchmarkTask{}
	}
	response.Success(c, gin.H{"items": tasks})
}

// CreateTask POST /api/v1/admin/benchmarks/tasks
func (h *BenchmarkGalleryHandler) CreateTask(c *gin.Context) {
	var req createBenchmarkTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	task := &service.BenchmarkTask{
		Name:            req.Name,
		AccountID:       req.AccountID,
		AccountAlias:    req.AccountAlias,
		ModelID:         req.ModelID,
		ReasoningEffort: req.ReasoningEffort,
		Prompt:          req.Prompt,
		OutputType:      req.OutputType,
		CronExpression:  req.CronExpression,
		Enabled:         true,
		IsPublic:        true,
		MaxResults:      req.MaxResults,
		SortOrder:       req.SortOrder,
	}
	if req.Enabled != nil {
		task.Enabled = *req.Enabled
	}
	if req.IsPublic != nil {
		task.IsPublic = *req.IsPublic
	}

	created, err := h.gallerySvc.CreateTask(c.Request.Context(), task)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, created)
}

// UpdateTask PUT /api/v1/admin/benchmarks/tasks/:id
func (h *BenchmarkGalleryHandler) UpdateTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}

	existing, err := h.gallerySvc.GetTask(c.Request.Context(), taskID)
	if err != nil {
		if errors.Is(err, service.ErrBenchmarkTaskNotFound) {
			response.NotFound(c, "benchmark task not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	var req updateBenchmarkTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.AccountID != nil && *req.AccountID > 0 {
		existing.AccountID = *req.AccountID
	}
	if req.AccountAlias != nil {
		existing.AccountAlias = *req.AccountAlias
	}
	if req.ModelID != nil {
		existing.ModelID = *req.ModelID
	}
	if req.ReasoningEffort != nil {
		existing.ReasoningEffort = *req.ReasoningEffort
	}
	if req.Prompt != nil {
		existing.Prompt = *req.Prompt
	}
	if req.OutputType != nil {
		existing.OutputType = *req.OutputType
	}
	if req.CronExpression != nil {
		existing.CronExpression = *req.CronExpression
	}
	if req.Enabled != nil {
		existing.Enabled = *req.Enabled
	}
	if req.IsPublic != nil {
		existing.IsPublic = *req.IsPublic
	}
	if req.MaxResults != nil {
		existing.MaxResults = *req.MaxResults
	}
	if req.SortOrder != nil {
		existing.SortOrder = *req.SortOrder
	}

	updated, err := h.gallerySvc.UpdateTask(c.Request.Context(), existing)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, updated)
}

// DeleteTask DELETE /api/v1/admin/benchmarks/tasks/:id
func (h *BenchmarkGalleryHandler) DeleteTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	if err := h.gallerySvc.DeleteTask(c.Request.Context(), taskID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "Benchmark task deleted successfully"})
}

// RunTaskNow POST /api/v1/admin/benchmarks/tasks/:id/run
func (h *BenchmarkGalleryHandler) RunTaskNow(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}

	res, err := h.gallerySvc.RunTaskNow(c.Request.Context(), taskID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBenchmarkTaskNotFound):
			response.NotFound(c, "benchmark task not found")
		case errors.Is(err, service.ErrBenchmarkTaskRunning):
			response.Error(c, http.StatusConflict, "benchmark task is already running")
		default:
			response.InternalError(c, err.Error())
		}
		return
	}
	response.Success(c, res)
}

// ListTaskResults GET /api/v1/admin/benchmarks/tasks/:id/results
func (h *BenchmarkGalleryHandler) ListTaskResults(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	includePayload := c.DefaultQuery("include_payload", "false") == "true"

	results, err := h.gallerySvc.ListTaskResults(c.Request.Context(), taskID, limit, includePayload)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if results == nil {
		results = []*service.BenchmarkResult{}
	}
	response.Success(c, gin.H{"items": results})
}

// DeleteResult DELETE /api/v1/admin/benchmarks/results/:id
func (h *BenchmarkGalleryHandler) DeleteResult(c *gin.Context) {
	resultID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid result id")
		return
	}
	if err := h.gallerySvc.DeleteResult(c.Request.Context(), resultID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "Benchmark result deleted successfully"})
}
