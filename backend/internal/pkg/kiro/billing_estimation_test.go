package kiro

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func specBenchmarkCoefficients() []KiroModelCoefficientRule {
	return []KiroModelCoefficientRule{
		{Pattern: "claude-opus-4-[56]*", KMiss: 6.78, KCache: 3.57, KOut: 328.0},
		{Pattern: "claude-opus-4-[78]*", KMiss: 11.09, KCache: 5.84, KOut: 656.0},
		{Pattern: "claude-opus-5*", KMiss: 19.64, KCache: 5.31, KOut: 593.0},
	}
}

func TestKiroBillingEstimation_SpecBenchmarkVectors(t *testing.T) {
	cfg := DefaultKiroBillingEstimationConfig()
	cfg.ModelCoefficients = specBenchmarkCoefficients()
	cfg.MaxCacheHitRatio = 1.0
	require.Equal(t, 10000, cfg.MinInversionInputTokens)
	require.InDelta(t, 0.0, cfg.FallbackCacheRatio, 1e-9)

	t.Run("Case 1: Claude Code multi-turn high cache hit (N_in=100000, N_out=1500, C=1.60)", func(t *testing.T) {
		res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
			RawInputTokens:  100000,
			OutputTokens:    1500,
			Credits:         1.60,
			HasMetering:     true,
			ModelCandidates: []string{"claude-opus-4-8"},
			IsMultiTurn:     true,
		}, cfg)

		require.Equal(t, KiroUsageSourceMeteringInversion, res.UsageSource)
		require.Equal(t, "claude-opus-4-[78]*", res.MatchedPattern)
		require.InDelta(t, 2.093, res.TheoreticalMaxCredits, 1e-9)
		require.InDelta(t, 93904.76190476, res.RawUnclampedCacheTokens, 1e-4)
		require.Equal(t, 93905, res.CacheReadInputTokens)
		require.Equal(t, 6095, res.UncachedInputTokens)
		require.Equal(t, 0, res.CacheCreationInputTokens)
		require.Equal(t, 1500, res.OutputTokens)
		require.Equal(t, 100000, res.TotalPromptTokens)

		// Audit metadata checks
		require.Equal(t, 100000, res.AuditMeta.RawInputTokens)
		require.Equal(t, 93905, res.AuditMeta.InferredCacheTokens)
		require.InDelta(t, 0.93905, res.AuditMeta.InferredCacheRatio, 1e-9)
		require.NotNil(t, res.AuditMeta.EstimatedCostRMB)
		// 130 / (10000 * 0.85) * 1.60 = 0.024470588...
		require.InDelta(t, 1.60*(130.0/(10000.0*0.85)), *res.AuditMeta.EstimatedCostRMB, 1e-9)
	})

	t.Run("Case 2: Single-turn batch zero cache (anti-arbitrage lower bound clamp)", func(t *testing.T) {
		res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
			RawInputTokens:  50000,
			OutputTokens:    1000,
			Credits:         1.215,
			HasMetering:     true,
			ModelCandidates: []string{"claude-opus-4-8"},
			IsMultiTurn:     false,
		}, cfg)

		require.Equal(t, KiroUsageSourceMeteringInversion, res.UsageSource)
		require.InDelta(t, 1.2105, res.TheoreticalMaxCredits, 1e-9)
		require.InDelta(t, -857.142857, res.RawUnclampedCacheTokens, 1e-3)
		require.Equal(t, 0, res.CacheReadInputTokens)
		require.Equal(t, 50000, res.UncachedInputTokens)
		require.Equal(t, 1000, res.OutputTokens)
		require.InDelta(t, 0.0, res.AuditMeta.InferredCacheRatio, 1e-9)
	})

	t.Run("Case 3: Tokenizer drift upper bound clamp to N_in", func(t *testing.T) {
		res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
			RawInputTokens:  80000,
			OutputTokens:    500,
			Credits:         0.60,
			HasMetering:     true,
			ModelCandidates: []string{"claude-opus-4.8"}, // dotted upstream ID also matches
			IsMultiTurn:     true,
		}, cfg)

		require.Equal(t, KiroUsageSourceMeteringInversion, res.UsageSource)
		require.InDelta(t, 1.2152, res.TheoreticalMaxCredits, 1e-9)
		require.InDelta(t, 117180.95238, res.RawUnclampedCacheTokens, 1e-2)
		require.Equal(t, 80000, res.CacheReadInputTokens)
		require.Equal(t, 0, res.UncachedInputTokens)
		require.Equal(t, 500, res.OutputTokens)
		require.InDelta(t, 1.0, res.AuditMeta.InferredCacheRatio, 1e-9)
	})

	t.Run("Case 4: Short context noise threshold protection (N_in=4500 < 10000)", func(t *testing.T) {
		res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
			RawInputTokens:  4500,
			OutputTokens:    800,
			Credits:         0.55,
			HasMetering:     true,
			ModelCandidates: []string{"claude-opus-4-8"},
			IsMultiTurn:     true,
		}, cfg)

		require.Equal(t, KiroUsageSourceShortContextSkip, res.UsageSource)
		require.Equal(t, 0, res.CacheReadInputTokens)
		require.Equal(t, 4500, res.UncachedInputTokens)
		require.Equal(t, 800, res.OutputTokens)
	})

	t.Run("Case 5A: Missing meteringEvent fallback (C=0 -> fallback_no_metering)", func(t *testing.T) {
		res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
			RawInputTokens:  60000,
			OutputTokens:    900,
			Credits:         0,
			HasMetering:     false,
			ModelCandidates: []string{"claude-opus-4-8"},
			IsMultiTurn:     true,
		}, cfg)

		require.Equal(t, KiroUsageSourceFallbackNoMetering, res.UsageSource)
		require.Equal(t, 0, res.CacheReadInputTokens)
		require.Equal(t, 60000, res.UncachedInputTokens)
		require.Nil(t, res.AuditMeta.EstimatedCostRMB)
	})

	t.Run("Case 5B: Credit floor guard triggered (Quota_token=$0.04, C=2.0, min_usd=0.04 -> $0.08)", func(t *testing.T) {
		finalUSD, floorUSD, triggered := CalculateKiroCreditFloorUSD(0.04, 2.0, 0.04)
		require.True(t, triggered)
		require.InDelta(t, 0.08, floorUSD, 1e-9)
		require.InDelta(t, 0.08, finalUSD, 1e-9)

		// When min_usd_quota_per_credit == 0, floor guard is disabled
		finalDisabled, floorDisabled, triggeredDisabled := CalculateKiroCreditFloorUSD(0.04, 2.0, 0)
		require.False(t, triggeredDisabled)
		require.InDelta(t, 0.0, floorDisabled, 1e-9)
		require.InDelta(t, 0.04, finalDisabled, 1e-9)
	})
}

