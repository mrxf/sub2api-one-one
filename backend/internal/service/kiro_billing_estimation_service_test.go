//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/anthropictokenizer"
	kiropkg "github.com/Wei-Shaw/sub2api/internal/pkg/kiro"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type memSettingRepo struct {
	mu   sync.RWMutex
	data map[string]string
}

func newMemSettingRepo() *memSettingRepo {
	return &memSettingRepo{data: make(map[string]string)}
}

func (r *memSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.data[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: val}, nil
}

func (r *memSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.data[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return val, nil
}

func (r *memSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[key] = value
	return nil
}

func (r *memSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *memSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range settings {
		r.data[k] = v
	}
	return nil
}

func (r *memSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]string, len(r.data))
	for k, v := range r.data {
		out[k] = v
	}
	return out, nil
}

func (r *memSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, key)
	return nil
}

func resetGatewayForwardingCacheForTest(t *testing.T) {
	t.Helper()
	prevXAI := xai.RuntimeModelMappingOptions()
	gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{expiresAt: 0})
	t.Cleanup(func() {
		gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{expiresAt: 0})
		xai.SetRuntimeModelMappingOptions(prevXAI)
	})
}

func TestKiroCreditFloorGuardAndAuditLog(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)

	// Spec §7 Test Vector 5B:
	// Quota_token = $0.04, upstream credits C = 2.0, min_usd_quota_per_credit = 0.04
	// => Quota_floor = $0.08 > $0.04 => final ActualCost = $0.08, floor_guard_triggered = true.
	guarded, triggered := ApplyKiroCreditFloorGuard(
		&CostBreakdown{
			InputCost:     0.01,
			CacheReadCost: 0.01,
			OutputCost:    0.02,
			TotalCost:     0.04,
			ActualCost:    0.04,
			BillingMode:   string(BillingModeToken),
		},
		2.0,
		0.04,
		1.0,
	)
	require.True(t, triggered)
	require.NotNil(t, guarded)
	require.InDelta(t, 0.08, guarded.ActualCost, 1e-9)
	require.InDelta(t, 0.08, guarded.TotalCost, 1e-9)

	// Disabling floor guard (min_usd_quota_per_credit = 0) leaves Quota_token untouched.
	unguarded, triggeredOff := ApplyKiroCreditFloorGuard(
		&CostBreakdown{
			TotalCost:  0.04,
			ActualCost: 0.04,
		},
		2.0,
		0.0,
		1.0,
	)
	require.False(t, triggeredOff)
	require.InDelta(t, 0.04, unguarded.ActualCost, 1e-9)

	// Verify buildRecordUsageLog populates RMB real cost & full Spec §5.3 audit fields.
	svc := &GatewayService{}
	result := &ForwardResult{
		RequestID: "req_kiro_floor_audit",
		Model:     "claude-opus-4-8",
		Usage: ClaudeUsage{
			InputTokens:          6095,
			CacheReadInputTokens: 93905,
			OutputTokens:         1500,
			KiroCredits:          2.0,
			KiroBillingMeta: &kiropkg.KiroBillingAuditMeta{
				UpstreamCredits:        2.0,
				RawInputTokens:         100000,
				InferredCacheTokens:    93905,
				InferredCacheRatio:     0.93905,
				UsageSource:            kiropkg.KiroUsageSourceMeteringInversion,
				MatchedCoefficientRule: "claude-opus-4-[78]*",
			},
		},
		Duration: time.Second,
	}
	usageLog := svc.buildRecordUsageLog(
		context.Background(),
		&recordUsageCoreInput{},
		result,
		&APIKey{ID: 10},
		&User{ID: 20},
		&Account{ID: 30, Platform: PlatformKiro},
		nil,
		"claude-opus-4-8",
		1.0,
		1.0,
		1.0,
		BillingTypeBalance,
		false,
		guarded,
	)
	usageLog.KiroBillingMeta.FloorGuardTriggered = triggered

	require.NotNil(t, usageLog.KiroCredits)
	require.InDelta(t, 2.0, *usageLog.KiroCredits, 1e-9)
	require.NotNil(t, usageLog.KiroBillingMeta)
	require.Equal(t, 100000, usageLog.KiroBillingMeta.RawInputTokens)
	require.Equal(t, 93905, usageLog.KiroBillingMeta.InferredCacheTokens)
	require.InDelta(t, 0.93905, usageLog.KiroBillingMeta.InferredCacheRatio, 1e-9)
	require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, usageLog.KiroBillingMeta.UsageSource)
	require.True(t, usageLog.KiroBillingMeta.FloorGuardTriggered)
	require.NotNil(t, usageLog.KiroBillingMeta.EstimatedCostRMB)
	// Default: 130 / (10000 * 0.85) * 2.0 = 0.030588235...
	wantRMB := 2.0 * (130.0 / (10000.0 * (1.0 - 0.15)))
	require.InDelta(t, wantRMB, *usageLog.KiroBillingMeta.EstimatedCostRMB, 1e-7)
	require.InDelta(t, 0.08, usageLog.ActualCost, 1e-9)
}

