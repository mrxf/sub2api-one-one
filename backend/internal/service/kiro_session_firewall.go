package service

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"time"

	kiropkg "github.com/Wei-Shaw/sub2api/internal/pkg/kiro"
	"github.com/tidwall/gjson"
)

type kiroFirewallContextKey int

const (
	kiroConversationLockedCtxKey kiroFirewallContextKey = iota + 1
	kiroFreshFirstTurnCtxKey
	kiroSessionRefCtxKey
)

const (
	kiroSessionOriginTTL        = 24 * time.Hour
	kiroSessionOriginMaxEntries = 65536
	accountPlatformCacheMax     = 65536
)

type gatewaySessionRef struct {
	groupID     int64
	sessionHash string
}

type kiroSessionOriginKey struct {
	groupID     int64
	sessionHash string
}

type kiroSessionOriginTracker struct {
	mu      sync.RWMutex
	entries map[kiroSessionOriginKey]time.Time
}

func newKiroSessionOriginTracker() *kiroSessionOriginTracker {
	return &kiroSessionOriginTracker{
		entries: make(map[kiroSessionOriginKey]time.Time),
	}
}

func (t *kiroSessionOriginTracker) mark(groupID *int64, sessionHash string, now time.Time) {
	sessionHash = strings.TrimSpace(sessionHash)
	if t == nil || sessionHash == "" {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}
	key := kiroSessionOriginKey{
		groupID:     derefGroupID(groupID),
		sessionHash: sessionHash,
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if _, exists := t.entries[key]; !exists && len(t.entries) >= kiroSessionOriginMaxEntries {
		cutoff := now.Add(-kiroSessionOriginTTL)
		var oldestKey kiroSessionOriginKey
		var oldestTime time.Time
		hasOldest := false
		removedExpired := 0
		for k, seenAt := range t.entries {
			if seenAt.Before(cutoff) {
				delete(t.entries, k)
				removedExpired++
				continue
			}
			if !hasOldest || seenAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = seenAt
				hasOldest = true
			}
		}
		if removedExpired == 0 && hasOldest {
			delete(t.entries, oldestKey)
		}
	}
	t.entries[key] = now
}

func (t *kiroSessionOriginTracker) has(groupID *int64, sessionHash string, now time.Time) bool {
	sessionHash = strings.TrimSpace(sessionHash)
	if t == nil || sessionHash == "" {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	key := kiroSessionOriginKey{
		groupID:     derefGroupID(groupID),
		sessionHash: sessionHash,
	}

	t.mu.RLock()
	seenAt, ok := t.entries[key]
	t.mu.RUnlock()
	if !ok {
		return false
	}
	if now.Sub(seenAt) > kiroSessionOriginTTL {
		t.mu.Lock()
		if cur, still := t.entries[key]; still && now.Sub(cur) > kiroSessionOriginTTL {
			delete(t.entries, key)
		}
		t.mu.Unlock()
		return false
	}
	return true
}

func (t *kiroSessionOriginTracker) reset() {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.entries = make(map[kiroSessionOriginKey]time.Time)
	t.mu.Unlock()
}

type accountPlatformMemoryCache struct {
	mu      sync.RWMutex
	entries map[int64]string
}

func newAccountPlatformMemoryCache() *accountPlatformMemoryCache {
	return &accountPlatformMemoryCache{
		entries: make(map[int64]string),
	}
}

func (c *accountPlatformMemoryCache) set(accountID int64, platform string) {
	platform = strings.TrimSpace(platform)
	if c == nil || accountID <= 0 || platform == "" {
		return
	}
	c.mu.Lock()
	if _, exists := c.entries[accountID]; !exists && len(c.entries) >= accountPlatformCacheMax {
		// Evict one arbitrary entry to keep memory strictly bounded.
		for k := range c.entries {
			delete(c.entries, k)
			break
		}
	}
	c.entries[accountID] = platform
	c.mu.Unlock()
}

func (c *accountPlatformMemoryCache) setBatch(accounts []Account) {
	if c == nil || len(accounts) == 0 {
		return
	}
	c.mu.Lock()
	for i := range accounts {
		id := accounts[i].ID
		platform := strings.TrimSpace(accounts[i].Platform)
		if id <= 0 || platform == "" {
			continue
		}
		if _, exists := c.entries[id]; !exists && len(c.entries) >= accountPlatformCacheMax {
			for k := range c.entries {
				delete(c.entries, k)
				break
			}
		}
		c.entries[id] = platform
	}
	c.mu.Unlock()
}

func (c *accountPlatformMemoryCache) get(accountID int64) string {
	if c == nil || accountID <= 0 {
		return ""
	}
	c.mu.RLock()
	platform := c.entries[accountID]
	c.mu.RUnlock()
	return platform
}

func (c *accountPlatformMemoryCache) reset() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries = make(map[int64]string)
	c.mu.Unlock()
}

var (
	globalKiroSessionOrigins   = newKiroSessionOriginTracker()
	globalAccountPlatformCache = newAccountPlatformMemoryCache()
)

