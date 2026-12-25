package domain

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeAndValidateGroupPlatformTrafficWeights(t *testing.T) {
	norm := NormalizeGroupPlatformTrafficWeights(GroupPlatformTrafficWeights{
		" Claude ": 70,
		"KIRO":     30,
		"antigravity": 0,
	})
	require.Equal(t, GroupPlatformTrafficWeights{
		PlatformAnthropic:   70,
		PlatformKiro:        30,
		PlatformAntigravity: 0,
	}, norm)
	require.NoError(t, ValidateGroupPlatformTrafficWeights(norm))

	require.Error(t, ValidateGroupPlatformTrafficWeights(GroupPlatformTrafficWeights{
		PlatformComposite: 50,
	}))
	require.Error(t, ValidateGroupPlatformTrafficWeights(GroupPlatformTrafficWeights{
		"unknown_platform": 50,
	}))
	require.Error(t, ValidateGroupPlatformTrafficWeights(GroupPlatformTrafficWeights{
		PlatformKiro: -1,
	}))
	require.Error(t, ValidateGroupPlatformTrafficWeights(GroupPlatformTrafficWeights{
		PlatformKiro: math.NaN(),
	}))
}

func TestOrderPlatformsByTrafficWeight_ProportionalAndStandby(t *testing.T) {
	weights := GroupPlatformTrafficWeights{
		PlatformAnthropic:   70,
		PlatformKiro:        30,
		PlatformAntigravity: 0, // standby only
	}
	platforms := []string{PlatformKiro, PlatformAntigravity, PlatformAnthropic}

	// Deterministic regardless of input slice order
	orderLow := OrderPlatformsByTrafficWeight(weights, platforms, 0.10)
	require.Equal(t, []string{PlatformAnthropic, PlatformKiro, PlatformAntigravity}, orderLow)

	orderHigh := OrderPlatformsByTrafficWeight(weights, platforms, 0.85)
	require.Equal(t, []string{PlatformKiro, PlatformAnthropic, PlatformAntigravity}, orderHigh)

	// Verify exact 70/30 distribution across 1000 uniform samples and 0% primary hits for standby
	counts := map[string]int{}
	const N = 1000
	for i := 0; i < N; i++ {
		u := (float64(i) + 0.5) / float64(N)
		ord := OrderPlatformsByTrafficWeight(weights, platforms, u)
		require.Len(t, ord, 3)
		counts[ord[0]]++
		require.Equal(t, PlatformAntigravity, ord[2], "0-weight standby platform must always come after positive-weight platforms")
	}
	require.Equal(t, 700, counts[PlatformAnthropic])
	require.Equal(t, 300, counts[PlatformKiro])
	require.Equal(t, 0, counts[PlatformAntigravity])

	// When positive-weight platforms are unavailable, returns nil so standby uses normal selection
	require.Nil(t, OrderPlatformsByTrafficWeight(weights, []string{PlatformAntigravity}, 0.5))
}