func buildLargeKiroAnthropicRequestBody(t *testing.T, stream bool) []byte {
	t.Helper()
	// Build a realistic multi-turn Claude Code request with MCP tools whose total tokens >= 12,000
	// so dynamic meteringEvent cache inversion triggers cleanly.
	longSystem := strings.Repeat("You are Claude Code working in a large Go + Vue monorepo. Follow strict architecture invariants. ", 300)
	longToolSchemaDesc := strings.Repeat("Execute shell commands or inspect repository symbols with detailed parameters and JSON validation. ", 180)
	req := map[string]any{
		"model":  "claude-opus-4-8",
		"stream": stream,
		"system": longSystem,
		"tools": []map[string]any{
			{
				"name":        "mcp__repo_inspector__analyze_workspace",
				"description": longToolSchemaDesc,
				"input_schema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":  map[string]string{"type": "string", "description": "Workspace relative path"},
						"query": map[string]string{"type": "string", "description": "Search query expression"},
					},
					"required": []string{"path"},
				},
			},
		},
		"messages": []map[string]any{
			{"role": "user", "content": strings.Repeat("Please inspect internal/pkg/kiro and summarize the EventStream parser. ", 180)},
			{"role": "assistant", "content": "I have inspected internal/pkg/kiro/translator.go and verified the EventStream parser."},
			{"role": "user", "content": "Great, now verify the meteringEvent dynamic cache hit inversion equations."},
		},
	}
	raw, err := json.Marshal(req)
	require.NoError(t, err)
	return raw
}

func TestEstimateKiroFullInputTokensCountsSerializedToolSchemas(t *testing.T) {
	body := buildLargeKiroAnthropicRequestBody(t, true)
	alg := anthropictokenizer.AlgorithmOfficial

	legacyEstimate := estimateKiroInputTokens(context.Background(), alg, body)
	fullEstimate := estimateKiroFullInputTokensForInversion(context.Background(), alg, body)

	// Full estimate includes the real serialized MCP tool schema (~3,000+ tokens) vs flat 150 tokens/tool.
	require.Greater(t, fullEstimate, legacyEstimate+1500)
	require.GreaterOrEqual(t, fullEstimate, 10000)
}

func TestKiroForwardAnthropicStreamingAndNonStreamingCacheInversion(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)
	gin.SetMode(gin.TestMode)

	for _, isStream := range []bool{true, false} {
		name := "non_streaming"
		if isStream {
			name = "streaming"
		}
		t.Run(name, func(t *testing.T) {
			reqBody := buildLargeKiroAnthropicRequestBody(t, isStream)
			fullNIn := estimateKiroFullInputTokensForInversion(context.Background(), anthropictokenizer.AlgorithmOfficial, reqBody)
			require.GreaterOrEqual(t, fullNIn, 10000)

			// Pick an upstream credit value C representing ~85% cache hit for claude-opus-4-8
			// under 2026 calibrated Kiro slopes (k_miss=6.965, k_cache=3.685, k_out=247.0):
			// C = (6.965 * 0.15 * N_in + 3.685 * 0.85 * N_in + 247 * N_out) / 1e6
			assistantReply := "Dynamic cache inversion verified cleanly across Kiro EventStream."
			estOut := anthropictokenizer.AlgorithmOfficial.CountTokens(assistantReply)
			credits := (6.965*0.15*float64(fullNIn) + 3.685*0.85*float64(fullNIn) + 247.0*float64(estOut)) / 1e6

			frames := [][]byte{
				buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
					"assistantResponseEvent": map[string]any{"content": assistantReply},
				}),
				buildKiroEventStreamFrame(t, "contextUsageEvent", map[string]any{
					"contextUsagePercentage": 12.5,
				}),
				buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
					"meteringEvent": map[string]any{"usage": credits},
				}),
			}
			upstreamBody := bytes.NewBuffer(nil)
			for _, f := range frames {
				_, _ = upstreamBody.Write(f)
			}

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(reqBody))
			c.Request.Header.Set("Content-Type", "application/json")

			account := &Account{
				ID: 88, Name: "kiro-opus-test", Platform: PlatformKiro, Type: AccountTypeOAuth,
				Status: StatusActive, Schedulable: true, Concurrency: 2,
				Credentials: map[string]any{
					"access_token": "kiro-access-token",
					"profile_arn":  "arn:aws:codewhisperer:us-east-1:123456789012:profile/OPUS48",
				},
			}
			upstream := &queuedHTTPUpstream{responses: []*http.Response{{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
				Body:       io.NopCloser(upstreamBody),
			}}}
			svc := &GatewayService{
				httpUpstream:        upstream,
				kiroCooldownStore:   &stubKiroCooldownStore{},
				tlsFPProfileService: &TLSFingerprintProfileService{},
				cfg:                 &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}},
				rateLimitService:    &RateLimitService{},
			}

			parsed, err := ParseGatewayRequest(NewRequestBodyRef(reqBody), domain.PlatformAnthropic)
			require.NoError(t, err)
			// Regression guard: mixed Anthropic/Composite subscription groups (e.g. "Pro大会员")
			// have KiroCacheEmulationEnabled=false and KiroCacheEmulationRatio=0, yet dynamic
			// meteringEvent cache inversion MUST still execute.
			groupID := int64(99)
			parsed.GroupID = &groupID
			parsed.Group = &Group{
				ID:                        groupID,
				Name:                      "Pro大会员",
				Platform:                  PlatformComposite,
				Status:                    StatusActive,
				KiroCacheEmulationEnabled: false,
				KiroCacheEmulationRatio:   0,
			}

			result, err := svc.Forward(context.Background(), c, account, parsed)
			require.NoError(t, err)
			require.NotNil(t, result)

			// Internal metadata field must never leak to downstream clients.
			outStr := rec.Body.String()
			require.NotContains(t, outStr, internalKiroBillingMetaUsageField)

			// Verify inverted token conservation: N_miss + N_cache == fullNIn, ~85% cache hit.
			require.Equal(t, fullNIn, result.Usage.InputTokens+result.Usage.CacheReadInputTokens)
			require.InDelta(t, float64(fullNIn)*0.85, float64(result.Usage.CacheReadInputTokens), float64(fullNIn)*0.02)
			require.Equal(t, 0, result.Usage.CacheCreationInputTokens)
			require.InDelta(t, credits, result.Usage.KiroCredits, 1e-9)
			require.NotNil(t, result.Usage.KiroBillingMeta)
			require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, result.Usage.KiroBillingMeta.UsageSource)
			require.NotNil(t, result.Usage.KiroBillingMeta.UpstreamEstContextTokens)

			if isStream {
				// Spec §4.4: message_start has 0 placeholders; message_delta has final 4 usage fields.
				var sawStart, sawDelta bool
				for _, line := range strings.Split(outStr, "\n") {
					if !strings.HasPrefix(line, "data: ") {
						continue
					}
					payload := strings.TrimPrefix(line, "data: ")
					switch gjson.Get(payload, "type").String() {
					case "message_start":
						sawStart = true
						require.Equal(t, int64(0), gjson.Get(payload, "message.usage.input_tokens").Int())
						require.Equal(t, int64(0), gjson.Get(payload, "message.usage.cache_creation_input_tokens").Int())
						require.Equal(t, int64(0), gjson.Get(payload, "message.usage.cache_read_input_tokens").Int())
						require.Equal(t, int64(0), gjson.Get(payload, "message.usage.output_tokens").Int())
					case "message_delta":
						sawDelta = true
						require.Equal(t, int64(result.Usage.InputTokens), gjson.Get(payload, "usage.input_tokens").Int())
						require.Equal(t, int64(0), gjson.Get(payload, "usage.cache_creation_input_tokens").Int())
						require.Equal(t, int64(result.Usage.CacheReadInputTokens), gjson.Get(payload, "usage.cache_read_input_tokens").Int())
						require.Equal(t, int64(result.Usage.OutputTokens), gjson.Get(payload, "usage.output_tokens").Int())
					}
				}
				require.True(t, sawStart)
				require.True(t, sawDelta)
			} else {
				require.Equal(t, int64(result.Usage.InputTokens), gjson.Get(outStr, "usage.input_tokens").Int())
				require.Equal(t, int64(0), gjson.Get(outStr, "usage.cache_creation_input_tokens").Int())
				require.Equal(t, int64(result.Usage.CacheReadInputTokens), gjson.Get(outStr, "usage.cache_read_input_tokens").Int())
				require.Equal(t, int64(result.Usage.OutputTokens), gjson.Get(outStr, "usage.output_tokens").Int())
			}
		})
	}
}

