package kiro

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// UsageSource constants recorded in audit metadata for Kiro dynamic cache estimation.
const (
	KiroUsageSourceMeteringInversion     = "metering_inversion"
	KiroUsageSourceSessionCompanion      = "session_companion_cache"
	KiroUsageSourceShortContextSkip      = "short_context_skip"
	KiroUsageSourceFallbackNoMetering    = "fallback_no_metering"
	KiroUsageSourceFallbackUnmappedModel = "fallback_unmapped_model"
)

// ShortMultiTurnStrategy controls optional fallback behavior when N_in < min_inversion_input_tokens
// on multi-turn conversations (messages containing historical assistant turns).
const (
	KiroShortMultiTurnZero          = "zero"
	KiroShortMultiTurnPrefixOverlap = "prefix_overlap"
)

const (
	KiroBillingSchemaVersionCurrent    = 3
	DefaultKiroMinInversionInputTokens = 10000
	DefaultKiroMaxCacheHitRatio        = 0.85
	DefaultKiroFallbackCacheRatio      = 0.0
	DefaultKiroTokenizerScaleFactor    = 1.0
	DefaultKiroPackageCostRMB          = 130.0
	DefaultKiroPackageCredits          = 10000.0
	DefaultKiroRiskLossRate            = 0.15
	DefaultKiroMinUSDQuotaPerCredit    = 0.06
	DefaultKiroMaxUSDQuotaPerCredit    = 0.12
	legacyV0235MinUSDQuotaPerCredit    = 0.04
	legacyV0238MinUSDQuotaPerCredit    = 0.15
	anthropicCacheControlTrailingMin   = 2
)

// KiroBillingEstimationConfig defines hot-reloadable configuration for Kiro dynamic
// cache hit inversion from meteringEvent credits and real cost floor/ceiling protection.
type KiroBillingEstimationConfig struct {
	SchemaVersion           int                        `json:"schema_version,omitempty" yaml:"schema_version,omitempty" mapstructure:"schema_version"`
	Enabled                 bool                       `json:"enabled" yaml:"enabled" mapstructure:"enabled"`
	MinInversionInputTokens int                        `json:"min_inversion_input_tokens" yaml:"min_inversion_input_tokens" mapstructure:"min_inversion_input_tokens"`
	MaxCacheHitRatio        float64                    `json:"max_cache_hit_ratio" yaml:"max_cache_hit_ratio" mapstructure:"max_cache_hit_ratio"`
	FallbackCacheRatio      float64                    `json:"fallback_cache_ratio" yaml:"fallback_cache_ratio" mapstructure:"fallback_cache_ratio"`
	TokenizerScaleFactor    float64                    `json:"tokenizer_scale_factor" yaml:"tokenizer_scale_factor" mapstructure:"tokenizer_scale_factor"`
	ShortMultiTurnStrategy  string                     `json:"short_multi_turn_strategy,omitempty" yaml:"short_multi_turn_strategy,omitempty" mapstructure:"short_multi_turn_strategy"`
	AllowUnmappedPrefixHit  bool                       `json:"allow_unmapped_prefix_hit" yaml:"allow_unmapped_prefix_hit" mapstructure:"allow_unmapped_prefix_hit"`
	SessionCompanionCache   bool                       `json:"session_companion_cache" yaml:"session_companion_cache" mapstructure:"session_companion_cache"`
	CostAccounting          KiroCostAccountingConfig   `json:"cost_accounting" yaml:"cost_accounting" mapstructure:"cost_accounting"`
	ModelCoefficients       []KiroModelCoefficientRule `json:"model_coefficients" yaml:"model_coefficients" mapstructure:"model_coefficients"`
}

// KiroCostAccountingConfig defines real account procurement cost accounting and downstream credit floor/ceiling guards.
type KiroCostAccountingConfig struct {
	PackageCostRMB       float64 `json:"package_cost_rmb" yaml:"package_cost_rmb" mapstructure:"package_cost_rmb"`
	PackageCredits       float64 `json:"package_credits" yaml:"package_credits" mapstructure:"package_credits"`
	RiskLossRate         float64 `json:"risk_loss_rate" yaml:"risk_loss_rate" mapstructure:"risk_loss_rate"`
	MinUSDQuotaPerCredit float64 `json:"min_usd_quota_per_credit" yaml:"min_usd_quota_per_credit" mapstructure:"min_usd_quota_per_credit"`
	MaxUSDQuotaPerCredit float64 `json:"max_usd_quota_per_credit" yaml:"max_usd_quota_per_credit" mapstructure:"max_usd_quota_per_credit"`
}

// KiroModelCoefficientRule defines linear credit slopes (Credits / 1M Tokens) for a model pattern.
type KiroModelCoefficientRule struct {
	Pattern string  `json:"pattern" yaml:"pattern" mapstructure:"pattern"`
	KMiss   float64 `json:"k_miss" yaml:"k_miss" mapstructure:"k_miss"`
	KCache  float64 `json:"k_cache" yaml:"k_cache" mapstructure:"k_cache"`
	KOut    float64 `json:"k_out" yaml:"k_out" mapstructure:"k_out"`
}

