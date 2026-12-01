package gemini

import (
	"net/http"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func GeminiResponsesHandler(c *gin.Context, info *relaycommon.RelayInfo, resp *http.Response) (*dto.Usage, *types.NewAPIError) {
	service.CloseResponseBodyGracefully(resp)
	return nil, types.NewError(relaycommon.CrossProtocolConversionDisabled(), types.ErrorCodeConvertRequestFailed, types.ErrOptionWithSkipRetry())
}

func GeminiResponsesStreamHandler(c *gin.Context, info *relaycommon.RelayInfo, resp *http.Response) (*dto.Usage, *types.NewAPIError) {
	service.CloseResponseBodyGracefully(resp)
	return nil, types.NewError(relaycommon.CrossProtocolConversionDisabled(), types.ErrorCodeConvertRequestFailed, types.ErrOptionWithSkipRetry())
}