func TestKiroForwardAsChatCompletionsOpenAIUsageMapping(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)
	gin.SetMode(gin.TestMode)

	// Build an OpenAI /v1/chat/completions request with >= 10,000 input tokens.
	ccReqMap := map[string]any{
		"model":  "claude-opus-4-8",
		"stream": false,
		"messages": []map[string]any{
			{"role": "system", "content": strings.Repeat("You are an expert Go backend engineer reviewing Kiro EventStream protocol adapters. ", 500)},
			{"role": "user", "content": strings.Repeat("Explain how meteringEvent credits map to prompt_tokens_details.cached_tokens. ", 450)},
			{"role": "assistant", "content": "Kiro server applies implicit prefix caching reflected in reduced meteringEvent credits."},
			{"role": "user", "content": "Compute the exact cached_tokens output for OpenAI chat completions."},
		},
	}
	ccReqBytes, err := json.Marshal(ccReqMap)
	require.NoError(t, err)

	assistantReply := "OpenAI chat completions reports prompt_tokens = N_in and cached_tokens = N_cache."
	// For ~13.5k tokens on claude-opus-4-8 (6.965 / 3.685 / 247), C_max ≈ 0.098 and 100% cache ≈ 0.054; C = 0.06 yields ~85% cache hit.
	frames := [][]byte{
		buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
			"assistantResponseEvent": map[string]any{"content": assistantReply},
		}),
		buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
			"meteringEvent": map[string]any{"usage": 0.06},
		}),
	}
	upstreamBody := bytes.NewBuffer(nil)
	for _, f := range frames {
		_, _ = upstreamBody.Write(f)
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(ccReqBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	account := &Account{
		ID: 89, Name: "kiro-cc-test", Platform: PlatformKiro, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 2,
		Credentials: map[string]any{
			"access_token": "kiro-access-token",
			"profile_arn":  "arn:aws:codewhisperer:us-east-1:123456789012:profile/OPUS48CC",
		},
	}
	upstream := &queuedHTTPUpstream{responses: []*http.Response{{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
		Body:       io.NopCloser(upstreamBody),
	}}}
	svc := &GatewayService{
		httpUpstream:        upstream,
		kiroCooldownStore:   &stubKiroCooldownStore{},
		tlsFPProfileService: &TLSFingerprintProfileService{},
		cfg:                 &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}},
		rateLimitService:    &RateLimitService{},
	}

	parsedCC, err := ParseGatewayRequest(NewRequestBodyRef(ccReqBytes), domain.PlatformAnthropic)
	require.NoError(t, err)
	parsedCC.Group = &Group{
		ID:                        100,
		Name:                      "Pro大会员",
		Platform:                  PlatformAnthropic,
		Status:                    StatusActive,
		KiroCacheEmulationEnabled: false,
	}

	result, err := svc.ForwardAsChatCompletions(context.Background(), c, account, ccReqBytes, parsedCC)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, http.StatusOK, rec.Code)

	respJSON := rec.Body.String()
	require.NotContains(t, respJSON, internalKiroBillingMetaUsageField)

	totalIn := result.Usage.InputTokens + result.Usage.CacheReadInputTokens
	require.GreaterOrEqual(t, totalIn, 10000)
	require.Positive(t, result.Usage.CacheReadInputTokens)

	// Spec §3.3.4 OpenAI usage contract:
	// prompt_tokens = N_in (total input including cached_tokens)
	// prompt_tokens_details.cached_tokens = N_cache
	// completion_tokens = N_out
	// total_tokens = N_in + N_out
	require.Equal(t, int64(totalIn), gjson.Get(respJSON, "usage.prompt_tokens").Int())
	require.Equal(t, int64(result.Usage.CacheReadInputTokens), gjson.Get(respJSON, "usage.prompt_tokens_details.cached_tokens").Int())
	require.Equal(t, int64(result.Usage.OutputTokens), gjson.Get(respJSON, "usage.completion_tokens").Int())
	require.Equal(t, int64(totalIn+result.Usage.OutputTokens), gjson.Get(respJSON, "usage.total_tokens").Int())

	// Internal billing hook receives final KiroCredits + KiroBillingMeta.
	require.InDelta(t, 0.06, result.Usage.KiroCredits, 1e-9)
	require.NotNil(t, result.Usage.KiroBillingMeta)
	require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, result.Usage.KiroBillingMeta.UsageSource)
}

