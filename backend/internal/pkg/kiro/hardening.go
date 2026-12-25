package kiro

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/tidwall/gjson"
)

const (
	// DefaultWriteChunkingMaxLines sets the recommended line cap per single Write/Edit/MultiEdit
	// tool call to stay safely under Kiro's ~240s silent toolUseEvent RST_STREAM timeout without
	// mutating client tool descriptions or over-splitting medium-sized files.
	DefaultWriteChunkingMaxLines = 300

	// kiroInterruptedToolResultText is synthesized as an error tool_result when a historical
	// tool_use has no adjacent tool_result (e.g. user pressed Esc in Claude Code), preserving
	// the model's memory of its attempted call while satisfying Kiro's strict pairing check.
	kiroInterruptedToolResultText = "Tool execution was interrupted before a result was returned."

	// SyntheticThinkingSignaturePrefix marks gateway-synthesized signatures emitted for tagged
	// <thinking> blocks when upstream Kiro did not return a native cryptographic signature.
	SyntheticThinkingSignaturePrefix = "sub2api_kiro_sig_v1_"

	kiroToolUseIDMaxLen         = 64
	kiroSchemaMaxPropertyDesc   = 2000
	kiroSchemaRefExpansionLimit = 4096
	kiroSchemaRefMaxDepth       = 64
	kiroEchoGuardMaxPendingLen  = 4096
)

var pollutedToolNarrationPattern = regexp.MustCompile(`\[Called\s+tool\s+[^\]]*\]`)

// MarshalJSON serializes either a standard text item ({"text": "..."}) or a structured
// Claude Code ToolSearch reference ({"type": "tool_reference", "tool_name": "..."}).
func (c KiroTextContent) MarshalJSON() ([]byte, error) {
	if c.Type == "tool_reference" {
		return json.Marshal(struct {
			Type     string `json:"type"`
			ToolName string `json:"tool_name"`
		}{
			Type:     "tool_reference",
			ToolName: c.ToolName,
		})
	}
	return json.Marshal(struct {
		Text string `json:"text"`
	}{
		Text: c.Text,
	})
}

