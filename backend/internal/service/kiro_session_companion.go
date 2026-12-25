package service

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	kiropkg "github.com/Wei-Shaw/sub2api/internal/pkg/kiro"
	"github.com/tidwall/gjson"
)

const (
	kiroSessionCompanionTTL                  = 5 * time.Minute
	kiroSessionCompanionMaxEntries           = 8192
	kiroSessionCompanionAllowancePerMainTurn = 3
	kiroSessionCompanionMinRatio             = 0.25
	kiroSessionCompanionMinInputTokens       = 2048
)

type kiroSessionCompanionEntry struct {
	CachedTokens       int
	RawInputTokens     int
	CachedRatio        float64
	RemainingAllowance int
	UpdatedAt          time.Time
}

type kiroSessionCompanionTracker struct {
	mu      sync.Mutex
	entries map[string]kiroSessionCompanionEntry
}

var globalKiroSessionCompanionCache = &kiroSessionCompanionTracker{
	entries: make(map[string]kiroSessionCompanionEntry),
}

func resetKiroSessionCompanionCacheForTest() {
	globalKiroSessionCompanionCache.mu.Lock()
	globalKiroSessionCompanionCache.entries = make(map[string]kiroSessionCompanionEntry)
	globalKiroSessionCompanionCache.mu.Unlock()
}

// extractKiroAuthenticatedSessionKey builds a tenant-scoped active session key ONLY when the
// client carries an explicit authenticated session identifier (HTTP X-Session-Id header,
// Claude Code metadata.user_id session_<uuid>, OpenAI prompt_cache_key, or body session_id).
// Content-derived fallback hashes are intentionally excluded so unrelated one-shot tasks
// never share companion cache state.
func extractKiroAuthenticatedSessionKey(ctx context.Context, account *Account, parsed *ParsedRequest, anthropicBody []byte) string {
	var sessionID string
	if parsed != nil {
		if explicit := strings.TrimSpace(parsed.ExplicitSessionID); explicit != "" {
			sessionID = explicit
		} else if rawMeta := strings.TrimSpace(parsed.MetadataUserID); rawMeta != "" {
			if uid := ParseMetadataUserID(rawMeta); uid != nil && strings.TrimSpace(uid.SessionID) != "" {
				sessionID = strings.TrimSpace(uid.SessionID)
			}
		}
	}
	if sessionID == "" {
		sessionID = kiroCacheSessionID(anthropicBody)
	}
	if sessionID == "" && parsed != nil {
		sessionID = strings.TrimSpace(parsed.BodySessionID)
	}
	if sessionID == "" {
		return ""
	}

	var apiKeyID int64
	if parsed != nil && parsed.SessionContext != nil && parsed.SessionContext.APIKeyID > 0 {
		apiKeyID = parsed.SessionContext.APIKeyID
	} else if ctx != nil {
		if id, ok := ctx.Value(ctxkey.APIKeyID).(int64); ok && id > 0 {
			apiKeyID = id
		}
	}

	if apiKeyID > 0 {
		return "ak:" + strconv.FormatInt(apiKeyID, 10) + "|sess:" + sessionID
	}
	if account != nil && account.ID > 0 {
		return "acct:" + strconv.FormatInt(account.ID, 10) + "|sess:" + sessionID
	}
	return "anon|sess:" + sessionID
}

// isKiroCompanionRequestCandidate reports whether the request matches Claude Code / IDE
// secondary helper call patterns within an active session: synchronous (`stream: false`)
// helper tasks or tool-stripped background companion requests.
func isKiroCompanionRequestCandidate(isStream bool, anthropicBody []byte) bool {
	if !isStream {
		return true
	}
	if len(anthropicBody) > 0 && !gjson.GetBytes(anthropicBody, "tools.0").Exists() {
		return true
	}
	return false
}