// KiroBillingAuditMeta captures request-level Kiro cache inversion & billing floor/ceiling diagnostics
// for persistence in usage_logs and admin inspection.
type KiroBillingAuditMeta struct {
	UpstreamCredits          float64  `json:"upstream_credits,omitempty"`
	EstimatedCostRMB         *float64 `json:"estimated_cost_rmb,omitempty"`
	RawInputTokens           int      `json:"raw_input_tokens"`
	InferredCacheTokens      int      `json:"inferred_cache_tokens"`
	InferredCacheRatio       float64  `json:"inferred_cache_ratio"`
	UsageSource              string   `json:"usage_source,omitempty"`
	FloorGuardTriggered      bool     `json:"floor_guard_triggered"`
	CeilingGuardTriggered    bool     `json:"ceiling_guard_triggered,omitempty"`
	MatchedCoefficientRule   string   `json:"matched_coefficient_rule,omitempty"`
	UpstreamEstContextTokens *int     `json:"upstream_est_context_tokens,omitempty"`
}

// KiroCacheInversionRequest supplies runtime request signals into ParseNonStreamingEventStreamWithContext
// and StreamEventStreamAsAnthropicWithContext when dynamic billing estimation is active.
type KiroCacheInversionRequest struct {
	Config                KiroBillingEstimationConfig
	RawInputTokens        int
	IsMultiTurn           bool
	PrefixMatchedTokens   int
	HasPrefixBound        bool
	HasCacheControl       bool
	AllowSessionCompanion bool
	CompanionCachedTokens int
	CompanionCachedRatio  float64
}

// KiroCacheInversionInput represents all inputs to InvertKiroCacheFromMetering.
type KiroCacheInversionInput struct {
	// RawInputTokens is the unscaled local tokenizer input estimate (system + tools + messages).
	RawInputTokens int
	// OutputTokens is the client-reported output token count (or credit-estimated output when hidden thinking exceeded 0% cache).
	OutputTokens int
	// VisibleOutputTokens is the locally tokenized streamed/returned output count before any credit-based output inference.
	VisibleOutputTokens int
	// BilledOutputTokens is the full upstream billed output token count including hidden thinking.
	BilledOutputTokens int
	// UpstreamPromptTokens is the resolved upstream prompt token count P = T - O_full (including Kiro's internal IDE prompt).
	UpstreamPromptTokens int
	// Credits is the actual credits reported by meteringEvent (C).
	Credits float64
	// HasMetering indicates whether a valid positive meteringEvent was observed.
	HasMetering bool
	// ModelCandidates lists candidate model identifiers (e.g. requested model, mapped model, upstream model ID).
	ModelCandidates []string
	// IsMultiTurn reports whether messages contain historical assistant turns.
	IsMultiTurn bool
	// PrefixMatchedTokens is an optional local prefix-match token count for multi-turn upper-bound & fallback.
	PrefixMatchedTokens int
	// HasPrefixBound indicates that PrefixMatchedTokens comes from a verified prior turn snapshot on the same account/session
	// and therefore acts as a physical upper bound on cached tokens.
	HasPrefixBound bool
	// HasCacheControl reports whether the client request carried Anthropic cache_control breakpoints (e.g. Claude Code).
	HasCacheControl bool
	// AllowSessionCompanion enables secondary-branch companion cache alignment when an authenticated active session
	// recently hit upstream cache (e.g. Claude Code synchronous background helper requests stripped of tools).
	AllowSessionCompanion bool
	// CompanionCachedTokens is the recent main-turn cached token count on the same active session.
	CompanionCachedTokens int
	// CompanionCachedRatio is the recent main-turn cache hit ratio on the same active session.
	CompanionCachedRatio float64
	// HasContextUsage indicates whether contextUsageEvent.contextUsagePercentage was received.
	HasContextUsage bool
	// ContextUsagePercentage is the raw contextUsageEvent percentage p in [0, 100].
	ContextUsagePercentage float64
	// ContextWindowTokens is the known upstream context window W for diagnostic logging.
	ContextWindowTokens int
}

// KiroCacheInversionResult holds the inverted token buckets and diagnostic audit metadata.
type KiroCacheInversionResult struct {
	CalibratedInputTokens    int
	UncachedInputTokens      int // Anthropic input_tokens (trailing uncached tokens when warm HasCacheControl, or all N_miss when cold)
	CacheReadInputTokens     int // N_cache -> Anthropic cache_read_input_tokens / OpenAI cached_tokens
	CacheCreationInputTokens int // Anthropic cache_creation_input_tokens (1.25x incremental cache write when warm HasCacheControl)
	OutputTokens             int // N_out
	TotalPromptTokens        int // N_in = N_miss + N_cache -> OpenAI prompt_tokens
	TheoreticalMaxCredits    float64
	RawUnclampedCacheTokens  float64
	UsageSource              string
	MatchedPattern           string
	UpstreamEstContextTokens *int
	AuditMeta                KiroBillingAuditMeta
}

// DefaultKiroModelCoefficients returns empirically calibrated 2026 Kiro credit regression slopes
// (Credits / 1M Tokens, aligned with kiroCreditRateTable and live production meteringEvent telemetry)
// covering both Opus (4.x / 5 / 5.5+) and Sonnet (4.x / 5 / 5.5+) families.
func DefaultKiroModelCoefficients() []KiroModelCoefficientRule {
	return []KiroModelCoefficientRule{
		{
			Pattern: "claude-opus-5-[56]*",
			KMiss:   12.28,
			KCache:  3.325,
			KOut:    221.07,
		},
		{
			Pattern: "claude-opus-5*",
			KMiss:   6.965,
			KCache:  3.684,
			KOut:    245.0,
		},
		{
			Pattern: "claude-opus-4-[78]*",
			KMiss:   6.965,
			KCache:  3.685,
			KOut:    247.0,
		},
		{
			Pattern: "claude-opus-4*",
			KMiss:   6.98,
			KCache:  3.70,
			KOut:    248.0,
		},
		{
			Pattern: "claude-sonnet-5-[56]*",
			KMiss:   7.97,
			KCache:  2.15,
			KOut:    145.0,
		},
		{
			Pattern: "claude-sonnet-*",
			KMiss:   4.116,
			KCache:  2.177,
			KOut:    146.0,
		},
	}
}