func TestKiroForwardOpus55MultiTurnHiddenThinkingInProGroup(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)
	gin.SetMode(gin.TestMode)

	// Reproduce a 2-turn claude-opus-5-5 conversation in mixed "Pro大会员" group
	// where Kiro only streams a short thinking summary + answer, while contextUsageEvent
	// and meteringEvent reflect hidden thinking tokens and ~99% prefix cache hit on Turn 2.
	longSystem := strings.Repeat("You are Claude Code assisting with Go & Vue architecture in Sub2API. ", 350)
	longTool := strings.Repeat("Inspect workspace files and execute targeted unit tests with JSON arguments. ", 220)

	makeBody := func(messages []map[string]any) []byte {
		raw, err := json.Marshal(map[string]any{
			"model":  "claude-opus-5-5",
			"stream": true,
			"system": []map[string]any{{
				"type":          "text",
				"text":          longSystem,
				"cache_control": map[string]string{"type": "ephemeral"},
			}},
			"tools": []map[string]any{{
				"name":        "mcp__sub2api__inspect_file",
				"description": longTool,
				"input_schema": map[string]any{
					"type":       "object",
					"properties": map[string]any{"path": map[string]string{"type": "string"}},
				},
			}},
			"messages": messages,
		})
		require.NoError(t, err)
		return raw
	}

	turn1Msgs := []map[string]any{
		{"role": "user", "content": strings.Repeat("Analyze Kiro EventStream meteringEvent cache inversion behavior. ", 200)},
	}
	turn1Body := makeBody(turn1Msgs)

	turn2Msgs := append(append([]map[string]any{}, turn1Msgs...),
		map[string]any{"role": "assistant", "content": "Analyzed Kiro EventStream."},
		map[string]any{"role": "user", "content": "Why was turn 2 cache hit zero earlier?"},
	)
	turn2Body := makeBody(turn2Msgs)

	// Upstream prompt P1 = 45,066 (cold on turn 1), O1_full = 874 (contextTotal = 45,940 -> 4.594% of 1M).
	// Cold credits on turn 1 = (12.28 * 45066 + 221.07 * 874) / 1e6 = 0.55341 + 0.19322 = 0.74663.
	turn1Frames := bytes.NewBuffer(nil)
	_, _ = turn1Frames.Write(buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
		"assistantResponseEvent": map[string]any{"content": "Analyzed Kiro EventStream."},
	}))
	_, _ = turn1Frames.Write(buildKiroEventStreamFrame(t, "contextUsageEvent", map[string]any{
		"contextUsagePercentage": 4.594,
	}))
	_, _ = turn1Frames.Write(buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
		"meteringEvent": map[string]any{"usage": 0.75},
	}))

	// Turn 2: P2 = 45,899 (45,066 cached + 833 new), O2_full = 156 (contextTotal = 46,055 -> 4.6055% of 1M), C = 0.19!
	turn2Frames := bytes.NewBuffer(nil)
	_, _ = turn2Frames.Write(buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
		"assistantResponseEvent": map[string]any{"content": "Fixed group gate and calibrated Opus 5.5 slopes."},
	}))
	_, _ = turn2Frames.Write(buildKiroEventStreamFrame(t, "contextUsageEvent", map[string]any{
		"contextUsagePercentage": 4.6055,
	}))
	_, _ = turn2Frames.Write(buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
		"meteringEvent": map[string]any{"usage": 0.19},
	}))

	account := &Account{
		ID: 199, Name: "kiro-opus55-pro", Platform: PlatformKiro, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 2,
		Credentials: map[string]any{
			"access_token": "kiro-access-token",
			"profile_arn":  "arn:aws:codewhisperer:us-east-1:123456789012:profile/OPUS55",
		},
	}
	upstream := &queuedHTTPUpstream{responses: []*http.Response{
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
			Body:       io.NopCloser(turn1Frames),
		},
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
			Body:       io.NopCloser(turn2Frames),
		},
	}}
	svc := &GatewayService{
		httpUpstream:        upstream,
		kiroCooldownStore:   &stubKiroCooldownStore{},
		tlsFPProfileService: &TLSFingerprintProfileService{},
		cfg:                 &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}},
		rateLimitService:    &RateLimitService{},
	}
	proGroup := &Group{
		ID:                        202,
		Name:                      "Pro大会员",
		Platform:                  PlatformAnthropic,
		Status:                    StatusActive,
		KiroCacheEmulationEnabled: false,
		KiroCacheEmulationRatio:   0,
	}

	// Execute Turn 1 (cold with cache_control -> 0 cache_read, billed at 1.0x input_tokens without 1.25x cache_creation penalty!)
	rec1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(rec1)
	c1.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(turn1Body))
	p1, err := ParseGatewayRequest(NewRequestBodyRef(turn1Body), domain.PlatformAnthropic)
	require.NoError(t, err)
	p1.Group = proGroup
	res1, err := svc.Forward(context.Background(), c1, account, p1)
	require.NoError(t, err)
	require.NotNil(t, res1.Usage.KiroBillingMeta)
	require.Equal(t, 0, res1.Usage.CacheReadInputTokens)
	require.Equal(t, 0, res1.Usage.CacheCreationInputTokens)
	require.Greater(t, res1.Usage.InputTokens, 10000)

	// Execute Turn 2 (warm, C=0.19) -> capped cleanly by default MaxCacheHitRatio=0.85, with remaining
	// uncached prefix billed as cache_creation_input_tokens + 2 trailing input_tokens!
	rec2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(rec2)
	c2.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(turn2Body))
	p2, err := ParseGatewayRequest(NewRequestBodyRef(turn2Body), domain.PlatformAnthropic)
	require.NoError(t, err)
	p2.Group = proGroup
	res2, err := svc.Forward(context.Background(), c2, account, p2)
	require.NoError(t, err)
	require.NotNil(t, res2.Usage.KiroBillingMeta)
	require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, res2.Usage.KiroBillingMeta.UsageSource)
	require.InDelta(t, 0.85, res2.Usage.KiroBillingMeta.InferredCacheRatio, 0.02)
	require.Positive(t, res2.Usage.CacheReadInputTokens)
	require.Positive(t, res2.Usage.CacheCreationInputTokens)
	require.Equal(t, 2, res2.Usage.InputTokens)
}

