//go:build unit

package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	kiropkg "github.com/Wei-Shaw/sub2api/internal/pkg/kiro"
	"github.com/stretchr/testify/require"
)

func TestKiroOneWayFirewallBlocksSpilloverToClaudeAcrossMixedAndCompositeGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		groupPlatform string
		loadBatch     bool
	}{
		{name: "anthropic_mixed_load_batch", groupPlatform: PlatformAnthropic, loadBatch: true},
		{name: "anthropic_mixed_legacy", groupPlatform: PlatformAnthropic, loadBatch: false},
		{name: "composite_pool_load_batch", groupPlatform: PlatformComposite, loadBatch: true},
		{name: "composite_pool_legacy", groupPlatform: PlatformComposite, loadBatch: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			globalKiroSessionOrigins.reset()
			globalAccountPlatformCache.reset()

			cfg := testConfig()
			cfg.Gateway.Scheduling.LoadBatchEnabled = tc.loadBatch
			cfg.Gateway.Scheduling.StickySessionMaxWaiting = 0

			groupID := int64(501)
			group := &Group{
				ID:       groupID,
				Name:     "pro-vip-" + tc.name,
				Platform: tc.groupPlatform,
				Status:   StatusActive,
				PlatformTrafficWeights: domain.GroupPlatformTrafficWeights{
					PlatformAnthropic: 50,
					PlatformKiro:      50,
				},
			}

			claudeAcc := Account{
				ID:          1,
				Name:        "claude-pro-oauth-1",
				Platform:    PlatformAnthropic,
				Type:        AccountTypeOAuth,
				Status:      StatusActive,
				Schedulable: true,
				Concurrency: 10,
				Priority:    1,
				GroupIDs:    []int64{groupID},
				AccountGroups: []AccountGroup{
					{AccountID: 1, GroupID: groupID, Priority: 1},
				},
			}
			kiro1 := Account{
				ID:          10,
				Name:        "kiro-pro-1",
				Platform:    PlatformKiro,
				Type:        AccountTypeOAuth,
				Status:      StatusActive,
				Schedulable: true,
				Concurrency: 10,
				Priority:    1,
				GroupIDs:    []int64{groupID},
				AccountGroups: []AccountGroup{
					{AccountID: 10, GroupID: groupID, Priority: 1},
				},
				Extra: map[string]any{"mixed_scheduling": true},
				Credentials: map[string]any{
					"refresh_token": "rt-1",
					"model_mapping": map[string]any{
						"claude-opus-4-6": "claude-opus-4.6",
					},
				},
			}
			kiro2 := Account{
				ID:          11,
				Name:        "kiro-pro-2",
				Platform:    PlatformKiro,
				Type:        AccountTypeOAuth,
				Status:      StatusActive,
				Schedulable: true,
				Concurrency: 10,
				Priority:    2,
				GroupIDs:    []int64{groupID},
				AccountGroups: []AccountGroup{
					{AccountID: 11, GroupID: groupID, Priority: 2},
				},
				Extra: map[string]any{"mixed_scheduling": true},
				Credentials: map[string]any{
					"refresh_token": "rt-2",
					"model_mapping": map[string]any{
						"claude-opus-4-6": "claude-opus-4.6",
					},
				},
			}

			repo := &mockAccountRepoForPlatform{
				accounts: []Account{claudeAcc, kiro1, kiro2},
				accountsByID: map[int64]*Account{
					1:  &claudeAcc,
					10: &kiro1,
					11: &kiro2,
				},
			}
			cache := &mockGatewayCacheForPlatform{sessionBindings: make(map[string]int64)}
			svc := &GatewayService{
				accountRepo:         repo,
				groupRepo:           &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
				cache:               cache,
				concurrencyService:  NewConcurrencyService(&mockConcurrencyCache{}),
				cfg:                 cfg,
				tlsFPProfileService: &TLSFingerprintProfileService{},
			}

			baseCtx := context.Background()
			if tc.groupPlatform == PlatformComposite {
				baseCtx = WithCompositeCandidatePlatforms(baseCtx, []string{PlatformAnthropic, PlatformKiro})
			}

			// 1. Existing Kiro conversation pinned to Kiro #1 (ID=10):
			sessionHash := "kiro-conv-sticky"
			cache.sessionBindings[sessionHash] = 10
			svc.CommitKiroConversationBinding(baseCtx, &groupID, sessionHash, &kiro1, group)

			// 2. Kiro #1 becomes unschedulable (e.g. monthly credits exhausted / rate limited).
			// Failover MUST pick Kiro #2 (ID=11), never Claude #1 (ID=1).
			repo.accounts[1].Schedulable = false
			kiro1.Schedulable = false
			turn2Ctx := baseCtx
			turn2Body := []byte(`{"model":"claude-opus-4-6","messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"hello"},{"role":"user","content":"continue"}]}`)
			turn2Ctx = svc.PrepareKiroSessionFirewallContext(turn2Ctx, &groupID, sessionHash, 10, turn2Body)

			res2, err := svc.SelectAccountWithLoadAwareness(turn2Ctx, &groupID, sessionHash, "claude-opus-4-6", map[int64]struct{}{10: {}}, "", 0)
			require.NoError(t, err)
			require.Equal(t, int64(11), res2.Account.ID, "Kiro->Kiro failover must succeed")
			if res2.ReleaseFunc != nil {
				res2.ReleaseFunc()
			}

			// 3. Now ALL Kiro accounts run out (Kiro #1 and Kiro #2 both unschedulable), while
			// Claude Pro #1 (ID=1) is completely healthy and idle.
			// Kiro conversation MUST return ErrNoAvailableAccounts and NEVER touch Claude Pro #1!
			repo.accounts[2].Schedulable = false
			kiro2.Schedulable = false
			turn3Ctx := baseCtx
			turn3Ctx = svc.PrepareKiroSessionFirewallContext(turn3Ctx, &groupID, sessionHash, 11, turn2Body)

			res3, err := svc.SelectAccountWithLoadAwareness(turn3Ctx, &groupID, sessionHash, "claude-opus-4-6", nil, "", 0)
			require.ErrorIs(t, err, ErrNoAvailableAccounts, "exhausted Kiro pool must NOT spill Kiro conversation onto Claude")
			require.Nil(t, res3)
		})
	}
}

