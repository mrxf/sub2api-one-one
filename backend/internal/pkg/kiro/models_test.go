package kiro

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultModels_MatchesKiroReferenceModels(t *testing.T) {
	ids := make([]string, 0, len(DefaultModels))
	for _, model := range DefaultModels {
		ids = append(ids, model.ID)
	}

	require.Contains(t, ids, "auto")
	require.Contains(t, ids, "gpt-5.6-sol")
	require.Contains(t, ids, "gpt-5.6-terra")
	require.Contains(t, ids, "gpt-5.6-luna")
	require.Contains(t, ids, "deepseek-3.2")
	require.Contains(t, ids, "minimax-m2.5")
	require.Contains(t, ids, "minimax-m2.1")
	require.Contains(t, ids, "glm-5")
	require.Contains(t, ids, "qwen3-coder-next")
	require.Contains(t, ids, "kimi-k3")
	require.Contains(t, ids, "claude-fable-5")
	require.Contains(t, ids, "claude-sonnet-4-6")
	require.Contains(t, ids, "claude-opus-4-7")
	require.Contains(t, ids, "claude-opus-4-8")
	require.Contains(t, ids, "claude-opus-5")
	require.Contains(t, ids, "claude-opus-5-thinking")
	require.Contains(t, ids, "claude-opus-5-5")
	require.Contains(t, ids, "claude-opus-5-5-thinking")
	require.Contains(t, ids, "claude-sonnet-5-5")
	require.Contains(t, ids, "claude-sonnet-5-5-thinking")
	require.Contains(t, ids, "claude-haiku-4-5-20251001-thinking")
	require.NotContains(t, ids, "gpt-5.6")
	require.NotContains(t, ids, "claude-sonnet-4")
	require.NotContains(t, ids, "gpt-4o")
	require.NotContains(t, ids, "claude-sonnet-4-6-chat")

	displayNames := make(map[string]string, len(DefaultModels))
	for _, model := range DefaultModels {
		displayNames[model.ID] = model.DisplayName
	}
	require.Equal(t, "GPT-5.6 Sol", displayNames["gpt-5.6-sol"])
	require.Equal(t, "GPT-5.6 Terra", displayNames["gpt-5.6-terra"])
	require.Equal(t, "GPT-5.6 Luna", displayNames["gpt-5.6-luna"])
	require.Equal(t, "DeepSeek V3.2", displayNames["deepseek-3.2"])
	require.Equal(t, "Qwen3 Coder Next", displayNames["qwen3-coder-next"])
}