// peekKiroSessionCompanionHint checks whether the current request belongs to a warm active
// session that hit genuine upstream cache within the last 5 minutes and qualifies for
// secondary-branch companion cache alignment when Kiro's single-branch cache misses.
func peekKiroSessionCompanionHint(sessionKey string, rawInputTokens int, isStream bool, anthropicBody []byte) (cachedTokens int, cachedRatio float64, allow bool) {
	if sessionKey == "" || rawInputTokens < kiroSessionCompanionMinInputTokens {
		return 0, 0, false
	}
	if !isKiroCompanionRequestCandidate(isStream, anthropicBody) {
		return 0, 0, false
	}

	now := time.Now()
	globalKiroSessionCompanionCache.mu.Lock()
	defer globalKiroSessionCompanionCache.mu.Unlock()

	entry, ok := globalKiroSessionCompanionCache.entries[sessionKey]
	if !ok {
		return 0, 0, false
	}
	if now.Sub(entry.UpdatedAt) > kiroSessionCompanionTTL {
		delete(globalKiroSessionCompanionCache.entries, sessionKey)
		return 0, 0, false
	}
	if entry.RemainingAllowance <= 0 || entry.CachedTokens <= 0 || entry.CachedRatio < kiroSessionCompanionMinRatio {
		return 0, 0, false
	}
	maxCompanionInput := int(float64(entry.RawInputTokens)*1.20) + 4096
	if entry.RawInputTokens > 0 && rawInputTokens > maxCompanionInput {
		return 0, 0, false
	}
	return entry.CachedTokens, entry.CachedRatio, true
}

// observeKiroSessionInversionOutcome updates the active-session companion cache tracker after
// Kiro meteringEvent inversion completes. Genuine upstream cache hits replenish the session's
// companion allowance; companion-aligned helper calls consume one allowance slot.
func observeKiroSessionInversionOutcome(sessionKey string, usage kiropkg.Usage) {
	if sessionKey == "" || usage.BillingMeta == nil {
		return
	}
	meta := usage.BillingMeta
	now := time.Now()

	globalKiroSessionCompanionCache.mu.Lock()
	defer globalKiroSessionCompanionCache.mu.Unlock()

	switch meta.UsageSource {
	case kiropkg.KiroUsageSourceMeteringInversion:
		if usage.CacheReadInputTokens <= 0 || meta.InferredCacheRatio < kiroSessionCompanionMinRatio {
			return
		}
		if len(globalKiroSessionCompanionCache.entries) >= kiroSessionCompanionMaxEntries {
			globalKiroSessionCompanionCache.pruneLocked(now)
		}
		globalKiroSessionCompanionCache.entries[sessionKey] = kiroSessionCompanionEntry{
			CachedTokens:       usage.CacheReadInputTokens,
			RawInputTokens:     meta.RawInputTokens,
			CachedRatio:        meta.InferredCacheRatio,
			RemainingAllowance: kiroSessionCompanionAllowancePerMainTurn,
			UpdatedAt:          now,
		}
	case kiropkg.KiroUsageSourceSessionCompanion:
		if entry, ok := globalKiroSessionCompanionCache.entries[sessionKey]; ok {
			if now.Sub(entry.UpdatedAt) > kiroSessionCompanionTTL {
				delete(globalKiroSessionCompanionCache.entries, sessionKey)
				return
			}
			if entry.RemainingAllowance > 0 {
				entry.RemainingAllowance--
			}
			globalKiroSessionCompanionCache.entries[sessionKey] = entry
		}
	}
}

func (t *kiroSessionCompanionTracker) pruneLocked(now time.Time) {
	var oldestKey string
	var oldestTime time.Time
	for k, v := range t.entries {
		if now.Sub(v.UpdatedAt) > kiroSessionCompanionTTL {
			delete(t.entries, k)
			continue
		}
		if oldestKey == "" || v.UpdatedAt.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.UpdatedAt
		}
	}
	if len(t.entries) >= kiroSessionCompanionMaxEntries && oldestKey != "" {
		delete(t.entries, oldestKey)
	}
}
