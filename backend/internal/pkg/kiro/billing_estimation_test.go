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
	cfg := DefaultKiroBillingEstimationConfig()

	// Live production Turn N: claude-opus-5-5, N_in=45066, N_out=874, C=0.35 -> ~98.3% cache hit (44,291 / 45,066)
	turn1 := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:  45066,
		OutputTokens:    874,
		Credits:         0.35,
		HasMetering:     true,
		ModelCandidates: []string{"claude-opus-5-5"},
		IsMultiTurn:     true,
	}, cfg)
	require.Equal(t, KiroUsageSourceMeteringInversion, turn1.UsageSource)
	require.Equal(t, 44291, turn1.CacheReadInputTokens)
	require.Equal(t, 775, turn1.UncachedInputTokens)
	require.InDelta(t, 0.9828, turn1.AuditMeta.InferredCacheRatio, 1e-3)

	// Live production Turn N+1: claude-opus-5-5, N_in=45899, N_out=156, C=0.19 -> ~99.3% cache hit (45,575 / 45,899)
	turn2 := InvertKiroCacheFromMetering(KiroCacheInversionInput{
		RawInputTokens:  45899,
		OutputTokens:    156,
		Credits:         0.19,
		HasMetering:     true,
		ModelCandidates: []string{"claude-opus-5.5"},
		IsMultiTurn:     true,
	}, cfg)
	require.Equal(t, KiroUsageSourceMeteringInversion, turn2.UsageSource)
	require.Equal(t, 45575, turn2.CacheReadInputTokens)
	require.Equal(t, 324, turn2.UncachedInputTokens)
	require.InDelta(t, 0.9929, turn2.AuditMeta.InferredCacheRatio, 1e-3)

	// Persisted unmodified v0.2.35 JSON auto-upgrades to 2026 calibrated Opus+Sonnet rules
	legacyJSON := `{"enabled":true,"min_inversion_input_tokens":10000,"fallback_cache_ratio":0,"tokenizer_scale_factor":1,"short_multi_turn_strategy":"zero","allow_unmapped_prefix_hit":true,"cost_accounting":{"package_cost_rmb":130,"package_credits":10000,"risk_loss_rate":0.15,"min_usd_quota_per_credit":0.04},"model_coefficients":[{"pattern":"claude-opus-4-[56]*","k_miss":6.78,"k_cache":3.57,"k_out":328},{"pattern":"claude-opus-4-[78]*","k_miss":11.09,"k_cache":5.84,"k_out":656},{"pattern":"claude-opus-5*","k_miss":19.64,"k_cache":5.31,"k_out":593}]}`
	parsed, err := ParseKiroBillingEstimationJSON(legacyJSON, DefaultKiroBillingEstimationConfig())
	require.NoError(t, err)
	require.Len(t, parsed.ModelCoefficients, 6)
	require.InDelta(t, 12.28, parsed.ModelCoefficients[0].KMiss, 1e-9)
	require.Equal(t, KiroShortMultiTurnPrefixOverlap, parsed.ShortMultiTurnStrategy)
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
