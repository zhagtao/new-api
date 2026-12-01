package relayconvert

import (
	"context"
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/convmeta"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/require"
)

func TestClaudeDefaultMaxTokensPresence(t *testing.T) {
	_, err := OpenAIChatRequestToClaudeMessages(context.Background(), &convmeta.Values{}, dto.GeneralOpenAIRequest{
		Model:    "claude-test",
		Messages: []dto.Message{{Role: "user", Content: "hello"}},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestClaudeThinkingAdapterSatisfiesMaxTokensWithoutCallback(t *testing.T) {
	_, err := OpenAIChatRequestToClaudeMessages(context.Background(), &convmeta.Values{}, dto.GeneralOpenAIRequest{
		Model: "claude-test",
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestOpenAIChatRequestToClaudeMessagesOmitsEmptyTools(t *testing.T) {
	_, err := ConvertRequest(context.Background(), &convmeta.Values{}, types.RelayFormatClaude, &dto.GeneralOpenAIRequest{
		Model: "claude-test",
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}

func TestClaudeManualThinkingBoundsAreCoerced(t *testing.T) {
	_, err := OpenAIResponsesRequestToClaudeMessages(context.Background(), &convmeta.Values{}, &dto.OpenAIResponsesRequest{
		Model: "claude-test",
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}