func TestKiroSessionCompanionCacheAndCreditCeilingGuard(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)
	resetKiroSessionCompanionCacheForTest()
	t.Cleanup(resetKiroSessionCompanionCacheForTest)
	gin.SetMode(gin.TestMode)

	// 1. Verify ApplyKiroCreditCeilingGuard caps cold requests proportionally across all CostBreakdown fields:
	capped, ceilingHit := ApplyKiroCreditCeilingGuard(
		&CostBreakdown{
			InputCost:         0.234048,
			OutputCost:        0.001580,
			CacheCreationCost: 0,
			CacheReadCost:     0,
			TotalCost:         0.235628,
			ActualCost:        0.235628,
			BillingMode:       string(BillingModeToken),
		},
		0.76,
		0.12,
		1.0,
	)
	require.True(t, ceilingHit)
	require.InDelta(t, 0.0912, capped.ActualCost, 1e-9)
	require.InDelta(t, 0.0912, capped.TotalCost, 1e-9)
	require.InDelta(t, 0.0912, capped.InputCost+capped.OutputCost, 1e-9)

	// 2. End-to-end active session companion cache alignment + branch ConversationID isolation:
	sessionMetaUserID := "user_0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef_account__session_11111111-2222-3333-4444-555555555555"
	longSystem := strings.Repeat("You are Claude Code assisting with Go & Vue architecture in Sub2API. ", 350)
	longTool := strings.Repeat("Inspect workspace files and execute targeted unit tests with JSON arguments. ", 300)

	mainTurnBody, err := json.Marshal(map[string]any{
		"model":    "claude-opus-5-5",
		"stream":   true,
		"metadata": map[string]string{"user_id": sessionMetaUserID},
		"system": []map[string]any{{
			"type":          "text",
			"text":          longSystem,
			"cache_control": map[string]string{"type": "ephemeral"},
		}},
		"tools": []map[string]any{{
			"name":        "mcp__sub2api__inspect_file",
			"description": longTool,
			"input_schema": map[string]any{
				"type":       "object",
				"properties": map[string]any{"path": map[string]string{"type": "string"}},
			},
		}},
		"messages": []map[string]any{
			{"role": "user", "content": strings.Repeat("Analyze Kiro EventStream meteringEvent cache inversion behavior. ", 260)},
			{"role": "assistant", "content": "Analyzed Kiro EventStream."},
			{"role": "user", "content": "Now optimize synchronous companion request billing."},
		},
	})
	require.NoError(t, err)

	// Synchronous background helper request (`stream: false`, NO tools, helper system prompt, single user turn, same session):
	syncCompanionBody, err := json.Marshal(map[string]any{
		"model":    "claude-opus-5-5",
		"stream":   false,
		"metadata": map[string]string{"user_id": sessionMetaUserID},
		"system": []map[string]any{{
			"type":          "text",
			"text":          "Summarize the active coding context concisely for status display.",
			"cache_control": map[string]string{"type": "ephemeral"},
		}},
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{{
				"type":          "text",
				"text":          strings.Repeat("Transcript excerpt from the active Claude Code session. ", 360),
				"cache_control": map[string]string{"type": "ephemeral"},
			}},
		}},
	})
	require.NoError(t, err)

	account := &Account{
		ID: 299, Name: "kiro-companion-test", Platform: PlatformKiro, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 2,
		Credentials: map[string]any{
			"access_token": "kiro-access-token",
			"profile_arn":  "arn:aws:codewhisperer:us-east-1:123456789012:profile/OPUS55",
		},
	}

	parsedMain, err := ParseGatewayRequest(NewRequestBodyRef(mainTurnBody), domain.PlatformAnthropic)
	require.NoError(t, err)
	parsedMain.SessionContext = &SessionContext{APIKeyID: 77}

	parsedSync, err := ParseGatewayRequest(NewRequestBodyRef(syncCompanionBody), domain.PlatformAnthropic)
	require.NoError(t, err)
	parsedSync.SessionContext = &SessionContext{APIKeyID: 77}

	// Toolless helper must receive a distinct upstream ConversationID from tool-bearing main turns!
	mainConvID := stableKiroConversationID(account, parsedMain, mainTurnBody, "claude-opus-5.5", "arn:test")
	syncConvID := stableKiroConversationID(account, parsedSync, syncCompanionBody, "claude-opus-5.5", "arn:test")
	require.NotEmpty(t, mainConvID)
	require.NotEmpty(t, syncConvID)
	require.NotEqual(t, mainConvID, syncConvID)

	buildStreamResp := func(text string, credits float64) *http.Response {
		buf := bytes.NewBuffer(nil)
		_, _ = buf.Write(buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
			"assistantResponseEvent": map[string]any{"content": text},
		}))
		_, _ = buf.Write(buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
			"meteringEvent": map[string]any{"usage": credits},
		}))
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
			Body:       io.NopCloser(buf),
		}
	}

	// Queue 1 warm main turn (~92% raw cache hit -> capped at 85%) followed by 4 cold sync companion calls (0% upstream cache):
	fullMainTokens := estimateKiroFullInputTokensForInversion(context.Background(), anthropictokenizer.AlgorithmOfficial, mainTurnBody)
	require.GreaterOrEqual(t, fullMainTokens, 10000)
	mainOutTokens := anthropictokenizer.AlgorithmOfficial.CountTokens("Main turn response.")
	mainCredits := (12.28*0.08*float64(fullMainTokens) + 3.325*0.92*float64(fullMainTokens) + 221.07*float64(mainOutTokens)) / 1e6
	upstream := &queuedHTTPUpstream{responses: []*http.Response{
		buildStreamResp("Main turn response.", mainCredits),
		buildStreamResp("Sync helper 1", 0.76),
		buildStreamResp("Sync helper 2", 0.76),
		buildStreamResp("Sync helper 3", 0.76),
		buildStreamResp("Sync helper 4 (exceeds allowance)", 0.76),
	}}
	svc := &GatewayService{
		httpUpstream:        upstream,
		kiroCooldownStore:   &stubKiroCooldownStore{},
		tlsFPProfileService: &TLSFingerprintProfileService{},
		cfg:                 &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}},
		rateLimitService:    &RateLimitService{},
	}
	proGroup := &Group{
		ID:       303,
		Name:     "Pro大会员",
		Platform: PlatformComposite,
		Status:   StatusActive,
	}
	parsedMain.Group = proGroup

	// Step A: Execute warm streaming main turn
	recMain := httptest.NewRecorder()
	cMain, _ := gin.CreateTestContext(recMain)
	cMain.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(mainTurnBody))
	resMain, err := svc.Forward(context.Background(), cMain, account, parsedMain)
	require.NoError(t, err)
	require.NotNil(t, resMain.Usage.KiroBillingMeta)
	require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, resMain.Usage.KiroBillingMeta.UsageSource)
	require.InDelta(t, 0.85, resMain.Usage.KiroBillingMeta.InferredCacheRatio, 0.02)

	// Step B: First 3 synchronous toolless helper calls inherit active-session companion cache!
	for i := 1; i <= 3; i++ {
		recSync := httptest.NewRecorder()
		cSync, _ := gin.CreateTestContext(recSync)
		cSync.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(syncCompanionBody))
		pSync, parseErr := ParseGatewayRequest(NewRequestBodyRef(syncCompanionBody), domain.PlatformAnthropic)
		require.NoError(t, parseErr)
		pSync.Group = proGroup
		pSync.SessionContext = &SessionContext{APIKeyID: 77}
		resSync, fwdErr := svc.Forward(context.Background(), cSync, account, pSync)
		require.NoError(t, fwdErr)
		require.NotNil(t, resSync.Usage.KiroBillingMeta)
		require.Equal(t, kiropkg.KiroUsageSourceSessionCompanion, resSync.Usage.KiroBillingMeta.UsageSource, "helper call %d", i)
		require.Positive(t, resSync.Usage.CacheReadInputTokens, "helper call %d", i)
		require.Equal(t, 2, resSync.Usage.InputTokens, "helper call %d", i)
	}

	// Step C: 4th consecutive cold sync call without a new genuine main-turn hit exhausts allowance -> 0% cache (anti-arbitrage)!
	recSync4 := httptest.NewRecorder()
	cSync4, _ := gin.CreateTestContext(recSync4)
	cSync4.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(syncCompanionBody))
	pSync4, err := ParseGatewayRequest(NewRequestBodyRef(syncCompanionBody), domain.PlatformAnthropic)
	require.NoError(t, err)
	pSync4.Group = proGroup
	pSync4.SessionContext = &SessionContext{APIKeyID: 77}
	resSync4, err := svc.Forward(context.Background(), cSync4, account, pSync4)
	require.NoError(t, err)
	require.Equal(t, 0, resSync4.Usage.CacheReadInputTokens)
	require.Equal(t, 0, resSync4.Usage.CacheCreationInputTokens)
}

