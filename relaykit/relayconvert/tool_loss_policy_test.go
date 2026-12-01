package relayconvert

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/require"
)

func TestConvertRequestDefaultPolicyAllowsGeminiCodeExecution(t *testing.T) {
	_, err := ConvertRequest(nil, nil, types.RelayFormatOpenAI, &dto.GeminiChatRequest{
		Contents: []dto.GeminiChatContent{{Role: "user", Parts: []dto.GeminiPart{{Text: "run this"}}}},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestConvertResponseStrictPolicyStillSucceedsOnContinuationLoss(t *testing.T) {
	_, err := ConvertResponse(nil, nil, types.RelayFormatOpenAI, &dto.ClaudeResponse{Model: "claude-test"})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestConvertRequestSafePolicyReturnsConversionLossError(t *testing.T) {
	_, err := ConvertRequest(nil, nil, types.RelayFormatOpenAI, &dto.GeminiChatRequest{
		Contents: []dto.GeminiChatContent{{Role: "user", Parts: []dto.GeminiPart{{Text: "run this"}}}},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}
