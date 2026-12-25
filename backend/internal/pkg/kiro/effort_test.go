package kiro

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestModelEffortProfileSchemaClampingAndMaxTokens(t *testing.T) {
	rawListModels := []byte(`{
		"models": [
			{
				"modelId": "auto",
				"additionalModelRequestFieldsSchema": {
					"type": "object",
					"properties": {
						"output_config": {
							"properties": {"effort": {"enum": ["low", "medium", "high"]}}
						}
					}
				}
			},
			{
				"modelId": "claude-opus-4.6",
				"tokenLimits": {"maxInputTokens": 1000000, "maxOutputTokens": 64000},
				"additionalModelRequestFieldsSchema": {
					"type": "object",
					"properties": {
						"thinking": {
							"properties": {"type": {"enum": ["disabled", "adaptive"]}}
						},
						"output_config": {
							"properties": {"effort": {"enum": ["low", "medium", "high", "max"]}}
						},
						"max_tokens": {"type": "integer"}
					}
				}
			},
			{
				"modelId": "gpt-5.6-sol",
				"tokenLimits": {"maxInputTokens": 1000000, "maxOutputTokens": 64000},
				"additionalModelRequestFieldsSchema": {
					"type": "object",
					"properties": {
						"reasoning": {
							"properties": {"effort": {"enum": ["none", "low", "medium", "high", "xhigh", "max"]}}
						}
					}
				}
			},
			{
				"modelId": "deepseek-3.2",
				"tokenLimits": {"maxInputTokens": 164000, "maxOutputTokens": 32768}
			}
		]
	}`)

	profile, entries, err := NewModelEffortProfileFromRawJSON(rawListModels)
	require.NoError(t, err)
	require.Len(t, entries, 4)

	// auto must never emit AMRF even if upstream attaches a schema
	require.False(t, profile.SupportsAMRF("auto"))

	// Opus 4.6 lacks "xhigh" -> clamps upward to "max", and clamps max_tokens into [1024, 64000]
	res, err := BuildKiroPayloadWithOptions(
		[]byte(`{"model":"claude-opus-4-6","max_tokens":512,"thinking":{"type":"adaptive"},"output_config":{"effort":"xhigh"},"messages":[{"role":"user","content":"hi"}]}`),
		"claude-opus-4.6", "", "AI_EDITOR", nil,
		KiroBuildOptions{
			ConversationID: DeterministicConversationID("acc1:sess1"),
			EffortProfile:  profile,
		},
	)
	require.NoError(t, err)
	require.Equal(t, "adaptive", gjson.GetBytes(res.Payload, "additionalModelRequestFields.thinking.type").String())
	require.Equal(t, "max", gjson.GetBytes(res.Payload, "additionalModelRequestFields.output_config.effort").String())
	require.Equal(t, int64(1024), gjson.GetBytes(res.Payload, "additionalModelRequestFields.max_tokens").Int())
	require.Equal(t,
		DeterministicConversationID("acc1:sess1"),
		gjson.GetBytes(res.Payload, "conversationState.conversationId").String(),
	)

	// When thinking.type == "disabled", "max" / "xhigh" downgrades to "high" and thinking envelope is omitted
	disabledRes, err := BuildKiroPayloadWithOptions(
		[]byte(`{"model":"claude-opus-4-6","thinking":{"type":"disabled"},"output_config":{"effort":"max"},"messages":[{"role":"user","content":"hi"}]}`),
		"claude-opus-4.6", "", "AI_EDITOR", nil,
		KiroBuildOptions{EffortProfile: profile},
	)
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(disabledRes.Payload, "additionalModelRequestFields.thinking").Exists())
	require.Equal(t, "high", gjson.GetBytes(disabledRes.Payload, "additionalModelRequestFields.output_config.effort").String())
}

func TestTranslatorCapturesUpstreamModelCacheTokensAndUppercaseStopReason(t *testing.T) {
	stream := bytes.NewBuffer(nil)
	_, _ = stream.Write(buildEventStreamFrame(t, "reasoningContentEvent", map[string]any{
		"reasoningContentEvent": map[string]any{
			"text":      "step by step",
			"signature": "sig_native_2026",
		},
	}))
	_, _ = stream.Write(buildEventStreamFrame(t, "assistantResponseEvent", map[string]any{
		"assistantResponseEvent": map[string]any{
			"content": "PONG",
			"modelId": "claude-opus-4.8",
		},
	}))
	_, _ = stream.Write(buildEventStreamFrame(t, "metadataEvent", map[string]any{
		"metadataEvent": map[string]any{
			"stopReason": "END_TURN",
			"tokenUsage": map[string]any{
				"uncachedInputTokens":  25,
				"cacheReadInputTokens": 400,
				"cacheWriteInputTokens": 100,
				"outputTokens":         12,
				"totalTokens":          537,
			},
		},
	}))

	rawBytes := stream.Bytes()

	parsed, err := ParseNonStreamingEventStreamWithContext(bytes.NewReader(rawBytes), "auto", KiroRequestContext{
		ThinkingEnabled:          true,
		PreferUpstreamCacheUsage: true,
	})
	require.NoError(t, err)
	require.Equal(t, "claude-opus-4.8", parsed.UpstreamModel)
	require.Equal(t, "end_turn", parsed.StopReason)
	require.Equal(t, 25, parsed.Usage.InputTokens)
	require.Equal(t, 400, parsed.Usage.CacheReadInputTokens)
	require.Equal(t, 100, parsed.Usage.CacheCreationInputTokens)
	require.Equal(t, 12, parsed.Usage.OutputTokens)
	require.Equal(t, "sig_native_2026", gjson.GetBytes(parsed.ResponseBody, "content.0.signature").String())
	require.Equal(t, int64(400), gjson.GetBytes(parsed.ResponseBody, "usage.cache_read_input_tokens").Int())
	require.Equal(t, int64(100), gjson.GetBytes(parsed.ResponseBody, "usage.cache_creation_input_tokens").Int())

	var sseOut bytes.Buffer
	streamRes, err := StreamEventStreamAsAnthropicWithContext(context.Background(), bytes.NewReader(rawBytes), &sseOut, "auto", 10, KiroRequestContext{
		ThinkingEnabled:          true,
		PreferUpstreamCacheUsage: true,
	})
	require.NoError(t, err)
	require.Equal(t, "claude-opus-4.8", streamRes.UpstreamModel)
	require.Equal(t, "end_turn", streamRes.StopReason)
	require.Equal(t, 400, streamRes.Usage.CacheReadInputTokens)
	require.Equal(t, 100, streamRes.Usage.CacheCreationInputTokens)
	require.Contains(t, sseOut.String(), `"signature_delta"`)
	require.Contains(t, sseOut.String(), `"sig_native_2026"`)
}