func TestKiroBillingEstimation_RealProductionOpus55AndLegacyMigration(t *testing.T) {
	defaultCfg := DefaultKiroBillingEstimationConfig()
	require.Equal(t, KiroBillingSchemaVersionCurrent, defaultCfg.SchemaVersion)
	require.True(t, defaultCfg.SessionCompanionCache)
	require.InDelta(t, 0.85, defaultCfg.MaxCacheHitRatio, 1e-9)
	require.InDelta(t, 0.06, defaultCfg.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.InDelta(t, 0.12, defaultCfg.CostAccounting.MaxUSDQuotaPerCredit, 1e-9)

	// 1. Default out-of-the-box config caps MaxCacheHitRatio at 85% and splits uncached prefix
	// into cache_creation_input_tokens (1.25x) + 2 trailing input_tokens when HasCacheControl=true and nCache > 0,
	// eliminating "$0.01 giveaway" pricing on Claude Code Opus 5.5 turns (N_in=31127, N_out=240, C=0.22):
	prodTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:  31127,
		OutputTokens:    240,
		Credits:         0.22,
		HasMetering:     true,
		ModelCandidates: []string{"claude-opus-5-5"},
		IsMultiTurn:     true,
		HasCacheControl: true,
	}, defaultCfg)
	require.Equal(t, KiroUsageSourceMeteringInversion, prodTurn.UsageSource)
	// Raw unclamped: C_max = (12.28*31127 + 221.07*240)/1e6 = 0.4353 -> nHatCache = (0.4353 - 0.22)/8.955 * 1e6 = 24,042 (77.24% < 85%)
	require.Equal(t, 24042, prodTurn.CacheReadInputTokens)
	require.Equal(t, 7083, prodTurn.CacheCreationInputTokens)
	require.Equal(t, 2, prodTurn.UncachedInputTokens)
	require.Equal(t, 31127, prodTurn.CacheReadInputTokens+prodTurn.CacheCreationInputTokens+prodTurn.UncachedInputTokens)
	require.InDelta(t, 0.7724, prodTurn.AuditMeta.InferredCacheRatio, 1e-3)

	// 2. When Kiro injects 16,843 hidden IDE system prompt tokens (UpstreamPromptTokens=47,970 > RawInputTokens=31,127)
	// and 5,000 user tokens missed cache (C_up = 42,970), ALL 5,000 uncached tokens belong to the user's prompt
	// rather than being diluted by 31127/47970:
	creditsWith5kUserMiss := (12.28*5000.0 + 3.325*42970.0 + 221.07*240.0) / 1e6
	hiddenPrefixTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:       31127,
		UpstreamPromptTokens: 47970,
		OutputTokens:         240,
		BilledOutputTokens:   240,
		Credits:              creditsWith5kUserMiss,
		HasMetering:          true,
		ModelCandidates:      []string{"claude-opus-5.5"},
		IsMultiTurn:          true,
		HasCacheControl:      true,
	}, defaultCfg)
	require.Equal(t, 26127, hiddenPrefixTurn.CacheReadInputTokens) // 31,127 - 5,000 = 26,127 (83.94% <= 85%)
	require.Equal(t, 4998, hiddenPrefixTurn.CacheCreationInputTokens)
	require.Equal(t, 2, hiddenPrefixTurn.UncachedInputTokens)

	// 3. Ultra-high cache turn (N_in=45899, N_out=156, C=0.19 -> raw ~99.3%) is capped at 85% by defaultCfg,
	// and reaches 45,575 when MaxCacheHitRatio=1.0:
	cappedTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:  45899,
		OutputTokens:    156,
		Credits:         0.19,
		HasMetering:     true,
		ModelCandidates: []string{"claude-opus-5.5"},
		IsMultiTurn:     true,
		HasCacheControl: true,
	}, defaultCfg)
	require.Equal(t, 39014, cappedTurn.CacheReadInputTokens) // round(45899 * 0.85)
	require.Equal(t, 6883, cappedTurn.CacheCreationInputTokens)
	require.Equal(t, 2, cappedTurn.UncachedInputTokens)

	unclampedCfg := defaultCfg
	unclampedCfg.MaxCacheHitRatio = 1.0
	rawTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:  45899,
		OutputTokens:    156,
		Credits:         0.19,
		HasMetering:     true,
		ModelCandidates: []string{"claude-opus-5.5"},
		IsMultiTurn:     true,
	}, unclampedCfg)
	require.Equal(t, 45575, rawTurn.CacheReadInputTokens)
	require.Equal(t, 324, rawTurn.UncachedInputTokens)

	// 4. Production synchronous companion request (46,810 input, 79 output, 0.76 credits, HasCacheControl=true):
	//    (a) Cold standalone turn (no active warm session) bills at 1.0x input_tokens (0 cache_creation surcharge)
	//        and is further bounded by CalculateKiroCreditCeilingUSD (0.76 * 0.12 = $0.0912 vs $0.188820).
	userCfg := defaultCfg
	userCfg.MaxCacheHitRatio = 0.95
	coldSyncTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:       46810,
		UpstreamPromptTokens: 60460,
		OutputTokens:         79,
		BilledOutputTokens:   79,
		Credits:              0.76,
		HasMetering:          true,
		ModelCandidates:      []string{"claude-opus-5-5"},
		IsMultiTurn:          false,
		HasCacheControl:      true,
	}, userCfg)
	require.Equal(t, 0, coldSyncTurn.CacheReadInputTokens)
	require.Equal(t, 0, coldSyncTurn.CacheCreationInputTokens)
	require.Equal(t, 46810, coldSyncTurn.UncachedInputTokens)
	cappedUSD, ceilingUSD, ceilingTriggered := CalculateKiroCreditCeilingUSD(0.188820, 0.76, 0.12)
	require.True(t, ceilingTriggered)
	require.InDelta(t, 0.0912, ceilingUSD, 1e-9)
	require.InDelta(t, 0.0912, cappedUSD, 1e-9)

	//    (b) Same synchronous helper request inside a warm active session (CompanionCachedTokens=78330, ratio=0.95)
	//        inherits active-session cache hit ratio (44,470 cached + 2,338 cache_creation + 2 uncached -> ~$0.0222)!
	warmCompanionTurn := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:        46810,
		UpstreamPromptTokens:  60460,
		OutputTokens:          79,
		BilledOutputTokens:    79,
		Credits:               0.76,
		HasMetering:           true,
		ModelCandidates:       []string{"claude-opus-5-5"},
		IsMultiTurn:           false,
		HasCacheControl:       true,
		AllowSessionCompanion: true,
		CompanionCachedTokens: 78330,
		CompanionCachedRatio:  0.95,
	}, userCfg)
	require.Equal(t, KiroUsageSourceSessionCompanion, warmCompanionTurn.UsageSource)
	require.Equal(t, 44470, warmCompanionTurn.CacheReadInputTokens)
	require.Equal(t, 2338, warmCompanionTurn.CacheCreationInputTokens)
	require.Equal(t, 2, warmCompanionTurn.UncachedInputTokens)

	// 5. Persisted v0.2.35-v0.2.38 JSON auto-upgrades to schema_version=3:
	//    - Legacy v0.2.35 JSON (min_usd=0.04, no schema_version) -> min=0.06, max=0.12, session_companion_cache=true.
	//    - v0.2.38 user-edited JSON (schema_version=2, max_cache_hit_ratio=0.95, min_usd=0.04) preserves 0.95 & 0.04 while adding max=0.12 & session_companion_cache=true.
	legacyJSON := `{"enabled":true,"min_inversion_input_tokens":10000,"fallback_cache_ratio":0,"tokenizer_scale_factor":1,"short_multi_turn_strategy":"zero","allow_unmapped_prefix_hit":true,"cost_accounting":{"package_cost_rmb":130,"package_credits":10000,"risk_loss_rate":0.15,"min_usd_quota_per_credit":0.04},"model_coefficients":[{"pattern":"claude-opus-4-[56]*","k_miss":6.78,"k_cache":3.57,"k_out":328},{"pattern":"claude-opus-4-[78]*","k_miss":11.09,"k_cache":5.84,"k_out":656},{"pattern":"claude-opus-5*","k_miss":19.64,"k_cache":5.31,"k_out":593}]}`
	parsed, err := ParseKiroBillingEstimationJSON(legacyJSON, DefaultKiroBillingEstimationConfig())
	require.NoError(t, err)
	require.Equal(t, KiroBillingSchemaVersionCurrent, parsed.SchemaVersion)
	require.True(t, parsed.SessionCompanionCache)
	require.InDelta(t, 0.85, parsed.MaxCacheHitRatio, 1e-9)
	require.InDelta(t, 0.06, parsed.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.InDelta(t, 0.12, parsed.CostAccounting.MaxUSDQuotaPerCredit, 1e-9)
	require.Len(t, parsed.ModelCoefficients, 6)
	require.InDelta(t, 12.28, parsed.ModelCoefficients[0].KMiss, 1e-9)
	require.Equal(t, KiroShortMultiTurnPrefixOverlap, parsed.ShortMultiTurnStrategy)

	v0238CustomJSON := `{"schema_version":2,"enabled":true,"min_inversion_input_tokens":10000,"max_cache_hit_ratio":0.95,"fallback_cache_ratio":0,"tokenizer_scale_factor":1,"cost_accounting":{"package_cost_rmb":130,"package_credits":10000,"risk_loss_rate":0.15,"min_usd_quota_per_credit":0.04},"model_coefficients":[{"pattern":"claude-opus-5-[56]*","k_miss":12.28,"k_cache":3.325,"k_out":221.07}]}`
	parsedV0238Custom, err := ParseKiroBillingEstimationJSON(v0238CustomJSON, DefaultKiroBillingEstimationConfig())
	require.NoError(t, err)
	require.Equal(t, 3, parsedV0238Custom.SchemaVersion)
	require.True(t, parsedV0238Custom.SessionCompanionCache)
	require.InDelta(t, 0.95, parsedV0238Custom.MaxCacheHitRatio, 1e-9)
	require.InDelta(t, 0.04, parsedV0238Custom.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.InDelta(t, 0.12, parsedV0238Custom.CostAccounting.MaxUSDQuotaPerCredit, 1e-9)
}

func TestMatchKiroModelCoefficients_PatternsAndUnmapped(t *testing.T) {
	rules := DefaultKiroModelCoefficients()

	// Opus 5.5 / 5.6 -> 12.28 / 3.325 / 221.07
	for _, model := range []string{"claude-opus-5-5", "claude-opus-5.5", "claude-opus-5.5-thinking", "claude-opus-5.6"} {
		rule, ok := MatchKiroModelCoefficients(rules, model)
		require.True(t, ok, "expected match for %s", model)
		require.InDelta(t, 12.28, rule.KMiss, 1e-9, "wrong rule for %s", model)
	}

	// Opus 5.0 -> 6.965 / 3.684 / 245.0
	for _, model := range []string{"claude-opus-5", "claude-opus-5-0"} {
		rule, ok := MatchKiroModelCoefficients(rules, model)
		require.True(t, ok, "expected match for %s", model)
		require.InDelta(t, 6.965, rule.KMiss, 1e-9, "wrong rule for %s", model)
		require.InDelta(t, 245.0, rule.KOut, 1e-9, "wrong rule for %s", model)
	}

	// Opus 4.7 / 4.8 -> 6.965 / 3.685 / 247.0
	for _, model := range []string{"claude-opus-4-7", "claude-opus-4.7", "claude-opus-4-8", "claude-opus-4.8", "claude-opus-4-8-thinking"} {
		rule, ok := MatchKiroModelCoefficients(rules, model)
		require.True(t, ok, "expected match for %s", model)
		require.InDelta(t, 6.965, rule.KMiss, 1e-9, "wrong rule for %s", model)
		require.InDelta(t, 247.0, rule.KOut, 1e-9, "wrong rule for %s", model)
	}

	// Opus 4.5 / 4.6 -> 6.98 / 3.70 / 248.0
	for _, model := range []string{"claude-opus-4-5", "claude-opus-4-5-20251101", "claude-opus-4-6", "claude-opus-4.6", "claude-opus-4.6-thinking"} {
		rule, ok := MatchKiroModelCoefficients(rules, model)
		require.True(t, ok, "expected match for %s", model)
		require.InDelta(t, 6.98, rule.KMiss, 1e-9, "wrong rule for %s", model)
	}

	// Sonnet 5.5 -> 7.97 / 2.15 / 145.0; Sonnet 4.5 / 4.6 / 5 -> 4.116 / 2.177 / 146.0
	sonnet55, ok := MatchKiroModelCoefficients(rules, "claude-sonnet-5-5")
	require.True(t, ok)
	require.InDelta(t, 7.97, sonnet55.KMiss, 1e-9)
	for _, model := range []string{"claude-sonnet-4-5", "claude-sonnet-4.6", "claude-sonnet-5"} {
		rule, ok := MatchKiroModelCoefficients(rules, model)
		require.True(t, ok, "expected match for %s", model)
		require.InDelta(t, 4.116, rule.KMiss, 1e-9, "wrong rule for %s", model)
	}

	// Unmapped Haiku / DeepSeek must NOT match Opus or Sonnet rules
	for _, model := range []string{"claude-haiku-4-5", "claude-haiku-5.5", "deepseek-3.2"} {
		_, ok := MatchKiroModelCoefficients(rules, model)
		require.False(t, ok, "expected unmapped for %s", model)
	}
}

func TestKiroBillingEstimation_ScaleFactorContextDiagnosticAndUnmappedFallback(t *testing.T) {
	cfg := DefaultKiroBillingEstimationConfig()
	cfg.TokenizerScaleFactor = 1.05

	// Unmapped Haiku model with multi-turn prefix match and contextUsageEvent diagnostic
	res := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:         20000,
		OutputTokens:           400,
		Credits:                0.15,
		HasMetering:            true,
		ModelCandidates:        []string{"claude-haiku-4-5"},
		IsMultiTurn:            true,
		PrefixMatchedTokens:    16000,
		HasContextUsage:        true,
		ContextUsagePercentage: 12.5, // 12.5% * 200,000 = 25,000 diagnostic tokens (must NOT overwrite calibrated N_in=21000!)
	}, cfg)

	require.Equal(t, KiroUsageSourceFallbackUnmappedModel, res.UsageSource)
	require.Equal(t, 21000, res.CalibratedInputTokens)
	require.Equal(t, 16000, res.CacheReadInputTokens)
	require.Equal(t, 5000, res.UncachedInputTokens)
	require.NotNil(t, res.UpstreamEstContextTokens)
	require.Equal(t, 25000, *res.UpstreamEstContextTokens)
}

