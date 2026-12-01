package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/relayconvert"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/model_setting"
)

// RelayFormatForPath maps an incoming relay path to the client wire protocol.
// Paths that are not a text/media protocol (tasks, Midjourney) return false so
// selection does not apply this filter.
func RelayFormatForPath(path string) (types.RelayFormat, bool) {
	switch path {
	case "/v1/chat/completions", "/pg/chat/completions", "/v1/completions", "/v1/moderations":
		return types.RelayFormatOpenAI, true
	case "/v1/messages":
		return types.RelayFormatClaude, true
	case "/v1/responses":
		return types.RelayFormatOpenAIResponses, true
	case "/v1/responses/compact":
		return types.RelayFormatOpenAIResponsesCompaction, true
	case "/v1/embeddings":
		return types.RelayFormatEmbedding, true
	case "/v1/images/generations", "/v1/images/edits", "/v1/edits":
		return types.RelayFormatOpenAIImage, true
	case "/v1/audio/transcriptions", "/v1/audio/translations", "/v1/audio/speech":
		return types.RelayFormatOpenAIAudio, true
	case "/v1/rerank":
		return types.RelayFormatRerank, true
	case "/v1/realtime":
		return types.RelayFormatOpenAIRealtime, true
	case "/v1/alpha/search":
		return types.RelayFormatOpenAIAlphaSearch, true
	case "/v1/tools/search", "/v1/tools/fetch":
		return types.RelayFormatDeepSeekTools, true
	}
	if strings.HasPrefix(path, "/v1beta/models/") || strings.HasPrefix(path, "/v1/models/") {
		return types.RelayFormatGemini, true
	}
	if strings.HasPrefix(path, "/v1/engines/") && strings.HasSuffix(path, "/embeddings") {
		return types.RelayFormatGemini, true
	}
	return "", false
}

// ChannelServesRelayFormat reports whether ch can answer a client of format
// without rewriting the body into another protocol family. OpenAI Chat and
// OpenAI Responses are one family. Claude Messages and Gemini generateContent
// are the other two. Task-plugin channels are left to the plugin filters.
func ChannelServesRelayFormat(ch *Channel, modelName, requestPath string, format types.RelayFormat) bool {
	if ch == nil {
		return false
	}
	if ch.Type == constant.ChannelTypeTaskPlugin {
		return true
	}
	if constant.IsAdvancedCustomChannel(ch.Type) {
		return advancedCustomServesFormat(ch, modelName, requestPath, format)
	}
	modelName = upstreamModelName(ch, modelName)
	switch format {
	case types.RelayFormatOpenAI:
		return servesOpenAIChat(ch, modelName, requestPath)
	case types.RelayFormatOpenAIResponses:
		return servesOpenAIResponses(ch)
	case types.RelayFormatOpenAIResponsesCompaction:
		return servesResponsesCompact(ch)
	case types.RelayFormatClaude:
		return servesClaude(ch, modelName)
	case types.RelayFormatGemini:
		return servesGemini(ch, modelName)
	case types.RelayFormatEmbedding:
		return servesOpenAIEmbedding(ch, modelName)
	case types.RelayFormatOpenAIImage:
		return servesOpenAIImage(ch)
	case types.RelayFormatOpenAIAudio:
		return servesOpenAIAudio(ch)
	case types.RelayFormatRerank:
		return servesOpenAIRerank(ch)
	case types.RelayFormatOpenAIRealtime:
		return servesOpenAIRealtime(ch)
	case types.RelayFormatOpenAIAlphaSearch:
		return servesAlphaSearch(ch)
	case types.RelayFormatDeepSeekTools:
		return servesDeepSeekTools(ch)
	default:
		return false
	}
}

