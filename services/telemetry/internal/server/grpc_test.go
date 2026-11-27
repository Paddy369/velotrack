package server

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func setupTestClient(t *testing.T) telemetryv1.TelemetryServiceClient {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	telemetryv1.RegisterTelemetryServiceServer(srv, New(logger))

	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.GracefulStop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial bufconn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return telemetryv1.NewTelemetryServiceClient(conn)
}

func TestAnalyzeTrackStream(t *testing.T) {
	client := setupTestClient(t)

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs(RequestIDHeader, "test-req-1"))
	stream, err := client.AnalyzeTrack(ctx)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}

	for i := 0; i < 120; i++ {
		err := stream.Send(&telemetryv1.TrackPoint{
			Latitude:      48.10 + float64(i)*0.0001,
			Longitude:     11.55,
			ElevationM:    500 + float64(i)*0.15,
			TimestampUnix: 1728000000 + int64(i*2),
		})
		if err != nil {
			t.Fatalf("send point %d: %v", i, err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		t.Fatalf("close stream: %v", err)
	}
	if resp.GetDistanceKm() <= 1.0 {
		t.Fatalf("expected distance > 1km, got %.3f", resp.GetDistanceKm())
	}
	if len(resp.GetKmSplits()) < 1 {
		t.Fatalf("expected at least 1 split, got %d", len(resp.GetKmSplits()))
	}
}

func TestAnalyzeTrackRejectsTooFewPoints(t *testing.T) {
	client := setupTestClient(t)

	stream, err := client.AnalyzeTrack(context.Background())
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	_ = stream.Send(&telemetryv1.TrackPoint{Latitude: 48.1, Longitude: 11.5, TimestampUnix: 100})

	_, err = stream.CloseAndRecv()
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("got code %v, want InvalidArgument", status.Code(err))
	}
}

func TestCompareRidesUnary(t *testing.T) {
	client := setupTestClient(t)

	resp, err := client.CompareRides(context.Background(), &telemetryv1.CompareRequest{
		BaseRideId:        "r1",
		TargetRideId:      "r2",
		BaseDistanceKm:    10.0,
		TargetDistanceKm:  10.0,
		BaseMovingTimeSec: 1200,
		TargetMovingTimeSec: 1140,
		BaseAvgSpeedKmh:   30.0,
		TargetAvgSpeedKmh: 31.6,
		BaseSplits: []*telemetryv1.Split{
			{KmIndex: 1, DurationSec: 120, AvgSpeedKmh: 30.0},
		},
		TargetSplits: []*telemetryv1.Split{
			{KmIndex: 1, DurationSec: 114, AvgSpeedKmh: 31.6},
		},
	})
	if err != nil {
		t.Fatalf("CompareRides() error: %v", err)
	}
	if resp.GetFasterRideId() != "r2" {
		t.Fatalf("FasterRideId = %q, want r2", resp.GetFasterRideId())
	}
	if len(resp.GetSplitDeltas()) != 1 || resp.GetSplitDeltas()[0].GetDeltaSec() != -6 {
		t.Fatalf("unexpected split deltas: %+v", resp.GetSplitDeltas())
	}
}
