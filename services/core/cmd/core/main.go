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

	"github.com/Paddy369/velotrack/services/core/internal/config"
	"github.com/Paddy369/velotrack/services/core/internal/db"
	"github.com/Paddy369/velotrack/services/core/internal/httpapi"
	"github.com/Paddy369/velotrack/services/core/internal/storage"
	"github.com/Paddy369/velotrack/services/core/internal/telemetryclient"
	"github.com/Paddy369/velotrack/services/core/internal/tracing"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := tracing.Init(ctx, "velotrack-core", cfg.OTLPEndpoint)
	if err != nil {
		log.Warn("failed initializing tracing, continuing without traces", "error", err)
	} else {
		defer func() { _ = shutdownTracing(context.Background()) }()
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed creating postgres pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := waitForDB(ctx, pool); err != nil {
		log.Error("database unreachable", "error", err)
		os.Exit(1)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Error("failed running migrations", "error", err)
		os.Exit(1)
	}

	store, err := waitForMinIO(ctx, cfg)
	if err != nil {
		log.Error("failed initializing MinIO storage", "error", err)
		os.Exit(1)
	}

	telemetryClient, err := telemetryclient.Dial(cfg.TelemetryGRPCAddr, grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	if err != nil {
		log.Error("failed dialing telemetry service", "addr", cfg.TelemetryGRPCAddr, "error", err)
		os.Exit(1)
	}
	defer telemetryClient.Close()

	queries := db.New(pool)
	apiServer := httpapi.NewServer(log, queries, store, telemetryClient)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           otelhttp.NewHandler(apiServer.Handler(), "core-http"),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("core HTTP server starting", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server error", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down core HTTP server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	log.Info("core HTTP server stopped")
}

func waitForDB(ctx context.Context, pool *pgxpool.Pool) error {
	var err error
	for attempt := 0; attempt < 15; attempt++ {
		if err = pool.Ping(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return err
}

func waitForMinIO(ctx context.Context, cfg config.Config) (*storage.MinIOStore, error) {
	var (
		store *storage.MinIOStore
		err   error
	)
	for attempt := 0; attempt < 15; attempt++ {
		store, err = storage.NewMinIO(ctx, cfg.S3Endpoint, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Bucket, cfg.S3UseSSL)
		if err == nil {
			return store, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, err
}
