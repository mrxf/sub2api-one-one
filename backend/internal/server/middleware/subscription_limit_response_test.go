package middleware

import (
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestApplySubscriptionLimitHeadersAndMessage_FiveHourAndWeekly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	fiveHourStart := now.Add(-2*time.Hour - 45*time.Minute) // 2h 15m left
	weeklyStart := now.Add(-3 * 24 * time.Hour)             // 4d 0h left

	sub := &service.UserSubscription{
		StartsAt:            weeklyStart,
		ExpiresAt:           now.Add(27 * 24 * time.Hour),
		FiveHourWindowStart: &fiveHourStart,
		WeeklyWindowStart:   &weeklyStart,
	}

	t.Run("five hour limit sets Retry-After and X-RateLimit-Reset", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		msg := applySubscriptionLimitHeadersAndMessage(c, sub, service.ErrFiveHourLimitExceeded, now)

		expectedReset := fiveHourStart.Add(5 * time.Hour)
		expectedSec := int64(2*3600 + 15*60)
		require.Equal(t, strconv.FormatInt(expectedSec, 10), rec.Header().Get("Retry-After"))
		require.Equal(t, strconv.FormatInt(expectedReset.Unix(), 10), rec.Header().Get("X-RateLimit-Reset"))
		require.Contains(t, msg, "5-hour usage limit exceeded")
		require.Contains(t, msg, "Resets in 2h 15m")
		require.Contains(t, msg, expectedReset.Format(time.RFC3339))
	})

	t.Run("weekly limit sets Retry-After and X-RateLimit-Reset", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		msg := applySubscriptionLimitHeadersAndMessage(c, sub, service.ErrWeeklyLimitExceeded, now)

		expectedReset := weeklyStart.Add(7 * 24 * time.Hour)
		expectedSec := int64(4 * 24 * 3600)
		require.Equal(t, strconv.FormatInt(expectedSec, 10), rec.Header().Get("Retry-After"))
		require.Equal(t, strconv.FormatInt(expectedReset.Unix(), 10), rec.Header().Get("X-RateLimit-Reset"))
		require.Contains(t, msg, "weekly usage limit exceeded")
		require.Contains(t, msg, "Resets in 4d 0h")
	})
}
