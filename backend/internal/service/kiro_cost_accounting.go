package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	kiropkg "github.com/Wei-Shaw/sub2api/internal/pkg/kiro"
)

const (
	KiroExtraKeyPackageCostRMB = "kiro_package_cost_rmb"
	KiroExtraKeyPackageCredits = "kiro_package_credits"
	KiroExtraKeyRiskLossRate   = "kiro_risk_loss_rate"

	maxKiroSyncedCreditsEntries = 4096
)

type kiroAccountSyncedCreditsRegistry struct {
	mu      sync.RWMutex
	entries map[int64]float64
}

var globalKiroSyncedCredits = &kiroAccountSyncedCreditsRegistry{
	entries: make(map[int64]float64),
}

func rememberKiroAccountSyncedCredits(accountID int64, info *UsageInfo) {
	if accountID <= 0 || info == nil {
		return
	}
	total := extractKiroTotalCreditsFromUsageInfo(info)
	if total <= 0 {
		return
	}
	globalKiroSyncedCredits.store(accountID, total)
}

func (r *kiroAccountSyncedCreditsRegistry) store(accountID int64, total float64) {
	if r == nil || accountID <= 0 || total <= 0 || math.IsNaN(total) || math.IsInf(total, 0) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.entries) >= maxKiroSyncedCreditsEntries {
		if _, exists := r.entries[accountID]; !exists {
			for k := range r.entries {
				delete(r.entries, k)
				break
			}
		}
	}
	r.entries[accountID] = total
}

func (r *kiroAccountSyncedCreditsRegistry) load(accountID int64) (float64, bool) {
	if r == nil || accountID <= 0 {
		return 0, false
	}
	r.mu.RLock()
	val, ok := r.entries[accountID]
	r.mu.RUnlock()
	if !ok || val <= 0 || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, false
	}
	return val, true
}

func extractKiroTotalCreditsFromUsageInfo(info *UsageInfo) float64 {
	if info == nil || info.ErrorCode != "" || info.Error != "" {
		return 0
	}
	total := 0.0
	if info.KiroCredit != nil && info.KiroCredit.UsageLimit > 0 && !math.IsNaN(info.KiroCredit.UsageLimit) && !math.IsInf(info.KiroCredit.UsageLimit, 0) {
		total += info.KiroCredit.UsageLimit
	}
	if info.KiroBonus != nil && info.KiroBonus.UsageLimit > 0 && !math.IsNaN(info.KiroBonus.UsageLimit) && !math.IsInf(info.KiroBonus.UsageLimit, 0) {
		total += info.KiroBonus.UsageLimit
	}
	for _, bonus := range info.KiroBonuses {
		if bonus != nil && bonus.UsageLimit > 0 && !math.IsNaN(bonus.UsageLimit) && !math.IsInf(bonus.UsageLimit, 0) {
			total += bonus.UsageLimit
		}
	}
	if total <= 0 || math.IsNaN(total) || math.IsInf(total, 0) {
		return 0
	}
	return total
}

func lookupKiroAccountSyncedCredits(account *Account) float64 {
	if account == nil {
		return 0
	}
	if account.ID > 0 {
		if val, ok := globalKiroSyncedCredits.load(account.ID); ok {
			return val
		}
	}
	if account.Extra == nil {
		return 0
	}
	for _, key := range []string{"imported_usage_data", "usage_data"} {
		raw, exists := account.Extra[key]
		if !exists || raw == nil {
			continue
		}
		total := extractKiroTotalCreditsFromRawUsageData(raw)
		if total > 0 {
			if account.ID > 0 {
				globalKiroSyncedCredits.store(account.ID, total)
			}
			return total
		}
	}
	return 0
}

func extractKiroTotalCreditsFromRawUsageData(raw any) float64 {
	var payload []byte
	switch typed := raw.(type) {
	case json.RawMessage:
		payload = typed
	case []byte:
		payload = typed
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return 0
		}
		payload = []byte(trimmed)
	default:
		marshaled, err := json.Marshal(typed)
		if err != nil {
			return 0
		}
		payload = marshaled
	}
	if len(payload) == 0 {
		return 0
	}
	var parsed kiroUsageLimitsResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return 0
	}
	info := mapKiroUsageToInfo(&parsed)
	return extractKiroTotalCreditsFromUsageInfo(info)
}

