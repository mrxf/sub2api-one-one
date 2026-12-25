package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	MaxGroupQuotaWeights    = 64
	MaxQuotaWeightValue     = 100.0
	MaxPlatformSubLimitKeys = 16
)

// GroupQuotaWeight defines a per-platform and/or per-model-pattern consumption
// multiplier applied on top of the group's base rate multiplier (and peak rate).
// Ideal for All-in-One (composite) managed subscriptions so durable providers
// (Gemini / GPT) consume quota slower (e.g. 0.5x / 0.7x) while scarce models
// (Claude Sonnet / Opus) consume quota faster (e.g. 1.2x / 1.8x).
type GroupQuotaWeight struct {
	Platform     string  `json:"platform,omitempty"`
	ModelPattern string  `json:"model_pattern,omitempty"`
	Multiplier   float64 `json:"multiplier"`
}

// GroupPlatformSubLimit caps how much of a subscription's rolling windows a
// single provider family (e.g. "anthropic" for Claude) may consume.
// Each non-zero ratio is a fraction in (0, 1] multiplied by the group's
// corresponding window limit (e.g. weekly_limit_usd * 0.35).
type GroupPlatformSubLimit struct {
	FiveHourRatio float64 `json:"five_hour_ratio,omitempty"`
	DailyRatio    float64 `json:"daily_ratio,omitempty"`
	WeeklyRatio   float64 `json:"weekly_ratio,omitempty"`
	MonthlyRatio  float64 `json:"monthly_ratio,omitempty"`
}

// HasAnyRatio reports whether at least one rolling window cap ratio is active.
func (l GroupPlatformSubLimit) HasAnyRatio() bool {
	return l.FiveHourRatio > 0 || l.DailyRatio > 0 || l.WeeklyRatio > 0 || l.MonthlyRatio > 0
}

// GroupPlatformSubLimits maps normalized quota family ("anthropic", "openai", "gemini", ...)
// to its per-window share cap.
type GroupPlatformSubLimits map[string]GroupPlatformSubLimit

// SubscriptionPlatformWindowUsage tracks per-platform-family subscription consumption
// aligned with the subscription's rolling windows.
type SubscriptionPlatformWindowUsage struct {
	FiveHourUsageUSD float64 `json:"five_hour_usage_usd"`
	DailyUsageUSD    float64 `json:"daily_usage_usd"`
	WeeklyUsageUSD   float64 `json:"weekly_usage_usd"`
	MonthlyUsageUSD  float64 `json:"monthly_usage_usd"`
}

// SubscriptionPlatformUsageMap maps normalized quota family -> per-window USD usage.
type SubscriptionPlatformUsageMap map[string]SubscriptionPlatformWindowUsage

// SubscriptionQuotaFamily normalizes a concrete platform and model name into a
// canonical provider family for subscription quota weighting and platform sub-caps.
// Crucially, Claude models served through Antigravity accounts still map to
// "anthropic", and Gemini models served through Antigravity map to "gemini",
// preventing any cross-account bypass of high-risk platform sub-caps.
func SubscriptionQuotaFamily(platform, model string) string {
	m := strings.ToLower(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "models/")
	if idx := strings.LastIndex(m, "/"); idx >= 0 && idx+1 < len(m) {
		// Handle provider-prefixed aliases such as "anthropic/claude-opus-4-6"
		// or "google/gemini-2.5-pro".
		m = m[idx+1:]
	}
	switch {
	case strings.HasPrefix(m, "claude"):
		return PlatformAnthropic
	case strings.HasPrefix(m, "gemini"):
		return PlatformGemini
	case strings.HasPrefix(m, "gpt-") || strings.HasPrefix(m, "gpt5") ||
		strings.HasPrefix(m, "o1") || strings.HasPrefix(m, "o3") ||
		strings.HasPrefix(m, "o4") || strings.Contains(m, "codex"):
		return PlatformOpenAI
	}

	p := strings.ToLower(strings.TrimSpace(platform))
	if p == "" || p == PlatformComposite {
		return ""
	}
	return p
}

// SubscriptionPlatformDisplayName returns a clean user-facing provider family label
// (never leaking internal USD config).
func SubscriptionPlatformDisplayName(family string) string {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case PlatformAnthropic:
		return "Claude"
	case PlatformOpenAI:
		return "GPT"
	case PlatformGemini:
		return "Gemini"
	case PlatformAntigravity:
		return "Antigravity"
	case PlatformKiro:
		return "Kiro"
	case PlatformGrok:
		return "Grok"
	default:
		trimmed := strings.TrimSpace(family)
		if trimmed == "" {
			return "Model"
		}
		return trimmed
	}
}