// IsLegacyV0235PlaceholderCoefficients reports whether rules match the unmodified 3-row
// placeholder coefficients shipped in v0.2.35/v0.2.36 so persisted settings rows without
// custom user edits upgrade seamlessly to empirically calibrated 2026 Opus/Sonnet slopes.
func IsLegacyV0235PlaceholderCoefficients(rules []KiroModelCoefficientRule) bool {
	if len(rules) != 3 {
		return false
	}
	return rules[0].Pattern == "claude-opus-4-[56]*" &&
		math.Abs(rules[0].KMiss-6.78) < 1e-6 &&
		math.Abs(rules[0].KCache-3.57) < 1e-6 &&
		math.Abs(rules[0].KOut-328.0) < 1e-6 &&
		rules[1].Pattern == "claude-opus-4-[78]*" &&
		math.Abs(rules[1].KMiss-11.09) < 1e-6 &&
		math.Abs(rules[1].KCache-5.84) < 1e-6 &&
		math.Abs(rules[1].KOut-656.0) < 1e-6 &&
		rules[2].Pattern == "claude-opus-5*" &&
		math.Abs(rules[2].KMiss-19.64) < 1e-6 &&
		math.Abs(rules[2].KCache-5.31) < 1e-6 &&
		math.Abs(rules[2].KOut-593.0) < 1e-6
}

// DefaultKiroBillingEstimationConfig returns the out-of-the-box Kiro dynamic cache inversion & cost guard configuration.
func DefaultKiroBillingEstimationConfig() KiroBillingEstimationConfig {
	return KiroBillingEstimationConfig{
		SchemaVersion:           KiroBillingSchemaVersionCurrent,
		Enabled:                 true,
		MinInversionInputTokens: DefaultKiroMinInversionInputTokens,
		MaxCacheHitRatio:        DefaultKiroMaxCacheHitRatio,
		FallbackCacheRatio:      DefaultKiroFallbackCacheRatio,
		TokenizerScaleFactor:    DefaultKiroTokenizerScaleFactor,
		ShortMultiTurnStrategy:  KiroShortMultiTurnPrefixOverlap,
		AllowUnmappedPrefixHit:  true,
		SessionCompanionCache:   true,
		CostAccounting: KiroCostAccountingConfig{
			PackageCostRMB:       DefaultKiroPackageCostRMB,
			PackageCredits:       DefaultKiroPackageCredits,
			RiskLossRate:         DefaultKiroRiskLossRate,
			MinUSDQuotaPerCredit: DefaultKiroMinUSDQuotaPerCredit,
			MaxUSDQuotaPerCredit: DefaultKiroMaxUSDQuotaPerCredit,
		},
		ModelCoefficients: DefaultKiroModelCoefficients(),
	}
}

// Normalize sanitizes bounds and fills missing defaults on a KiroBillingEstimationConfig.
func (c KiroBillingEstimationConfig) Normalize() KiroBillingEstimationConfig {
	out := c
	if out.SchemaVersion <= 0 {
		out.SchemaVersion = KiroBillingSchemaVersionCurrent
	}
	if out.MinInversionInputTokens < 0 {
		out.MinInversionInputTokens = DefaultKiroMinInversionInputTokens
	}
	if math.IsNaN(out.MaxCacheHitRatio) || math.IsInf(out.MaxCacheHitRatio, 0) || out.MaxCacheHitRatio <= 0 {
		out.MaxCacheHitRatio = DefaultKiroMaxCacheHitRatio
	} else if out.MaxCacheHitRatio > 1 {
		out.MaxCacheHitRatio = 1.0
	}
	if math.IsNaN(out.FallbackCacheRatio) || math.IsInf(out.FallbackCacheRatio, 0) || out.FallbackCacheRatio < 0 {
		out.FallbackCacheRatio = 0
	} else if out.FallbackCacheRatio > 1 {
		out.FallbackCacheRatio = 1
	}
	if math.IsNaN(out.TokenizerScaleFactor) || math.IsInf(out.TokenizerScaleFactor, 0) || out.TokenizerScaleFactor <= 0 {
		out.TokenizerScaleFactor = DefaultKiroTokenizerScaleFactor
	}
	switch strings.ToLower(strings.TrimSpace(out.ShortMultiTurnStrategy)) {
	case KiroShortMultiTurnPrefixOverlap:
		out.ShortMultiTurnStrategy = KiroShortMultiTurnPrefixOverlap
	default:
		out.ShortMultiTurnStrategy = KiroShortMultiTurnZero
	}
	if math.IsNaN(out.CostAccounting.PackageCostRMB) || math.IsInf(out.CostAccounting.PackageCostRMB, 0) || out.CostAccounting.PackageCostRMB < 0 {
		out.CostAccounting.PackageCostRMB = 0
	}
	if math.IsNaN(out.CostAccounting.PackageCredits) || math.IsInf(out.CostAccounting.PackageCredits, 0) || out.CostAccounting.PackageCredits < 0 {
		out.CostAccounting.PackageCredits = 0
	}
	if math.IsNaN(out.CostAccounting.RiskLossRate) || math.IsInf(out.CostAccounting.RiskLossRate, 0) || out.CostAccounting.RiskLossRate < 0 {
		out.CostAccounting.RiskLossRate = 0
	} else if out.CostAccounting.RiskLossRate >= 1 {
		out.CostAccounting.RiskLossRate = 0.99
	}
	if math.IsNaN(out.CostAccounting.MinUSDQuotaPerCredit) || math.IsInf(out.CostAccounting.MinUSDQuotaPerCredit, 0) || out.CostAccounting.MinUSDQuotaPerCredit < 0 {
		out.CostAccounting.MinUSDQuotaPerCredit = 0
	}
	if math.IsNaN(out.CostAccounting.MaxUSDQuotaPerCredit) || math.IsInf(out.CostAccounting.MaxUSDQuotaPerCredit, 0) || out.CostAccounting.MaxUSDQuotaPerCredit < 0 {
		out.CostAccounting.MaxUSDQuotaPerCredit = 0
	}
	if out.CostAccounting.MinUSDQuotaPerCredit > 0 && out.CostAccounting.MaxUSDQuotaPerCredit > 0 &&
		out.CostAccounting.MaxUSDQuotaPerCredit < out.CostAccounting.MinUSDQuotaPerCredit {
		out.CostAccounting.MaxUSDQuotaPerCredit = out.CostAccounting.MinUSDQuotaPerCredit
	}
	cleaned := make([]KiroModelCoefficientRule, 0, len(out.ModelCoefficients))
	for _, rule := range out.ModelCoefficients {
		p := strings.TrimSpace(rule.Pattern)
		if p == "" {
			continue
		}
		if math.IsNaN(rule.KMiss) || math.IsInf(rule.KMiss, 0) ||
			math.IsNaN(rule.KCache) || math.IsInf(rule.KCache, 0) ||
			math.IsNaN(rule.KOut) || math.IsInf(rule.KOut, 0) {
			continue
		}
		cleaned = append(cleaned, KiroModelCoefficientRule{
			Pattern: p,
			KMiss:   rule.KMiss,
			KCache:  rule.KCache,
			KOut:    rule.KOut,
		})
	}
	out.ModelCoefficients = cleaned
	return out
}

