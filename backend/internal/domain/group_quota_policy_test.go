package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubscriptionQuotaFamily(t *testing.T) {
	tests := []struct {
		name     string
		platform string
		model    string
		want     string
	}{
		{name: "claude on anthropic", platform: PlatformAnthropic, model: "claude-sonnet-4-6", want: PlatformAnthropic},
		{name: "claude opus via antigravity still maps to anthropic", platform: PlatformAntigravity, model: "claude-opus-4-6", want: PlatformAnthropic},
		{name: "gemini via antigravity maps to gemini", platform: PlatformAntigravity, model: "models/gemini-2.5-pro", want: PlatformGemini},
		{name: "prefixed provider alias", platform: PlatformComposite, model: "anthropic/claude-opus-4-6", want: PlatformAnthropic},
		{name: "gpt-5 maps to openai", platform: PlatformOpenAI, model: "gpt-5.4", want: PlatformOpenAI},
		{name: "codex maps to openai", platform: PlatformComposite, model: "gpt-5.3-codex", want: PlatformOpenAI},
		{name: "o3 maps to openai", platform: PlatformOpenAI, model: "o3-mini", want: PlatformOpenAI},
		{name: "unknown alias falls back to concrete platform", platform: PlatformAnthropic, model: "my-custom-alias", want: PlatformAnthropic},
		{name: "composite without concrete model returns empty", platform: PlatformComposite, model: "unknown-model", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, SubscriptionQuotaFamily(tc.platform, tc.model))
		})
	}
}

func TestResolveGroupQuotaWeight_Precedence(t *testing.T) {
	weights := []GroupQuotaWeight{
		{Platform: PlatformAnthropic, Multiplier: 1.2},
		{ModelPattern: "claude-*", Multiplier: 1.3},
		{ModelPattern: "claude-opus-*", Multiplier: 1.8},
		{Platform: PlatformAnthropic, ModelPattern: "claude-opus-*", Multiplier: 2.0},
		{ModelPattern: "claude-opus-4-6", Multiplier: 2.2},
		{Platform: PlatformAnthropic, ModelPattern: "claude-opus-4-6", Multiplier: 2.5},
		{ModelPattern: "gpt-*", Multiplier: 0.7},
		{Platform: PlatformGemini, Multiplier: 0.5},
	}

	// 1. Exact model + platform wins over exact model any-platform
	require.Equal(t, 2.5, ResolveGroupQuotaWeight(weights, PlatformAnthropic, "claude-opus-4-6"))
	// Antigravity serving claude-opus-4-6 also matches platform=anthropic via family normalization
	require.Equal(t, 2.5, ResolveGroupQuotaWeight(weights, PlatformAntigravity, "claude-opus-4-6"))
	// 2. Prefix + platform beats prefix any-platform, and longer prefix beats shorter prefix
	require.Equal(t, 2.0, ResolveGroupQuotaWeight(weights, PlatformAnthropic, "claude-opus-4-5"))
	require.Equal(t, 1.3, ResolveGroupQuotaWeight(weights, PlatformAnthropic, "claude-sonnet-4-6"))
	// 3. OpenAI prefix
	require.Equal(t, 0.7, ResolveGroupQuotaWeight(weights, PlatformOpenAI, "gpt-5.4"))
	// 4. Platform-only rule
	require.Equal(t, 0.5, ResolveGroupQuotaWeight(weights, PlatformGemini, "gemini-2.5-pro"))
	require.Equal(t, 0.5, ResolveGroupQuotaWeight(weights, PlatformAntigravity, "gemini-2.5-flash"))
	// 5. Fallback 1.0 when unmatched
	require.Equal(t, 1.0, ResolveGroupQuotaWeight(weights, PlatformGrok, "grok-4"))
}

func TestValidateGroupQuotaWeightsAndSubLimits(t *testing.T) {
	require.NoError(t, ValidateGroupQuotaWeights(NormalizeGroupQuotaWeights([]GroupQuotaWeight{
		{ModelPattern: "claude-opus-*", Multiplier: 1.8},
		{Platform: "claude", Multiplier: 1.2},
		{ModelPattern: "gpt-*", Multiplier: 0.7},
		{ModelPattern: "gemini-*", Multiplier: 0.5},
	})))

	require.Error(t, ValidateGroupQuotaWeights([]GroupQuotaWeight{
		{ModelPattern: "claude-*", Multiplier: 0},
	}))
	require.Error(t, ValidateGroupQuotaWeights([]GroupQuotaWeight{
		{ModelPattern: "claude-*-opus", Multiplier: 1.5},
	}))

	normalized := NormalizeGroupPlatformSubLimits(GroupPlatformSubLimits{
		"claude": {FiveHourRatio: 0.4, WeeklyRatio: 0.35},
		"openai": {},
	})
	require.Len(t, normalized, 1)
	require.Contains(t, normalized, PlatformAnthropic)
	require.NoError(t, ValidateGroupPlatformSubLimits(normalized))

	require.Error(t, ValidateGroupPlatformSubLimits(GroupPlatformSubLimits{
		PlatformAnthropic: {WeeklyRatio: 1.2},
	}))
	require.Error(t, ValidateGroupPlatformSubLimits(GroupPlatformSubLimits{
		PlatformComposite: {WeeklyRatio: 0.5},
	}))
}

func TestMaskKiroPlatformForUser(t *testing.T) {
	require.Equal(t, PlatformAnthropic, MaskKiroPlatformForUser(PlatformKiro, "claude-opus-4-6"))
	require.Equal(t, PlatformAnthropic, MaskKiroPlatformForUser("KIRO", "auto"))
	require.Equal(t, PlatformAnthropic, MaskKiroPlatformForUser(PlatformKiro, ""))
	require.Equal(t, PlatformOpenAI, MaskKiroPlatformForUser(PlatformKiro, "gpt-5.6-luna"))
	require.Equal(t, PlatformDeepseek, MaskKiroPlatformForUser(PlatformKiro, "deepseek-3.2"))
	require.Equal(t, PlatformMiniMax, MaskKiroPlatformForUser(PlatformKiro, "minimax-m2.5"))
	require.Equal(t, PlatformZhipu, MaskKiroPlatformForUser(PlatformKiro, "glm-5"))
	require.Equal(t, PlatformOpenAI, MaskKiroPlatformForUser(PlatformOpenAI, "gpt-5.4"))
	require.Equal(t, PlatformAntigravity, MaskKiroPlatformForUser(PlatformAntigravity, "claude-opus-4-6"))
}