// MaskKiroPlatformForUser masks the internal "kiro" upstream platform on
// user-facing surfaces by mapping it to the model's public provider family
// (defaulting to "anthropic" / Claude). Admin surfaces must NOT call this
// helper so operator analytics and cost accounting preserve real Kiro metrics.
func MaskKiroPlatformForUser(platform, model string) string {
	trimmed := strings.TrimSpace(platform)
	if !strings.EqualFold(trimmed, PlatformKiro) {
		return trimmed
	}
	m := strings.ToLower(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "models/")
	if idx := strings.LastIndex(m, "/"); idx >= 0 && idx+1 < len(m) {
		m = m[idx+1:]
	}
	switch {
	case strings.HasPrefix(m, "gpt-") || strings.HasPrefix(m, "gpt5") || strings.HasPrefix(m, "gpt6") ||
		strings.HasPrefix(m, "o1") || strings.HasPrefix(m, "o3") ||
		strings.HasPrefix(m, "o4") || strings.HasPrefix(m, "o5") || strings.Contains(m, "codex"):
		return PlatformOpenAI
	case strings.HasPrefix(m, "gemini"):
		return PlatformGemini
	case m == "grok" || strings.HasPrefix(m, "grok-"):
		return PlatformGrok
	case strings.HasPrefix(m, "deepseek"):
		return PlatformDeepseek
	case strings.HasPrefix(m, "kimi-") || strings.HasPrefix(m, "moonshot-"):
		return PlatformKimi
	case strings.HasPrefix(m, "minimax-"):
		return PlatformMiniMax
	case strings.HasPrefix(m, "glm-"):
		return PlatformZhipu
	default:
		return PlatformAnthropic
	}
}