// ValidateKiroBillingEstimationConfig validates user-supplied config before saving to settings.
func ValidateKiroBillingEstimationConfig(cfg KiroBillingEstimationConfig) error {
	if cfg.MinInversionInputTokens < 0 {
		return fmt.Errorf("min_inversion_input_tokens must be >= 0")
	}
	if cfg.MaxCacheHitRatio != 0 && (math.IsNaN(cfg.MaxCacheHitRatio) || math.IsInf(cfg.MaxCacheHitRatio, 0) || cfg.MaxCacheHitRatio < 0.05 || cfg.MaxCacheHitRatio > 1) {
		return fmt.Errorf("max_cache_hit_ratio must be in [0.05, 1]")
	}
	if math.IsNaN(cfg.FallbackCacheRatio) || math.IsInf(cfg.FallbackCacheRatio, 0) || cfg.FallbackCacheRatio < 0 || cfg.FallbackCacheRatio > 1 {
		return fmt.Errorf("fallback_cache_ratio must be in [0, 1]")
	}
	if math.IsNaN(cfg.TokenizerScaleFactor) || math.IsInf(cfg.TokenizerScaleFactor, 0) || cfg.TokenizerScaleFactor <= 0 || cfg.TokenizerScaleFactor > 10 {
		return fmt.Errorf("tokenizer_scale_factor must be in (0, 10]")
	}
	if math.IsNaN(cfg.CostAccounting.RiskLossRate) || math.IsInf(cfg.CostAccounting.RiskLossRate, 0) || cfg.CostAccounting.RiskLossRate < 0 || cfg.CostAccounting.RiskLossRate >= 1 {
		return fmt.Errorf("cost_accounting.risk_loss_rate must be in [0, 1)")
	}
	if math.IsNaN(cfg.CostAccounting.PackageCostRMB) || math.IsInf(cfg.CostAccounting.PackageCostRMB, 0) || cfg.CostAccounting.PackageCostRMB < 0 {
		return fmt.Errorf("cost_accounting.package_cost_rmb must be >= 0")
	}
	if math.IsNaN(cfg.CostAccounting.PackageCredits) || math.IsInf(cfg.CostAccounting.PackageCredits, 0) || cfg.CostAccounting.PackageCredits < 0 {
		return fmt.Errorf("cost_accounting.package_credits must be >= 0")
	}
	if math.IsNaN(cfg.CostAccounting.MinUSDQuotaPerCredit) || math.IsInf(cfg.CostAccounting.MinUSDQuotaPerCredit, 0) || cfg.CostAccounting.MinUSDQuotaPerCredit < 0 {
		return fmt.Errorf("cost_accounting.min_usd_quota_per_credit must be >= 0")
	}
	if math.IsNaN(cfg.CostAccounting.MaxUSDQuotaPerCredit) || math.IsInf(cfg.CostAccounting.MaxUSDQuotaPerCredit, 0) || cfg.CostAccounting.MaxUSDQuotaPerCredit < 0 {
		return fmt.Errorf("cost_accounting.max_usd_quota_per_credit must be >= 0")
	}
	if cfg.CostAccounting.MinUSDQuotaPerCredit > 0 && cfg.CostAccounting.MaxUSDQuotaPerCredit > 0 &&
		cfg.CostAccounting.MaxUSDQuotaPerCredit < cfg.CostAccounting.MinUSDQuotaPerCredit {
		return fmt.Errorf("cost_accounting.max_usd_quota_per_credit must be >= min_usd_quota_per_credit (or 0 to disable)")
	}
	for i, rule := range cfg.ModelCoefficients {
		pattern := strings.TrimSpace(rule.Pattern)
		if pattern == "" {
			return fmt.Errorf("model_coefficients[%d].pattern must not be empty", i)
		}
		if _, err := compileKiroCoefficientPattern(pattern); err != nil {
			return fmt.Errorf("model_coefficients[%d].pattern %q is invalid: %w", i, pattern, err)
		}
		if rule.KMiss <= 0 || rule.KCache < 0 || rule.KOut < 0 {
			return fmt.Errorf("model_coefficients[%d] rates must be positive (k_miss > 0, k_cache >= 0, k_out >= 0)", i)
		}
		if rule.KMiss <= rule.KCache {
			return fmt.Errorf("model_coefficients[%d] must satisfy k_miss > k_cache", i)
		}
	}
	return nil
}

