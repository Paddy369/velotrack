package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/telemetry/internal/config"
	"github.com/Paddy369/velotrack/services/telemetry/internal/server"
	"github.com/Paddy369/velotrack/services/telemetry/internal/tracing"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := tracing.Init(ctx, "velotrack-telemetry", cfg.OTLPEndpoint)
	if err != nil {
		log.Warn("failed initializing tracing, continuing without traces", "error", err)
	} else {
		defer func() { _ = shutdownTracing(context.Background()) }()
	}

	lis, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		log.Error("failed to listen", "addr", cfg.ListenAddr, "error", err)
		os.Exit(1)
	}

	grpcServer := grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler()))
	telemetryv1.RegisterTelemetryServiceServer(grpcServer, server.New(log))

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	reflection.Register(grpcServer)

	go func() {
		log.Info("telemetry gRPC server starting", "addr", cfg.ListenAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Error("gRPC server exited with error", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down telemetry server")
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	grpcServer.GracefulStop()
	log.Info("telemetry server stopped")
}