func TestSettingServiceKiroBillingEstimationHotReload(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)

	repo := newMemSettingRepo()
	cfg := &config.Config{}
	settingSvc := NewSettingService(repo, cfg)

	// Initial read returns defaults.
	initial := settingSvc.GetGatewayKiroBillingEstimation(context.Background())
	require.True(t, initial.Enabled)
	require.True(t, initial.SessionCompanionCache)
	require.Equal(t, 10000, initial.MinInversionInputTokens)
	require.InDelta(t, 0.85, initial.MaxCacheHitRatio, 1e-9)
	require.InDelta(t, 0.06, initial.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.InDelta(t, 0.12, initial.CostAccounting.MaxUSDQuotaPerCredit, 1e-9)

	// Update settings with custom coefficients, floor guard, and ceiling guard, verifying instant hot-reload.
	allSettings, err := settingSvc.GetAllSettings(context.Background())
	require.NoError(t, err)
	allSettings.GatewayKiroBillingEstimation = kiropkg.KiroBillingEstimationConfig{
		SchemaVersion:           kiropkg.KiroBillingSchemaVersionCurrent,
		Enabled:                 true,
		MinInversionInputTokens: 8000,
		MaxCacheHitRatio:        0.88,
		FallbackCacheRatio:      0.15,
		TokenizerScaleFactor:    1.05,
		ShortMultiTurnStrategy:  kiropkg.KiroShortMultiTurnPrefixOverlap,
		AllowUnmappedPrefixHit:  true,
		SessionCompanionCache:   true,
		CostAccounting: kiropkg.KiroCostAccountingConfig{
			PackageCostRMB:       125.0,
			PackageCredits:       10000.0,
			RiskLossRate:         0.10,
			MinUSDQuotaPerCredit: 0.08,
			MaxUSDQuotaPerCredit: 0.16,
		},
		ModelCoefficients: []kiropkg.KiroModelCoefficientRule{
			{Pattern: "claude-opus-4-8*", KMiss: 12.0, KCache: 6.0, KOut: 660.0},
		},
	}
	require.NoError(t, settingSvc.UpdateSettings(context.Background(), allSettings))

	reloaded := settingSvc.GetGatewayKiroBillingEstimation(context.Background())
	require.Equal(t, 8000, reloaded.MinInversionInputTokens)
	require.InDelta(t, 0.88, reloaded.MaxCacheHitRatio, 1e-9)
	require.InDelta(t, 0.15, reloaded.FallbackCacheRatio, 1e-9)
	require.InDelta(t, 1.05, reloaded.TokenizerScaleFactor, 1e-9)
	require.InDelta(t, 0.08, reloaded.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.InDelta(t, 0.16, reloaded.CostAccounting.MaxUSDQuotaPerCredit, 1e-9)
	require.Len(t, reloaded.ModelCoefficients, 1)
	require.InDelta(t, 12.0, reloaded.ModelCoefficients[0].KMiss, 1e-9)

	// Invalid coefficient rule (k_cache >= k_miss) must be rejected by UpdateSettings.
	allSettings.GatewayKiroBillingEstimation.ModelCoefficients = []kiropkg.KiroModelCoefficientRule{
		{Pattern: "claude-opus-4-8*", KMiss: 5.0, KCache: 6.0, KOut: 660.0},
	}
	err = settingSvc.UpdateSettings(context.Background(), allSettings)
	require.Error(t, err)
}

func TestResolveKiroAccountCostAccountingAndValidation(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)

	globalCost := kiropkg.KiroCostAccountingConfig{
		PackageCostRMB:       130.0,
		PackageCredits:       10000.0,
		RiskLossRate:         0.15,
		MinUSDQuotaPerCredit: 0.15,
	}

	// 1. Account without purchase overrides keeps global cost paired with global credits (even if 550 synced credits exist).
	rememberKiroAccountSyncedCredits(9101, &UsageInfo{
		KiroCredit: &KiroCreditProgress{UsageLimit: 50},
		KiroBonus:  &KiroCreditProgress{UsageLimit: 500},
	})
	accInherit := &Account{ID: 9101, Platform: PlatformKiro, Extra: map[string]any{}}
	resInherit := ResolveKiroAccountCostAccounting(accInherit, globalCost)
	require.InDelta(t, 130.0, resInherit.PackageCostRMB, 1e-9)
	require.InDelta(t, 10000.0, resInherit.PackageCredits, 1e-9)
	require.InDelta(t, 0.15, resInherit.RiskLossRate, 1e-9)

	// 2. Account with kiro_package_cost_rmb=15 and unset credits auto-uses synced 550 credits!
	accTrialSynced := &Account{
		ID:       9101,
		Platform: PlatformKiro,
		Extra:    map[string]any{KiroExtraKeyPackageCostRMB: 15.0},
	}
	resTrialSynced := ResolveKiroAccountCostAccounting(accTrialSynced, globalCost)
	require.InDelta(t, 15.0, resTrialSynced.PackageCostRMB, 1e-9)
	require.InDelta(t, 550.0, resTrialSynced.PackageCredits, 1e-9)
	require.InDelta(t, 0.15, resTrialSynced.RiskLossRate, 1e-9)

	// 3. Freshly JSON-imported account (before first live usage poll) auto-extracts 550 credits from imported_usage_data!
	importedUsageJSON := json.RawMessage(`{"usageBreakdownList":[{"resourceType":"CREDIT","usageLimitWithPrecision":50,"freeTrialInfo":{"freeTrialStatus":"ACTIVE","usageLimitWithPrecision":500}}]}`)
	accImported := &Account{
		ID:       9102,
		Platform: PlatformKiro,
		Extra: map[string]any{
			KiroExtraKeyPackageCostRMB: 18.5,
			"imported_usage_data":      importedUsageJSON,
		},
	}
	resImported := ResolveKiroAccountCostAccounting(accImported, globalCost)
	require.InDelta(t, 18.5, resImported.PackageCostRMB, 1e-9)
	require.InDelta(t, 550.0, resImported.PackageCredits, 1e-9)

	// 4. Explicit cost + explicit credits + explicit 0% risk loss rate override!
	accExplicitZeroLoss := &Account{
		ID:       9103,
		Platform: PlatformKiro,
		Extra: map[string]any{
			KiroExtraKeyPackageCostRMB: 68.0,
			KiroExtraKeyPackageCredits: 2000.0,
			KiroExtraKeyRiskLossRate:   0.0,
		},
	}
	resExplicit := ResolveKiroAccountCostAccounting(accExplicitZeroLoss, globalCost)
	require.InDelta(t, 68.0, resExplicit.PackageCostRMB, 1e-9)
	require.InDelta(t, 2000.0, resExplicit.PackageCredits, 1e-9)
	require.InDelta(t, 0.0, resExplicit.RiskLossRate, 1e-9)

	// Verify buildRecordUsageLog reflects per-account RMB cost (2.0 credits * 68 / 2000 = ¥0.068).
	svc := &GatewayService{}
	logEntry := svc.buildRecordUsageLog(
		context.Background(),
		&recordUsageCoreInput{},
		&ForwardResult{
			RequestID: "req_per_account_cost",
			Model:     "claude-opus-5-5",
			Usage:     ClaudeUsage{InputTokens: 100, OutputTokens: 50, KiroCredits: 2.0},
		},
		&APIKey{ID: 1},
		&User{ID: 1},
		accExplicitZeroLoss,
		nil,
		"claude-opus-5-5",
		1.0, 1.0, 1.0,
		BillingTypeBalance,
		false,
		&CostBreakdown{TotalCost: 0.30, ActualCost: 0.30},
	)
	require.NotNil(t, logEntry.KiroBillingMeta)
	require.NotNil(t, logEntry.KiroBillingMeta.EstimatedCostRMB)
	require.InDelta(t, 2.0*(68.0/2000.0), *logEntry.KiroBillingMeta.EstimatedCostRMB, 1e-9)

	// 5. Validation checks
	validClear := map[string]any{
		KiroExtraKeyPackageCostRMB: "",
		KiroExtraKeyPackageCredits: nil,
		KiroExtraKeyRiskLossRate:   "",
	}
	require.NoError(t, ValidateKiroCostAccountingFromExtra(validClear))
	require.Nil(t, validClear[KiroExtraKeyPackageCostRMB])
	require.Nil(t, validClear[KiroExtraKeyRiskLossRate])

	require.Error(t, ValidateKiroCostAccountingFromExtra(map[string]any{KiroExtraKeyPackageCostRMB: -1}))
	require.Error(t, ValidateKiroCostAccountingFromExtra(map[string]any{KiroExtraKeyPackageCredits: -100}))
	require.Error(t, ValidateKiroCostAccountingFromExtra(map[string]any{KiroExtraKeyRiskLossRate: 1.0}))
	require.Error(t, ValidateKiroCostAccountingFromExtra(map[string]any{KiroExtraKeyRiskLossRate: -0.1}))
}

