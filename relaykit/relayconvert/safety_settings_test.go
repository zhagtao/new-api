package relayconvert

import (
	"context"
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/convmeta"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/require"
)

func TestOpenAIToGeminiSafetySettings(t *testing.T) {
	_, err := ConvertRequest(context.Background(), &convmeta.Values{}, types.RelayFormatGemini, &dto.GeneralOpenAIRequest{
		Model:    "gemini-test",
		Messages: []dto.Message{{Role: "user", Content: "hello"}},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "not registered")
}
