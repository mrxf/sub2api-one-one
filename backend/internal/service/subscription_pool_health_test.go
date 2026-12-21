package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildSubscriptionPoolHealthReport_MetricsAndAlerts(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	activeWin := now.Add(-1 * time.Hour)
	expiredWin := now.Add(-6 * time.Hour)
	futureCooldown := now.Add(30 * time.Minute)

	limit5h := 10.0
	limit7d := 50.0

	// Group 1: Managed seat group with 2 healthy accounts, 3 active seats (1 heavy + 1 throttled 5h, 1 expired 5h window)
	managedGroup := &Group{
		ID:               10,
		Name:             "Claude Pro 托管席位",
		Platform:         PlatformAnthropic,
		SubscriptionType: SubscriptionTypeSubscription,
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
	}

	// Group 2: Critical group with 2 active seats and 0 healthy accounts
	criticalGroup := &Group{
		ID:               20,
		Name:             "Claude Max 托管席位",
		Platform:         PlatformAnthropic,
		SubscriptionType: SubscriptionTypeSubscription,
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
	}

	report := buildSubscriptionPoolHealthReport([]poolGroupHealthInput{
		{
			Group: managedGroup,
			Subscriptions: []UserSubscription{
				{
					ID: 1, GroupID: 10, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(28 * 24 * time.Hour),
					FiveHourWindowStart: &activeWin, FiveHourUsageUSD: 9.5, // >= 90% throttled
					WeeklyWindowStart: &activeWin, WeeklyUsageUSD: 42.0,    // >= 80% heavy
				},
				{
					ID: 2, GroupID: 10, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(28 * 24 * time.Hour),
					FiveHourWindowStart: &expiredWin, FiveHourUsageUSD: 9.8, // expired >5h, should normalize to 0
					WeeklyWindowStart: &activeWin, WeeklyUsageUSD: 18.0,
				},
				{
					ID: 3, GroupID: 10, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(28 * 24 * time.Hour),
					WeeklyWindowStart: &activeWin, WeeklyUsageUSD: 15.0,
				},
			},
			Accounts: []poolAccountSnapshot{
				{Status: StatusActive, Schedulable: true},
				{Status: StatusActive, Schedulable: true},
				{Status: StatusActive, Schedulable: true, RateLimitResetAt: &futureCooldown},
				{Status: "error", Schedulable: false},
			},
		},
		{
			Group: criticalGroup,
			Subscriptions: []UserSubscription{
				{
					ID: 4, GroupID: 20, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-24 * time.Hour), ExpiresAt: now.Add(29 * 24 * time.Hour),
					WeeklyWindowStart: &activeWin, WeeklyUsageUSD: 10.0,
				},
				{
					ID: 5, GroupID: 20, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-24 * time.Hour), ExpiresAt: now.Add(29 * 24 * time.Hour),
					WeeklyWindowStart: &activeWin, WeeklyUsageUSD: 5.0,
				},
			},
			Accounts: []poolAccountSnapshot{
				{Status: StatusActive, Schedulable: true, RateLimitResetAt: &futureCooldown},
			},
		},
	}, now)

	require.Equal(t, 2, report.Summary.TotalGroups)
	require.Equal(t, 2, report.Summary.ManagedGroups)
	require.Equal(t, 5, report.Summary.ActiveSeats)
	require.Equal(t, 1, report.Summary.HeavySeats)
	require.Equal(t, 1, report.Summary.ThrottledFiveHourSeats)
	require.Equal(t, 250.0, report.Summary.TotalCommittedWeeklyUSD)
	require.Equal(t, 90.0, report.Summary.TotalActualWeeklyUsedUSD)
	require.InDelta(t, 36.0, report.Summary.AvgWeeklyUtilizationPct, 0.1)
	require.Equal(t, 2, report.Summary.TotalHealthyAccounts)
	require.Equal(t, 1, report.Summary.CriticalGroups)
	require.Equal(t, 1, report.Summary.WarningGroups)

	// Critical group should be sorted first
	require.Len(t, report.Groups, 2)
	require.Equal(t, int64(20), report.Groups[0].GroupID)
	require.Equal(t, PoolHealthLevelCritical, report.Groups[0].HealthLevel)
	require.Contains(t, report.Groups[0].AlertReasons, PoolAlertNoHealthyAccounts)
	require.Equal(t, 0, report.Groups[0].HealthyAccounts)
	require.Equal(t, 1, report.Groups[0].RateLimitedAccounts)

	// Managed group metrics
	g1 := report.Groups[1]
	require.Equal(t, int64(10), g1.GroupID)
	require.Equal(t, 3, g1.ActiveSeats)
	require.Equal(t, 1, g1.ActiveFiveHourSeats) // expired 5h window excluded
	require.Equal(t, 9.5, g1.ActualFiveHourUsedUSD)
	require.Equal(t, 1, g1.ThrottledFiveHourSeats)
	require.Equal(t, 1, g1.HeavySeats)
	require.Equal(t, 150.0, g1.CommittedWeeklyUSD)
	require.Equal(t, 75.0, g1.ActualWeeklyUsedUSD)
	require.InDelta(t, 50.0, g1.AvgWeeklyUtilizationPct, 0.1)
	require.Equal(t, 2, g1.HealthyAccounts)
	require.Equal(t, 1, g1.RateLimitedAccounts)
	require.Equal(t, 1, g1.ErrorAccounts)
	require.InDelta(t, 1.5, g1.SeatsPerHealthyAccount, 0.01)
	require.Equal(t, PoolHealthLevelWarning, g1.HealthLevel) // 1/3 >= 30% 5h throttled
	require.Contains(t, g1.AlertReasons, PoolAlertHighFiveHourThrottle)
}

