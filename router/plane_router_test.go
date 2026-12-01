package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestControlPlaneRouterIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prevPreparerErr := jsplugin.DefaultRegistry.SetGenerationPreparer(nil)
	require.NoError(t, prevPreparerErr)
	t.Cleanup(func() { _ = jsplugin.DefaultRegistry.SetGenerationPreparer(nil) })

	engine := gin.New()
	proxyCalled := false
	SetControlPlaneRouter(engine, func(c *gin.Context) {
		proxyCalled = true
		c.String(http.StatusOK, "playground-proxied")
	})

	routes := make(map[string]bool)
	for _, r := range engine.Routes() {
		routes[r.Method+" "+r.Path] = true
	}

	// Control plane serves management routes and optional /pg/* proxy.
	assert.True(t, routes[http.MethodGet+" /api/status"])
	assert.True(t, routes[http.MethodPost+" /api/user/login"])
	assert.True(t, routes[http.MethodGet+" /api/channel/test/:id"])

	// Control plane must not register data-plane relay, billing-usage, or internal endpoints.
	assert.False(t, routes[http.MethodPost+" /v1/chat/completions"])
	assert.False(t, routes[http.MethodGet+" /v1/models"])
	assert.False(t, routes[http.MethodPost+" /v1beta/models/*path"])
	assert.False(t, routes[http.MethodPost+" /mj/submit/imagine"])
	assert.False(t, routes[http.MethodGet+" /dashboard/billing/subscription"])
	assert.False(t, routes[http.MethodPost+" "+controller.InternalChannelTestPath])

	// Built-in plugin routing errors must remain empty after InitControlPlanePluginValidator.
	assert.Empty(t, jsplugin.DefaultRegistry.RoutingErrors())

	// Playground requests hitting control plane directly flow through the proxy callback.
	pgRec := httptest.NewRecorder()
	engine.ServeHTTP(pgRec, httptest.NewRequest(http.MethodPost, "/pg/chat/completions", nil))
	assert.True(t, proxyCalled)
	assert.Equal(t, http.StatusOK, pgRec.Code)
	assert.Equal(t, "playground-proxied", pgRec.Body.String())

	// Relay and plugin paths return 404 JSON with no-store cache headers on control plane.
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/chat/completions"},
		{http.MethodPost, "/doubao/api/v3/contents/generations/tasks"},
	} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		assert.Equal(t, http.StatusNotFound, rec.Code, tc.path)
		assert.Contains(t, rec.Body.String(), "Invalid URL")
		assert.Contains(t, rec.Header().Get("Cache-Control"), "no-store")
	}
}

func TestDataPlaneRouterIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { _ = jsplugin.DefaultRegistry.SetGenerationPreparer(nil) })
	prevInternal := common.InternalAPISecret
	prevExplicit := common.SessionSecretExplicit
	t.Cleanup(func() {
		common.InternalAPISecret = prevInternal
		common.SessionSecretExplicit = prevExplicit
	})

	engine := gin.New()
	SetDataPlaneRouter(engine)

	routes := make(map[string]bool)
	for _, r := range engine.Routes() {
		routes[r.Method+" "+r.Path] = true
	}

	// Data plane serves relay, Playground, billing usage, healthz, and internal channel test.
	assert.True(t, routes[http.MethodGet+" /api/healthz"])
	assert.True(t, routes[http.MethodPost+" "+controller.InternalChannelTestPath])
	assert.True(t, routes[http.MethodPost+" /v1/chat/completions"])
	assert.True(t, routes[http.MethodGet+" /v1/models"])
	assert.True(t, routes[http.MethodPost+" /v1beta/models/*path"])
	assert.True(t, routes[http.MethodPost+" /pg/chat/completions"])
	assert.True(t, routes[http.MethodPost+" /mj/submit/imagine"])
	assert.True(t, routes[http.MethodGet+" /dashboard/billing/subscription"])
	assert.True(t, routes[http.MethodPost+" /v1/tasks/:key"])

	// Data plane must not register control-plane management routes.
	assert.False(t, routes[http.MethodGet+" /api/status"])
	assert.False(t, routes[http.MethodPost+" /api/user/login"])
	assert.False(t, routes[http.MethodGet+" /api/option/"])
	assert.False(t, routes[http.MethodGet+" /api/channel/test/:id"])

	// Health check returns plane=data.
	healthRec := httptest.NewRecorder()
	engine.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/api/healthz", nil))
	assert.Equal(t, http.StatusOK, healthRec.Code)
	assert.Contains(t, healthRec.Body.String(), `"plane":"data"`)

	// Internal channel test fails closed (503) when secret is unconfigured, and 401 when unsigned.
	common.InternalAPISecret = ""
	common.SessionSecretExplicit = false
	unconfigRec := httptest.NewRecorder()
	engine.ServeHTTP(unconfigRec, httptest.NewRequest(http.MethodPost, controller.InternalChannelTestPath, nil))
	assert.Equal(t, http.StatusServiceUnavailable, unconfigRec.Code)

	common.InternalAPISecret = "data-plane-test-secret"
	unauthRec := httptest.NewRecorder()
	engine.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodPost, controller.InternalChannelTestPath, nil))
	assert.Equal(t, http.StatusUnauthorized, unauthRec.Code)

	// Control-plane management paths return 404 RelayNotFound on data plane.
	mgmtRec := httptest.NewRecorder()
	engine.ServeHTTP(mgmtRec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	assert.Equal(t, http.StatusNotFound, mgmtRec.Code)
	assert.Contains(t, mgmtRec.Body.String(), "Invalid URL")
}
