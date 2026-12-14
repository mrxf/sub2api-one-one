package dto

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserSubscriptionFromService_HideUSDQuotaRedactsAmounts(t *testing.T) {
	now := time.Now().UTC()
	limit5h := 10.0
	limit7d := 50.0
	sub := &service.UserSubscription{
		ID:                  1,
		UserID:              2,
		GroupID:             3,
		StartsAt:            now.Add(-24 * time.Hour),
		ExpiresAt:           now.Add(29 * 24 * time.Hour),
		Status:              service.SubscriptionStatusActive,
		FiveHourWindowStart: &now,
		WeeklyWindowStart:   &now,
		FiveHourUsageUSD:    3.5,
		WeeklyUsageUSD:      12.5,
		Group: &service.Group{
			ID:               3,
			Name:             "Claude Pro Managed",
			Platform:         service.PlatformAnthropic,
			SubscriptionType: service.SubscriptionTypeSubscription,
			FiveHourLimitUSD: &limit5h,
			WeeklyLimitUSD:   &limit7d,
			HideUSDQuota:     true,
		},
	}

	userDTO := UserSubscriptionFromService(sub)
	require.NotNil(t, userDTO)
	require.True(t, userDTO.HasFiveHourLimit)
	require.True(t, userDTO.HasWeeklyLimit)
	require.NotNil(t, userDTO.FiveHourUsagePercent)
	require.InDelta(t, 35.0, *userDTO.FiveHourUsagePercent, 0.001)
	require.NotNil(t, userDTO.WeeklyUsagePercent)
	require.InDelta(t, 25.0, *userDTO.WeeklyUsagePercent, 0.001)

	// 用户侧 DTO 必须完全隐藏底层 USD 用量与限额
	require.Equal(t, 0.0, userDTO.FiveHourUsageUSD)
	require.Equal(t, 0.0, userDTO.DailyUsageUSD)
	require.Equal(t, 0.0, userDTO.WeeklyUsageUSD)
	require.Equal(t, 0.0, userDTO.MonthlyUsageUSD)
	require.NotNil(t, userDTO.Group)
	require.True(t, userDTO.Group.HideUSDQuota)
	require.Nil(t, userDTO.Group.FiveHourLimitUSD)
	require.Nil(t, userDTO.Group.DailyLimitUSD)
	require.Nil(t, userDTO.Group.WeeklyLimitUSD)
	require.Nil(t, userDTO.Group.MonthlyLimitUSD)

	// 管理员侧 DTO 保留完整 USD 明细
	adminDTO := UserSubscriptionFromServiceAdmin(sub)
	require.NotNil(t, adminDTO)
	require.Equal(t, 3.5, adminDTO.FiveHourUsageUSD)
	require.Equal(t, 12.5, adminDTO.WeeklyUsageUSD)
	require.NotNil(t, adminDTO.Group)
	require.NotNil(t, adminDTO.Group.FiveHourLimitUSD)
	require.Equal(t, 10.0, *adminDTO.Group.FiveHourLimitUSD)
	require.NotNil(t, adminDTO.Group.WeeklyLimitUSD)
	require.Equal(t, 50.0, *adminDTO.Group.WeeklyLimitUSD)
}
