package bootstrap

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	perfmetrics "github.com/QuantumNous/new-api/pkg/perf_metrics"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/relay/requestplugin"
	kitutil "github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/QuantumNous/new-api/service"
	_ "github.com/QuantumNous/new-api/setting/performance_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/bytedance/gopkg/util/gopool"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	_ "net/http/pprof"
)

// SharedInitConfig defines plane-specific hooks and defaults for InitShared.
type SharedInitConfig struct {
	Plane           string
	DefaultPort     int
	ForceSlave      bool
	AfterDBInit     func() error
	AfterCommonInit func() error
}

// RunPluginCLIIfRequested executes the plugin CLI subcommand when invoked as `<binary> plugin ...`.
func RunPluginCLIIfRequested() {
	if len(os.Args) > 1 && os.Args[1] == "plugin" {
		os.Exit(jsplugin.RunCLI(os.Args[2:], os.Stdout, os.Stderr))
	}
}

// InitShared initializes resources shared by both control-plane and data-plane binaries.
func InitShared(cfg SharedInitConfig) (time.Time, func()) {
	startTime := time.Now()
	kitutil.SetLogging(common.SysLog, func(message string) {
		logger.LogError(nil, message)
	})
	kitutil.SetSystemErrorLogging(common.SysError)

	if err := godotenv.Load(".env"); err != nil {
		if common.DebugEnabled {
			common.SysLog(common.LogText("No .env file found, using default environment variables. If needed, please create a .env file and set the relevant variables."))
		}
	}

	common.NodePlane = cfg.Plane
	common.InitEnvWithDefaultPort(cfg.DefaultPort)
	if cfg.ForceSlave {
		common.IsMasterNode = false
	}

	logger.SetupLogger()
	ratio_setting.InitRatioSettings()
	service.InitHttpClient()

	if err := model.InitDB(); err != nil {
		common.FatalLog(common.LogText("failed to initialize database: %s", err.Error()))
		return startTime, func() {}
	}
	cleanup := func() {
		if err := model.CloseDB(); err != nil {
			common.FatalLog(common.LogText("failed to close database: %s", err.Error()))
		}
	}

	// Read revisions before startup loads so concurrent writes reload on first sync tick.
	service.ReadStartupSyncRevisions()

	if cfg.AfterDBInit != nil {
		if err := cfg.AfterDBInit(); err != nil {
			common.FatalLog(common.LogText("failed to initialize resources: %s", err.Error()))
			cleanup()
			os.Exit(1)
		}
	}

	model.InitOptionMap()
	common.CleanupOldCacheFiles()

	if err := model.InitLogDB(); err != nil {
		common.FatalLog(common.LogText("failed to initialize resources: %s", err.Error()))
		cleanup()
		os.Exit(1)
	}

	if err := common.InitRedisClient(); err != nil {
		common.FatalLog(common.LogText("failed to initialize resources: %s", err.Error()))
		cleanup()
		os.Exit(1)
	}

	perfmetrics.Init()
	common.StartSystemMonitor()

	if err := i18n.Init(); err != nil {
		common.SysError(common.LogText("failed to initialize i18n: %s", err.Error()))
	} else {
		common.SysLog(common.LogText("i18n initialized with languages: %s", strings.Join(i18n.SupportedLanguages(), ", ")))
	}
	i18n.SetUserLangLoader(model.GetUserLanguage)

	if cfg.AfterCommonInit != nil {
		if err := cfg.AfterCommonInit(); err != nil {
			common.FatalLog(common.LogText("failed to initialize resources: %s", err.Error()))
			cleanup()
			os.Exit(1)
		}
	}

	common.SysLog(common.LogText("New API %s started", common.Version))
	common.SysLog("active node plane: " + common.NodePlane)
	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if common.DebugEnabled {
		common.SysLog(common.LogText("running in debug mode"))
	}
	kitutil.Debug.Store(common.DebugEnabled)

	if common.RedisEnabled {
		// for compatibility with old versions
		common.MemoryCacheEnabled = true
	}
	if common.MemoryCacheEnabled {
		common.SysLog(common.LogText("memory cache enabled"))
		common.SysLog(common.LogText("sync frequency: %d seconds", common.SyncFrequency))

		func() {
			defer func() {
				if r := recover(); r != nil {
					common.SysLog(common.LogText("InitChannelCache panic: %v, retrying once", r))
					_, _, fixErr := model.FixAbility()
					if fixErr != nil {
						common.FatalLog(common.LogText("InitChannelCache failed: %s", fixErr.Error()))
					}
				}
			}()
			model.InitChannelCache()
		}()

		go model.SyncChannelCache(common.SyncFrequency)
	}

	// Warm pricing after channel cache initialization so endpoint inference sees cached routes.
	model.GetPricing()
	controller.SyncTaskPluginsOnce()

	service.GetTaskAdaptorFunc = func(platform constant.TaskPlatform) service.TaskPollingAdaptor {
		a := relay.GetTaskAdaptor(platform)
		if a == nil {
			return nil
		}
		return a
	}
	service.ReportTaskFunc = requestplugin.ReportTask

	return startTime, cleanup
}

