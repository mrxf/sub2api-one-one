package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fiveHourTestSubRepo struct {
	UserSubscriptionRepository
	sub             *UserSubscription
	resetCalls      int
	lastExpected    *time.Time
	lastNewStart    time.Time
	activateCalls   int
	lastPeriodicAt  time.Time
}

func (r *fiveHourTestSubRepo) GetByID(_ context.Context, _ int64) (*UserSubscription, error) {
	cp := *r.sub
	return &cp, nil
}

func (r *fiveHourTestSubRepo) ActivateWindows(_ context.Context, _ int64, dailyStart, periodicStart time.Time) error {
	r.activateCalls++
	r.lastPeriodicAt = periodicStart
	r.sub.FiveHourWindowStart = &periodicStart
	r.sub.DailyWindowStart = &dailyStart
	r.sub.WeeklyWindowStart = &periodicStart
	r.sub.MonthlyWindowStart = &periodicStart
	return nil
}

func (r *fiveHourTestSubRepo) ResetFiveHourUsage(_ context.Context, _ int64, expectedWindowStart *time.Time, newWindowStart time.Time) error {
	r.resetCalls++
	r.lastExpected = expectedWindowStart
	r.lastNewStart = newWindowStart
	r.sub.FiveHourWindowStart = &newWindowStart
	r.sub.FiveHourUsageUSD = 0
	return nil
}

func (r *fiveHourTestSubRepo) ResetDailyUsage(context.Context, int64, *time.Time, time.Time) error {
	return nil
}

func (r *fiveHourTestSubRepo) ResetWeeklyUsage(context.Context, int64, *time.Time, time.Time) error {
	return nil
}

func (r *fiveHourTestSubRepo) ResetMonthlyUsage(context.Context, int64, *time.Time, time.Time) error {
	return nil
}

func TestUserSubscriptionFiveHourWindow_ExactPlus5HoursAndReset(t *testing.T) {
	firstReqAt := time.Date(2026, 12, 14, 10, 23, 45, 0, time.UTC)
	limit5h := 10.0
	limit7d := 50.0
	group := &Group{
		ID:               1,
		Name:             "Claude Pro 托管席位",
		SubscriptionType: SubscriptionTypeSubscription,
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
	}

	sub := &UserSubscription{
		ID:        100,
		UserID:    200,
		GroupID:   1,
		Status:    SubscriptionStatusActive,
		StartsAt:  firstReqAt.Add(-time.Hour),
		ExpiresAt: firstReqAt.Add(30 * 24 * time.Hour),
	}

	repo := &fiveHourTestSubRepo{sub: sub}
	svc := &SubscriptionService{
		userSubRepo: repo,
		now:         func() time.Time { return firstReqAt },
	}

	// 1. 首次请求前：窗口未激活，ValidateAndCheckLimits 应触发 maintenance
	needsMaint, err := svc.ValidateAndCheckLimits(sub, group)
	require.NoError(t, err)
	require.True(t, needsMaint)

	refreshed, err := svc.EnsureWindowMaintenance(context.Background(), sub)
	require.NoError(t, err)
	require.NotNil(t, refreshed.FiveHourWindowStart)
	require.Equal(t, firstReqAt, *refreshed.FiveHourWindowStart)

	// 重置时间应精确为 firstReqAt + 5h
	resetAt := refreshed.FiveHourResetTime()
	require.NotNil(t, resetAt)
	require.Equal(t, firstReqAt.Add(5*time.Hour), *resetAt)

	// 2. 窗口内达到 5h 限额后，4h59m59s 时应拦截
	refreshed.FiveHourUsageUSD = 10.5
	repo.sub.FiveHourUsageUSD = 10.5
	svc.now = func() time.Time { return firstReqAt.Add(5*time.Hour - time.Second) }
	_, err = svc.ValidateAndCheckLimits(refreshed, group)
	require.ErrorIs(t, err, ErrFiveHourLimitExceeded)

	// 3. 超过 5h 后（例如 6h10m 后发起新请求），应自动重置并从新请求时刻重新精确 +5h
	secondWindowAt := firstReqAt.Add(6*time.Hour + 10*time.Minute)
	svc.now = func() time.Time { return secondWindowAt }
	needsMaint, err = svc.ValidateAndCheckLimits(refreshed, group)
	require.NoError(t, err)
	require.True(t, needsMaint)

	refreshed2, err := svc.EnsureWindowMaintenance(context.Background(), refreshed)
	require.NoError(t, err)
	require.Equal(t, 1, repo.resetCalls)
	require.Equal(t, secondWindowAt, *refreshed2.FiveHourWindowStart)
	require.Equal(t, 0.0, refreshed2.FiveHourUsageUSD)
	require.Equal(t, secondWindowAt.Add(5*time.Hour), *refreshed2.FiveHourResetTime())
}

func TestSubscriptionService_CalculateProgress_HideUSDQuota(t *testing.T) {
	now := time.Now().UTC()
	winStart := now.Add(-time.Hour)
	limit5h := 10.0
	limit7d := 50.0
	group := &Group{
		ID:               1,
		Name:             "Pro 托管",
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
	}
	sub := &UserSubscription{
		ID:                  101,
		UserID:              201,
		GroupID:             1,
		Status:              SubscriptionStatusActive,
		StartsAt:            now.Add(-24 * time.Hour),
		ExpiresAt:           now.Add(29 * 24 * time.Hour),
		FiveHourWindowStart: &winStart,
		FiveHourUsageUSD:    4.0,
		WeeklyWindowStart:   &winStart,
		WeeklyUsageUSD:      12.5,
	}

	svc := &SubscriptionService{now: func() time.Time { return now }}
	progress := svc.calculateProgress(sub, group)

	require.True(t, progress.HideUSDQuota)
	require.NotNil(t, progress.FiveHour)
	require.InDelta(t, 40.0, progress.FiveHour.Percentage, 0.001)
	require.Equal(t, 0.0, progress.FiveHour.LimitUSD)
	require.Equal(t, 0.0, progress.FiveHour.UsedUSD)
	require.Equal(t, 0.0, progress.FiveHour.RemainingUSD)

	require.NotNil(t, progress.Weekly)
	require.InDelta(t, 25.0, progress.Weekly.Percentage, 0.001)
	require.Equal(t, 0.0, progress.Weekly.LimitUSD)
	require.Equal(t, 0.0, progress.Weekly.UsedUSD)
	require.Equal(t, 0.0, progress.Weekly.RemainingUSD)
}
