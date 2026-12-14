package middleware

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func isSubscriptionUsageLimitError(err error) bool {
	return errors.Is(err, service.ErrFiveHourLimitExceeded) ||
		errors.Is(err, service.ErrDailyLimitExceeded) ||
		errors.Is(err, service.ErrWeeklyLimitExceeded) ||
		errors.Is(err, service.ErrMonthlyLimitExceeded)
}

func applySubscriptionLimitHeadersAndMessageNow(c *gin.Context, sub *service.UserSubscription, err error) string {
	return applySubscriptionLimitHeadersAndMessage(c, sub, err, time.Now())
}

// applySubscriptionLimitHeadersAndMessage enriches HTTP 429 subscription limit responses
// with standard Retry-After / X-RateLimit-Reset headers and a human-readable reset countdown.
func applySubscriptionLimitHeadersAndMessage(c *gin.Context, sub *service.UserSubscription, err error, now time.Time) string {
	if err == nil {
		return ""
	}
	baseMsg := err.Error()
	if sub == nil {
		return baseMsg
	}

	var resetsAt *time.Time
	switch {
	case errors.Is(err, service.ErrFiveHourLimitExceeded):
		resetsAt = sub.FiveHourResetTime()
	case errors.Is(err, service.ErrDailyLimitExceeded):
		resetsAt = sub.DailyResetTime()
	case errors.Is(err, service.ErrWeeklyLimitExceeded):
		resetsAt = sub.WeeklyResetTime()
	case errors.Is(err, service.ErrMonthlyLimitExceeded):
		resetsAt = sub.MonthlyResetTime()
	default:
		return baseMsg
	}

	if resetsAt == nil || resetsAt.IsZero() {
		return baseMsg
	}

	remaining := resetsAt.Sub(now)
	retryAfterSec := int64(math.Ceil(remaining.Seconds()))
	if retryAfterSec < 1 {
		retryAfterSec = 1
	}

	if c != nil {
		c.Header("Retry-After", strconv.FormatInt(retryAfterSec, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(resetsAt.Unix(), 10))
	}

	return fmt.Sprintf("%s. Resets in %s (%s)", baseMsg, formatRetryDuration(time.Duration(retryAfterSec)*time.Second), resetsAt.UTC().Format(time.RFC3339))
}

func formatRetryDuration(d time.Duration) string {
	if d < time.Minute {
		sec := int(d.Seconds())
		if sec < 1 {
			sec = 1
		}
		return fmt.Sprintf("%ds", sec)
	}
	totalMinutes := int(math.Ceil(d.Minutes()))
	days := totalMinutes / (24 * 60)
	hours := (totalMinutes % (24 * 60)) / 60
	minutes := totalMinutes % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		if minutes > 0 {
			return fmt.Sprintf("%dh %dm", hours, minutes)
		}
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}