// UnmarshalJSON deserializes both text and tool_reference content entries inside KiroToolResult.
func (c *KiroTextContent) UnmarshalJSON(data []byte) error {
	var raw struct {
		Text     string `json:"text"`
		Type     string `json:"type"`
		ToolName string `json:"tool_name"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Type == "tool_reference" {
		c.Type = "tool_reference"
		c.ToolName = raw.ToolName
		c.Text = ""
		return nil
	}
	c.Type = ""
	c.ToolName = ""
	c.Text = raw.Text
	return nil
}

// GenerateSyntheticThinkingSignature returns a deterministic >=100-char signature token for
// tagged <thinking> blocks that lack an upstream reasoningContentEvent.signature.
func GenerateSyntheticThinkingSignature(thinkingText string) string {
	first := sha256.Sum256([]byte("kiro-thinking-sig-a:" + thinkingText))
	second := sha256.Sum256([]byte("kiro-thinking-sig-b:" + thinkingText))
	var combined [64]byte
	copy(combined[:32], first[:])
	copy(combined[32:], second[:])
	return SyntheticThinkingSignaturePrefix + base64.RawURLEncoding.EncodeToString(combined[:])
}

// IsSyntheticThinkingSignature reports whether sig was synthesized by the Kiro gateway.
func IsSyntheticThinkingSignature(sig string) bool {
	return strings.HasPrefix(strings.TrimSpace(sig), SyntheticThinkingSignaturePrefix)
}

// normalizeKiroToolUseID maps non-conforming tool_use IDs (empty, >64 bytes, or containing
// characters outside [A-Za-z0-9_-] such as '.', ':', '/') to a deterministic 64-char toolu_ ID.
func normalizeKiroToolUseID(id string) string {
	id = strings.TrimSpace(id)
	if isValidKiroToolUseID(id) {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	hexStr := hex.EncodeToString(sum[:])
	return "toolu_" + hexStr[:kiroToolUseIDMaxLen-len("toolu_")]
}

func isValidKiroToolUseID(id string) bool {
	if len(id) == 0 || len(id) > kiroToolUseIDMaxLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		b := id[i]
		isAlphaNum := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
		if !isAlphaNum && b != '_' && b != '-' {
			return false
		}
	}
	return true
}

// isUnsupportedAnthropicServerTool filters Anthropic server-executed tools (e.g. advisor_20260301)
// that Kiro cannot execute and should not expose as client-callable tool specifications.
func isUnsupportedAnthropicServerTool(tool gjson.Result) bool {
	toolType := strings.ToLower(strings.TrimSpace(tool.Get("type").String()))
	return strings.HasPrefix(toolType, "advisor_")
}

// isContentWritingToolName reports whether a tool carries large file-edit payloads that can
// exceed Kiro's ~240s silent toolUseEvent generation timeout.
func isContentWritingToolName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "write", "edit", "multiedit", "write_to_file", "fswrite", "create_file", "edit_file", "str_replace_editor", "apply_diff":
		return true
	default:
		return false
	}
}

func hasContentWritingTools(tools gjson.Result) bool {
	if !tools.IsArray() {
		return false
	}
	for _, tool := range tools.Array() {
		if isUnsupportedAnthropicServerTool(tool) {
			continue
		}
		name := strings.TrimSpace(tool.Get("name").String())
		if isContentWritingToolName(name) {
			return true
		}
	}
	return false
}

func writeChunkingSystemNote(maxLines int) string {
	if maxLines <= 0 {
		return ""
	}
	return fmt.Sprintf(
		"IMPORTANT: The service aborts any single tool call whose arguments take longer than about 4 minutes to generate. Never put more than about %d lines of content in the arguments of one tool call. This limit applies to the Write content, to the Edit new_string, and to the combined size of all edits inside one MultiEdit call. For anything larger, write the first part with Write (or one Edit) and then append each further part with separate Edit or Bash calls, splitting a large MultiEdit into several smaller calls. Follow this silently without mentioning this limit.",
		maxLines,
	)
}

// normalizeAnthropicBillingHeader replaces Claude Code's per-turn changing cch=<hash> inside
// x-anthropic-billing-header with cch=0 so history[0] stays byte-identical across turns and
// hits Kiro's server-side prompt cache.
func normalizeAnthropicBillingHeader(content string) string {
	const headerMarker = "x-anthropic-billing-header"
	const cchPrefix = "cch="
	headerPos := strings.Index(content, headerMarker)
	if headerPos < 0 {
		return content
	}
	lineEnd := len(content)
	if nl := strings.IndexByte(content[headerPos:], '\n'); nl >= 0 {
		lineEnd = headerPos + nl
	}
	relCCH := strings.Index(content[headerPos:lineEnd], cchPrefix)
	if relCCH < 0 {
		return content
	}
	valStart := headerPos + relCCH + len(cchPrefix)
	valEnd := lineEnd
	if semi := strings.IndexByte(content[valStart:lineEnd], ';'); semi >= 0 {
		valEnd = valStart + semi
	}
	return content[:valStart] + "0" + content[valEnd:]
}

func isDynamicClaudeCodeHookBlock(text string) bool {
	trimmed := strings.TrimLeft(text, " \t\r\n")
	for _, notice := range []string{
		"The following deferred tools are now available",
		"The following MCP servers are still connecting",
		"The task tools haven't been used recently",
	} {
		if strings.HasPrefix(trimmed, notice) {
			return true
		}
	}
	for _, event := range []string{"UserPromptSubmit", "PreToolUse", "PostToolUse", "Stop"} {
		if !strings.HasPrefix(trimmed, event) {
			continue
		}
		rest := trimmed[len(event):]
		if strings.HasPrefix(rest, ":") {
			if spaceIdx := strings.IndexByte(rest[1:], ' '); spaceIdx >= 0 {
				after := rest[1+spaceIdx+1:]
				if strings.HasPrefix(after, "hook ") {
					return true
				}
			}
			continue
		}
		if strings.HasPrefix(rest, " hook ") {
			return true
		}
	}
	return false
}

func isTokenBudgetReminderBlock(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "<total_tokens>") || !strings.HasSuffix(trimmed, "</total_tokens>") {
		return false
	}
	inner := trimmed[len("<total_tokens>") : len(trimmed)-len("</total_tokens>")]
	return !strings.ContainsAny(inner, "<>")
}

// extractAndStabilizeSystemPrompt splits top-level Claude system blocks into:
//   - stableSystem: frozen prefix for history[0] (with cch=0 normalized)
//   - dynamicReminder: per-turn dynamic hook / deferred-tool / token-budget notices diverted
//     to currentMessage so history[0] never drifts across turns.
func extractAndStabilizeSystemPrompt(claudeBody []byte) (stableSystem string, dynamicReminder string) {
	sys := gjson.GetBytes(claudeBody, "system")
	if !sys.Exists() {
		return "", ""
	}
	if !sys.IsArray() {
		raw := sys.String()
		if isTokenBudgetReminderBlock(raw) || isDynamicClaudeCodeHookBlock(raw) {
			return "", strings.TrimSpace(raw)
		}
		return normalizeAnthropicBillingHeader(raw), ""
	}

	var stableParts []string
	var dynamicParts []string
	latestBudget := ""
	for _, block := range sys.Array() {
		var text string
		if block.Get("type").String() == "text" {
			text = block.Get("text").String()
		} else if block.Type == gjson.String {
			text = block.String()
		} else {
			continue
		}
		if text == "" {
			continue
		}
		if isTokenBudgetReminderBlock(text) {
			latestBudget = strings.TrimSpace(text)
			continue
		}
		if isDynamicClaudeCodeHookBlock(text) {
			dynamicParts = append(dynamicParts, strings.TrimSpace(text))
			continue
		}
		stableParts = append(stableParts, normalizeAnthropicBillingHeader(text))
	}
	if latestBudget != "" {
		dynamicParts = append(dynamicParts, latestBudget)
	}
	return strings.Join(stableParts, ""), strings.Join(dynamicParts, "\n\n")
}

// scrubHistoricalAssistantText removes echoed/replayed tool-call narration ("[Called ... with args: ...]"
// or "[Called tool ...]") and raw <thinking>...</thinking> tags from historical assistant turns so
// history remains compact, byte-stable across turns, and free of few-shot narration pollution.
func scrubHistoricalAssistantText(text string) string {
	if text == "" {
		return ""
	}
	cleaned, _ := parseEmbeddedToolCalls(text)
	if strings.Contains(cleaned, "[Called tool ") {
		cleaned = pollutedToolNarrationPattern.ReplaceAllString(cleaned, "")
	}
	if findRealThinkingStartTag(cleaned, 0) != -1 {
		var sb strings.Builder
		pos := 0
		for pos < len(cleaned) {
			start := findRealThinkingStartTag(cleaned, pos)
			if start == -1 {
				_, _ = sb.WriteString(cleaned[pos:])
				break
			}
			if start > pos {
				_, _ = sb.WriteString(cleaned[pos:start])
			}
			end := findRealThinkingEndTag(cleaned, start+len(thinkingStartTag))
			if end == -1 {
				_, _ = sb.WriteString(cleaned[start:])
				break
			}
			pos = end + len(thinkingEndTag)
			if strings.HasPrefix(cleaned[pos:], "\n\n") {
				pos += len("\n\n")
			}
		}
		cleaned = sb.String()
	}
	return cleaned
}

// ResponseEchoGuard strips an echoed leading <system-reminder>...</system-reminder> block at the
// start of an assistant response, switching immediately to zero-overhead passthrough once resolved.
type ResponseEchoGuard struct {
	pending                strings.Builder
	resolved               bool
	trimLeadingNextNonVoid bool
}

func NewResponseEchoGuard() *ResponseEchoGuard {
	return &ResponseEchoGuard{}
}

func (g *ResponseEchoGuard) Filter(chunk string) string {
	if chunk == "" {
		return ""
	}
	if g.resolved {
		if g.trimLeadingNextNonVoid {
			trimmed := strings.TrimLeft(chunk, " \r\n")
			if trimmed != "" {
				g.trimLeadingNextNonVoid = false
			}
			return trimmed
		}
		return chunk
	}
	_, _ = g.pending.WriteString(chunk)
	buf := g.pending.String()
	if remaining, ok := stripLeadingSystemReminderBlock(buf); ok {
		g.resolved = true
		g.pending.Reset()
		g.trimLeadingNextNonVoid = remaining == ""
		return remaining
	}
	if isPartialSystemReminderPrefix(buf) && len(buf) < kiroEchoGuardMaxPendingLen {
		return ""
	}
	g.resolved = true
	g.pending.Reset()
	return buf
}

func (g *ResponseEchoGuard) Flush() string {
	if g.resolved || g.pending.Len() == 0 {
		return ""
	}
	g.resolved = true
	out := g.pending.String()
	g.pending.Reset()
	return out
}

func isPartialSystemReminderPrefix(buf string) bool {
	const openTag = "<system-reminder>"
	if len(buf) < len(openTag) {
		return strings.HasPrefix(openTag, buf)
	}
	return strings.HasPrefix(buf, openTag)
}

func stripLeadingSystemReminderBlock(buf string) (string, bool) {
	const openTag = "<system-reminder>"
	const closeTag = "</system-reminder>"
	if !strings.HasPrefix(buf, openTag) {
		return "", false
	}
	rest := buf[len(openTag):]
	closeIdx := strings.Index(rest, closeTag)
	if closeIdx < 0 {
		return "", false
	}
	after := rest[closeIdx+len(closeTag):]
	return strings.TrimLeft(after, " \r\n"), true
}

// --- Deep JSON Schema Normalization ($ref expansion + union reduction + keyword sanitization) ---

type kiroSchemaRefResolver struct {
	defs      map[string]any
	visiting  map[string]bool
	remaining int
}

func expandKiroSchemaRefs(root map[string]any) map[string]any {
	defs := make(map[string]any)
	for _, defKey := range []string{"$defs", "definitions"} {
		if rawDefs, ok := root[defKey].(map[string]any); ok {
			for k, v := range rawDefs {
				defs[k] = v
			}
		}
	}
	cloned := deepCloneJSONMap(root)
	delete(cloned, "$defs")
	delete(cloned, "definitions")
	if len(defs) == 0 {
		return cloned
	}
	resolver := &kiroSchemaRefResolver{
		defs:      defs,
		visiting:  make(map[string]bool),
		remaining: kiroSchemaRefExpansionLimit,
	}
	resolver.resolveMap(cloned, 0)
	return cloned
}

func (r *kiroSchemaRefResolver) resolveMap(obj map[string]any, depth int) {
	if obj == nil || depth > kiroSchemaRefMaxDepth {
		return
	}
	if props, ok := obj["properties"].(map[string]any); ok {
		for k, v := range props {
			if child, ok := v.(map[string]any); ok {
				r.resolveMap(child, depth+1)
				props[k] = child
			}
		}
	}
	if items, ok := obj["items"].(map[string]any); ok {
		r.resolveMap(items, depth+1)
	} else if arr, ok := obj["items"].([]any); ok {
		for i := range arr {
			if child, ok := arr[i].(map[string]any); ok {
				r.resolveMap(child, depth+1)
				arr[i] = child
			}
		}
	}
	if addProps, ok := obj["additionalProperties"].(map[string]any); ok {
		r.resolveMap(addProps, depth+1)
	}
	for _, comb := range []string{"anyOf", "oneOf", "allOf"} {
		if arr, ok := obj[comb].([]any); ok {
			for i := range arr {
				if child, ok := arr[i].(map[string]any); ok {
					r.resolveMap(child, depth+1)
					arr[i] = child
				}
			}
		}
	}

	refStr, hasRef := obj["$ref"].(string)
	if !hasRef {
		return
	}
	delete(obj, "$ref")
	defName := ""
	if after, ok := strings.CutPrefix(refStr, "#/$defs/"); ok {
		defName = after
	} else if after, ok := strings.CutPrefix(refStr, "#/definitions/"); ok {
		defName = after
	}
	if defName != "" && !r.visiting[defName] {
		if target, ok := r.defs[defName].(map[string]any); ok {
			cost := estimateSchemaNodeCost(target)
			if cost <= r.remaining {
				r.remaining -= cost
				r.visiting[defName] = true
				expanded := deepCloneJSONMap(target)
				r.resolveMap(expanded, depth+1)
				delete(r.visiting, defName)
				for k, v := range expanded {
					if _, exists := obj[k]; !exists {
						obj[k] = v
					}
				}
				return
			}
		}
	}
	if _, exists := obj["type"]; !exists {
		obj["type"] = "object"
	}
	if _, exists := obj["additionalProperties"]; !exists {
		obj["additionalProperties"] = true
	}
}

func estimateSchemaNodeCost(v any) int {
	switch val := v.(type) {
	case map[string]any:
		cost := 1
		for k, child := range val {
			cost += len(k)/256 + estimateSchemaNodeCost(child)
		}
		return cost
	case []any:
		cost := 1
		for _, child := range val {
			cost += estimateSchemaNodeCost(child)
		}
		return cost
	case string:
		return 1 + len(val)/256
	default:
		return 1
	}
}

func deepCloneJSONMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = deepCloneJSONValue(v)
	}
	return out
}

func deepCloneJSONValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return deepCloneJSONMap(val)
	case []any:
		arr := make([]any, len(val))
		for i, item := range val {
			arr[i] = deepCloneJSONValue(item)
		}
		return arr
	default:
		return v
	}
}

func normalizeKiroSchemaType(raw any) string {
	switch v := raw.(type) {
	case string:
		t := strings.ToLower(strings.TrimSpace(v))
		if isValidKiroSchemaPrimitiveType(t) {
			return t
		}
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				continue
			}
			t := strings.ToLower(strings.TrimSpace(s))
			if t != "" && t != "null" && isValidKiroSchemaPrimitiveType(t) {
				return t
			}
		}
	}
	return ""
}

func isValidKiroSchemaPrimitiveType(t string) bool {
	switch t {
	case "object", "array", "string", "number", "integer", "boolean":
		return true
	default:
		return false
	}
}

// flattenNullableUnion lifts a single non-null branch from anyOf/oneOf (e.g. Pydantic Optional[T]
// producing {"anyOf": [{"type": "string"}, {"type": "null"}]}) into obj before composite keywords
// are removed.
func flattenNullableUnion(obj map[string]any) {
	for _, key := range []string{"anyOf", "oneOf"} {
		arr, ok := obj[key].([]any)
		if !ok || len(arr) == 0 {
			continue
		}
		var nonNullBranches []map[string]any
		for _, elem := range arr {
			branch, ok := elem.(map[string]any)
			if !ok || branch == nil {
				continue
			}
			if bt, ok := branch["type"].(string); ok && strings.EqualFold(strings.TrimSpace(bt), "null") && len(branch) == 1 {
				continue
			}
			nonNullBranches = append(nonNullBranches, branch)
		}
		if len(nonNullBranches) == 1 {
			for k, v := range nonNullBranches[0] {
				if _, exists := obj[k]; !exists {
					obj[k] = v
				}
			}
		}
	}
}

func truncateSchemaRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	count := 0
	for idx := range s {
		if count == maxRunes {
			return s[:idx]
		}
		count++
	}
	return s
}

// SanitizeAnthropicBodyForPlatformFailover strips unverified or gateway-synthesized thinking /
// redacted_thinking blocks from messages[].content when a request fails over between Kiro and
// native Anthropic accounts, preventing HTTP 400 "Invalid signature in thinking block" rejections.
func SanitizeAnthropicBodyForPlatformFailover(body []byte, stripAllThinking bool) ([]byte, bool) {
	if len(body) == 0 || !bytes.Contains(body, []byte("thinking")) || !gjson.GetBytes(body, "messages").IsArray() {
		return body, false
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, false
	}
	rawMessages, ok := payload["messages"].([]any)
	if !ok || len(rawMessages) == 0 {
		return body, false
	}
	changed := false
	for i, rawMsg := range rawMessages {
		msg, ok := rawMsg.(map[string]any)
		if !ok {
			continue
		}
		role, _ := msg["role"].(string)
		if role != "assistant" {
			continue
		}
		blocks, ok := msg["content"].([]any)
		if !ok || len(blocks) == 0 {
			continue
		}
		filtered := make([]any, 0, len(blocks))
		msgChanged := false
		for _, rawBlk := range blocks {
			blk, ok := rawBlk.(map[string]any)
			if !ok {
				filtered = append(filtered, rawBlk)
				continue
			}
			bType, _ := blk["type"].(string)
			switch bType {
			case "thinking":
				sig, _ := blk["signature"].(string)
				if stripAllThinking || strings.TrimSpace(sig) == "" || IsSyntheticThinkingSignature(sig) {
					msgChanged = true
					continue
				}
			case "redacted_thinking":
				if stripAllThinking {
					msgChanged = true
					continue
				}
			}
			filtered = append(filtered, rawBlk)
		}
		if !msgChanged {
			continue
		}
		if len(filtered) == 0 {
			filtered = []any{map[string]any{"type": "text", "text": " "}}
		}
		msg["content"] = filtered
		rawMessages[i] = msg
		changed = true
	}
	if !changed {
		return body, false
	}
	payload["messages"] = rawMessages
	encoded, err := json.Marshal(payload)
	if err != nil {
		return body, false
	}
	return encoded, true
}