// ParseKiroBillingEstimationJSON parses a JSON string into KiroBillingEstimationConfig,
// returning fallback if raw is empty, and seamlessly migrating v0.2.35-v0.2.38 rows to schema_version=3.
func ParseKiroBillingEstimationJSON(raw string, fallback KiroBillingEstimationConfig) (KiroBillingEstimationConfig, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback.Normalize(), nil
	}
	var rawProbe struct {
		SchemaVersion         *int     `json:"schema_version"`
		MaxCacheHitRatio      *float64 `json:"max_cache_hit_ratio"`
		SessionCompanionCache *bool    `json:"session_companion_cache"`
		CostAccounting        *struct {
			MaxUSDQuotaPerCredit *float64 `json:"max_usd_quota_per_credit"`
		} `json:"cost_accounting"`
	}
	_ = json.Unmarshal([]byte(trimmed), &rawProbe)

	cfg := fallback
	// Reset slice so explicit empty list in JSON replaces default coefficients rather than merging.
	cfg.ModelCoefficients = nil
	if err := json.Unmarshal([]byte(trimmed), &cfg); err != nil {
		return fallback.Normalize(), err
	}
	normalized := cfg.Normalize()
	if IsLegacyV0235PlaceholderCoefficients(normalized.ModelCoefficients) {
		normalized.ModelCoefficients = DefaultKiroModelCoefficients()
		if normalized.ShortMultiTurnStrategy == KiroShortMultiTurnZero {
			normalized.ShortMultiTurnStrategy = KiroShortMultiTurnPrefixOverlap
		}
	}
	prevSchema := 0
	if rawProbe.SchemaVersion != nil {
		prevSchema = *rawProbe.SchemaVersion
	}
	if prevSchema < KiroBillingSchemaVersionCurrent {
		if rawProbe.MaxCacheHitRatio == nil {
			normalized.MaxCacheHitRatio = DefaultKiroMaxCacheHitRatio
		}
		if rawProbe.SessionCompanionCache == nil {
			normalized.SessionCompanionCache = true
		}
		if (prevSchema < 2 && math.Abs(normalized.CostAccounting.MinUSDQuotaPerCredit-legacyV0235MinUSDQuotaPerCredit) < 1e-9) ||
			math.Abs(normalized.CostAccounting.MinUSDQuotaPerCredit-legacyV0238MinUSDQuotaPerCredit) < 1e-9 {
			normalized.CostAccounting.MinUSDQuotaPerCredit = DefaultKiroMinUSDQuotaPerCredit
		}
		if rawProbe.CostAccounting == nil || rawProbe.CostAccounting.MaxUSDQuotaPerCredit == nil {
			normalized.CostAccounting.MaxUSDQuotaPerCredit = math.Max(DefaultKiroMaxUSDQuotaPerCredit, normalized.CostAccounting.MinUSDQuotaPerCredit)
		}
		normalized.SchemaVersion = KiroBillingSchemaVersionCurrent
	}
	return normalized.Normalize(), nil
}

// CalculateEffectiveCreditPriceRMB returns single-credit effective RMB cost:
// p_credit = package_cost_rmb / (package_credits * (1 - risk_loss_rate))
func CalculateEffectiveCreditPriceRMB(costCfg KiroCostAccountingConfig) (float64, bool) {
	if costCfg.PackageCostRMB <= 0 || costCfg.PackageCredits <= 0 ||
		costCfg.RiskLossRate < 0 || costCfg.RiskLossRate >= 1 ||
		math.IsNaN(costCfg.PackageCostRMB) || math.IsNaN(costCfg.PackageCredits) || math.IsNaN(costCfg.RiskLossRate) {
		return 0, false
	}
	denom := costCfg.PackageCredits * (1.0 - costCfg.RiskLossRate)
	if denom <= 0 {
		return 0, false
	}
	p := costCfg.PackageCostRMB / denom
	if math.IsNaN(p) || math.IsInf(p, 0) || p <= 0 {
		return 0, false
	}
	return p, true
}

// CalculateKiroEstimatedCostRMB returns Cost_RMB = C * p_credit when credits > 0 and cost config is valid.
func CalculateKiroEstimatedCostRMB(credits float64, costCfg KiroCostAccountingConfig) (*float64, bool) {
	if credits <= 0 || math.IsNaN(credits) || math.IsInf(credits, 0) {
		return nil, false
	}
	unitPriceRMB, ok := CalculateEffectiveCreditPriceRMB(costCfg)
	if !ok {
		return nil, false
	}
	cost := credits * unitPriceRMB
	if math.IsNaN(cost) || math.IsInf(cost, 0) {
		return nil, false
	}
	return &cost, true
}

