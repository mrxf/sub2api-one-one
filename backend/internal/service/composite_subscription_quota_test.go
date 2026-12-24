package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

type compositeSubCapTestCache struct {
	BillingCache
	subData *SubscriptionCacheData
}

func (c *compositeSubCapTestCache) GetSubscriptionCache(context.Context, int64, int64) (*SubscriptionCacheData, error) {
	return c.subData, nil
}
func (c *compositeSubCapTestCache) SetSubscriptionCache(_ context.Context, _, _ int64, data *SubscriptionCacheData) error {
	c.subData = data
	return nil
}

func TestCompositeSubscription_PlatformSubLimitEnforcement(t *testing.T) {
	now := time.Now().UTC()
	win5h := now.Add(-1 * time.Hour)
	win7d := now.Add(-24 * time.Hour)
	limit5h := 30.0
	limit7d := 200.0

	group := &Group{
		ID:               99,
		Name:             "All-in-One Pass",
		Platform:         PlatformComposite,
		SubscriptionType: SubscriptionTypeSubscription,
		FiveHourLimitUSD: &limit5h,
		WeeklyLimitUSD:   &limit7d,
		HideUSDQuota:     true,
		QuotaWeights: []GroupQuotaWeight{
			{ModelPattern: "claude-opus-*", Multiplier: 1.8},
			{ModelPattern: "claude-*", Multiplier: 1.2},
			{ModelPattern: "gpt-*", Multiplier: 0.7},
			{ModelPattern: "gemini-*", Multiplier: 0.5},
		},
		PlatformSubLimits: GroupPlatformSubLimits{
			PlatformAnthropic: {FiveHourRatio: 0.4, WeeklyRatio: 0.35}, // 5h cap $12, weekly cap $70
		},
	}

	sub := &UserSubscription{
		ID:                  501,
		UserID:              10,
		GroupID:             99,
		Status:              SubscriptionStatusActive,
		StartsAt:            now.Add(-48 * time.Hour),
		ExpiresAt:           now.Add(28 * 24 * time.Hour),
		FiveHourWindowStart: &win5h,
		WeeklyWindowStart:   &win7d,
		FiveHourUsageUSD:    12.5, // total 5h ($12.5/$30) still has plenty of room
		WeeklyUsageUSD:      72.0, // total weekly ($72/$200) still has plenty of room
		PlatformUsage: SubscriptionPlatformUsageMap{
			PlatformAnthropic: {
				FiveHourUsageUSD: 12.1, // exceeded Claude 5h sub-cap ($30 * 0.40 = $12.00)
				WeeklyUsageUSD:   45.0,
			},
			PlatformOpenAI: {
				FiveHourUsageUSD: 0.4,
				WeeklyUsageUSD:   27.0,
			},
		},
	}

	cache := &compositeSubCapTestCache{
		subData: &SubscriptionCacheData{
			Status:        sub.Status,
			ExpiresAt:     sub.ExpiresAt,
			FiveHourUsage: sub.FiveHourUsageUSD,
			WeeklyUsage:   sub.WeeklyUsageUSD,
			PlatformUsage: domain.CloneSubscriptionPlatformUsage(sub.PlatformUsage),
		},
	}

	billingSvc := &BillingCacheService{
		cache: cache,
		cfg:   &config.Config{},
	}
	user := &User{ID: 10, Status: StatusActive}
	apiKey := &APIKey{ID: 1, UserID: 10, GroupID: &group.ID, Group: group, User: user}

	// 1. Direct Anthropic request is blocked with ErrSubscriptionPlatformLimitExceeded
	err := billingSvc.CheckBillingEligibility(context.Background(), user, apiKey, group, sub, PlatformAnthropic)
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrSubscriptionPlatformLimitExceeded), "expected ErrSubscriptionPlatformLimitExceeded, got %v", err)

	// 2. Claude Opus routed via Antigravity is ALSO blocked (no bypass via antigravity!)
	agClaudeCtx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:        true,
		TargetPlatform: PlatformAntigravity,
		PublicModel:    "claude-opus-4-6",
		UpstreamModel:  "claude-opus-4-6",
	})
	err = billingSvc.CheckBillingEligibility(agClaudeCtx, user, apiKey, group, sub, PlatformAntigravity)
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrSubscriptionPlatformLimitExceeded))

	// 3. GPT and Gemini requests continue working seamlessly on the exact same subscription!
	require.NoError(t, billingSvc.CheckBillingEligibility(context.Background(), user, apiKey, group, sub, PlatformOpenAI))
	require.NoError(t, billingSvc.CheckBillingEligibility(context.Background(), user, apiKey, group, sub, PlatformGemini))

	// 4. Composite pool attempt check also blocks anthropic while allowing openai/gemini
	require.ErrorIs(t, billingSvc.CheckUserPlatformQuotaEligibilityForRequest(context.Background(), user, group, sub, PlatformAnthropic), ErrSubscriptionPlatformLimitExceeded)
	require.NoError(t, billingSvc.CheckUserPlatformQuotaEligibilityForRequest(context.Background(), user, group, sub, PlatformOpenAI))
}

