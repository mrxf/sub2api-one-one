package kiro

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestHardening_SchemaRefExpansionAndNullableUnion(t *testing.T) {
	body := []byte(`{
		"model":"claude-sonnet-4-5",
		"messages":[{"role":"user","content":"call mcp tool"}],
		"tools":[
			{
				"type":"advisor_20260301",
				"name":"advisor"
			},
			{
				"name":"mcp__fastmcp__search",
				"description":"FastMCP tool with $defs and nullable union",
				"input_schema":{
					"$schema":"https://json-schema.org/draft/2020-12/schema",
					"$defs":{
						"Filter":{
							"type":"object",
							"properties":{
								"tag":{"anyOf":[{"type":"string","description":"filter tag"},{"type":"null"}]},
								"count":{"type":["integer","null"],"default":10}
							},
							"required":["tag"]
						}
					},
					"type":"object",
					"properties":{
						"filter":{"$ref":"#/$defs/Filter"},
						"mode":{"enum":["fast","deep",null]}
					},
					"required":["filter"]
				}
			},
			{
				"name":"MCP__FASTMCP__SEARCH",
				"description":"case-insensitive duplicate should be dropped",
				"input_schema":{"type":"object"}
			}
		]
	}`)

	res, err := BuildKiroPayloadWithContext(body, "claude-sonnet-4.5", "", "AI_EDITOR", nil)
	require.NoError(t, err)

	tools := gjson.GetBytes(res.Payload, "conversationState.currentMessage.userInputMessage.userInputMessageContext.tools").Array()
	require.Len(t, tools, 1, "advisor_* server tool and case-insensitive duplicate must be filtered")

	spec := tools[0].Get("toolSpecification")
	require.Equal(t, "mcp__fastmcp__search", spec.Get("name").String())

	schema := spec.Get("inputSchema.json")
	require.False(t, schema.Get("$defs").Exists())
	require.False(t, schema.Get("$schema").Exists())
	require.Equal(t, "object", schema.Get("properties.filter.type").String())
	require.Equal(t, "string", schema.Get("properties.filter.properties.tag.type").String())
	require.Equal(t, "filter tag", schema.Get("properties.filter.properties.tag.description").String())
	require.False(t, schema.Get("properties.filter.properties.tag.anyOf").Exists())
	require.Equal(t, "integer", schema.Get("properties.filter.properties.count.type").String())
	require.False(t, schema.Get("properties.filter.properties.count.default").Exists())
	require.Equal(t, 2, len(schema.Get("properties.mode.enum").Array()))
}

func TestHardening_ToolReferencePassthroughAndToolUseIDNormalization(t *testing.T) {
	longToolName := "mcp__github_enterprise_server__get_pull_request_review_comments_detailed"
	weirdToolUseID := "call:openai/resp.01:with/dots:and:slashes:exceeding:normal:charset"

	body := []byte(`{
		"model":"claude-sonnet-4-5",
		"messages":[
			{
				"role":"assistant",
				"content":[
					{"type":"tool_use","id":"` + weirdToolUseID + `","name":"ToolSearch","input":{"query":"github pr"}}
				]
			},
			{
				"role":"user",
				"content":[
					{
						"type":"tool_result",
						"tool_use_id":"` + weirdToolUseID + `",
						"content":[
							{"type":"text","text":"Loaded matching deferred tools:"},
							{"type":"tool_reference","tool_name":"` + longToolName + `"}
						]
					}
				]
			}
		],
		"tools":[
			{"name":"ToolSearch","description":"Search deferred tools","input_schema":{"type":"object"}},
			{"name":"` + longToolName + `","description":"Fetch PR comments","input_schema":{"type":"object"}}
		]
	}`)

	res, err := BuildKiroPayloadWithContext(body, "claude-sonnet-4.5", "", "AI_EDITOR", nil)
	require.NoError(t, err)

	requireKiroToolPairing(t, res.Payload)
	histToolID := gjson.GetBytes(res.Payload, "conversationState.history.2.assistantResponseMessage.toolUses.0.toolUseId").String()
	curResultID := gjson.GetBytes(res.Payload, "conversationState.currentMessage.userInputMessage.userInputMessageContext.toolResults.0.toolUseId").String()
	require.Equal(t, histToolID, curResultID)
	require.True(t, isValidKiroToolUseID(histToolID))
	require.NotEqual(t, weirdToolUseID, histToolID)

	refEntry := gjson.GetBytes(res.Payload, "conversationState.currentMessage.userInputMessage.userInputMessageContext.toolResults.0.content.1")
	require.Equal(t, "tool_reference", refEntry.Get("type").String())
	shortName := refEntry.Get("tool_name").String()
	require.LessOrEqual(t, len(shortName), kiroMaxToolNameLen)
	require.Equal(t, longToolName, res.Context.ToolNameMap[shortName])
}

