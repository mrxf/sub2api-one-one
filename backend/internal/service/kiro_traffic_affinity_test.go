//go:build unit

package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestClaudeKiroMixedTrafficWeightsAndSessionAffinity(t *testing.T) {
	cfg := testConfig()
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 0

	groupID := int64(101)
	group := &Group{
		ID:       groupID,
		Name:     "claude-kiro-sub-mix",
		Platform: PlatformAnthropic,
		Status:   StatusActive,
		PlatformTrafficWeights: domain.GroupPlatformTrafficWeights{
			PlatformAnthropic: 70,
			PlatformKiro:      30,
		},
	}

	// Intentionally use 1 Claude account and 4 Kiro accounts so naive equal-account
	// load balancing would send 80% to Kiro, whereas PlatformTrafficWeights must
	// enforce ~70% Claude : ~30% Kiro across new conversation sessions!
	accounts := []Account{
		{
			ID:          1,
			Name:        "claude-pro-1",
			Platform:    PlatformAnthropic,
			Type:        AccountTypeOAuth,
			Status:      StatusActive,
			Schedulable: true,
			Concurrency: 10,
			Priority:    1,
			GroupIDs:    []int64{groupID},
		},
	}
	for i := 0; i < 4; i++ {
		accounts = append(accounts, Account{
			ID:          int64(10 + i),
			Name:        fmt.Sprintf("kiro-pro-%d", i+1),
			Platform:    PlatformKiro,
			Type:        AccountTypeOAuth,
			Status:      StatusActive,
			Schedulable: true,
			Concurrency: 10,
			Priority:    1,
			GroupIDs:    []int64{groupID},
			Extra:       map[string]any{"mixed_scheduling": true},
			Credentials: map[string]any{
				"model_mapping": map[string]any{
					"claude-sonnet-4-5-20250929": "claude-sonnet-4.5",
					"claude-opus-4-6":            "claude-opus-4.6",
				},
			},
		})
	}
	accountsByID := make(map[int64]*Account, len(accounts))
	for i := range accounts {
		accCopy := accounts[i]
		accountsByID[accCopy.ID] = &accCopy
	}

	cache := &mockGatewayCacheForPlatform{sessionBindings: make(map[string]int64)}
	svc := &GatewayService{
		accountRepo:         &mockAccountRepoForPlatform{accounts: accounts, accountsByID: accountsByID},
		groupRepo:           &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
		cache:               cache,
		concurrencyService:  NewConcurrencyService(&mockConcurrencyCache{}),
		cfg:                 cfg,
		tlsFPProfileService: &TLSFingerprintProfileService{},
	}

	const totalSessions = 300
	claudeSessions := 0
	kiroSessions := 0
	firstTurnAccount := make(map[string]int64, totalSessions)

	for i := 0; i < totalSessions; i++ {
		sess := fmt.Sprintf("conv-session-%04d", i)
		res, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, sess, "claude-opus-4-6", nil, "", 0)
		require.NoError(t, err)
		require.NotNil(t, res)
		if res.ReleaseFunc != nil {
			res.ReleaseFunc()
		}
		firstTurnAccount[sess] = res.Account.ID
		switch res.Account.Platform {
		case PlatformAnthropic:
			claudeSessions++
		case PlatformKiro:
			kiroSessions++
		default:
			t.Fatalf("unexpected platform %q", res.Account.Platform)
		}
	}

	require.Equal(t, totalSessions, claudeSessions+kiroSessions)
	claudeShare := float64(claudeSessions) / float64(totalSessions)
	require.InDelta(t, 0.70, claudeShare, 0.10, "expected ~70%% Claude / ~30%% Kiro split across new sessions, got claude=%d kiro=%d", claudeSessions, kiroSessions)

	// Multi-turn affinity: Turns 2 and 3 for every conversation MUST stay pinned to
	// the exact same account (zero cross-platform cache loss).
	for i := 0; i < 40; i++ {
		sess := fmt.Sprintf("conv-session-%04d", i)
		wantID := firstTurnAccount[sess]
		for turn := 2; turn <= 3; turn++ {
			res, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, sess, "claude-opus-4-6", nil, "", 0)
			require.NoError(t, err)
			require.Equal(t, wantID, res.Account.ID, "session %s turn %d jumped accounts", sess, turn)
			if res.ReleaseFunc != nil {
				res.ReleaseFunc()
			}
		}
	}
}

