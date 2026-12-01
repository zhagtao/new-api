package bootstrap

import (
	"context"
	"os"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/internal/internalauth"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/router"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/service/authz"
)

// RunControlPlane starts the control-plane binary (management APIs, auth,
// migrations, and master scheduled/async background tasks).
func RunControlPlane() {
	startTime, cleanup := InitShared(SharedInitConfig{
		Plane:       common.NodePlaneControl,
		DefaultPort: 3000,
		ForceSlave:  false,
		AfterDBInit: func() error {
			if err := authz.Init(model.DB); err != nil {
				common.FatalLog(common.LogText("failed to initialize authorization: %s", err.Error()))
				return err
			}
			if common.IsMasterNode {
				model.BumpSyncTopic(model.SyncTopicAuthz)
			}
			if common.PasswordLoginEncryptionEnabled {
				if err := model.InitPasswordEncryption(); err != nil {
					common.FatalLog(common.LogText("failed to initialize password encryption: %s", err.Error()))
					return err
				}
			}
			model.CheckSetup()
			if common.IsMasterNode {
				if err := model.MigrateRetiredFrontendOptions(); err != nil {
					common.SysError(common.LogText("failed to migrate retired frontend options: %s", err.Error()))
				}
				if err := model.MigrateSensitiveWords(); err != nil {
					common.SysError(common.LogText("failed to migrate sensitive words: %s", err.Error()))
				}
			}
			return nil
		},
		AfterCommonInit: func() error {
			if err := oauth.LoadCustomProviders(); err != nil {
				common.SysError(common.LogText("failed to load custom OAuth providers: %s", err.Error()))
				service.SyncTopicLoadFailed(model.SyncTopicOAuthProviders, err)
			}
			service.StartAuthArtifactCleanup()
			return nil
		},
	})
	defer cleanup()

	service.RegisterSyncTopic(model.SyncTopicOptions, func(context.Context) error { return model.LoadOptionsFromDatabase() })
	if common.MemoryCacheEnabled || common.IsMasterNode {
		service.RegisterSyncTopic(model.SyncTopicChannels, func(ctx context.Context) error {
			if common.MemoryCacheEnabled {
				model.InitChannelCache()
			}
			return service.ScanScheduledPlugins(ctx)
		})
	}
	service.RegisterSyncTopic(model.SyncTopicAuthz, func(context.Context) error { return authz.ReloadPolicy() })
	service.RegisterSyncTopic(model.SyncTopicPlugins, controller.SyncTaskPluginsOnceContext)
	service.RegisterSyncTopic(model.SyncTopicOAuthProviders, func(context.Context) error { return oauth.LoadCustomProviders() })
	service.RegisterSyncTopic(model.SyncTopicModels, func(context.Context) error {
		model.RefreshPricing()
		return nil
	})
	if !common.RedisEnabled {
		service.RegisterSyncTopic(model.SyncTopicSubscriptionPlans, func(context.Context) error { return model.PurgeSubscriptionPlanCache() })
	}
	service.StartNodeSync()

	go authz.StartPolicySync(common.SyncFrequency)

	if os.Getenv("CHANNEL_UPDATE_FREQUENCY") != "" {
		if _, err := strconv.Atoi(os.Getenv("CHANNEL_UPDATE_FREQUENCY")); err != nil {
			common.FatalLog(common.LogText("failed to parse CHANNEL_UPDATE_FREQUENCY: %s", err.Error()))
		}
	}

	service.StartCodexCredentialAutoRefreshTask()
	service.StartPluginCredentialRefreshTask()
	service.StartSubscriptionQuotaResetTask()

	controller.RegisterScheduledSystemTasks()
	service.StartSystemTaskRunner()

	StartSharedBackgroundTasks("8005")

	controller.SetChannelTestExecutor(controller.NewRemoteChannelTestExecutor(common.DataPlaneURL, nil))
	if common.DataPlaneURL == "" {
		common.SysLog("WARNING: DATA_PLANE_URL is not configured; channel tests and fallback /pg/* proxy requests will fail until configured")
	}
	if _, err := internalauth.ResolveSecret(); err != nil {
		common.SysLog("WARNING: INTERNAL_API_SECRET or explicit SESSION_SECRET is not configured; internal channel test calls to data plane will fail closed")
	}

	server := NewHTTPServer()
	if server == nil {
		return
	}
	router.SetControlPlaneRouter(server, NewPlaygroundProxy(common.DataPlaneURL))
	ServeAndWaitShutdown(server, startTime)
}
