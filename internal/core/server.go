package core

import (
	"context"
	"errors"
	"fmt"
	"internal-image-generator/internal/config"
	"internal-image-generator/internal/logging"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func (app *Application) setupServer(router *chi.Mux) {
	app.httpServer = &http.Server{
		Addr:         config.GetServer().Host + ":" + config.GetServer().Port,
		Handler:      router,
		ReadTimeout:  config.GetServer().ReadTimeout,
		WriteTimeout: config.GetServer().WriteTimeout,
		IdleTimeout:  config.GetServer().IdleTimeout,
	}
	logging.ApplicationLogger.Debugf("[SERVER] Configured on %s:%s", config.GetServer().Host, config.GetServer().Port)

}

func (app *Application) StartServer() error {
	go func() {
		logging.ApplicationLogger.Debugf("[SERVER] Starting on %s", app.httpServer.Addr)
		if err := app.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logging.ApplicationLogger.Warnf("[SERVER] Unexpected error with server start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	return app.StopServer()
}

func (app *Application) StopServer() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	logging.ApplicationLogger.Infow("[SERVER] Shutting down gracefully", "timeout_sec", 30)

	if err := app.httpServer.Shutdown(ctx); err != nil {
		logging.ApplicationLogger.Errorw("[SERVER] Server shutdown failed", "error", err)
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	if app.database != nil {
		if err := app.database.Close(); err != nil {
			logging.ApplicationLogger.Errorw("[SERVER] Database close failed", "error", err)
			return fmt.Errorf("db close failed: %w", err)
		}
	}

	logging.ApplicationLogger.Debugln("[SERVER] Shutdown complete")
	return nil
}