func TestClaudeKiroZeroWeightStandbyFailoverAndHealthyStickySpillover(t *testing.T) {
	cfg := testConfig()
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 0

	groupID := int64(102)
	group := &Group{
		ID:       groupID,
		Name:     "claude-primary-kiro-standby",
		Platform: PlatformAnthropic,
		Status:   StatusActive,
		PlatformTrafficWeights: domain.GroupPlatformTrafficWeights{
			PlatformAnthropic: 100,
			PlatformKiro:      0, // 0 = standby failover only
		},
	}

	claudeAcc := Account{
		ID:          1,
		Name:        "claude-primary",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    1,
		GroupIDs:    []int64{groupID},
	}
	kiroStandby := Account{
		ID:          2,
		Name:        "kiro-standby",
		Platform:    PlatformKiro,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 5,
		Priority:    1,
		GroupIDs:    []int64{groupID},
		Extra:       map[string]any{"mixed_scheduling": true},
		Credentials: map[string]any{
			"model_mapping": map[string]any{"claude-sonnet-4-5-20250929": "claude-sonnet-4.5"},
		},
	}
	accounts := []Account{claudeAcc, kiroStandby}
	accountsByID := map[int64]*Account{1: &claudeAcc, 2: &kiroStandby}

	cache := &mockGatewayCacheForPlatform{sessionBindings: make(map[string]int64)}
	concCache := &mockConcurrencyCache{}
	svc := &GatewayService{
		accountRepo:         &mockAccountRepoForPlatform{accounts: accounts, accountsByID: accountsByID},
		groupRepo:           &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
		cache:               cache,
		concurrencyService:  NewConcurrencyService(concCache),
		cfg:                 cfg,
		tlsFPProfileService: &TLSFingerprintProfileService{},
	}

	// 1. All new sessions pick 100%-weight Claude while slots are available.
	for i := 0; i < 20; i++ {
		sess := fmt.Sprintf("standby-check-%d", i)
		res, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, sess, "claude-sonnet-4-5-20250929", nil, "", 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), res.Account.ID)
		if res.ReleaseFunc != nil {
			res.ReleaseFunc()
		}
	}

	// 2. Hold Claude's single concurrency slot busy on mockConcurrencyCache, then send a
	// concurrent request on an existing Claude-pinned session ("pinned-claude"): because
	// StickySessionMaxWaiting=0, it spills over to Kiro standby, AND under the one-way
	// anti-ban firewall, rebinds sticky session permanently to Kiro so Kiro-contaminated
	// history never boomerangs back onto the native Claude OAuth account!
	globalKiroSessionOrigins.reset()
	globalAccountPlatformCache.reset()

	held, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "pinned-claude", "claude-sonnet-4-5-20250929", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), held.Account.ID)
	require.Equal(t, int64(1), cache.sessionBindings["pinned-claude"])

	concCache.acquireResults = map[int64]bool{1: false, 2: true}
	concCache.loadMap = map[int64]*AccountLoadInfo{
		1: {AccountID: 1, CurrentConcurrency: 1, LoadRate: 100},
		2: {AccountID: 2, CurrentConcurrency: 0, LoadRate: 0},
	}

	overflow, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "pinned-claude", "claude-sonnet-4-5-20250929", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), overflow.Account.ID, "saturated primary should spill over to 0-weight Kiro standby")
	if overflow.ReleaseFunc != nil {
		overflow.ReleaseFunc()
	}
	require.Equal(t, int64(2), cache.sessionBindings["pinned-claude"], "cross-platform Claude->Kiro spillover must rebind sticky session one-way to Kiro")

	// Release held Claude slot -> next turn of "pinned-claude" stays locked on Kiro Account 2 (no boomerang to Claude)!
	if held.ReleaseFunc != nil {
		held.ReleaseFunc()
	}
	concCache.acquireResults = nil
	concCache.loadMap = nil

	resumed, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "pinned-claude", "claude-sonnet-4-5-20250929", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), resumed.Account.ID, "once spilled into Kiro, session must remain on Kiro even after Claude recovers")
	if resumed.ReleaseFunc != nil {
		resumed.ReleaseFunc()
	}

	// 3. A brand-new session ("fresh-after-recovery") still picks 100%-weight Claude primary.
	freshAfterRecovery, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "fresh-after-recovery", "claude-sonnet-4-5-20250929", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), freshAfterRecovery.Account.ID)
	if freshAfterRecovery.ReleaseFunc != nil {
		freshAfterRecovery.ReleaseFunc()
	}
	failoverRes, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "fresh-after-recovery", "claude-sonnet-4-5-20250929", map[int64]struct{}{1: {}}, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), failoverRes.Account.ID)
	if failoverRes.ReleaseFunc != nil {
		failoverRes.ReleaseFunc()
	}
	require.Equal(t, int64(2), cache.sessionBindings["fresh-after-recovery"])
}

