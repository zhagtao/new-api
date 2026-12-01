package model

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	kitdto "github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelayFormatForPath(t *testing.T) {
	format, ok := RelayFormatForPath("/v1/chat/completions")
	require.True(t, ok)
	assert.Equal(t, string(types.RelayFormatOpenAI), string(format))

	format, ok = RelayFormatForPath("/v1/messages")
	require.True(t, ok)
	assert.Equal(t, string(types.RelayFormatClaude), string(format))

	format, ok = RelayFormatForPath("/v1beta/models/gemini-2.0-flash:generateContent")
	require.True(t, ok)
	assert.Equal(t, string(types.RelayFormatGemini), string(format))

	_, ok = RelayFormatForPath("/mj/submit/imagine")
	assert.False(t, ok)
}

func TestChannelServesRelayFormat(t *testing.T) {
	chat := types.RelayFormatOpenAI
	chatPath := "/v1/chat/completions"

	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeOpenAI}, "gpt-4o", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAzure}, "gpt-4o", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeDeepSeek}, "deepseek-chat", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeMoonshot}, "kimi-k2", chatPath, chat))

	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAnthropic}, "claude-3-5-sonnet", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeGemini}, "gemini-2.0-flash", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeBaidu}, "ernie", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeZhipu}, "glm-4", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeMistral}, "mistral-large", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAws}, "claude-3-5-sonnet", chatPath, chat))

	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAnthropic}, "claude-3-5-sonnet", "/v1/messages", types.RelayFormatClaude))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeDeepSeek}, "deepseek-chat", "/v1/messages", types.RelayFormatClaude))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeOpenAI}, "gpt-4o", "/v1/messages", types.RelayFormatClaude))

	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeVertexAi}, "llama-3", chatPath, chat))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeVertexAi}, "claude-3-5-sonnet", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeVertexAi}, "claude-3-5-sonnet", "/v1/messages", types.RelayFormatClaude))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeVertexAi}, "gemini-2.0-flash", "/v1beta/models/gemini-2.0-flash:generateContent", types.RelayFormatGemini))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeVertexAi}, "gemini-2.0-flash", chatPath, chat))

	mapped := &Channel{Type: constant.ChannelTypeVertexAi}
	mapping := `{"gpt-4o":"claude-3-5-sonnet"}`
	mapped.ModelMapping = &mapping
	assert.False(t, ChannelServesRelayFormat(mapped, "gpt-4o", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(mapped, "gpt-4o", "/v1/messages", types.RelayFormatClaude))

	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAli}, "qwen-plus", "/v1/messages", types.RelayFormatClaude))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAli}, "llama-4-scout", "/v1/messages", types.RelayFormatClaude))
	assert.False(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAli}, "qwen-plus", chatPath, chat))
	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeAli}, "qwen-plus", "/v1/responses", types.RelayFormatOpenAIResponses))

	ollama := &Channel{Type: constant.ChannelTypeOllama}
	assert.False(t, ChannelServesRelayFormat(ollama, "llama3", chatPath, chat))
	ollama.SetOtherSettings(kitdto.ChannelOtherSettings{OllamaOpenAIChat: true})
	assert.True(t, ChannelServesRelayFormat(ollama, "llama3", chatPath, chat))

	native := &Channel{Type: constant.ChannelTypeAdvancedCustom}
	native.SetOtherSettings(kitdto.ChannelOtherSettings{AdvancedCustom: &kitdto.AdvancedCustomConfig{Routes: []kitdto.AdvancedCustomRoute{{
		IncomingPath: chatPath,
		Converter:    relayconvert.ConverterNone,
	}}}})
	assert.True(t, ChannelServesRelayFormat(native, "gpt-4o", chatPath, chat))

	cross := &Channel{Type: constant.ChannelTypeAdvancedCustom}
	cross.SetOtherSettings(kitdto.ChannelOtherSettings{AdvancedCustom: &kitdto.AdvancedCustomConfig{Routes: []kitdto.AdvancedCustomRoute{{
		IncomingPath: chatPath,
		Converter:    relayconvert.ConverterOpenAIChatToClaudeMessages,
	}}}})
	assert.False(t, ChannelServesRelayFormat(cross, "gpt-4o", chatPath, chat))

	bridge := &Channel{Type: constant.ChannelTypeAdvancedCustom}
	bridge.SetOtherSettings(kitdto.ChannelOtherSettings{AdvancedCustom: &kitdto.AdvancedCustomConfig{Routes: []kitdto.AdvancedCustomRoute{{
		IncomingPath: chatPath,
		Converter:    relayconvert.ConverterOpenAIChatToOpenAIResponses,
	}}}})
	assert.True(t, ChannelServesRelayFormat(bridge, "gpt-4o", chatPath, chat))

	assert.True(t, ChannelServesRelayFormat(&Channel{Type: constant.ChannelTypeTaskPlugin}, "kling", chatPath, chat))
}

func TestChannelServesRelayFormatCodexChatRequiresPolicy(t *testing.T) {
	settings := model_setting.GetGlobalSettings()
	saved := settings.ChatCompletionsToResponsesPolicy
	t.Cleanup(func() { settings.ChatCompletionsToResponsesPolicy = saved })

	codex := &Channel{Id: 7, Type: constant.ChannelTypeCodex}
	assert.False(t, ChannelServesRelayFormat(codex, "gpt-5", "/v1/chat/completions", types.RelayFormatOpenAI))
	assert.True(t, ChannelServesRelayFormat(codex, "gpt-5", "/v1/responses", types.RelayFormatOpenAIResponses))

	settings.ChatCompletionsToResponsesPolicy = model_setting.ChatCompletionsToResponsesPolicy{
		Enabled:       true,
		ChannelTypes:  []int{constant.ChannelTypeCodex},
		ModelPatterns: []string{"gpt-5"},
	}
	assert.True(t, ChannelServesRelayFormat(codex, "gpt-5", "/v1/chat/completions", types.RelayFormatOpenAI))
	assert.False(t, ChannelServesRelayFormat(codex, "claude-3", "/v1/chat/completions", types.RelayFormatOpenAI))
}

func TestRelayFormatFilterRejectsPinnedCrossProtocolChannel(t *testing.T) {
	ok, kind := ChannelSatisfiesFilters(&Channel{Type: constant.ChannelTypeAnthropic}, "claude-3-5-sonnet", []dto.ChannelFilter{{
		Kind:        dto.FilterRelayFormat,
		RequestPath: "/v1/chat/completions",
		RelayFormat: string(types.RelayFormatOpenAI),
	}})
	assert.False(t, ok)
	assert.Equal(t, dto.FilterRelayFormat, kind)

	ok, kind = ChannelSatisfiesFilters(&Channel{Type: constant.ChannelTypeOpenAI}, "gpt-4o", []dto.ChannelFilter{{
		Kind:        dto.FilterRelayFormat,
		RequestPath: "/v1/chat/completions",
		RelayFormat: string(types.RelayFormatOpenAI),
	}})
	require.True(t, ok)
	assert.Empty(t, kind)
}