// StartSharedBackgroundTasks starts periodic tasks needed by both control-plane and data-plane nodes.
func StartSharedBackgroundTasks(defaultPprofPort string) {
	go model.SyncOptions(common.SyncFrequency)
	go controller.SyncTaskPlugins()
	go model.UpdateQuotaData()
	service.StartSystemInstanceReporter()

	if os.Getenv("BATCH_UPDATE_ENABLED") == "true" {
		common.BatchUpdateEnabled = true
		common.SysLog(common.LogText("batch update enabled with interval %ss", strconv.Itoa(common.BatchUpdateInterval)))
		model.InitBatchUpdater()
	}

	host := os.Getenv("HOST")
	if os.Getenv("ENABLE_PPROF") == "true" {
		pprofPort := strings.TrimSpace(os.Getenv("PPROF_PORT"))
		if pprofPort == "" {
			pprofPort = defaultPprofPort
		}
		gopool.Go(func() {
			log.Println(http.ListenAndServe(net.JoinHostPort(host, pprofPort), nil))
		})
		go common.Monitor()
		common.SysLog(common.LogText("pprof enabled"))
	}

	if err := common.StartPyroScope(); err != nil {
		common.SysError(common.LogText("start pyroscope error : %v", err))
	}
}

// NewHTTPServer creates a Gin engine configured with shared proxy, recovery, i18n, and logging middleware.
func NewHTTPServer() *gin.Engine {
	server := gin.New()
	if err := middleware.ConfigureTrustedProxies(server); err != nil {
		common.FatalLog(common.LogText("failed to configure trusted proxies: %s", err.Error()))
		return nil
	}
	server.Use(middleware.PanicRecover())
	server.Use(middleware.RequestId())
	server.Use(middleware.Version())
	server.Use(middleware.I18n())
	middleware.SetUpLogger(server)
	return server
}

// ServeAndWaitShutdown serves HTTP traffic and waits for SIGINT/SIGTERM for graceful shutdown.
func ServeAndWaitShutdown(server *gin.Engine, startTime time.Time) {
	if server == nil {
		return
	}
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	if port == "" {
		port = strconv.Itoa(*common.Port)
	}

	srv := &http.Server{
		Addr:    net.JoinHostPort(host, port),
		Handler: server,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			common.FatalLog(common.LogText("failed to start HTTP server: %s", err.Error()))
		}
	}()

	time.Sleep(100 * time.Millisecond)
	common.LogStartupSuccess(startTime, host, port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	common.SysLog(common.LogText("received signal: %v, shutting down...", sig))

	shutdownTimeout := time.Duration(common.GetEnvOrDefault("SHUTDOWN_TIMEOUT_SECONDS", 120)) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		common.SysError(common.LogText("server forced to shutdown: %v", err))
	}
	if common.DataExportEnabled {
		model.SaveQuotaDataCache()
	}
	common.SysLog(common.LogText("server exited"))
}
