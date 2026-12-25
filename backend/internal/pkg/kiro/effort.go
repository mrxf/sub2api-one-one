package kiro

import (
	"encoding/json"
	"slices"
	"strings"
)

// EffortField indicates where a Kiro model expects reasoning effort inside additionalModelRequestFields.
type EffortField string

const (
	// EffortFieldOutputConfig is used by Claude 4.6+/5.x/Fable models: {"output_config": {"effort": ...}}.
	EffortFieldOutputConfig EffortField = "output_config"
	// EffortFieldReasoning is used by GPT-5.6 / Kimi models: {"reasoning": {"effort": ...}}.
	EffortFieldReasoning EffortField = "reasoning"

	DefaultThinkingEffortLevel = "high"
	minAMRFMaxTokens           = 1024
)

var effortRankOrder = []string{"low", "medium", "high", "xhigh", "max"}
var thinkingDisabledExcludedLevels = []string{"xhigh", "max"}

// EffortEnum holds the parsed effort field path and allowed levels from a model's schema.
type EffortEnum struct {
	Field  EffortField
	Levels []string
}

// AvailableModelTokenLimits represents tokenLimits in Kiro ListAvailableModels items.
type AvailableModelTokenLimits struct {
	MaxInputTokens  int64 `json:"maxInputTokens,omitempty"`
	MaxOutputTokens int64 `json:"maxOutputTokens,omitempty"`
}

// AvailableModelEntry represents a single model returned by Kiro ListAvailableModels.
type AvailableModelEntry struct {
	ModelID                            string                     `json:"modelId"`
	ModelName                          string                     `json:"modelName,omitempty"`
	Description                        string                     `json:"description,omitempty"`
	SupportedInputTypes                []string                   `json:"supportedInputTypes,omitempty"`
	TokenLimits                        *AvailableModelTokenLimits `json:"tokenLimits,omitempty"`
	AdditionalModelRequestFieldsSchema map[string]any             `json:"additionalModelRequestFieldsSchema,omitempty"`
}

// ModelEffortProfile derives per-model AMRF capabilities dynamically from ListAvailableModels.
type ModelEffortProfile struct {
	modelIDs           map[string]struct{}
	schemas            map[string]map[string]any
	profiles           map[string]EffortEnum
	toggleableThinking map[string]struct{}
	outputLimits       map[string]int64
}

// NewModelEffortProfileFromModels constructs a ModelEffortProfile from parsed ListAvailableModels entries.
func NewModelEffortProfileFromModels(models []AvailableModelEntry) *ModelEffortProfile {
	p := &ModelEffortProfile{
		modelIDs:           make(map[string]struct{}, len(models)),
		schemas:            make(map[string]map[string]any, len(models)),
		profiles:           make(map[string]EffortEnum, len(models)),
		toggleableThinking: make(map[string]struct{}, len(models)),
		outputLimits:       make(map[string]int64, len(models)),
	}
	for _, m := range models {
		id := strings.TrimSpace(m.ModelID)
		if id == "" {
			continue
		}
		p.modelIDs[id] = struct{}{}
		if m.TokenLimits != nil && m.TokenLimits.MaxOutputTokens > 0 {
			p.outputLimits[id] = m.TokenLimits.MaxOutputTokens
		}
		if len(m.AdditionalModelRequestFieldsSchema) == 0 {
			continue
		}
		p.schemas[id] = m.AdditionalModelRequestFieldsSchema
		if thinkingIsToggleable(m.AdditionalModelRequestFieldsSchema) {
			p.toggleableThinking[id] = struct{}{}
		}
		if effort, ok := ParseEffortEnum(m.AdditionalModelRequestFieldsSchema); ok {
			p.profiles[id] = effort
		}
	}
	return p
}

// NewModelEffortProfileFromRawJSON parses a ListAvailableModels response JSON object ({"models":[...]}) or array ([...]).
func NewModelEffortProfileFromRawJSON(raw []byte) (*ModelEffortProfile, []AvailableModelEntry, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, nil, nil
	}
	var entries []AvailableModelEntry
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &entries); err != nil {
			return nil, nil, err
		}
	} else {
		var wrapper struct {
			Models []AvailableModelEntry `json:"models"`
		}
		if err := json.Unmarshal([]byte(trimmed), &wrapper); err != nil {
			return nil, nil, err
		}
		entries = wrapper.Models
	}
	return NewModelEffortProfileFromModels(entries), entries, nil
}