func TestKiroStatelessThinkingSignatureLocksConversationAfterStickyExpiry(t *testing.T) {
	globalKiroSessionOrigins.reset()
	globalAccountPlatformCache.reset()

	cfg := testConfig()
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 0

	groupID := int64(502)
	group := &Group{
		ID:       groupID,
		Name:     "pro-vip-stateless",
		Platform: PlatformAnthropic,
		Status:   StatusActive,
	}
	claudeAcc := Account{
		ID:          1,
		Name:        "claude-pro-oauth-1",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 10,
		Priority:    1,
		GroupIDs:    []int64{groupID},
	}

	// Simulate: all Kiro accounts were deleted or disabled, Redis sticky session expired (empty),
	// and process restarted (in-memory session tracker empty), while client resumes a Kiro
	// Claude Code conversation carrying a historical Kiro synthetic thinking signature.
	svc := &GatewayService{
		accountRepo: &mockAccountRepoForPlatform{
			accounts:     []Account{claudeAcc},
			accountsByID: map[int64]*Account{1: &claudeAcc},
		},
		groupRepo:           &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
		cache:               &mockGatewayCacheForPlatform{sessionBindings: make(map[string]int64)},
		concurrencyService:  NewConcurrencyService(&mockConcurrencyCache{}),
		cfg:                 cfg,
		tlsFPProfileService: &TLSFingerprintProfileService{},
	}

	kiroSig := kiropkg.GenerateSyntheticThinkingSignature("analyzing repository layout")
	body := []byte(fmt.Sprintf(`{
		"model":"claude-opus-4-6",
		"messages":[
			{"role":"user","content":"inspect main.go"},
			{"role":"assistant","content":[
				{"type":"thinking","thinking":"analyzing repository layout","signature":%q},
				{"type":"text","text":"Here is main.go"}
			]},
			{"role":"user","content":"now edit main.go"}
		]
	}`, kiroSig))

	require.True(t, RequestHasKiroHistory(body))
	ctx := svc.PrepareKiroSessionFirewallContext(context.Background(), &groupID, "expired-redis-session", 0, body)
	require.True(t, IsKiroConversationLocked(ctx))

	res, err := svc.SelectAccountWithLoadAwareness(ctx, &groupID, "expired-redis-session", "claude-opus-4-6", nil, "", 0)
	require.ErrorIs(t, err, ErrNoAvailableAccounts, "stateless Kiro signature proof must block routing to Claude even after sticky TTL expiry")
	require.Nil(t, res)
}

