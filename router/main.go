package router

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

// SetControlPlaneRouter registers management, authentication, billing console,
// and optional fallback /pg/* reverse-proxy routes on the control-plane engine.
func SetControlPlaneRouter(router *gin.Engine, playgroundProxy gin.HandlerFunc) {
	SetApiRouter(router)
	InitControlPlanePluginValidator()
	if playgroundProxy != nil {
		router.Any("/pg/*path", middleware.RouteTag("relay"), playgroundProxy)
	}
	router.NoRoute(
		middleware.RouteTag("api"),
		middleware.AccessTokenAudit(),
		controller.RelayNotFound,
	)
}

// SetDataPlaneRouter registers relay, Playground, task-plugin, billing-usage,
// health check, and authenticated internal channel-test routes on the data-plane engine.
func SetDataPlaneRouter(router *gin.Engine) {
	router.GET("/api/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"plane":   common.NodePlaneData,
			"version": common.Version,
		})
	})
	router.POST(controller.InternalChannelTestPath, middleware.InternalPlaneAuth(), controller.InternalTestChannel)

	SetDashboardRouter(router)
	SetRelayRouter(router)
	SetTaskPluginProtocolRouter(router)
	SetVideoRouter(router)
	SetTaskRouter(router)
	pluginDispatcher := SetPluginRouter(router)
	router.NoRoute(pluginDispatcher, controller.RelayNotFound)
}