// WithKiroConversationLocked marks ctx as an ongoing Kiro conversation that must never
// spill over or boomerang into a native Claude (PlatformAnthropic) account.
func WithKiroConversationLocked(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, kiroConversationLockedCtxKey, true)
}

// IsKiroConversationLocked reports whether ctx is locked to non-Anthropic-native pools.
func IsKiroConversationLocked(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	locked, _ := ctx.Value(kiroConversationLockedCtxKey).(bool)
	return locked
}

// WithFreshFirstTurnAttempt marks ctx as a brand-new Turn 1 request (zero prior sticky
// binding, zero Kiro session history, and zero historical assistant turns in request body)
// so a speculative pre-selection sticky write on Attempt 1 does not falsely lock Attempt 2
// if the very first Kiro attempt fails before emitting any output.
func WithFreshFirstTurnAttempt(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, kiroFreshFirstTurnCtxKey, true)
}

func isFreshFirstTurnAttempt(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	fresh, _ := ctx.Value(kiroFreshFirstTurnCtxKey).(bool)
	return fresh
}

// WithGatewaySessionRef attaches (groupID, sessionHash) to ctx for downstream runtime tracking.
func WithGatewaySessionRef(ctx context.Context, groupID *int64, sessionHash string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	sessionHash = strings.TrimSpace(sessionHash)
	if sessionHash == "" {
		return ctx
	}
	return context.WithValue(ctx, kiroSessionRefCtxKey, gatewaySessionRef{
		groupID:     derefGroupID(groupID),
		sessionHash: sessionHash,
	})
}

func gatewaySessionRefFromContext(ctx context.Context) (gatewaySessionRef, bool) {
	if ctx == nil {
		return gatewaySessionRef{}, false
	}
	ref, ok := ctx.Value(kiroSessionRefCtxKey).(gatewaySessionRef)
	return ref, ok && ref.sessionHash != ""
}

// RequestHasKiroHistory performs a fast stateless check on the raw request JSON for Kiro
// gateway-synthesized thinking signatures (sub2api_kiro_sig_v1_*), catching Kiro conversations
// even after Redis sticky-session TTL expiration or process restarts.
func RequestHasKiroHistory(body []byte) bool {
	return len(body) > 0 && bytes.Contains(body, []byte(kiropkg.SyntheticThinkingSignaturePrefix))
}

// RequestHasHistoricalAssistantTurn reports whether the inbound request body already carries
// multi-turn history (an assistant turn, tool response message, or Responses function output)
// across Anthropic Messages, OpenAI Chat Completions, and OpenAI Responses payloads.
func RequestHasHistoricalAssistantTurn(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	if messages := gjson.GetBytes(body, "messages"); messages.IsArray() {
		for _, msg := range messages.Array() {
			role := strings.ToLower(strings.TrimSpace(msg.Get("role").String()))
			if role == "assistant" || role == "tool" {
				return true
			}
			if content := msg.Get("content"); content.IsArray() {
				for _, block := range content.Array() {
					blockType := strings.ToLower(strings.TrimSpace(block.Get("type").String()))
					if blockType == "tool_result" || blockType == "tool_use" {
						return true
					}
				}
			}
		}
	}
	if input := gjson.GetBytes(body, "input"); input.IsArray() {
		for _, item := range input.Array() {
			role := strings.ToLower(strings.TrimSpace(item.Get("role").String()))
			if role == "assistant" || role == "tool" {
				return true
			}
			itemType := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
			if itemType == "function_call" || itemType == "function_call_output" {
				return true
			}
		}
	}
	return false
}

// MarkKiroSessionOrigin records that (groupID, sessionHash) has executed at least one turn on Kiro.
func MarkKiroSessionOrigin(groupID *int64, sessionHash string) {
	globalKiroSessionOrigins.mark(groupID, sessionHash, time.Now())
}

// IsKiroSessionOrigin reports whether (groupID, sessionHash) has executed on Kiro within the 24h TTL.
func IsKiroSessionOrigin(groupID *int64, sessionHash string) bool {
	return globalKiroSessionOrigins.has(groupID, sessionHash, time.Now())
}

func rememberAccountPlatform(accountID int64, platform string) {
	globalAccountPlatformCache.set(accountID, platform)
}

func rememberAccountPlatforms(accounts []Account) {
	globalAccountPlatformCache.setBatch(accounts)
}

func (s *GatewayService) resolveAccountPlatformByID(ctx context.Context, accountID int64, accountByID map[int64]*Account) string {
	if accountID <= 0 {
		return ""
	}
	if accountByID != nil {
		if acc, ok := accountByID[accountID]; ok && acc != nil && strings.TrimSpace(acc.Platform) != "" {
			rememberAccountPlatform(accountID, acc.Platform)
			return acc.Platform
		}
	}
	if cached := globalAccountPlatformCache.get(accountID); cached != "" {
		return cached
	}
	if s != nil && s.accountRepo != nil {
		if acc, err := s.accountRepo.GetByID(ctx, accountID); err == nil && acc != nil && strings.TrimSpace(acc.Platform) != "" {
			rememberAccountPlatform(accountID, acc.Platform)
			return acc.Platform
		}
	}
	return ""
}

