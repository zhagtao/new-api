package bootstrap

import (
	"context"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/internal/internalauth"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/wsmanager"
	"github.com/QuantumNous/new-api/router"
	"github.com/QuantumNous/new-api/service"
)

// RunDataPlane starts the data-plane binary (stateless AI relay, Playground,
// task plugin execution, and internal channel test probes).
func RunDataPlane() {
	startTime, cleanup := InitShared(SharedInitConfig{
		Plane:       common.NodePlaneData,
		DefaultPort: 3001,
		ForceSlave:  true,
	})
	defer cleanup()

	wsmanager.StartSubscriber(context.Background())

	service.RegisterSyncTopic(model.SyncTopicOptions, func(context.Context) error { return model.LoadOptionsFromDatabase() })
	if common.MemoryCacheEnabled {
		service.RegisterSyncTopic(model.SyncTopicChannels, func(context.Context) error {
			model.InitChannelCache()
			return nil
		})
	}
	service.RegisterSyncTopic(model.SyncTopicPlugins, controller.SyncTaskPluginsOnceContext)
	service.RegisterSyncTopic(model.SyncTopicModels, func(context.Context) error {
		model.RefreshPricing()
		return nil
	})
	if !common.RedisEnabled {
		service.RegisterSyncTopic(model.SyncTopicSubscriptionPlans, func(context.Context) error { return model.PurgeSubscriptionPlanCache() })
	}
	service.StartNodeSync()

	StartSharedBackgroundTasks("8006")

	if _, err := internalauth.ResolveSecret(); err != nil {
		common.SysLog("WARNING: INTERNAL_API_SECRET or explicit SESSION_SECRET is not configured; /api/internal/channel/test will fail closed until configured")
	}

	server := NewHTTPServer()
	if server == nil {
		return
	}
	router.SetDataPlaneRouter(server)
	ServeAndWaitShutdown(server, startTime)
}