// ValidateKiroCostAccountingFromExtra validates and normalizes optional per-account Kiro
// purchase cost accounting fields stored in account.Extra.
// Empty strings or nil values normalize to nil so single-account edits and bulk JSONB merges
// can cleanly reset overrides back to global defaults.
func ValidateKiroCostAccountingFromExtra(extra map[string]any) error {
	if extra == nil {
		return nil
	}
	for _, key := range []string{KiroExtraKeyPackageCostRMB, KiroExtraKeyPackageCredits} {
		val, present, err := parseNullableExtraFloat(extra, key)
		if err != nil {
			return err
		}
		if !present {
			continue
		}
		if val == nil {
			extra[key] = nil
			continue
		}
		if *val < 0 {
			return fmt.Errorf("%s must be a finite number >= 0", key)
		}
		extra[key] = *val
	}

	riskVal, present, err := parseNullableExtraFloat(extra, KiroExtraKeyRiskLossRate)
	if err != nil {
		return err
	}
	if present {
		if riskVal == nil {
			extra[KiroExtraKeyRiskLossRate] = nil
		} else {
			if *riskVal < 0 || *riskVal >= 1 {
				return fmt.Errorf("%s must be a finite number in [0, 1)", KiroExtraKeyRiskLossRate)
			}
			extra[KiroExtraKeyRiskLossRate] = *riskVal
		}
	}
	return nil
}

func parseNullableExtraFloat(extra map[string]any, key string) (*float64, bool, error) {
	if extra == nil {
		return nil, false, nil
	}
	raw, exists := extra[key]
	if !exists {
		return nil, false, nil
	}
	if raw == nil {
		return nil, true, nil
	}
	var value float64
	switch v := raw.(type) {
	case float64:
		value = v
	case float32:
		value = float64(v)
	case int:
		value = float64(v)
	case int64:
		value = float64(v)
	case json.Number:
		str := strings.TrimSpace(v.String())
		if str == "" {
			return nil, true, nil
		}
		parsed, err := v.Float64()
		if err != nil {
			return nil, true, fmt.Errorf("%s must be a number", key)
		}
		value = parsed
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil, true, nil
		}
		parsed, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return nil, true, fmt.Errorf("%s must be a number", key)
		}
		value = parsed
	default:
		return nil, true, fmt.Errorf("%s must be a number", key)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil, true, fmt.Errorf("%s must be a finite number", key)
	}
	return &value, true, nil
}

// ResolveKiroAccountCostAccounting merges optional per-account purchase cost overrides from
// account.Extra over the global KiroCostAccountingConfig.
//
// Inheritance rules:
//  1. When kiro_package_cost_rmb > 0 on the account, it overrides global PackageCostRMB; if
//     kiro_package_credits is unset/0 on that account, we automatically substitute the account's
//     live synced Kiro total credits (monthly limit + bonus limit) or imported usage snapshot,
//     falling back to global PackageCredits only when account credits are unknown.
//  2. When kiro_package_cost_rmb is unset/0, global PackageCostRMB is kept paired with global
//     PackageCredits (unless kiro_package_credits > 0 was explicitly set on the account) so a
//     global ¥130/10000 default is never accidentally paired with a 550-credit trial account.
//  3. When kiro_risk_loss_rate is explicitly set in [0, 1) (including 0), it overrides global
//     RiskLossRate; nil/unset inherits global RiskLossRate.
func ResolveKiroAccountCostAccounting(account *Account, globalCfg kiropkg.KiroCostAccountingConfig) kiropkg.KiroCostAccountingConfig {
	resolved := globalCfg
	if account == nil || account.Platform != PlatformKiro || account.Extra == nil {
		return resolved
	}

	costPtr, hasCost, costErr := parseNullableExtraFloat(account.Extra, KiroExtraKeyPackageCostRMB)
	hasPositiveCost := costErr == nil && hasCost && costPtr != nil && *costPtr > 0

	creditsPtr, hasCredits, creditsErr := parseNullableExtraFloat(account.Extra, KiroExtraKeyPackageCredits)
	hasPositiveCredits := creditsErr == nil && hasCredits && creditsPtr != nil && *creditsPtr > 0

	if hasPositiveCost {
		resolved.PackageCostRMB = *costPtr
		if hasPositiveCredits {
			resolved.PackageCredits = *creditsPtr
		} else if synced := lookupKiroAccountSyncedCredits(account); synced > 0 {
			resolved.PackageCredits = synced
		}
	} else if hasPositiveCredits {
		resolved.PackageCredits = *creditsPtr
	}

	riskPtr, hasRisk, riskErr := parseNullableExtraFloat(account.Extra, KiroExtraKeyRiskLossRate)
	if riskErr == nil && hasRisk && riskPtr != nil && *riskPtr >= 0 && *riskPtr < 1 {
		resolved.RiskLossRate = *riskPtr
	}

	return resolved
}
