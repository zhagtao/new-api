package controller

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/internal/internalauth"
	"github.com/gin-gonic/gin"
)

const InternalChannelTestPath = "/api/internal/channel/test"

const (
	internalChannelTestModeManual      = "manual"
	internalChannelTestModeHealthCheck = "health_check"

	defaultRemoteChannelTestTimeout = 5 * time.Minute
)

type internalChannelTestRequest struct {
	Mode        string                         `json:"mode"`
	Manual      *ChannelTestManualRequest      `json:"manual,omitempty"`
	HealthCheck *ChannelTestHealthCheckRequest `json:"health_check,omitempty"`
}

type internalChannelTestResponse struct {
	Success     bool                     `json:"success"`
	Message     string                   `json:"message,omitempty"`
	Manual      *ChannelTestManualResult `json:"manual,omitempty"`
	HealthCheck *channelTestSummary      `json:"health_check,omitempty"`
}

// InternalTestChannel executes channel test probes on the data plane when
// invoked by the control plane over HMAC-authenticated internal HTTP.
func InternalTestChannel(c *gin.Context) {
	var req internalChannelTestRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		c.JSON(http.StatusBadRequest, internalChannelTestResponse{
			Success: false,
			Message: "invalid internal channel test payload",
		})
		return
	}

	ctx := context.Background()
	if c.Request != nil {
		ctx = c.Request.Context()
	}

	exec := localChannelTestExecutor{}
	switch req.Mode {
	case internalChannelTestModeManual:
		if req.Manual == nil || req.Manual.ChannelID <= 0 || req.Manual.TestUserID <= 0 {
			c.JSON(http.StatusBadRequest, internalChannelTestResponse{
				Success: false,
				Message: "manual channel test payload requires positive channel_id and test_user_id",
			})
			return
		}
		res, err := exec.RunManual(ctx, *req.Manual)
		if err != nil {
			c.JSON(http.StatusOK, internalChannelTestResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, internalChannelTestResponse{
			Success: true,
			Manual:  &res,
		})
	case internalChannelTestModeHealthCheck:
		if req.HealthCheck == nil || req.HealthCheck.ChannelID <= 0 || req.HealthCheck.TestUserID <= 0 {
			c.JSON(http.StatusBadRequest, internalChannelTestResponse{
				Success: false,
				Message: "health check payload requires positive channel_id and test_user_id",
			})
			return
		}
		summary, err := exec.RunHealthCheck(ctx, *req.HealthCheck)
		if err != nil {
			c.JSON(http.StatusOK, internalChannelTestResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, internalChannelTestResponse{
			Success:     true,
			HealthCheck: &summary,
		})
	default:
		c.JSON(http.StatusBadRequest, internalChannelTestResponse{
			Success: false,
			Message: "unsupported internal channel test mode",
		})
	}
}

type remoteChannelTestExecutor struct {
	baseURL string
	client  *http.Client
}

// NewRemoteChannelTestExecutor returns a ChannelTestExecutor that delegates
// channel tests to a data-plane instance over signed internal HTTP.
func NewRemoteChannelTestExecutor(baseURL string, client *http.Client) ChannelTestExecutor {
	if client == nil {
		client = &http.Client{Timeout: defaultRemoteChannelTestTimeout}
	}
	return &remoteChannelTestExecutor{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  client,
	}
}

func (e *remoteChannelTestExecutor) RunManual(ctx context.Context, req ChannelTestManualRequest) (ChannelTestManualResult, error) {
	resp, err := e.doRequest(ctx, internalChannelTestRequest{
		Mode:   internalChannelTestModeManual,
		Manual: &req,
	})
	if err != nil {
		return ChannelTestManualResult{}, err
	}
	if resp.Manual == nil {
		return ChannelTestManualResult{}, errors.New("data plane returned empty manual channel test result")
	}
	return *resp.Manual, nil
}

func (e *remoteChannelTestExecutor) RunHealthCheck(ctx context.Context, req ChannelTestHealthCheckRequest) (channelTestSummary, error) {
	resp, err := e.doRequest(ctx, internalChannelTestRequest{
		Mode:        internalChannelTestModeHealthCheck,
		HealthCheck: &req,
	})
	if err != nil {
		return channelTestSummary{}, err
	}
	if resp.HealthCheck == nil {
		return channelTestSummary{}, errors.New("data plane returned empty health check summary")
	}
	return *resp.HealthCheck, nil
}

func (e *remoteChannelTestExecutor) doRequest(ctx context.Context, payload internalChannelTestRequest) (internalChannelTestResponse, error) {
	if e.baseURL == "" {
		return internalChannelTestResponse{}, errors.New("DATA_PLANE_URL is not configured on control plane")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	rawBody, err := common.Marshal(payload)
	if err != nil {
		return internalChannelTestResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+InternalChannelTestPath, bytes.NewReader(rawBody))
	if err != nil {
		return internalChannelTestResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if err := internalauth.SignRequest(httpReq, rawBody); err != nil {
		return internalChannelTestResponse{}, err
	}

	httpResp, err := e.client.Do(httpReq)
	if err != nil {
		return internalChannelTestResponse{}, err
	}
	defer func() { _ = httpResp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(httpResp.Body, internalauth.MaxBodyBytes))
	if err != nil {
		return internalChannelTestResponse{}, err
	}
	var parsed internalChannelTestResponse
	_ = common.Unmarshal(respBody, &parsed)

	if httpResp.StatusCode != http.StatusOK {
		if parsed.Message != "" {
			return internalChannelTestResponse{}, fmt.Errorf("data plane returned status %d: %s", httpResp.StatusCode, parsed.Message)
		}
		return internalChannelTestResponse{}, fmt.Errorf("data plane returned status %d", httpResp.StatusCode)
	}
	if !parsed.Success {
		if parsed.Message != "" {
			return internalChannelTestResponse{}, errors.New(parsed.Message)
		}
		return internalChannelTestResponse{}, errors.New("data plane channel test failed")
	}
	return parsed, nil
}
