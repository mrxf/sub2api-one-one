package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	MaxPlatformTrafficWeightKeys  = 16
	MaxPlatformTrafficWeightValue = 10000.0
)

// GroupPlatformTrafficWeights maps concrete platform ID ("anthropic", "kiro",
// "antigravity", ...) to its relative traffic allocation weight for new
// conversations when multiple platforms can serve the same requested model.
//
// Semantics:
//   - Empty map: disabled (legacy account-level priority/load/LRU scheduling).
//   - Positive weight (> 0): receives proportional share w_p / sum(w_available)
//     for new sessions; existing conversations remain 100% pinned to their
//     sticky-bound account so prompt cache affinity is never broken.
//   - Zero weight (== 0): pure-failover standby pool — receives 0% of new
//     sessions while any positive-weight candidate platform has capacity, and
//     automatically takes over when positive-weight platforms are exhausted.
type GroupPlatformTrafficWeights map[string]float64

// NormalizeGroupPlatformTrafficWeights trims/lowercases platform keys and
// normalizes aliases ("claude" -> "anthropic"). Explicit 0 values are preserved
// so admins can configure a 0% failover-standby platform; negative or NaN values
// are preserved for ValidateGroupPlatformTrafficWeights to reject cleanly.
func NormalizeGroupPlatformTrafficWeights(weights GroupPlatformTrafficWeights) GroupPlatformTrafficWeights {
	if len(weights) == 0 {
		return nil
	}
	out := make(GroupPlatformTrafficWeights, len(weights))
	for rawKey, v := range weights {
		k := strings.ToLower(strings.TrimSpace(rawKey))
		if k == "claude" {
			k = PlatformAnthropic
		}
		if k == "" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateGroupPlatformTrafficWeights validates normalized platform traffic weights.
func ValidateGroupPlatformTrafficWeights(weights GroupPlatformTrafficWeights) error {
	if len(weights) > MaxPlatformTrafficWeightKeys {
		return fmt.Errorf("platform_traffic_weights exceeds maximum of %d platforms", MaxPlatformTrafficWeightKeys)
	}
	for rawKey, v := range weights {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		if key == "" {
			return errors.New("platform_traffic_weights key cannot be empty")
		}
		if key == PlatformComposite {
			return errors.New("platform_traffic_weights key must be a concrete platform, not composite")
		}
		if !IsConcretePlatform(key) {
			return fmt.Errorf("platform_traffic_weights[%q]: unknown platform", key)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > MaxPlatformTrafficWeightValue {
			return fmt.Errorf("platform_traffic_weights[%q] must be in [0, %v], got %v", key, MaxPlatformTrafficWeightValue, v)
		}
	}
	return nil
}

// CloneGroupPlatformTrafficWeights returns a shallow copy of the map.
func CloneGroupPlatformTrafficWeights(weights GroupPlatformTrafficWeights) GroupPlatformTrafficWeights {
	if len(weights) == 0 {
		return nil
	}
	out := make(GroupPlatformTrafficWeights, len(weights))
	for k, v := range weights {
		out[k] = v
	}
	return out
}

// HasActivePlatformTrafficWeights reports whether weights contains at least one
// configured entry.
func HasActivePlatformTrafficWeights(weights GroupPlatformTrafficWeights) bool {
	return len(weights) > 0
}

// OrderPlatformsByTrafficWeight orders available candidate platforms for new-session
// selection according to weights and a [0, 1) unit sample u (derived deterministically
// from the conversation sessionHash when present, or uniform random when stateless).
//
// Primary positive-weight platforms are ordered via weighted sampling without
// replacement (so failover tries the second weighted platform next if slot
// acquisition on the first platform fails), followed by zero-weight / unconfigured
// standby platforms in deterministic alphabetical order.
//
// If none of the availablePlatforms has a positive configured weight, returns nil
// so the caller falls back to standard cross-account priority/load/LRU selection.
func OrderPlatformsByTrafficWeight(
	weights GroupPlatformTrafficWeights,
	availablePlatforms []string,
	unitSample float64,
) []string {
	if len(weights) == 0 || len(availablePlatforms) <= 1 {
		return nil
	}

	type weightedPlatform struct {
		platform string
		weight   float64
	}

	seen := make(map[string]struct{}, len(availablePlatforms))
	positive := make([]weightedPlatform, 0, len(availablePlatforms))
	standby := make([]string, 0, len(availablePlatforms))

	for _, raw := range availablePlatforms {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}

		w, exists := weights[p]
		if exists && !math.IsNaN(w) && !math.IsInf(w, 0) && w > 0 {
			positive = append(positive, weightedPlatform{platform: p, weight: w})
		} else {
			standby = append(standby, p)
		}
	}

	if len(positive) == 0 {
		return nil
	}

	// Sort deterministically first so identical unitSample always maps to the
	// exact same platform regardless of input slice iteration order!
	sort.Slice(positive, func(i, j int) bool {
		return positive[i].platform < positive[j].platform
	})
	sort.Strings(standby)

	if math.IsNaN(unitSample) || math.IsInf(unitSample, 0) || unitSample < 0 {
		unitSample = 0
	} else if unitSample >= 1 {
		unitSample = math.Mod(unitSample, 1.0)
	}

	ordered := make([]string, 0, len(positive)+len(standby))
	remaining := positive
	sample := unitSample
	for len(remaining) > 0 {
		if len(remaining) == 1 {
			ordered = append(ordered, remaining[0].platform)
			break
		}
		total := 0.0
		for _, item := range remaining {
			total += item.weight
		}
		target := sample * total
		chosenIdx := len(remaining) - 1
		acc := 0.0
		var chosenStart, chosenWeight float64
		for i, item := range remaining {
			next := acc + item.weight
			if target < next || i == len(remaining)-1 {
				chosenIdx = i
				chosenStart = acc
				chosenWeight = item.weight
				break
			}
			acc = next
		}
		ordered = append(ordered, remaining[chosenIdx].platform)
		// Rescale residual sample into [0, 1) for deterministic subsequent failover tie-breaking.
		if chosenWeight > 0 {
			sample = (target - chosenStart) / chosenWeight
			if sample < 0 {
				sample = 0
			} else if sample >= 1 {
				sample = 0.999999999
			}
		}
		nextRemaining := make([]weightedPlatform, 0, len(remaining)-1)
		nextRemaining = append(nextRemaining, remaining[:chosenIdx]...)
		nextRemaining = append(nextRemaining, remaining[chosenIdx+1:]...)
		remaining = nextRemaining
	}

	ordered = append(ordered, standby...)
	return ordered
}
