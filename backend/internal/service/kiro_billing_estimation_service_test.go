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

			// Pick an upstream credit value C representing ~85% cache hit for claude-opus-4-8:
			// C = (11.09 * 0.15 * N_in + 5.84 * 0.85 * N_in + 656 * N_out) / 1e6
			assistantReply := "Dynamic cache inversion verified cleanly across Kiro EventStream."
			estOut := anthropictokenizer.AlgorithmOfficial.CountTokens(assistantReply)
			credits := (11.09*0.15*float64(fullNIn) + 5.84*0.85*float64(fullNIn) + 656.0*float64(estOut)) / 1e6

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
	// For ~13.5k tokens on claude-opus-4-8, C_max ≈ 0.160 and 100% cache ≈ 0.089; C = 0.10 yields high cache hit.
	frames := [][]byte{
		buildKiroEventStreamFrame(t, "assistantResponseEvent", map[string]any{
			"assistantResponseEvent": map[string]any{"content": assistantReply},
		}),
		buildKiroEventStreamFrame(t, "meteringEvent", map[string]any{
			"meteringEvent": map[string]any{"usage": 0.10},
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

	result, err := svc.ForwardAsChatCompletions(context.Background(), c, account, ccReqBytes, nil)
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
	require.InDelta(t, 0.10, result.Usage.KiroCredits, 1e-9)
	require.NotNil(t, result.Usage.KiroBillingMeta)
	require.Equal(t, kiropkg.KiroUsageSourceMeteringInversion, result.Usage.KiroBillingMeta.UsageSource)
}

func TestSettingServiceKiroBillingEstimationHotReload(t *testing.T) {
	resetGatewayForwardingCacheForTest(t)

	repo := newMemSettingRepo()
	cfg := &config.Config{}
	settingSvc := NewSettingService(repo, cfg)

	// Initial read returns defaults.
	initial := settingSvc.GetGatewayKiroBillingEstimation(context.Background())
	require.True(t, initial.Enabled)
	require.Equal(t, 10000, initial.MinInversionInputTokens)
	require.InDelta(t, 0.04, initial.CostAccounting.MinUSDQuotaPerCredit, 1e-9)

	// Update settings with custom coefficients and floor guard, verifying instant hot-reload.
	allSettings, err := settingSvc.GetAllSettings(context.Background())
	require.NoError(t, err)
	allSettings.GatewayKiroBillingEstimation = kiropkg.KiroBillingEstimationConfig{
		Enabled:                 true,
		MinInversionInputTokens: 8000,
		FallbackCacheRatio:      0.15,
		TokenizerScaleFactor:    1.05,
		ShortMultiTurnStrategy:  kiropkg.KiroShortMultiTurnPrefixOverlap,
		AllowUnmappedPrefixHit:  true,
		CostAccounting: kiropkg.KiroCostAccountingConfig{
			PackageCostRMB:       125.0,
			PackageCredits:       10000.0,
			RiskLossRate:         0.10,
			MinUSDQuotaPerCredit: 0.045,
		},
		ModelCoefficients: []kiropkg.KiroModelCoefficientRule{
			{Pattern: "claude-opus-4-8*", KMiss: 12.0, KCache: 6.0, KOut: 660.0},
		},
	}
	require.NoError(t, settingSvc.UpdateSettings(context.Background(), allSettings))

	reloaded := settingSvc.GetGatewayKiroBillingEstimation(context.Background())
	require.Equal(t, 8000, reloaded.MinInversionInputTokens)
	require.InDelta(t, 0.15, reloaded.FallbackCacheRatio, 1e-9)
	require.InDelta(t, 1.05, reloaded.TokenizerScaleFactor, 1e-9)
	require.InDelta(t, 0.045, reloaded.CostAccounting.MinUSDQuotaPerCredit, 1e-9)
	require.Len(t, reloaded.ModelCoefficients, 1)
	require.InDelta(t, 12.0, reloaded.ModelCoefficients[0].KMiss, 1e-9)

	// Invalid coefficient rule (k_cache >= k_miss) must be rejected by UpdateSettings.
	allSettings.GatewayKiroBillingEstimation.ModelCoefficients = []kiropkg.KiroModelCoefficientRule{
		{Pattern: "claude-opus-4-8*", KMiss: 5.0, KCache: 6.0, KOut: 660.0},
	}
	err = settingSvc.UpdateSettings(context.Background(), allSettings)
	require.Error(t, err)
}