func TestClaudeToKiroOneWayAllowedAndBoomerangBlocked_WhileFreshTurn1CanFallback(t *testing.T) {
	globalKiroSessionOrigins.reset()
	globalAccountPlatformCache.reset()

	cfg := testConfig()
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 0

	groupID := int64(503)
	group := &Group{
		ID:       groupID,
		Name:     "pro-vip-one-way",
		Platform: PlatformAnthropic,
		Status:   StatusActive,
	}

	claudeAcc := Account{
		ID:          1,
		Name:        "claude-pro-1",
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 10,
		Priority:    1,
		GroupIDs:    []int64{groupID},
	}
	kiroAcc := Account{
		ID:          10,
		Name:        "kiro-pro-1",
		Platform:    PlatformKiro,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 10,
		Priority:    2,
		GroupIDs:    []int64{groupID},
		Extra:       map[string]any{"mixed_scheduling": true},
		Credentials: map[string]any{
			"model_mapping": map[string]any{"claude-opus-4-6": "claude-opus-4.6"},
		},
	}

	repo := &mockAccountRepoForPlatform{
		accounts:     []Account{claudeAcc, kiroAcc},
		accountsByID: map[int64]*Account{1: &claudeAcc, 10: &kiroAcc},
	}
	cache := &mockGatewayCacheForPlatform{sessionBindings: make(map[string]int64)}
	svc := &GatewayService{
		accountRepo:         repo,
		groupRepo:           &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
		cache:               cache,
		concurrencyService:  NewConcurrencyService(&mockConcurrencyCache{}),
		cfg:                 cfg,
		tlsFPProfileService: &TLSFingerprintProfileService{},
	}

	// Part A: Claude -> Kiro failover is ALLOWED when Claude runs out, and permanently locks
	// the session one-way to Kiro (blocking Claude -> Kiro -> Claude boomerang).
	sess := "claude-starts-then-spills"
	turn1Body := []byte(`{"model":"claude-opus-4-6","messages":[{"role":"user","content":"hello"}]}`)
	ctx1 := svc.PrepareKiroSessionFirewallContext(context.Background(), &groupID, sess, 0, turn1Body)
	res1, err := svc.SelectAccountWithLoadAwareness(ctx1, &groupID, sess, "claude-opus-4-6", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), res1.Account.ID)
	if res1.ReleaseFunc != nil {
		res1.ReleaseFunc()
	}

	// Turn 2: Claude #1 is exhausted/excluded -> fails over to Kiro #10!
	turn2Body := []byte(`{"model":"claude-opus-4-6","messages":[{"role":"user","content":"hello"},{"role":"assistant","content":"hi"},{"role":"user","content":"step 2"}]}`)
	ctx2 := svc.PrepareKiroSessionFirewallContext(context.Background(), &groupID, sess, 1, turn2Body)
	res2, err := svc.SelectAccountWithLoadAwareness(ctx2, &groupID, sess, "claude-opus-4-6", map[int64]struct{}{1: {}}, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(10), res2.Account.ID, "Claude -> Kiro failover must remain allowed")
	if res2.ReleaseFunc != nil {
		res2.ReleaseFunc()
	}
	svc.CommitKiroConversationBinding(ctx2, &groupID, sess, &kiroAcc, group)

	// Turn 3: Even if someone tampered Redis sticky back to Claude #1 AND Kiro #10 later runs out,
	// Turn 3 MUST NOT boomerang back onto Claude #1!
	cache.sessionBindings[sess] = 1
	repo.accounts[1].Schedulable = false
	kiroAcc.Schedulable = false
	ctx3 := svc.PrepareKiroSessionFirewallContext(context.Background(), &groupID, sess, 1, turn2Body)
	res3, err := svc.SelectAccountWithLoadAwareness(ctx3, &groupID, sess, "claude-opus-4-6", nil, "", 0)
	require.ErrorIs(t, err, ErrNoAvailableAccounts, "Claude -> Kiro -> Claude boomerang must be blocked")
	require.Nil(t, res3)

	// Part B: A brand-new Turn 1 request (0 assistant turns, 0 prior binding) whose first Kiro
	// attempt fails BEFORE emitting any output can still cleanly start on Claude from Turn 1.
	repo.accounts[1].Schedulable = true
	kiroAcc.Schedulable = true
	repo.accounts[0].Priority = 2 // Put Kiro priority=1 ahead of Claude priority=2
	repo.accounts[1].Priority = 1

	freshSess := "brand-new-turn1"
	freshCtx := svc.PrepareKiroSessionFirewallContext(context.Background(), &groupID, freshSess, 0, turn1Body)
	// Attempt 1 picks Kiro #10...
	attempt1, err := svc.SelectAccountWithLoadAwareness(freshCtx, &groupID, freshSess, "claude-opus-4-6", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(10), attempt1.Account.ID)
	if attempt1.ReleaseFunc != nil {
		attempt1.ReleaseFunc()
	}
	// ...suppose Kiro #10 returns pre-output 402/429 (CommitKiroConversationBinding is NOT called!),
	// so Attempt 2 retries in the same Turn 1 loop with excludedIDs={10}:
	attempt2, err := svc.SelectAccountWithLoadAwareness(freshCtx, &groupID, freshSess, "claude-opus-4-6", map[int64]struct{}{10: {}}, "", 0)
	require.NoError(t, err, "brand-new Turn 1 pre-output failure must be able to start cleanly on Claude")
	require.Equal(t, int64(1), attempt2.Account.ID)
	if attempt2.ReleaseFunc != nil {
		attempt2.ReleaseFunc()
	}
}