func TestHardening_BillingHeaderNormalizationAndDynamicHookDiversion(t *testing.T) {
	turn1 := []byte(`{
		"model":"claude-opus-5-5",
		"system":[
			{"type":"text","text":"x-anthropic-billing-header: cc_version=2.1.90; cch=9f8a7b6c5d;\nYou are Claude Code."},
			{"type":"text","text":"PostToolUse:Bash hook succeeded: lint clean"},
			{"type":"text","text":"<total_tokens>985000 tokens left</total_tokens>"}
		],
		"messages":[
			{"role":"user","content":"fix main.go"},
			{"role":"system","content":"<total_tokens>980000 tokens left</total_tokens>"}
		]
	}`)
	turn2 := []byte(`{
		"model":"claude-opus-5-5",
		"system":[
			{"type":"text","text":"x-anthropic-billing-header: cc_version=2.1.90; cch=11223344aa;\nYou are Claude Code."},
			{"type":"text","text":"PostToolUse:Edit hook succeeded: formatted"},
			{"type":"text","text":"The task tools haven't been used recently. Consider tracking progress."},
			{"type":"text","text":"<total_tokens>940000 tokens left</total_tokens>"}
		],
		"messages":[
			{"role":"user","content":"fix main.go"}
		]
	}`)

	res1, err := BuildKiroPayloadWithContext(turn1, "claude-opus-5.5", "", "AI_EDITOR", nil)
	require.NoError(t, err)
	res2, err := BuildKiroPayloadWithContext(turn2, "claude-opus-5.5", "", "AI_EDITOR", nil)
	require.NoError(t, err)

	h0Turn1 := gjson.GetBytes(res1.Payload, "conversationState.history.0.userInputMessage.content").String()
	h0Turn2 := gjson.GetBytes(res2.Payload, "conversationState.history.0.userInputMessage.content").String()
	require.Equal(t, h0Turn1, h0Turn2, "history[0] must remain 100% byte-identical across turns despite changing cch, hooks, and token budget reminders")
	require.Contains(t, h0Turn1, "cch=0;")
	require.NotContains(t, h0Turn1, "PostToolUse")
	require.NotContains(t, h0Turn1, "<total_tokens>")

	cur2 := gjson.GetBytes(res2.Payload, "conversationState.currentMessage.userInputMessage.content").String()
	require.Contains(t, cur2, "<system-reminder>")
	require.Contains(t, cur2, "PostToolUse:Edit hook succeeded")
	require.Contains(t, cur2, "940000 tokens left")
}

func TestHardening_ResponseEchoGuardAndNativeReasoningFastPath(t *testing.T) {
	stream := bytes.NewBuffer(nil)
	_, _ = stream.Write(buildEventStreamFrame(t, "reasoningContentEvent", map[string]any{
		"reasoningContentEvent": map[string]any{
			"text":      "native thinking",
			"signature": "native_sig_abc",
		},
	}))
	_, _ = stream.Write(buildEventStreamFrame(t, "assistantResponseEvent", map[string]any{
		"assistantResponseEvent": map[string]any{
			"content": "<system-reminder>\nInternal reminder echoed\n</system-reminder>\n\nLiteral <thinking>not a tag</thinking> answer",
		},
	}))

	var out bytes.Buffer
	_, err := StreamEventStreamAsAnthropicWithContext(
		context.Background(),
		stream,
		&out,
		"claude-opus-5-5",
		42,
		KiroRequestContext{ThinkingEnabled: true},
	)
	require.NoError(t, err)

	sse := out.String()
	require.NotContains(t, sse, "Internal reminder echoed")
	require.Contains(t, sse, `"signature":"native_sig_abc"`)
	// Since native reasoningContentEvent was already seen, literal <thinking> in body text is emitted verbatim as text_delta
	// (Go json.Marshal HTML-escapes '<' and '>' as \u003c and \u003e in SSE JSON).
	require.Contains(t, sse, `Literal \u003cthinking\u003enot a tag\u003c/thinking\u003e answer`)
	require.Equal(t, 1, bytes.Count(out.Bytes(), []byte(`"type":"thinking"`)), "must not open a second thinking block")
}

func TestHardening_Grok47ClampsMaxEffortToXHighAnd500KWindow(t *testing.T) {
	require.Equal(t, 500_000, KiroContextWindowTokens("grok-4.7"))
	body := []byte(`{"model":"grok-4.7","output_config":{"effort":"max"},"messages":[{"role":"user","content":"hi"}]}`)
	res, err := BuildKiroPayloadWithContext(body, "grok-4.7", "", "AI_EDITOR", nil)
	require.NoError(t, err)
	require.Equal(t, "xhigh", gjson.GetBytes(res.Payload, "additionalModelRequestFields.reasoning.effort").String())
	require.False(t, gjson.GetBytes(res.Payload, "additionalModelRequestFields.output_config").Exists())
}

func TestHardening_SanitizeAnthropicBodyForPlatformFailover(t *testing.T) {
	synthSig := GenerateSyntheticThinkingSignature("reason")
	body := []byte(`{
		"model":"claude-opus-4-6",
		"messages":[
			{"role":"user","content":"hi"},
			{"role":"assistant","content":[
				{"type":"thinking","thinking":"synthetic","signature":"` + synthSig + `"},
				{"type":"text","text":"hello"}
			]}
		]
	}`)

	cleaned, changed := SanitizeAnthropicBodyForPlatformFailover(body, false)
	require.True(t, changed)
	blocks := gjson.GetBytes(cleaned, "messages.1.content").Array()
	require.Len(t, blocks, 1)
	require.Equal(t, "text", blocks[0].Get("type").String())
}