// IsAutoModel reports whether modelID is Kiro's dynamic router SKU ("auto" / "default").
func IsAutoModel(modelID string) bool {
	m := strings.ToLower(strings.TrimSpace(modelID))
	return m == "auto" || m == "default"
}

// HasModel reports whether modelID appeared in the upstream ListAvailableModels list.
func (p *ModelEffortProfile) HasModel(modelID string) bool {
	if p == nil {
		return false
	}
	_, ok := p.modelIDs[strings.TrimSpace(modelID)]
	return ok
}

// SupportsAMRF reports whether upstream declared an additionalModelRequestFieldsSchema for modelID.
func (p *ModelEffortProfile) SupportsAMRF(modelID string) bool {
	if p == nil || IsAutoModel(modelID) {
		return false
	}
	_, ok := p.schemas[strings.TrimSpace(modelID)]
	return ok
}

// EffortFieldFor returns the declared effort field path for modelID, if any.
func (p *ModelEffortProfile) EffortFieldFor(modelID string) (EffortField, bool) {
	if p == nil {
		return "", false
	}
	e, ok := p.profiles[strings.TrimSpace(modelID)]
	if !ok {
		return "", false
	}
	return e.Field, true
}

// AllowedLevels returns the declared effort enum levels for modelID, if any.
func (p *ModelEffortProfile) AllowedLevels(modelID string) ([]string, bool) {
	if p == nil {
		return nil, false
	}
	e, ok := p.profiles[strings.TrimSpace(modelID)]
	if !ok || len(e.Levels) == 0 {
		return nil, false
	}
	return e.Levels, true
}

// OutputLimit returns upstream tokenLimits.maxOutputTokens for modelID, if declared.
func (p *ModelEffortProfile) OutputLimit(modelID string) (int64, bool) {
	if p == nil {
		return 0, false
	}
	limit, ok := p.outputLimits[strings.TrimSpace(modelID)]
	return limit, ok && limit > 0
}

// ThinkingToggleable reports whether upstream declared both "disabled" and "adaptive" in thinking.type.enum.
// The second return bool indicates whether modelID was present in the upstream list.
func (p *ModelEffortProfile) ThinkingToggleable(modelID string) (toggleable bool, known bool) {
	if p == nil {
		return false, false
	}
	id := strings.TrimSpace(modelID)
	if _, exists := p.modelIDs[id]; !exists {
		return false, false
	}
	_, toggleable = p.toggleableThinking[id]
	return toggleable, true
}

// DeclaresMaxTokens reports whether upstream declared properties.max_tokens in additionalModelRequestFieldsSchema.
func (p *ModelEffortProfile) DeclaresMaxTokens(modelID string) bool {
	if p == nil {
		return false
	}
	schema, ok := p.schemas[strings.TrimSpace(modelID)]
	if !ok {
		return false
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return false
	}
	_, hasMax := props["max_tokens"]
	return hasMax
}

// ResolveLevelWithThinkingState clamps or downgrades requested effort against upstream allowed levels.
func (p *ModelEffortProfile) ResolveLevelWithThinkingState(modelID, requested string, thinkingDisabled bool) (string, bool) {
	allowed, ok := p.AllowedLevels(modelID)
	if !ok {
		return "", false
	}
	if thinkingDisabled {
		if downgraded, ok := downgradeLevelWhenThinkingDisabled(requested, allowed); ok {
			return downgraded, true
		}
	}
	return clampEffortToLevels(requested, allowed)
}

// ParseEffortEnum inspects an additionalModelRequestFieldsSchema object for output_config or reasoning effort enums.
func ParseEffortEnum(schema map[string]any) (EffortEnum, bool) {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return EffortEnum{}, false
	}
	candidates := []struct {
		key   string
		field EffortField
	}{
		{"output_config", EffortFieldOutputConfig},
		{"reasoning", EffortFieldReasoning},
	}
	for _, cand := range candidates {
		section, ok := props[cand.key].(map[string]any)
		if !ok {
			continue
		}
		secProps, ok := section["properties"].(map[string]any)
		if !ok {
			continue
		}
		effortObj, ok := secProps["effort"].(map[string]any)
		if !ok {
			continue
		}
		levels := extractStringSlice(effortObj["enum"])
		if len(levels) > 0 {
			return EffortEnum{Field: cand.field, Levels: levels}, true
		}
	}
	return EffortEnum{}, false
}

