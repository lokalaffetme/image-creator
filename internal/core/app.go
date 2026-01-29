package core

import (
	"context"
	"database/sql"
	"internal-image-generator/internal/api/router"
	"internal-image-generator/internal/config"
	"internal-image-generator/internal/logging"
	"internal-image-generator/internal/mariadb"
	"internal-image-generator/internal/metrics"
	"internal-image-generator/internal/render"
	"internal-image-generator/internal/repository/image"
	"math"
	"net/http"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/go-chi/chi/v5"

	"github.com/cenkalti/backoff/v4"
)

type Application struct {
	database          *sql.DB
	httpServer        *http.Server
	httpRouter        *chi.Mux
	imageStorage      render.Storage
	browserConnection *BrowserConnection
	renderEngine      *render.ImageRenderer
}

type BrowserConnection struct {
	Context context.Context
	Close   context.CancelFunc
}

func InitializeApplication(ctx context.Context) (*Application, error) {
	app := &Application{}

	app.initializeDatabase()
	storage := app.configureStorage()
	browserCtx := app.initializeBrowser(ctx)
	renderer := app.configureRenderer(browserCtx)
	router := app.initializeRouter(app.getDatabase(), storage, renderer)
	app.configureHTTPServer(router)

	metrics.Metrics.ServiceUp.Set(1)
	logging.ApplicationLogger.Debugln("Application initialized")
	return app, nil
}

func (app *Application) initializeDatabase() {
	go func() {
		connectionString := config.GetDSN()

		retryDelay := time.Duration(config.GetDB().RetryInterval) * time.Second
		maxAttempts := config.GetDB().MaxRetries
		backoffFactor := config.GetDB().BackoffMultiplier

		connectOperation := func() error {
			db, connectErr := mariadb.GetConnection(
				connectionString,
				config.GetDB().ConnMaxLifetime,
				config.GetDB().MaxOpenConns,
				config.GetDB().MaxIdleConns,
			)
			if connectErr != nil {
				logging.ApplicationLogger.Warnf("Database connection failed: %v", connectErr)
				return connectErr
			}

			if pingErr := db.Ping(); pingErr != nil {
				logging.ApplicationLogger.Warnf("Database ping failed: %v", pingErr)
				return pingErr
			}

			logging.ApplicationLogger.Infoln("Database connection established")
			app.database = db
			return nil
		}

		var retryStrategy backoff.BackOff

		if backoffFactor > 0 {
			exponentialBackoff := backoff.NewExponentialBackOff()
			exponentialBackoff.InitialInterval = retryDelay
			exponentialBackoff.Multiplier = backoffFactor
			exponentialBackoff.MaxInterval = time.Duration(math.MaxInt64)
			exponentialBackoff.MaxElapsedTime = 0

			if maxAttempts > 0 {
				retryStrategy = backoff.WithMaxRetries(exponentialBackoff, uint64(maxAttempts))
			} else {
				retryStrategy = exponentialBackoff
			}
		} else {
			constantBackoff := backoff.NewConstantBackOff(retryDelay)
			if maxAttempts > 0 {
				retryStrategy = backoff.WithMaxRetries(constantBackoff, uint64(maxAttempts))
			} else {
				retryStrategy = constantBackoff
			}
		}

		if retryErr := backoff.Retry(connectOperation, retryStrategy); retryErr != nil {
			logging.ApplicationLogger.Errorf("Failed to establish database connection: %v", retryErr)
		}
	}()
}

func (app *Application) configureStorage() render.Storage {
	storageConfig := config.GetImageStorage().Type
	switch storageConfig {
	case image.STORAGE_TYPE_LOCAL:
		localRepo := &image.LocalStorage{StoragePath: config.GetImageStorage().LocalDirPath}
		initErr := localRepo.Init()
		if initErr != nil {
			logging.ApplicationLogger.Warnf("Local storage initialization failed: %v", initErr)
		}
		logging.ApplicationLogger.Debugln("Local storage initialized")
		app.imageStorage = localRepo
		return localRepo
	default:
		logging.ApplicationLogger.Warnf("Unknown storage type: %s", storageConfig)
		return nil
	}
}

func (app *Application) initializeRouter(db *sql.DB, storage render.Storage, renderEngine *render.ImageRenderer) *chi.Mux {
	httpRouter := router.NewRouter(db, storage, renderEngine, config.GetImageStorage().LocalDirPath, config.GetAuth().Tokens)
	logging.ApplicationLogger.Debugln("HTTP router initialized")
	app.httpRouter = httpRouter
	return httpRouter
}

func (app *Application) initializeBrowser(ctx context.Context) *BrowserConnection {
	browserOptions := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", config.GetBrowser().Headless),
		chromedp.Flag("user-agent", config.GetBrowser().UserAgent),
		chromedp.Flag("no-sandbox", config.GetBrowser().NoSandBox),
		chromedp.Flag("disable-dev-shm-usage", config.GetBrowser().DisableDevShmUsage),
		chromedp.Flag("disable-gpu", config.GetBrowser().DisableGpu),
	)

	allocatorCtx, allocatorCancel := chromedp.NewExecAllocator(ctx, browserOptions...)
	browserCtx, browserCancel := chromedp.NewContext(allocatorCtx)
	connection := &BrowserConnection{
		Context: browserCtx,
		Close: func() {
			browserCancel()
			allocatorCancel()
		},
	}
	logging.ApplicationLogger.Debugln("Browser context initialized")
	app.browserConnection = connection
	return connection
}

func (app *Application) configureRenderer(browser *BrowserConnection) *render.ImageRenderer {
	renderer := &render.ImageRenderer{
		BrowserContext:     browser.Context,
		ConcurrencyLimiter: make(chan struct{}, config.GetBrowser().MaxConcurrent),
	}
	app.renderEngine = renderer
	return renderer
}

func (app *Application) configureHTTPServer(router *chi.Mux) {
	app.httpServer = &http.Server{
		Addr:    ":8080",
		Handler: router,
	}
}

func (app *Application) getDatabase() *sql.DB {
	return app.database
}

func (app *Application) GetServer() *http.Server {
	return app.httpServer
}

func (app *Application) GetRouter() *chi.Mux {
	return app.httpRouter
}

func (app *Application) GetImageRepository() render.Storage {
	return app.imageStorage
}

func (app *Application) GetBrowser() *BrowserConnection {
	return app.browserConnection
}