func TestGroupQuotaWeights_EffectiveCostDifferentiation(t *testing.T) {
	group := &Group{
		ID:               88,
		Platform:         PlatformComposite,
		SubscriptionType: SubscriptionTypeSubscription,
		RateMultiplier:   1.0,
		QuotaWeights: []GroupQuotaWeight{
			{ModelPattern: "claude-opus-*", Multiplier: 1.8},
			{ModelPattern: "claude-*", Multiplier: 1.2},
			{ModelPattern: "gpt-*", Multiplier: 0.7},
			{ModelPattern: "gemini-*", Multiplier: 0.5},
		},
	}

	require.InDelta(t, 1.8, group.ResolveQuotaWeight(PlatformAnthropic, "claude-opus-4-6"), 1e-9)
	require.InDelta(t, 1.8, group.ResolveQuotaWeight(PlatformAntigravity, "claude-opus-4-6"), 1e-9)
	require.InDelta(t, 1.2, group.ResolveQuotaWeight(PlatformAnthropic, "claude-sonnet-4-6"), 1e-9)
	require.InDelta(t, 0.7, group.ResolveQuotaWeight(PlatformOpenAI, "gpt-5.4"), 1e-9)
	require.InDelta(t, 0.5, group.ResolveQuotaWeight(PlatformGemini, "gemini-2.5-pro"), 1e-9)
	require.InDelta(t, 0.5, group.ResolveQuotaWeight(PlatformAntigravity, "gemini-2.5-flash"), 1e-9)
}

func TestNormalizeExpiredWindowsAt_ZerosPlatformUsage(t *testing.T) {
	now := time.Now().UTC()
	expired5h := now.Add(-6 * time.Hour)
	active7d := now.Add(-24 * time.Hour)

	subs := []UserSubscription{
		{
			ID:                  1,
			StartsAt:            now.Add(-48 * time.Hour),
			ExpiresAt:           now.Add(20 * 24 * time.Hour),
			FiveHourWindowStart: &expired5h,
			WeeklyWindowStart:   &active7d,
			FiveHourUsageUSD:    11.0,
			WeeklyUsageUSD:      50.0,
			PlatformUsage: SubscriptionPlatformUsageMap{
				PlatformAnthropic: {FiveHourUsageUSD: 8.0, WeeklyUsageUSD: 30.0},
				PlatformOpenAI:    {FiveHourUsageUSD: 3.0, WeeklyUsageUSD: 20.0},
			},
		},
	}

	normalizeExpiredWindowsAt(subs, now)
	require.Nil(t, subs[0].FiveHourWindowStart)
	require.Equal(t, 0.0, subs[0].FiveHourUsageUSD)
	require.Equal(t, 0.0, subs[0].PlatformWindowUsage(PlatformAnthropic).FiveHourUsageUSD)
	require.Equal(t, 0.0, subs[0].PlatformWindowUsage(PlatformOpenAI).FiveHourUsageUSD)
	// Weekly window is still active, so weekly platform usage must stay intact
	require.Equal(t, 30.0, subs[0].PlatformWindowUsage(PlatformAnthropic).WeeklyUsageUSD)
	require.Equal(t, 20.0, subs[0].PlatformWindowUsage(PlatformOpenAI).WeeklyUsageUSD)
}

func TestShouldEnforceClaudeCodeOnlyForRequest_CompositeScopedToAnthropic(t *testing.T) {
	anthropicGroup := &Group{Platform: PlatformAnthropic, ClaudeCodeOnly: true}
	compositeGroup := &Group{Platform: PlatformComposite, ClaudeCodeOnly: true}
	disabledGroup := &Group{Platform: PlatformComposite, ClaudeCodeOnly: false}

	baseCtx := context.Background()
	require.False(t, ShouldEnforceClaudeCodeOnlyForRequest(baseCtx, nil))
	require.False(t, ShouldEnforceClaudeCodeOnlyForRequest(baseCtx, disabledGroup))
	require.True(t, ShouldEnforceClaudeCodeOnlyForRequest(baseCtx, anthropicGroup))

	// Composite group: enforced for Anthropic, bypassed for OpenAI and Gemini
	ctxAnthropic := WithCompositeRouteDecision(baseCtx, CompositeRouteDecision{Matched: true, TargetPlatform: PlatformAnthropic})
	ctxOpenAI := WithCompositeRouteDecision(baseCtx, CompositeRouteDecision{Matched: true, TargetPlatform: PlatformOpenAI})
	ctxGemini := WithCompositeRouteDecision(baseCtx, CompositeRouteDecision{Matched: true, TargetPlatform: PlatformGemini})
	require.True(t, ShouldEnforceClaudeCodeOnlyForRequest(ctxAnthropic, compositeGroup))
	require.False(t, ShouldEnforceClaudeCodeOnlyForRequest(ctxOpenAI, compositeGroup))
	require.False(t, ShouldEnforceClaudeCodeOnlyForRequest(ctxGemini, compositeGroup))

	// Composite candidate pool: enforced only if Anthropic is among candidate platforms
	ctxPoolWithClaude := WithCompositeRouteDecision(baseCtx, CompositeRouteDecision{
		Matched:            true,
		CandidatePlatforms: []string{PlatformAnthropic, PlatformOpenAI},
	})
	ctxPoolNoClaude := WithCompositeRouteDecision(baseCtx, CompositeRouteDecision{
		Matched:            true,
		CandidatePlatforms: []string{PlatformOpenAI, PlatformGemini},
	})
	require.True(t, ShouldEnforceClaudeCodeOnlyForRequest(ctxPoolWithClaude, compositeGroup))
	require.False(t, ShouldEnforceClaudeCodeOnlyForRequest(ctxPoolNoClaude, compositeGroup))

	// Fail-safe when no composite route context is present
	require.True(t, ShouldEnforceClaudeCodeOnlyForRequest(baseCtx, compositeGroup))
}