func thinkingIsToggleable(schema map[string]any) bool {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		return false
	}
	thinkingObj, ok := props["thinking"].(map[string]any)
	if !ok {
		return false
	}
	thinkingProps, ok := thinkingObj["properties"].(map[string]any)
	if !ok {
		return false
	}
	typeObj, ok := thinkingProps["type"].(map[string]any)
	if !ok {
		return false
	}
	levels := extractStringSlice(typeObj["enum"])
	return slices.Contains(levels, "disabled") && slices.Contains(levels, "adaptive")
}

func extractStringSlice(raw any) []string {
	switch v := raw.(type) {
	case []string:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					out = append(out, trimmed)
				}
			}
		}
		return out
	default:
		return nil
	}
}

func effortRank(level string) (int, bool) {
	idx := slices.Index(effortRankOrder, strings.ToLower(strings.TrimSpace(level)))
	if idx < 0 {
		return 0, false
	}
	return idx, true
}

func clampEffortToLevels(requested string, allowed []string) (string, bool) {
	if len(allowed) == 0 {
		return "", false
	}
	req := strings.ToLower(strings.TrimSpace(requested))
	if req == "" {
		return "", false
	}
	for _, lvl := range allowed {
		if strings.EqualFold(strings.TrimSpace(lvl), req) {
			return strings.ToLower(strings.TrimSpace(lvl)), true
		}
	}
	reqRank, ok := effortRank(req)
	if !ok {
		return "", false
	}
	bestHigherRank := -1
	bestHigher := ""
	bestLowerRank := -1
	bestLower := ""
	for _, lvl := range allowed {
		norm := strings.ToLower(strings.TrimSpace(lvl))
		rank, ok := effortRank(norm)
		if !ok {
			continue
		}
		if rank >= reqRank {
			if bestHigher == "" || rank < bestHigherRank {
				bestHigherRank = rank
				bestHigher = norm
			}
		} else {
			if bestLower == "" || rank > bestLowerRank {
				bestLowerRank = rank
				bestLower = norm
			}
		}
	}
	if bestHigher != "" {
		return bestHigher, true
	}
	if bestLower != "" {
		return bestLower, true
	}
	return "", false
}

func downgradeLevelWhenThinkingDisabled(requested string, allowed []string) (string, bool) {
	req := strings.ToLower(strings.TrimSpace(requested))
	if !slices.Contains(thinkingDisabledExcludedLevels, req) {
		return "", false
	}
	for i := len(allowed) - 1; i >= 0; i-- {
		cand := strings.ToLower(strings.TrimSpace(allowed[i]))
		if cand != "" && !slices.Contains(thinkingDisabledExcludedLevels, cand) {
			return cand, true
		}
	}
	return "", false
}

// FallbackAllowedEffortLevels returns the official Kiro static effort enum when ListAvailableModels is unavailable.
func FallbackAllowedEffortLevels(modelID string) ([]string, bool) {
	model := strings.ToLower(strings.TrimSpace(modelID))
	if IsAutoModel(model) {
		return nil, false
	}
	if IsKiroGPTModel(model) {
		return []string{"none", "low", "medium", "high", "xhigh", "max"}, true
	}
	if model == "grok-4.7" || model == "grok-4-7" {
		return []string{"low", "medium", "high", "xhigh"}, true
	}
	if strings.Contains(model, "4.6") || strings.Contains(model, "4-6") {
		return []string{"low", "medium", "high", "max"}, true
	}
	if isOutputConfigPathModel(model) || strings.HasPrefix(model, "claude-fable-") {
		return []string{"low", "medium", "high", "xhigh", "max"}, true
	}
	return nil, false
}

// FallbackEffortField returns the static effort field location for a Kiro model ID.
func FallbackEffortField(modelID string) EffortField {
	model := strings.ToLower(strings.TrimSpace(modelID))
	if IsKiroGPTModel(model) || model == "grok-4.7" || model == "grok-4-7" {
		return EffortFieldReasoning
	}
	return EffortFieldOutputConfig
}

