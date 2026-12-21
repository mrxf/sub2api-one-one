package service

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

// SubscriptionCacheData represents cached subscription data
type SubscriptionCacheData struct {
	Status        string
	ExpiresAt     time.Time
	FiveHourUsage float64
	DailyUsage    float64
	WeeklyUsage   float64
	MonthlyUsage  float64
	PlatformUsage domain.SubscriptionPlatformUsageMap
	Version       int64
}