func TestBuildSubscriptionPoolHealthReport_CompositePlatformDegradedAlert(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	activeWin := now.Add(-1 * time.Hour)
	limit5h := 30.0
	limit7d := 200.0

	compositeGroup := &Group{
		ID:               99,
		Name:             "All-in-One Pass",
		Platform:         PlatformComposite,
		SubscriptionType: SubscriptionTypeSubscription,
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
	}

	report := buildSubscriptionPoolHealthReport([]poolGroupHealthInput{
		{
			Group: compositeGroup,
			Subscriptions: []UserSubscription{
				{
					ID: 1, GroupID: 99, Status: SubscriptionStatusActive,
					StartsAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(28 * 24 * time.Hour),
					FiveHourWindowStart: &activeWin, WeeklyWindowStart: &activeWin,
					FiveHourUsageUSD: 10.0, WeeklyUsageUSD: 60.0,
					PlatformUsage: SubscriptionPlatformUsageMap{
						PlatformAnthropic: {FiveHourUsageUSD: 4.0, WeeklyUsageUSD: 24.0},
						PlatformOpenAI:    {FiveHourUsageUSD: 4.0, WeeklyUsageUSD: 24.0},
						PlatformGemini:    {FiveHourUsageUSD: 2.0, WeeklyUsageUSD: 12.0},
					},
				},
			},
			Accounts: []poolAccountSnapshot{
				// All Claude accounts dead/banned, while OpenAI and Gemini are healthy!
				{Platform: PlatformAnthropic, Status: StatusError, Schedulable: false},
				{Platform: PlatformAnthropic, Status: StatusError, Schedulable: false},
				{Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
				{Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
				{Platform: PlatformGemini, Status: StatusActive, Schedulable: true},
			},
		},
	}, now)

	require.Len(t, report.Groups, 1)
	g := report.Groups[0]
	require.Equal(t, 3, g.HealthyAccounts)
	require.Equal(t, PoolHealthLevelCritical, g.HealthLevel)
	require.Contains(t, g.AlertReasons, PoolAlertPlatformDegraded)
	require.Len(t, g.PlatformBreakdown, 3)

	require.Equal(t, PlatformAnthropic, g.PlatformBreakdown[0].Platform)
	require.Equal(t, 0, g.PlatformBreakdown[0].HealthyAccounts)
	require.Equal(t, 2, g.PlatformBreakdown[0].ErrorAccounts)
	require.InDelta(t, 40.0, g.PlatformBreakdown[0].WeeklySharePct, 0.1)

	require.Equal(t, PlatformOpenAI, g.PlatformBreakdown[1].Platform)
	require.Equal(t, 2, g.PlatformBreakdown[1].HealthyAccounts)
	require.InDelta(t, 40.0, g.PlatformBreakdown[1].WeeklySharePct, 0.1)

	require.Equal(t, PlatformGemini, g.PlatformBreakdown[2].Platform)
	require.Equal(t, 1, g.PlatformBreakdown[2].HealthyAccounts)
	require.InDelta(t, 20.0, g.PlatformBreakdown[2].WeeklySharePct, 0.1)
}