func TestKiroBillingEstimation_StreamingAndNonStreamingEventStreamLifecycle(t *testing.T) {
	cfg := DefaultKiroBillingEstimationConfig()
	cfg.ModelCoefficients = specBenchmarkCoefficients()
	cfg.MaxCacheHitRatio = 1.0

	buildMeteringFrames := func(t *testing.T) *bytes.Buffer {
		t.Helper()
		buf := bytes.NewBuffer(nil)
		_, _ = buf.Write(buildEventStreamFrame(t, "assistantResponseEvent", map[string]any{
			"assistantResponseEvent": map[string]any{"content": "ok"},
		}))
		// Provide exact outputTokens=1500 via metadataEvent so Test Vector 1 holds deterministically
		_, _ = buf.Write(buildEventStreamFrame(t, "messageMetadataEvent", map[string]any{
			"messageMetadataEvent": map[string]any{
				"tokenUsage": map[string]any{
					"outputTokens": 1500,
				},
			},
		}))
		_, _ = buf.Write(buildEventStreamFrame(t, "contextUsageEvent", map[string]any{
			"contextUsageEvent": map[string]any{"contextUsagePercentage": 10.6}, // 10.6% * 1M = 106,000 diagnostic
		}))
		_, _ = buf.Write(buildEventStreamFrame(t, "meteringEvent", map[string]any{
			"meteringEvent": map[string]any{"usage": 1.60},
		}))
		return buf
	}

	reqCtx := KiroRequestContext{
		UpstreamModelID: "claude-opus-4.8",
		CacheInversion: &KiroCacheInversionRequest{
			Config:         cfg,
			RawInputTokens: 100000,
			IsMultiTurn:    true,
		},
	}

	t.Run("Streaming SSE lifecycle: message_start zero placeholders -> message_delta final inverted usage", func(t *testing.T) {
		var sseOut bytes.Buffer
		res, err := StreamEventStreamAsAnthropicWithContext(
			context.Background(),
			buildMeteringFrames(t),
			&sseOut,
			"claude-opus-4-8",
			100000,
			reqCtx,
		)
		require.NoError(t, err)
		require.NotNil(t, res)

		// 1. message_start MUST have zero placeholders for all 4 billing fields
		msgStart := gjson.ParseBytes(extractSSEEventData(t, sseOut.String(), "message_start")).Get("message.usage")
		require.True(t, msgStart.Get("input_tokens").Exists())
		require.True(t, msgStart.Get("cache_creation_input_tokens").Exists())
		require.True(t, msgStart.Get("cache_read_input_tokens").Exists())
		require.True(t, msgStart.Get("output_tokens").Exists())
		require.Equal(t, 0, int(msgStart.Get("input_tokens").Int()))
		require.Equal(t, 0, int(msgStart.Get("cache_creation_input_tokens").Int()))
		require.Equal(t, 0, int(msgStart.Get("cache_read_input_tokens").Int()))
		require.Equal(t, 0, int(msgStart.Get("output_tokens").Int()))

		// 2. message_delta MUST carry all 4 final inverted billing fields
		msgDelta := gjson.ParseBytes(extractSSEEventData(t, sseOut.String(), "message_delta")).Get("usage")
		require.Equal(t, 6095, int(msgDelta.Get("input_tokens").Int()))
		require.Equal(t, 0, int(msgDelta.Get("cache_creation_input_tokens").Int()))
		require.Equal(t, 93905, int(msgDelta.Get("cache_read_input_tokens").Int()))
		require.Equal(t, 1500, int(msgDelta.Get("output_tokens").Int()))
		require.InDelta(t, 1.60, msgDelta.Get("_sub2api_kiro_credits").Float(), 1e-9)
		require.Equal(t, KiroUsageSourceMeteringInversion, msgDelta.Get("_sub2api_kiro_billing_meta.usage_source").String())

		// 3. StreamResult.Usage matches
		require.Equal(t, 6095, res.Usage.InputTokens)
		require.Equal(t, 93905, res.Usage.CacheReadInputTokens)
		require.Equal(t, 0, res.Usage.CacheCreationInputTokens)
		require.Equal(t, 1500, res.Usage.OutputTokens)
		require.NotNil(t, res.Usage.BillingMeta)
		require.NotNil(t, res.Usage.BillingMeta.UpstreamEstContextTokens)
		require.Equal(t, 106000, *res.Usage.BillingMeta.UpstreamEstContextTokens)
	})

	t.Run("Non-streaming JSON lifecycle: final inverted usage without internal fields", func(t *testing.T) {
		parsed, err := ParseNonStreamingEventStreamWithContext(buildMeteringFrames(t), "claude-opus-4-8", reqCtx)
		require.NoError(t, err)
		require.NotNil(t, parsed)

		u := gjson.GetBytes(parsed.ResponseBody, "usage")
		require.Equal(t, 6095, int(u.Get("input_tokens").Int()))
		require.Equal(t, 0, int(u.Get("cache_creation_input_tokens").Int()))
		require.Equal(t, 93905, int(u.Get("cache_read_input_tokens").Int()))
		require.Equal(t, 1500, int(u.Get("output_tokens").Int()))
		require.False(t, u.Get("_sub2api_kiro_billing_meta").Exists())
		require.NotNil(t, parsed.Usage.BillingMeta)
		require.Equal(t, KiroUsageSourceMeteringInversion, parsed.Usage.BillingMeta.UsageSource)
	})
}