// CalculateKiroCreditFloorUSD computes Quota_floor = C * min_usd_quota_per_credit
// and returns (finalUSD, floorUSD, triggered).
// When min_usd_quota_per_credit <= 0 or credits <= 0, floor guard is inactive and quotaTokenUSD is returned unchanged.
func CalculateKiroCreditFloorUSD(quotaTokenUSD, credits, minUSDQuotaPerCredit float64) (finalUSD, floorUSD float64, triggered bool) {
	if credits <= 0 || minUSDQuotaPerCredit <= 0 ||
		math.IsNaN(credits) || math.IsInf(credits, 0) ||
		math.IsNaN(minUSDQuotaPerCredit) || math.IsInf(minUSDQuotaPerCredit, 0) {
		return quotaTokenUSD, 0, false
	}
	floorUSD = credits * minUSDQuotaPerCredit
	if floorUSD > quotaTokenUSD {
		return floorUSD, floorUSD, true
	}
	return quotaTokenUSD, floorUSD, false
}

// CalculateKiroCreditCeilingUSD computes Quota_ceiling = C * max_usd_quota_per_credit
// and returns (finalUSD, ceilingUSD, triggered).
// When max_usd_quota_per_credit <= 0 or credits <= 0, ceiling guard is inactive and quotaTokenUSD is returned unchanged.
func CalculateKiroCreditCeilingUSD(quotaTokenUSD, credits, maxUSDQuotaPerCredit float64) (finalUSD, ceilingUSD float64, triggered bool) {
	if credits <= 0 || maxUSDQuotaPerCredit <= 0 ||
		math.IsNaN(credits) || math.IsInf(credits, 0) ||
		math.IsNaN(maxUSDQuotaPerCredit) || math.IsInf(maxUSDQuotaPerCredit, 0) {
		return quotaTokenUSD, 0, false
	}
	ceilingUSD = credits * maxUSDQuotaPerCredit
	if quotaTokenUSD > ceilingUSD {
		return ceilingUSD, ceilingUSD, true
	}
	return quotaTokenUSD, ceilingUSD, false
}

