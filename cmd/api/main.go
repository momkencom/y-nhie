package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/momkencom/y-nhie/internal/modules/fhir"
	"github.com/momkencom/y-nhie/internal/modules/health"
	"github.com/momkencom/y-nhie/internal/modules/mpi"
	"github.com/momkencom/y-nhie/internal/modules/registry"
	"github.com/momkencom/y-nhie/internal/platform/config"
	"github.com/momkencom/y-nhie/internal/platform/database"
	"github.com/momkencom/y-nhie/internal/platform/httpserver"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	startupCtx, startupCancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.Open(startupCtx, cfg.DatabaseURL)
	startupCancel()
	if err != nil {
		logger.Error("connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	registryRepository := registry.NewRepository(db.Pool)
	registryHandler := registry.NewHandler(registryRepository, cfg.RegistryAPIToken)
	mpiRepository := mpi.NewRepository(db.Pool)
	mpiHandler := mpi.NewHandler(mpiRepository, cfg.MPIAPIToken)
	fhirHandler := fhir.NewHandler(mpiRepository, cfg.MPIAPIToken)
	handler := httpserver.NewRouter(health.NewHandler(db), registryHandler, mpiHandler, fhirHandler)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("HTTP server starting", "addr", cfg.HTTPAddr, "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()
	select {
	case err := <-serverErr:
		if err != nil {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
		return
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		_ = server.Close()
		os.Exit(1)
	}
	if err := <-serverErr; err != nil {
		logger.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
	logger.Info("HTTP server stopped")
}
