package main

import (
	"context"
	"internal-image-generator/internal/config"
	"internal-image-generator/internal/core"
	"internal-image-generator/internal/logging"
	"internal-image-generator/internal/metrics"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
)

func main() {
	metrics.InitializeCollector()

	configLoadError := config.Load()
	if configLoadError != nil {
		log.Printf("Configuration loading failed: %v", configLoadError)
	}

	var applicationLogger *zap.SugaredLogger
	applicationLogger, loggerInitError := logging.NewLogger()
	if loggerInitError != nil {
		applicationLogger.Warnf("Logger initialization error: %v", loggerInitError)
	}

	applicationInstance, appInitError := core.InitializeApplication(context.Background())
	if appInitError != nil {
		applicationLogger.Warnf("Application initialization failed: %v", appInitError)
	}
	defer applicationInstance.GetBrowser().Close()

	if serverStartError := applicationInstance.StartServer(); serverStartError != nil {
		applicationLogger.Warnf("HTTP server startup failed: %v", serverStartError)
	}
}