// usesOpenAIAdaptor is a channel whose chat, responses, and OpenAI media
// endpoints are the OpenAI adaptor with no protocol rewrite.
func usesOpenAIAdaptor(channelType int) bool {
	switch channelType {
	case constant.ChannelTypeOpenAI,
		constant.ChannelTypeAzure,
		constant.ChannelTypeOpenAIMax,
		constant.ChannelTypeOhMyGPT,
		constant.ChannelTypeCustom,
		constant.ChannelTypeAILS,
		constant.ChannelTypeAIProxy,
		constant.ChannelTypeAPI2GPT,
		constant.ChannelTypeAIGC2D,
		constant.ChannelType360,
		constant.ChannelTypeFastGPT,
		constant.ChannelTypeLingYiWanWu,
		constant.ChannelTypeOpenRouter,
		constant.ChannelTypeXinference:
		return true
	default:
		return false
	}
}

func openAIChatPath(path string) bool {
	return path == "/v1/chat/completions" || path == "/pg/chat/completions"
}

func servesOpenAIChat(ch *Channel, modelName, requestPath string) bool {
	switch ch.Type {
	case constant.ChannelTypeCodex:
		return model_setting.GetGlobalSettings().ChatCompletionsToResponsesPolicy.Matches(ch.Id, ch.Type, modelName)
	case constant.ChannelTypeOllama:
		return openAIChatPath(requestPath) && ch.GetOtherSettings().OllamaOpenAIChat
	case constant.ChannelCloudflare:
		// Completions are rewritten into Cloudflare's own schema.
		return openAIChatPath(requestPath) || requestPath == "/v1/moderations"
	case constant.ChannelTypeVertexAi:
		return vertexProtocol(modelName) == vertexProtocolOpenAI
	case constant.ChannelTypeMoonshot,
		constant.ChannelTypeSiliconFlow,
		constant.ChannelTypeSubmodel,
		constant.ChannelTypeVolcEngine,
		constant.ChannelTypeMiniMax,
		constant.ChannelTypeDeepSeek,
		constant.ChannelTypeXai,
		constant.ChannelTypeXunfei,
		constant.ChannelTypeJina,
		constant.ChannelTypeBaiduV2,
		constant.ChannelTypePaLM,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesOpenAIResponses(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeCodex,
		constant.ChannelTypeMoonshot,
		constant.ChannelCloudflare,
		constant.ChannelTypeVolcEngine,
		constant.ChannelTypeDeepSeek,
		constant.ChannelTypeXai,
		constant.ChannelTypeZhipu_v4,
		constant.ChannelTypePerplexity,
		constant.ChannelTypeAli,
		constant.ChannelTypeOllama,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesResponsesCompact(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeOpenAI,
		constant.ChannelTypeAzure,
		constant.ChannelTypeOpenAIMax,
		constant.ChannelTypeOhMyGPT,
		constant.ChannelTypeCustom,
		constant.ChannelTypeAILS,
		constant.ChannelTypeAIProxy,
		constant.ChannelTypeAPI2GPT,
		constant.ChannelTypeAIGC2D,
		constant.ChannelType360,
		constant.ChannelTypeFastGPT,
		constant.ChannelTypeLingYiWanWu,
		constant.ChannelTypeCodex,
		constant.ChannelTypeSub2API,
		constant.ChannelTypeNewAPI:
		return true
	default:
		return false
	}
}

func servesClaude(ch *Channel, modelName string) bool {
	switch ch.Type {
	case constant.ChannelTypeAnthropic,
		constant.ChannelTypeDeepSeek,
		constant.ChannelTypeMoonshot,
		constant.ChannelTypeMiniMax,
		constant.ChannelTypeZhipu_v4,
		constant.ChannelTypeOllama,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API:
		return true
	case constant.ChannelTypeAws:
		return !strings.Contains(modelName, "nova-")
	case constant.ChannelTypeVertexAi:
		return vertexProtocol(modelName) == vertexProtocolClaude
	case constant.ChannelTypeAli:
		return common.SupportsAliAnthropicMessages(modelName)
	case constant.ChannelTypeVolcEngine:
		_, ok := constant.ChannelSpecialBases[ch.GetBaseURL()]
		return ok
	default:
		return false
	}
}

func servesGemini(ch *Channel, modelName string) bool {
	switch ch.Type {
	case constant.ChannelTypeGemini,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API:
		return true
	case constant.ChannelTypeVertexAi:
		return vertexProtocol(modelName) == vertexProtocolGemini
	default:
		return false
	}
}

func servesOpenAIEmbedding(ch *Channel, modelName string) bool {
	switch ch.Type {
	case constant.ChannelTypeMoonshot,
		constant.ChannelTypeSiliconFlow,
		constant.ChannelCloudflare,
		constant.ChannelTypeVolcEngine,
		constant.ChannelTypeMiniMax,
		constant.ChannelTypeZhipu_v4,
		constant.ChannelTypeJina,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API,
		constant.ChannelTypeMokaAI:
		return true
	case constant.ChannelTypeAli:
		return !aliMultimodalEmbedding(modelName)
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesOpenAIImage(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeMoonshot,
		constant.ChannelTypeVolcEngine,
		constant.ChannelTypeZhipu_v4,
		constant.ChannelTypeNewAPI,
		constant.ChannelTypeSub2API:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesOpenAIAudio(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeSiliconFlow:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesOpenAIRerank(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeMoonshot,
		constant.ChannelTypeSiliconFlow,
		constant.ChannelCloudflare,
		constant.ChannelTypeJina:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesOpenAIRealtime(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeNewAPI, constant.ChannelTypeSub2API:
		return true
	default:
		return usesOpenAIAdaptor(ch.Type)
	}
}

func servesAlphaSearch(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeSub2API, constant.ChannelTypeNewAPI, constant.ChannelTypeCodex:
		return true
	default:
		return false
	}
}

func servesDeepSeekTools(ch *Channel) bool {
	switch ch.Type {
	case constant.ChannelTypeDeepSeek, constant.ChannelTypeNewAPI, constant.ChannelTypeSub2API:
		return true
	default:
		return false
	}
}

const (
	vertexProtocolClaude = iota
	vertexProtocolGemini
	vertexProtocolOpenAI
)

// vertexProtocol mirrors vertex.Adaptor.Init. The request model is followed
// through the channel model map first, which is the name Init sees.
func vertexProtocol(modelName string) int {
	if strings.HasPrefix(modelName, "claude") {
		return vertexProtocolClaude
	}
	if strings.Contains(modelName, "llama") || strings.Contains(modelName, "-maas") {
		return vertexProtocolOpenAI
	}
	return vertexProtocolGemini
}

func advancedCustomServesFormat(ch *Channel, modelName, requestPath string, format types.RelayFormat) bool {
	route, ok := ch.GetOtherSettings().AdvancedCustom.MatchPathForModel(requestPath, modelName)
	if !ok {
		return false
	}
	if route.IsNative() {
		return true
	}
	converter := strings.TrimSpace(route.Converter)
	switch format {
	case types.RelayFormatOpenAI:
		return converter == relayconvert.ConverterOpenAIChatToOpenAIResponses
	case types.RelayFormatOpenAIResponses:
		return converter == relayconvert.ConverterOpenAIResponsesToOpenAIChat
	default:
		return false
	}
}

func aliMultimodalEmbedding(modelName string) bool {
	return strings.Contains(modelName, "vl-embedding") ||
		strings.Contains(modelName, "embedding-vision") ||
		strings.HasPrefix(modelName, "multimodal-embedding")
}

// upstreamModelName applies the channel model map the relay uses, so protocol
// decisions see the same name as the adaptor. A broken map keeps the request name.
func upstreamModelName(ch *Channel, modelName string) string {
	raw := ch.GetModelMapping()
	if raw == "" || raw == "{}" {
		return modelName
	}
	var modelMap map[string]string
	if err := common.Unmarshal([]byte(raw), &modelMap); err != nil {
		return modelName
	}
	current := modelName
	seen := map[string]bool{current: true}
	for {
		next, ok := modelMap[current]
		if !ok || next == "" || seen[next] {
			return current
		}
		seen[next] = true
		current = next
	}
}
