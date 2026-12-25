package kiro

type Model struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
}

var DefaultModels = []Model{
	{ID: "auto", Type: "model", DisplayName: "Kiro Auto"},
	{ID: "gpt-6.2-astra", Type: "model", DisplayName: "GPT-6.2 Astra"},
	{ID: "gpt-6-luna", Type: "model", DisplayName: "GPT-6 Luna"},
	{ID: "gpt-5.6-sol", Type: "model", DisplayName: "GPT-5.6 Sol"},
	{ID: "gpt-5.6-terra", Type: "model", DisplayName: "GPT-5.6 Terra"},
	{ID: "gpt-5.6-luna", Type: "model", DisplayName: "GPT-5.6 Luna"},
	{ID: "grok-4.7", Type: "model", DisplayName: "Grok 4.7"},
	{ID: "kimi-k3", Type: "model", DisplayName: "Kimi K3"},
	{ID: "deepseek-3.2", Type: "model", DisplayName: "DeepSeek V3.2"},
	{ID: "minimax-m2.5", Type: "model", DisplayName: "MiniMax M2.5"},
	{ID: "minimax-m2.1", Type: "model", DisplayName: "MiniMax M2.1"},
	{ID: "glm-5", Type: "model", DisplayName: "GLM-5"},
	{ID: "qwen3-coder-next", Type: "model", DisplayName: "Qwen3 Coder Next"},
	{ID: "amazon-ergo", Type: "model", DisplayName: "Amazon Ergo"},
	{ID: "claude-fable-5", Type: "model", DisplayName: "Claude Fable 5"},
	{ID: "claude-fable-5-1", Type: "model", DisplayName: "Claude Fable 5.1"},
	{ID: "claude-fable-5-2", Type: "model", DisplayName: "Claude Fable 5.2"},
	{ID: "claude-opus-4-8", Type: "model", DisplayName: "Claude Opus 4.8"},
	{ID: "claude-opus-4-8-thinking", Type: "model", DisplayName: "Claude Opus 4.8 (Thinking)"},
	{ID: "claude-opus-4-7", Type: "model", DisplayName: "Claude Opus 4.7"},
	{ID: "claude-opus-4-7-thinking", Type: "model", DisplayName: "Claude Opus 4.7 (Thinking)"},
	{ID: "claude-opus-4-6", Type: "model", DisplayName: "Claude Opus 4.6"},
	{ID: "claude-opus-4-6-thinking", Type: "model", DisplayName: "Claude Opus 4.6 (Thinking)"},
	{ID: "claude-opus-5", Type: "model", DisplayName: "Claude Opus 5"},
	{ID: "claude-opus-5-thinking", Type: "model", DisplayName: "Claude Opus 5 (Thinking)"},
	{ID: "claude-opus-5-5", Type: "model", DisplayName: "Claude Opus 5.5"},
	{ID: "claude-opus-5-5-thinking", Type: "model", DisplayName: "Claude Opus 5.5 (Thinking)"},
	{ID: "claude-opus-5-6", Type: "model", DisplayName: "Claude Opus 5.6"},
	{ID: "claude-opus-5-6-thinking", Type: "model", DisplayName: "Claude Opus 5.6 (Thinking)"},
	{ID: "claude-sonnet-5", Type: "model", DisplayName: "Claude Sonnet 5"},
	{ID: "claude-sonnet-5-thinking", Type: "model", DisplayName: "Claude Sonnet 5 (Thinking)"},
	{ID: "claude-sonnet-5-5", Type: "model", DisplayName: "Claude Sonnet 5.5"},
	{ID: "claude-sonnet-5-5-thinking", Type: "model", DisplayName: "Claude Sonnet 5.5 (Thinking)"},
	{ID: "claude-sonnet-5-6", Type: "model", DisplayName: "Claude Sonnet 5.6"},
	{ID: "claude-sonnet-5-6-thinking", Type: "model", DisplayName: "Claude Sonnet 5.6 (Thinking)"},
	{ID: "claude-sonnet-4-6", Type: "model", DisplayName: "Claude Sonnet 4.6"},
	{ID: "claude-sonnet-4-6-thinking", Type: "model", DisplayName: "Claude Sonnet 4.6 (Thinking)"},
	{ID: "claude-opus-4-5-20251101", Type: "model", DisplayName: "Claude Opus 4.5"},
	{ID: "claude-opus-4-5-20251101-thinking", Type: "model", DisplayName: "Claude Opus 4.5 (Thinking)"},
	{ID: "claude-sonnet-4-5-20250929", Type: "model", DisplayName: "Claude Sonnet 4.5"},
	{ID: "claude-sonnet-4-5-20250929-thinking", Type: "model", DisplayName: "Claude Sonnet 4.5 (Thinking)"},
	{ID: "claude-haiku-4-5-20251001", Type: "model", DisplayName: "Claude Haiku 4.5"},
	{ID: "claude-haiku-4-5-20251001-thinking", Type: "model", DisplayName: "Claude Haiku 4.5 (Thinking)"},
	{ID: "claude-haiku-5-5", Type: "model", DisplayName: "Claude Haiku 5.5"},
	{ID: "claude-haiku-5-5-thinking", Type: "model", DisplayName: "Claude Haiku 5.5 (Thinking)"},
}
