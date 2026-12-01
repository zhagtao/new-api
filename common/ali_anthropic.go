package common

import "strings"

const (
	// AliAnthropicMessagesModelsEnv lists model-name fragments that DashScope
	// serves on its native Anthropic Messages endpoint. The same list decides
	// channel selection and request handling.
	AliAnthropicMessagesModelsEnv     = "ALI_ANTHROPIC_MESSAGES_MODELS"
	DefaultAliAnthropicMessagesModels = "qwen,deepseek-v4,kimi,glm,minimax-m"
)

// SupportsAliAnthropicMessages reports whether modelName is on DashScope's
// native Anthropic Messages allowlist.
func SupportsAliAnthropicMessages(modelName string) bool {
	normalized := strings.ToLower(strings.TrimSpace(modelName))
	if normalized == "" {
		return false
	}
	configured := GetEnvOrDefaultString(AliAnthropicMessagesModelsEnv, DefaultAliAnthropicMessagesModels)
	for pattern := range strings.SplitSeq(configured, ",") {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern != "" && strings.Contains(normalized, pattern) {
			return true
		}
	}
	return false
}
