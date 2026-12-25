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

func TestUserSubscriptionFromService_CompositePlatformSubQuotasHideUSD(t *testing.T) {
	now := time.Now().UTC()
	limit5h := 30.0
	limit7d := 200.0
	sub := &service.UserSubscription{
		ID:                  11,
		UserID:              22,
		GroupID:             33,
		StartsAt:            now.Add(-24 * time.Hour),
		ExpiresAt:           now.Add(29 * 24 * time.Hour),
		Status:              service.SubscriptionStatusActive,
		FiveHourWindowStart: &now,
		WeeklyWindowStart:   &now,
		FiveHourUsageUSD:    9.0,
		WeeklyUsageUSD:      50.0,
		PlatformUsage: service.SubscriptionPlatformUsageMap{
			service.PlatformAnthropic: {FiveHourUsageUSD: 6.0, WeeklyUsageUSD: 35.0},
			service.PlatformOpenAI:    {FiveHourUsageUSD: 3.0, WeeklyUsageUSD: 15.0},
		},
		Group: &service.Group{
			ID:               33,
			Name:             "御三家全模型大会员",
			Platform:         service.PlatformComposite,
			SubscriptionType: service.SubscriptionTypeSubscription,
			FiveHourLimitUSD: &limit5h,
			WeeklyLimitUSD:   &limit7d,
			HideUSDQuota:     true,
			QuotaWeights: []service.GroupQuotaWeight{
				{ModelPattern: "claude-opus-*", Multiplier: 1.8},
				{ModelPattern: "gpt-*", Multiplier: 0.7},
				{ModelPattern: "gemini-*", Multiplier: 0.5},
			},
			PlatformSubLimits: service.GroupPlatformSubLimits{
				service.PlatformAnthropic: {FiveHourRatio: 0.4, WeeklyRatio: 0.35}, // $12 5h, $70 weekly
			},
		},
	}

	userDTO := UserSubscriptionFromService(sub)
	require.NotNil(t, userDTO)
	require.Equal(t, []string{service.PlatformAnthropic, service.PlatformOpenAI, service.PlatformGemini}, userDTO.IncludedPlatforms)
	require.Len(t, userDTO.PlatformSubQuotas, 1)
	sq := userDTO.PlatformSubQuotas[0]
	require.Equal(t, service.PlatformAnthropic, sq.Platform)
	require.True(t, sq.HasFiveHourLimit)
	require.True(t, sq.HasWeeklyLimit)
	require.NotNil(t, sq.FiveHourUsagePercent)
	require.InDelta(t, 50.0, *sq.FiveHourUsagePercent, 0.01) // $6 / $12 = 50%
	require.NotNil(t, sq.WeeklyUsagePercent)
	require.InDelta(t, 50.0, *sq.WeeklyUsagePercent, 0.01) // $35 / $70 = 50%
	// Strictly zeroed/nil USD fields for user DTO!
	require.Equal(t, 0.0, sq.FiveHourUsageUSD)
	require.Equal(t, 0.0, sq.WeeklyUsageUSD)
	require.Nil(t, sq.FiveHourLimitUSD)
	require.Nil(t, sq.WeeklyLimitUSD)

	// Admin DTO retains USD breakdown
	adminDTO := UserSubscriptionFromServiceAdmin(sub)
	require.Len(t, adminDTO.PlatformSubQuotas, 1)
	require.Equal(t, 6.0, adminDTO.PlatformSubQuotas[0].FiveHourUsageUSD)
	require.Equal(t, 35.0, adminDTO.PlatformSubQuotas[0].WeeklyUsageUSD)
	require.NotNil(t, adminDTO.PlatformSubQuotas[0].WeeklyLimitUSD)
	require.Equal(t, 70.0, *adminDTO.PlatformSubQuotas[0].WeeklyLimitUSD)
}

func TestUserSubscriptionFromService_MasksKiroForUserButKeepsAdminRaw(t *testing.T) {
	limit7d := 100.0
	sub := &service.UserSubscription{
		ID:       901,
		UserID:   7,
		GroupID:  44,
		StartsAt: time.Now().Add(-time.Hour),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Status:   service.SubscriptionStatusActive,
		Group: &service.Group{
			ID:               44,
			Name:             "Claude Pro + Kiro Mixed",
			Platform:         service.PlatformComposite,
			SubscriptionType: service.SubscriptionTypeSubscription,
			WeeklyLimitUSD:   &limit7d,
			QuotaWeights: []service.GroupQuotaWeight{
				{Platform: service.PlatformKiro, Multiplier: 1.0},
			},
			PlatformSubLimits: service.GroupPlatformSubLimits{
				service.PlatformKiro: {WeeklyRatio: 0.5},
			},
		},
	}

	userDTO := UserSubscriptionFromService(sub)
	require.NotNil(t, userDTO)
	require.Equal(t, []string{service.PlatformAnthropic}, userDTO.IncludedPlatforms)
	require.Len(t, userDTO.PlatformSubQuotas, 1)
	require.Equal(t, service.PlatformAnthropic, userDTO.PlatformSubQuotas[0].Platform)

	adminDTO := UserSubscriptionFromServiceAdmin(sub)
	require.NotNil(t, adminDTO)
	require.Len(t, adminDTO.PlatformSubQuotas, 1)
	require.Equal(t, service.PlatformKiro, adminDTO.PlatformSubQuotas[0].Platform)
}