// NormalizeGroupQuotaWeights trims/lowercases rule identifiers and drops empty rows.
func NormalizeGroupQuotaWeights(weights []GroupQuotaWeight) []GroupQuotaWeight {
	if len(weights) == 0 {
		return nil
	}
	out := make([]GroupQuotaWeight, 0, len(weights))
	for _, w := range weights {
		p := strings.ToLower(strings.TrimSpace(w.Platform))
		if p == "claude" {
			p = PlatformAnthropic
		}
		m := strings.ToLower(strings.TrimSpace(w.ModelPattern))
		if p == "" && m == "" {
			continue
		}
		out = append(out, GroupQuotaWeight{
			Platform:     p,
			ModelPattern: m,
			Multiplier:   w.Multiplier,
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateGroupQuotaWeights validates normalized quota weight rules.
func ValidateGroupQuotaWeights(weights []GroupQuotaWeight) error {
	if len(weights) > MaxGroupQuotaWeights {
		return fmt.Errorf("quota_weights exceeds maximum of %d rules", MaxGroupQuotaWeights)
	}
	for i, w := range weights {
		if strings.TrimSpace(w.Platform) == "" && strings.TrimSpace(w.ModelPattern) == "" {
			return fmt.Errorf("quota_weights[%d]: platform or model_pattern is required", i)
		}
		if math.IsNaN(w.Multiplier) || math.IsInf(w.Multiplier, 0) || w.Multiplier <= 0 || w.Multiplier > MaxQuotaWeightValue {
			return fmt.Errorf("quota_weights[%d]: multiplier must be in (0, %v], got %v", i, MaxQuotaWeightValue, w.Multiplier)
		}
		if m := strings.TrimSpace(w.ModelPattern); strings.Contains(m, "*") && !strings.HasSuffix(m, "*") {
			return fmt.Errorf("quota_weights[%d]: model_pattern %q only supports trailing '*' wildcard", i, m)
		}
	}
	return nil
}

// ResolveGroupQuotaWeight returns the matching consumption weight multiplier for
// (platform, model), defaulting to 1.0 when no rule matches.
//
// Deterministic precedence:
//  1. Exact model match + exact concrete platform (e.g. platform="kiro")
//  2. Exact model match + family platform (e.g. platform="anthropic" for claude-* on kiro)
//  3. Exact model match (any platform)
//  4. Longest prefix model match ("prefix*") + exact concrete platform
//  5. Longest prefix model match ("prefix*") + family platform
//  6. Longest prefix model match ("prefix*") (any platform)
//  7. Platform-only rule (exact concrete platform > family platform)
func ResolveGroupQuotaWeight(weights []GroupQuotaWeight, platform, model string) float64 {
	if len(weights) == 0 {
		return 1.0
	}
	targetPlatform := strings.ToLower(strings.TrimSpace(platform))
	familyPlatform := SubscriptionQuotaFamily(targetPlatform, model)
	targetModel := strings.ToLower(strings.TrimSpace(model))
	targetModel = strings.TrimPrefix(targetModel, "models/")

	// platformMatchScore returns 2 for exact concrete platform, 1 for family platform,
	// 0 for wildcard (empty rule platform), and -1 for mismatch.
	platformMatchScore := func(rulePlatform string) int {
		if rulePlatform == "" {
			return 0
		}
		if targetPlatform != "" && rulePlatform == targetPlatform {
			return 2
		}
		if familyPlatform != "" && rulePlatform == familyPlatform {
			return 1
		}
		return -1
	}

	bestTier := -1
	bestPrefixLen := -1
	bestMultiplier := 1.0

	for _, raw := range weights {
		if math.IsNaN(raw.Multiplier) || math.IsInf(raw.Multiplier, 0) || raw.Multiplier <= 0 {
			continue
		}
		rp := strings.ToLower(strings.TrimSpace(raw.Platform))
		if rp == "claude" {
			rp = PlatformAnthropic
		}
		rm := strings.ToLower(strings.TrimSpace(raw.ModelPattern))
		if rp == "" && rm == "" {
			continue
		}
		pScore := platformMatchScore(rp)
		if pScore < 0 {
			continue
		}

		tier := -1
		prefixLen := 0
		if rm == "" {
			// Platform-only rule (rp must be non-empty here, so pScore is 1 or 2 -> tier 0 or 1).
			tier = pScore - 1
		} else if targetModel != "" {
			if rm == targetModel {
				// Exact model: wildcard=5, family=6, concrete=7
				tier = 5 + pScore
				prefixLen = len(rm)
			} else if strings.HasSuffix(rm, "*") {
				prefix := strings.TrimSuffix(rm, "*")
				if strings.HasPrefix(targetModel, prefix) {
					// Prefix model: wildcard=2, family=3, concrete=4
					tier = 2 + pScore
					prefixLen = len(prefix)
				}
			}
		}

		if tier < 0 {
			continue
		}
		if tier > bestTier || (tier == bestTier && prefixLen > bestPrefixLen) {
			bestTier = tier
			bestPrefixLen = prefixLen
			bestMultiplier = raw.Multiplier
		}
	}

	return bestMultiplier
}

// NormalizeGroupPlatformSubLimits trims/lowercases platform keys and strips empty entries.
func NormalizeGroupPlatformSubLimits(limits GroupPlatformSubLimits) GroupPlatformSubLimits {
	if len(limits) == 0 {
		return nil
	}
	out := make(GroupPlatformSubLimits, len(limits))
	for rawKey, cfg := range limits {
		k := strings.ToLower(strings.TrimSpace(rawKey))
		if k == "claude" {
			k = PlatformAnthropic
		}
		if k == "" || !cfg.HasAnyRatio() {
			continue
		}
		out[k] = cfg
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateGroupPlatformSubLimits verifies that all configured ratios are within (0, 1]
// (or 0 to indicate unset).
func ValidateGroupPlatformSubLimits(limits GroupPlatformSubLimits) error {
	if len(limits) > MaxPlatformSubLimitKeys {
		return fmt.Errorf("platform_sub_limits exceeds maximum of %d platforms", MaxPlatformSubLimitKeys)
	}
	checkRatio := func(platform, field string, v float64) error {
		if v == 0 {
			return nil
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			return fmt.Errorf("platform_sub_limits[%q].%s must be in (0, 1], got %v", platform, field, v)
		}
		return nil
	}
	for k, cfg := range limits {
		key := strings.ToLower(strings.TrimSpace(k))
		if key == "" {
			return errors.New("platform_sub_limits key cannot be empty")
		}
		if key == PlatformComposite {
			return errors.New("platform_sub_limits key must be a concrete platform family, not composite")
		}
		if err := checkRatio(key, "five_hour_ratio", cfg.FiveHourRatio); err != nil {
			return err
		}
		if err := checkRatio(key, "daily_ratio", cfg.DailyRatio); err != nil {
			return err
		}
		if err := checkRatio(key, "weekly_ratio", cfg.WeeklyRatio); err != nil {
			return err
		}
		if err := checkRatio(key, "monthly_ratio", cfg.MonthlyRatio); err != nil {
			return err
		}
	}
	return nil
}

// CloneGroupQuotaWeights returns a shallow copy of the slice.
func CloneGroupQuotaWeights(weights []GroupQuotaWeight) []GroupQuotaWeight {
	if len(weights) == 0 {
		return nil
	}
	out := make([]GroupQuotaWeight, len(weights))
	copy(out, weights)
	return out
}

// CloneGroupPlatformSubLimits returns a copy of the map.
func CloneGroupPlatformSubLimits(limits GroupPlatformSubLimits) GroupPlatformSubLimits {
	if len(limits) == 0 {
		return nil
	}
	out := make(GroupPlatformSubLimits, len(limits))
	for k, v := range limits {
		out[k] = v
	}
	return out
}

// CloneSubscriptionPlatformUsage returns a copy of the platform usage map.
func CloneSubscriptionPlatformUsage(usage SubscriptionPlatformUsageMap) SubscriptionPlatformUsageMap {
	if len(usage) == 0 {
		return nil
	}
	out := make(SubscriptionPlatformUsageMap, len(usage))
	for k, v := range usage {
		out[k] = v
	}
	return out
}
