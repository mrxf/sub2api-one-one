package handler

import (
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// BenchmarkGalleryHandler serves read-only public gallery endpoints.
type BenchmarkGalleryHandler struct {
	gallerySvc *service.BenchmarkGalleryService
}

func NewBenchmarkGalleryHandler(gallerySvc *service.BenchmarkGalleryService) *BenchmarkGalleryHandler {
	return &BenchmarkGalleryHandler{gallerySvc: gallerySvc}
}

// GetGallery GET /api/v1/public/benchmarks/gallery
func (h *BenchmarkGalleryHandler) GetGallery(c *gin.Context) {
	tasks, err := h.gallerySvc.ListPublicGallery(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Failed to load benchmark gallery")
		return
	}
	response.Success(c, gin.H{"items": tasks})
}

// ListTaskResults GET /api/v1/public/benchmarks/tasks/:id/results
func (h *BenchmarkGalleryHandler) ListTaskResults(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	results, err := h.gallerySvc.ListPublicTaskResults(c.Request.Context(), taskID, limit)
	if err != nil {
		if errors.Is(err, service.ErrBenchmarkTaskNotFound) {
			response.NotFound(c, "benchmark task not found")
			return
		}
		response.InternalError(c, "Failed to load benchmark history")
		return
	}
	response.Success(c, gin.H{"items": results})
}

// GetResult GET /api/v1/public/benchmarks/results/:id
func (h *BenchmarkGalleryHandler) GetResult(c *gin.Context) {
	resultID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid result id")
		return
	}
	result, err := h.gallerySvc.GetPublicResult(c.Request.Context(), resultID)
	if err != nil {
		if errors.Is(err, service.ErrBenchmarkResultNotFound) {
			response.NotFound(c, "benchmark result not found")
			return
		}
		response.InternalError(c, "Failed to load benchmark result")
		return
	}
	response.Success(c, result)
}