func TestTier3DigestChainAffinityAndCompositePoolKiroClaims(t *testing.T) {
	digestStore := NewDigestSessionStore()
	defer digestStore.Close()

	svc := &GatewayService{
		digestStore: digestStore,
	}

	// Headerless Turn 1 -> no stable session anchor -> digest chain matching activates.
	turn1Body := NewRequestBodyRef([]byte(`{"model":"claude-sonnet-4-5-20250929","system":"You are a coding assistant.","messages":[{"role":"user","content":"Write a fibonacci function"}]}`))
	turn1Req, err := ParseGatewayRequest(turn1Body, PlatformAnthropic)
	require.NoError(t, err)
	require.False(t, svc.HasStableSessionAnchor(turn1Req))

	chain1 := BuildAnthropicDigestChain(turn1Req)
	require.NotEmpty(t, chain1)
	prefixHash := GenerateGeminiPrefixHash(7, 88, "10.0.0.1", "anthropic-sdk-python/1.0", PlatformAnthropic, "")
	_, _, _, found := svc.FindAnthropicSession(context.Background(), 101, prefixHash, chain1)
	require.False(t, found)

	require.NoError(t, svc.SaveAnthropicSession(context.Background(), 101, prefixHash, chain1, "uuid-conv-1", 42, ""))

	// Headerless Turn 2 appends assistant + user messages -> prefix matches Turn 1 -> returns account 42!
	turn2Body := NewRequestBodyRef([]byte(`{"model":"claude-opus-4-6","system":"You are a coding assistant.","messages":[{"role":"user","content":"Write a fibonacci function"},{"role":"assistant","content":"def fib(n): ..."},{"role":"user","content":"Now add memoization"}]}`))
	turn2Req, err := ParseGatewayRequest(turn2Body, PlatformAnthropic)
	require.NoError(t, err)
	chain2 := BuildAnthropicDigestChain(turn2Req)
	gotUUID, gotAccID, matchedChain, found := svc.FindAnthropicSession(context.Background(), 101, prefixHash, chain2)
	require.True(t, found)
	require.Equal(t, "uuid-conv-1", gotUUID)
	require.Equal(t, int64(42), gotAccID)
	require.Equal(t, chain1, matchedChain)

	// Separate unrelated conversation does NOT collide with Turn 1!
	otherBody := NewRequestBodyRef([]byte(`{"model":"claude-sonnet-4-5-20250929","system":"You are a coding assistant.","messages":[{"role":"user","content":"Explain Raft consensus"}]}`))
	otherReq, err := ParseGatewayRequest(otherBody, PlatformAnthropic)
	require.NoError(t, err)
	_, _, _, otherFound := svc.FindAnthropicSession(context.Background(), 101, prefixHash, BuildAnthropicDigestChain(otherReq))
	require.False(t, otherFound)

	// Composite account_pool claim & servability checks for Kiro accounts.
	kiroPoolAcc := &Account{
		ID:          55,
		Platform:    PlatformKiro,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"refresh_token": "rt-test",
			"model_mapping": map[string]any{
				"claude-sonnet-4-5-20250929": "claude-sonnet-4.5",
			},
		},
	}
	require.True(t, genericCompositePoolAccountServable(kiroPoolAcc))
	require.False(t, GenericCompositePoolCountableAccount(kiroPoolAcc), "direct Kiro OAuth account should be skipped by pool count_tokens")
	require.Equal(t, CompositeClaimExplicit, CompositeAccountClaimStrength(kiroPoolAcc, "claude-sonnet-4-5-20250929"))
	require.Equal(t, CompositeClaimNone, CompositeAccountClaimStrength(kiroPoolAcc, "gemini-2.5-pro"))
}