// InvertKiroCacheFromMetering executes dynamic cache hit inversion from meteringEvent credits C,
// local input token count N_in, and local output token count N_out, applying noise-suppression,
// physical prefix & max_cache_hit_ratio bounds, active-session companion branch cache alignment,
// and incremental Anthropic cache_creation_input_tokens splitting.
func InvertKiroCacheFromMetering(in KiroCacheInversionInput, rawCfg KiroBillingEstimationConfig) KiroCacheInversionResult {
	cfg := rawCfg.Normalize()

	rawIn := max(in.RawInputTokens, 0)
	calibratedIn := rawIn
	if rawIn > 0 && cfg.TokenizerScaleFactor > 0 && cfg.TokenizerScaleFactor != 1.0 {
		calibratedIn = max(int(math.Round(float64(rawIn)*cfg.TokenizerScaleFactor)), 0)
	}
	outTokens := max(in.OutputTokens, 0)
	billedOut := outTokens
	if in.BilledOutputTokens > billedOut {
		billedOut = in.BilledOutputTokens
	}

	var upstreamEstCtx *int
	if in.HasContextUsage && in.ContextUsagePercentage > 0 && !math.IsNaN(in.ContextUsagePercentage) && !math.IsInf(in.ContextUsagePercentage, 0) {
		window := in.ContextWindowTokens
		if window <= 0 {
			for _, candidate := range in.ModelCandidates {
				if strings.TrimSpace(candidate) != "" {
					window = KiroContextWindowTokens(candidate)
					break
				}
			}
		}
		if window > 0 {
			est := int(math.Round(in.ContextUsagePercentage / 100.0 * float64(window)))
			upstreamEstCtx = &est
		}
	}

	hasValidCredits := in.HasMetering && in.Credits > 0 && !math.IsNaN(in.Credits) && !math.IsInf(in.Credits, 0)
	var creditsVal float64
	if hasValidCredits {
		creditsVal = in.Credits
	}

	ratioBoundedMax := calibratedIn
	if cfg.MaxCacheHitRatio > 0 && cfg.MaxCacheHitRatio < 1.0 {
		ratioBoundedMax = min(ratioBoundedMax, int(math.Round(float64(calibratedIn)*cfg.MaxCacheHitRatio)))
	}

	maxAllowedCache := ratioBoundedMax
	if !in.IsMultiTurn {
		// Single-turn cold start has zero historical turns to hit cache; force 0 to eliminate
		// tokenizer rounding jitter and single-shot batch arbitrage.
		maxAllowedCache = 0
	} else if in.HasPrefixBound && in.PrefixMatchedTokens >= 0 {
		maxAllowedCache = min(maxAllowedCache, in.PrefixMatchedTokens)
	}

	buildResultWithCap := func(nCache, capOverride, finalOut int, usageSource, matchedPattern string, cMax, rawUnclamped float64) KiroCacheInversionResult {
		if nCache < 0 {
			nCache = 0
		}
		if nCache > capOverride {
			nCache = capOverride
		}
		if nCache > calibratedIn {
			nCache = calibratedIn
		}
		nMiss := calibratedIn - nCache
		cacheCreation := 0
		uncachedInput := nMiss
		// Only bill incremental uncached tokens as 1.25x cache_creation_input_tokens when the conversation
		// actually hit prompt cache (nCache > 0). Cold 0%-cache requests on Kiro never create a reusable
		// secondary cache_control branch, so charging 1.25x on 100% of N_in would over-penalize cold calls.
		if in.HasCacheControl && nCache > 0 && nMiss > anthropicCacheControlTrailingMin {
			trailing := min(anthropicCacheControlTrailingMin, nMiss)
			cacheCreation = nMiss - trailing
			uncachedInput = trailing
		}
		ratio := 0.0
		if calibratedIn > 0 {
			ratio = float64(nCache) / float64(calibratedIn)
		}
		estCostRMB, _ := CalculateKiroEstimatedCostRMB(creditsVal, cfg.CostAccounting)
		meta := KiroBillingAuditMeta{
			UpstreamCredits:          creditsVal,
			EstimatedCostRMB:         estCostRMB,
			RawInputTokens:           calibratedIn,
			InferredCacheTokens:      nCache,
			InferredCacheRatio:       ratio,
			UsageSource:              usageSource,
			FloorGuardTriggered:      false,
			MatchedCoefficientRule:   matchedPattern,
			UpstreamEstContextTokens: upstreamEstCtx,
		}
		return KiroCacheInversionResult{
			CalibratedInputTokens:    calibratedIn,
			UncachedInputTokens:      uncachedInput,
			CacheReadInputTokens:     nCache,
			CacheCreationInputTokens: cacheCreation,
			OutputTokens:             finalOut,
			TotalPromptTokens:        calibratedIn,
			TheoreticalMaxCredits:    cMax,
			RawUnclampedCacheTokens:  rawUnclamped,
			UsageSource:              usageSource,
			MatchedPattern:           matchedPattern,
			UpstreamEstContextTokens: upstreamEstCtx,
			AuditMeta:                meta,
		}
	}

	buildResult := func(nCache, finalOut int, usageSource, matchedPattern string, cMax, rawUnclamped float64) KiroCacheInversionResult {
		return buildResultWithCap(nCache, maxAllowedCache, finalOut, usageSource, matchedPattern, cMax, rawUnclamped)
	}

	resolveCompanionCache := func() (int, int, bool) {
		if !cfg.SessionCompanionCache || !in.AllowSessionCompanion || calibratedIn <= 0 ||
			in.CompanionCachedTokens <= 0 || in.CompanionCachedRatio < 0.25 {
			return 0, 0, false
		}
		effRatio := math.Min(in.CompanionCachedRatio, cfg.MaxCacheHitRatio)
		est := int(math.Round(float64(calibratedIn) * effRatio))
		companionCap := min(ratioBoundedMax, in.CompanionCachedTokens)
		if est > companionCap {
			est = companionCap
		}
		if est <= 0 {
			return 0, 0, false
		}
		return est, companionCap, true
	}

	// Guard 1 (§4.2): Missing meteringEvent or C <= 0 -> fallback_no_metering
	// Single-turn requests force 0.0 to prevent single-shot batch arbitrage.
	if !hasValidCredits {
		fallbackCache := 0
		if in.IsMultiTurn && cfg.FallbackCacheRatio > 0 && calibratedIn > 0 {
			fallbackCache = int(math.Round(float64(calibratedIn) * cfg.FallbackCacheRatio))
		}
		return buildResult(fallbackCache, outTokens, KiroUsageSourceFallbackNoMetering, "", 0, 0)
	}

	// Guard 2 (§4.2): Lookup model regression coefficients top-to-bottom.
	rule, matched := MatchKiroModelCoefficients(cfg.ModelCoefficients, in.ModelCandidates...)
	deltaK := rule.KMiss - rule.KCache
	if !matched || deltaK <= 0 {
		fallbackCache := 0
		if in.IsMultiTurn && calibratedIn > 0 {
			if cfg.FallbackCacheRatio > 0 {
				fallbackCache = int(math.Round(float64(calibratedIn) * cfg.FallbackCacheRatio))
			} else if cfg.AllowUnmappedPrefixHit && in.PrefixMatchedTokens > 0 {
				fallbackCache = min(calibratedIn, in.PrefixMatchedTokens)
			}
		}
		return buildResult(fallbackCache, outTokens, KiroUsageSourceFallbackUnmappedModel, "", 0, 0)
	}

	// Guard 3 (§4.1): Short context noise threshold (N_in < min_inversion_input_tokens).
	if calibratedIn < cfg.MinInversionInputTokens {
		if companionCache, companionCap, ok := resolveCompanionCache(); ok && calibratedIn >= 2048 {
			return buildResultWithCap(companionCache, companionCap, outTokens, KiroUsageSourceSessionCompanion, rule.Pattern, 0, float64(companionCache))
		}
		shortCache := 0
		if in.IsMultiTurn && cfg.ShortMultiTurnStrategy == KiroShortMultiTurnPrefixOverlap && in.PrefixMatchedTokens > 0 {
			shortCache = min(calibratedIn, in.PrefixMatchedTokens)
		}
		return buildResult(shortCache, outTokens, KiroUsageSourceShortContextSkip, rule.Pattern, 0, 0)
	}

	// Step 1 (§3.3): Zero-cache theoretical maximum credits C_max in upstream billed space:
	effectivePrompt := calibratedIn
	if in.UpstreamPromptTokens > calibratedIn {
		effectivePrompt = in.UpstreamPromptTokens
	}
	numeratorMTok := rule.KMiss*float64(effectivePrompt) + rule.KOut*float64(billedOut)
	cMax := numeratorMTok / 1e6

	// Step 2 (§3.3): Invert upstream cached tokens cUp and subtract any hidden IDE prefix ΔP:
	cUp := (numeratorMTok - 1e6*creditsVal) / deltaK
	hiddenIDEPrefix := float64(effectivePrompt - calibratedIn)
	nHatCache := cUp - hiddenIDEPrefix
	if math.IsNaN(nHatCache) || math.IsInf(nHatCache, 0) {
		nHatCache = 0
	}

	// Step 3 (§3.3): Clamp to [0, maxAllowedCache] and round:
	clamped := math.Min(float64(calibratedIn), math.Max(0.0, nHatCache))
	nCache := int(math.Round(clamped))
	effectiveCacheAfterCap := min(nCache, maxAllowedCache)

	// Step 4: Active-session companion cache alignment (e.g. Claude Code synchronous background tasks
	// stripped of tools / using a helper system prompt or flattened transcript within a warm active session):
	if calibratedIn > 0 && float64(effectiveCacheAfterCap)/float64(calibratedIn) < 0.15 {
		if companionCache, companionCap, ok := resolveCompanionCache(); ok && companionCache > effectiveCacheAfterCap {
			return buildResultWithCap(companionCache, companionCap, outTokens, KiroUsageSourceSessionCompanion, rule.Pattern, cMax, nHatCache)
		}
	}

	return buildResult(nCache, outTokens, KiroUsageSourceMeteringInversion, rule.Pattern, cMax, nHatCache)
}

