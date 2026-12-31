package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterBenchmarkGalleryRoutes registers read-only public benchmark gallery endpoints.
func RegisterBenchmarkGalleryRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil || h.BenchmarkGallery == nil {
		return
	}
	benchmarks := v1.Group("/public/benchmarks")
	benchmarks.Use(panelRateLimiter.PublicIP())
	{
		benchmarks.GET("/gallery", h.BenchmarkGallery.GetGallery)
		benchmarks.GET("/tasks/:id/results", h.BenchmarkGallery.ListTaskResults)
		benchmarks.GET("/results/:id", h.BenchmarkGallery.GetResult)
	}
}
