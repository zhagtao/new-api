package relayconvert

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/require"
)

func TestGeminiToOpenAIStatefulStreamTerminal(t *testing.T) {
	_, err := NewResponseStreamState(types.RelayFormatGemini, types.RelayFormatOpenAI, ResponseStreamOptions{})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestClaudeTargetStatefulStreamTerminalTail(t *testing.T) {
	_, err := NewResponseStreamState(types.RelayFormatGemini, types.RelayFormatClaude, ResponseStreamOptions{})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestConvertStreamResponseKeepsStatelessCompatibility(t *testing.T) {
	_, err := ConvertStreamResponse(nil, nil, types.RelayFormatClaude, &struct{}{})
	require.Error(t, err)
}