// MatchKiroModelCoefficients evaluates rules top-to-bottom against candidate model names
// (supporting both glob wildcards like "claude-opus-4-[56]*" / "claude-opus-5*" and explicit regexes,
// as well as dotted vs hyphenated Kiro version IDs like "claude-opus-4.8" <-> "claude-opus-4-8").
func MatchKiroModelCoefficients(rules []KiroModelCoefficientRule, modelCandidates ...string) (KiroModelCoefficientRule, bool) {
	if len(rules) == 0 || len(modelCandidates) == 0 {
		return KiroModelCoefficientRule{}, false
	}
	variants := expandKiroModelMatchVariants(modelCandidates)
	if len(variants) == 0 {
		return KiroModelCoefficientRule{}, false
	}
	for _, rule := range rules {
		re, err := compileKiroCoefficientPattern(rule.Pattern)
		if err != nil {
			continue
		}
		for _, candidate := range variants {
			if re.MatchString(candidate) {
				return rule, true
			}
		}
	}
	return KiroModelCoefficientRule{}, false
}

var kiroVersionDotBetweenDigitsRe = regexp.MustCompile(`(\d)\.(\d)`)

func expandKiroModelMatchVariants(candidates []string) []string {
	seen := make(map[string]struct{}, len(candidates)*3)
	out := make([]string, 0, len(candidates)*3)
	add := func(s string) {
		s = strings.TrimSpace(strings.ToLower(s))
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	for _, raw := range candidates {
		trimmed := strings.TrimSpace(strings.ToLower(raw))
		if trimmed == "" {
			continue
		}
		add(trimmed)
		// Normalize version dots between digits (e.g. "claude-opus-4.8" -> "claude-opus-4-8")
		hyphenated := kiroVersionDotBetweenDigitsRe.ReplaceAllString(trimmed, "$1-$2")
		add(hyphenated)
		// Also include Kiro canonical key (e.g. "claude-opus-4-8-20260601" -> "claude-opus-4.8" -> "claude-opus-4-8")
		canonical := normalizeKiroModelKey(trimmed)
		add(canonical)
		add(kiroVersionDotBetweenDigitsRe.ReplaceAllString(canonical, "$1-$2"))
	}
	return out
}

// compileKiroCoefficientPattern supports both shell/glob wildcards (e.g. "claude-opus-4-[56]*", "claude-opus-5*")
// and full regular expressions (prefixed with "re:", anchored with "^"/"$", or containing regex-only operators like ".*", "(", "|", "\").
func compileKiroCoefficientPattern(pattern string) (*regexp.Regexp, error) {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return nil, fmt.Errorf("empty pattern")
	}
	if strings.HasPrefix(strings.ToLower(p), "re:") {
		rawRe := strings.TrimSpace(p[3:])
		return regexp.Compile("(?i)" + rawRe)
	}
	if isExplicitRegexCoefficientPattern(p) {
		return regexp.Compile("(?i)" + p)
	}
	// Glob/wildcard conversion:
	// '*' -> '.*'
	// '?' -> '.'
	// '[...]' -> character class '[...]'
	// Other regex metacharacters escaped literally, anchored '^...$'.
	var sb strings.Builder
	sb.WriteString("(?i)^")
	inClass := false
	for i := 0; i < len(p); i++ {
		ch := p[i]
		if inClass {
			if ch == ']' {
				inClass = false
			}
			sb.WriteByte(ch)
			continue
		}
		switch ch {
		case '*':
			sb.WriteString(".*")
		case '?':
			sb.WriteByte('.')
		case '[':
			if closeIdx := strings.IndexByte(p[i+1:], ']'); closeIdx >= 0 {
				inClass = true
				sb.WriteByte('[')
			} else {
				sb.WriteString(`\[`)
			}
		case '.', '+', '^', '$', '(', ')', '{', '}', '|', '\\':
			sb.WriteByte('\\')
			sb.WriteByte(ch)
		default:
			sb.WriteByte(ch)
		}
	}
	sb.WriteByte('$')
	return regexp.Compile(sb.String())
}

func isExplicitRegexCoefficientPattern(p string) bool {
	if strings.HasPrefix(p, "^") || strings.HasSuffix(p, "$") {
		return true
	}
	if strings.Contains(p, ".*") || strings.Contains(p, ".+") ||
		strings.Contains(p, "\\") || strings.Contains(p, "|") ||
		strings.Contains(p, "(") || strings.Contains(p, ")") {
		return true
	}
	return false
}