// ResolveEffortLevel resolves and clamps an effort level using the upstream ModelEffortProfile first and static fallback second.
func ResolveEffortLevel(profile *ModelEffortProfile, modelID, requested string, thinkingDisabled bool) (string, bool) {
	if strings.TrimSpace(requested) == "" || IsAutoModel(modelID) {
		return "", false
	}
	if profile != nil {
		if _, ok := profile.AllowedLevels(modelID); ok {
			return profile.ResolveLevelWithThinkingState(modelID, requested, thinkingDisabled)
		}
		if profile.HasModel(modelID) {
			return "", false
		}
	}
	allowed, ok := FallbackAllowedEffortLevels(modelID)
	if !ok {
		return "", false
	}
	if thinkingDisabled {
		if downgraded, ok := downgradeLevelWhenThinkingDisabled(requested, allowed); ok {
			return downgraded, true
		}
	}
	return clampEffortToLevels(requested, allowed)
}

// BuildAMRFInput describes the client's thinking, effort, and output-token directives for AMRF assembly.
type BuildAMRFInput struct {
	ModelID                 string
	Thinking                *thinkingDirective
	ThinkingDisabled        bool
	ExplicitOutputEffort    string
	ExplicitReasoningEffort string
	MaxTokens               int
	Profile                 *ModelEffortProfile
}

// BuildAdditionalModelRequestFieldsFromInput builds Kiro's top-level additionalModelRequestFields
// driven by upstream ListAvailableModels schema (with official static fallback).
func BuildAdditionalModelRequestFieldsFromInput(in BuildAMRFInput) map[string]any {
	modelID := strings.TrimSpace(in.ModelID)
	if modelID == "" || IsAutoModel(modelID) {
		return nil
	}

	field := FallbackEffortField(modelID)
	if in.Profile != nil {
		if f, ok := in.Profile.EffortFieldFor(modelID); ok {
			field = f
		}
	}

	switch field {
	case EffortFieldReasoning:
		if in.Profile != nil && in.Profile.HasModel(modelID) && !in.Profile.SupportsAMRF(modelID) {
			return nil
		}
		reqEffort := strings.TrimSpace(in.ExplicitReasoningEffort)
		if reqEffort == "" && !IsKiroGPTModel(modelID) {
			reqEffort = strings.TrimSpace(in.ExplicitOutputEffort)
		}
		if reqEffort == "" {
			return nil
		}
		resolved, ok := ResolveEffortLevel(in.Profile, modelID, reqEffort, false)
		if !ok || resolved == "" {
			return nil
		}
		return map[string]any{
			"reasoning": map[string]any{"effort": resolved},
		}

	default: // EffortFieldOutputConfig (Claude 4.6+ / 5.x / Fable)
		supportsAMRF := isOutputConfigPathModel(modelID) || strings.HasPrefix(strings.ToLower(modelID), "claude-fable-")
		if in.Profile != nil {
			if in.Profile.HasModel(modelID) {
				supportsAMRF = in.Profile.SupportsAMRF(modelID)
			} else if in.Profile.SupportsAMRF(modelID) {
				supportsAMRF = true
			}
		}
		if !supportsAMRF {
			return nil
		}

		thinkingEnabled := in.Thinking != nil && !in.ThinkingDisabled
		reqEffort := strings.TrimSpace(in.ExplicitOutputEffort)
		if reqEffort == "" && thinkingEnabled {
			switch in.Thinking.Mode {
			case "adaptive":
				reqEffort = strings.TrimSpace(in.Thinking.Effort)
			case "enabled":
				reqEffort = budgetToEffort(in.Thinking.BudgetTokens)
			}
			if reqEffort == "" {
				reqEffort = DefaultThinkingEffortLevel
			}
		}

		fields := make(map[string]any, 3)
		thinkingToggleable := true
		if in.Profile != nil {
			if toggleable, known := in.Profile.ThinkingToggleable(modelID); known {
				thinkingToggleable = toggleable
			}
		}
		if thinkingEnabled && thinkingToggleable {
			fields["thinking"] = map[string]any{"type": "adaptive"}
		}
		if reqEffort != "" {
			if resolved, ok := ResolveEffortLevel(in.Profile, modelID, reqEffort, in.ThinkingDisabled); ok && resolved != "" {
				fields["output_config"] = map[string]any{"effort": resolved}
			}
		}
		if in.MaxTokens > 0 && in.Profile != nil && in.Profile.DeclaresMaxTokens(modelID) {
			clamped := int64(in.MaxTokens)
			if clamped < minAMRFMaxTokens {
				clamped = minAMRFMaxTokens
			}
			if limit, ok := in.Profile.OutputLimit(modelID); ok && clamped > limit {
				clamped = limit
			}
			fields["max_tokens"] = clamped
		}
		if len(fields) == 0 {
			return nil
		}
		return fields
	}
}