// PrepareKiroSessionFirewallContext inspects request body signals, 24h session origin memory,
// and any pre-existing sticky account binding BEFORE the handler's failover loop begins.
//   - If the conversation has already touched Kiro, ctx is locked via WithKiroConversationLocked
//     so no failover attempt can spill over or boomerang onto a native Claude (PlatformAnthropic) account.
//   - If the request is a brand-new Turn 1 conversation with no prior binding or assistant history,
//     ctx is tagged with WithFreshFirstTurnAttempt so pre-output failure on Attempt 1 can still fail over cleanly.
func (s *GatewayService) PrepareKiroSessionFirewallContext(
	ctx context.Context,
	groupID *int64,
	sessionHash string,
	knownBoundAccountID int64,
	body []byte,
) context.Context {
	ctx = WithGatewaySessionRef(ctx, groupID, sessionHash)
	if IsKiroConversationLocked(ctx) {
		MarkKiroSessionOrigin(groupID, sessionHash)
		return ctx
	}
	if RequestHasKiroHistory(body) || IsKiroSessionOrigin(groupID, sessionHash) {
		MarkKiroSessionOrigin(groupID, sessionHash)
		return WithKiroConversationLocked(ctx)
	}

	boundID := knownBoundAccountID
	if boundID <= 0 && strings.TrimSpace(sessionHash) != "" && s != nil {
		boundID, _ = s.GetCachedSessionAccountID(ctx, groupID, sessionHash)
	}
	if boundID > 0 {
		if s.resolveAccountPlatformByID(ctx, boundID, nil) == PlatformKiro {
			MarkKiroSessionOrigin(groupID, sessionHash)
			return WithKiroConversationLocked(ctx)
		}
		return ctx
	}

	if !RequestHasHistoricalAssistantTurn(body) {
		return WithFreshFirstTurnAttempt(ctx)
	}
	return ctx
}

// resolveKiroConversationLock determines inside scheduler account selection whether native
// Claude (PlatformAnthropic) accounts must be excluded to prevent Kiro -> Claude spillover
// and Claude -> Kiro -> Claude boomerang.
func (s *GatewayService) resolveKiroConversationLock(
	ctx context.Context,
	groupID *int64,
	sessionHash string,
	stickyAccountID int64,
	accountByID map[int64]*Account,
) bool {
	if IsKiroConversationLocked(ctx) {
		MarkKiroSessionOrigin(groupID, sessionHash)
		return true
	}
	if IsKiroSessionOrigin(groupID, sessionHash) {
		return true
	}
	if stickyAccountID > 0 && !isFreshFirstTurnAttempt(ctx) {
		if s.resolveAccountPlatformByID(ctx, stickyAccountID, accountByID) == PlatformKiro {
			MarkKiroSessionOrigin(groupID, sessionHash)
			return true
		}
	}
	return false
}

func (s *GatewayService) recordKiroConversationServedFromContext(ctx context.Context, account *Account) {
	if account == nil || account.Platform != PlatformKiro {
		return
	}
	rememberAccountPlatform(account.ID, PlatformKiro)
	if ref, ok := gatewaySessionRefFromContext(ctx); ok {
		gid := ref.groupID
		MarkKiroSessionOrigin(&gid, ref.sessionHash)
	}
}

// CommitKiroConversationBinding permanently locks (groupID, sessionHash) to the Kiro pool
// once a Kiro account has served or begun streaming a turn, and rebinds Redis sticky session
// away from any previous non-Kiro (e.g. PlatformAnthropic) account to prevent boomerang.
func (s *GatewayService) CommitKiroConversationBinding(
	ctx context.Context,
	groupID *int64,
	sessionHash string,
	account *Account,
	group *Group,
) {
	if s == nil || account == nil || account.Platform != PlatformKiro {
		return
	}
	rememberAccountPlatform(account.ID, PlatformKiro)
	sessionHash = strings.TrimSpace(sessionHash)
	if sessionHash == "" {
		return
	}
	MarkKiroSessionOrigin(groupID, sessionHash)
	if s.cache == nil {
		return
	}
	bindCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	existingID, err := s.cache.GetSessionAccountID(bindCtx, derefGroupID(groupID), sessionHash)
	if err == nil && existingID > 0 {
		if existingID == account.ID {
			return
		}
		// Preserve existing sticky affinity only if it already points to a healthy, quota-eligible
		// Kiro account (e.g. temporary concurrency overflow between two healthy Kiro accounts).
		// If it points to a non-Kiro account (e.g. Claude -> Kiro failover) or an exhausted/rate-limited
		// Kiro account, rebind immediately to the active Kiro account.
		if existingAcc, getErr := s.getSchedulableAccount(bindCtx, existingID); getErr == nil &&
			existingAcc != nil &&
			existingAcc.Platform == PlatformKiro &&
			s.isAccountSchedulableForSelection(existingAcc) &&
			s.isAccountSchedulableForQuota(existingAcc) {
			return
		}
	}
	_ = s.BindStickySessionForGroup(bindCtx, groupID, sessionHash, account.ID, group)
}
