package server

import (
	"context"
	"io"
	"log/slog"
	"time"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/telemetry/internal/metrics"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const RequestIDHeader = "x-request-id"

type TelemetryServer struct {
	telemetryv1.UnimplementedTelemetryServiceServer
	log *slog.Logger
}

func New(log *slog.Logger) *TelemetryServer {
	return &TelemetryServer{log: log}
}

func (s *TelemetryServer) AnalyzeTrack(stream grpc.ClientStreamingServer[telemetryv1.TrackPoint, telemetryv1.RideAnalysis]) error {
	start := time.Now()
	reqID := requestIDFromContext(stream.Context())

	points := make([]metrics.Point, 0, 1024)
	for {
		tp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			s.log.Error("failed receiving trackpoint stream", "request_id", reqID, "error", err)
			return status.Errorf(codes.Internal, "receive stream: %v", err)
		}

		points = append(points, metrics.Point{
			Lat:       tp.GetLatitude(),
			Lon:       tp.GetLongitude(),
			Elevation: tp.GetElevationM(),
			Timestamp: tp.GetTimestampUnix(),
			HeartRate: tp.GetHeartRateBpm(),
			Cadence:   tp.GetCadenceRpm(),
			Power:     tp.GetPowerWatts(),
		})
	}

	if len(points) < 2 {
		return status.Error(codes.InvalidArgument, "at least two trackpoints are required")
	}

	res := metrics.Analyze(points)

	pbSplits := make([]*telemetryv1.Split, len(res.Splits))
	for i, sp := range res.Splits {
		pbSplits[i] = &telemetryv1.Split{
			KmIndex:        sp.KmIndex,
			DistanceKm:     sp.DistanceKm,
			DurationSec:    sp.DurationSec,
			AvgSpeedKmh:    sp.AvgSpeedKmh,
			ElevationDiffM: sp.ElevationDiff,
		}
	}

	pbRoute := make([]*telemetryv1.GeoPoint, len(res.SimplifiedRoute))
	for i, pt := range res.SimplifiedRoute {
		pbRoute[i] = &telemetryv1.GeoPoint{
			Latitude:   pt.Lat,
			Longitude:  pt.Lon,
			ElevationM: pt.Elevation,
			DistanceKm: pt.DistanceKm,
			GradePct:   pt.GradePct,
			SpeedKmh:   pt.SpeedKmh,
		}
	}

	pbClimbs := make([]*telemetryv1.Climb, len(res.Climbs))
	for i, cl := range res.Climbs {
		pbClimbs[i] = &telemetryv1.Climb{
			Index:          cl.Index,
			StartKm:        cl.StartKm,
			EndKm:          cl.EndKm,
			LengthM:        cl.LengthM,
			ElevationGainM: cl.ElevationGainM,
			AvgGradePct:    cl.AvgGradePct,
			MaxGradePct:    cl.MaxGradePct,
			Category:       cl.Category,
		}
	}

	s.log.Info("analyzed track",
		"request_id", reqID,
		"raw_points", len(points),
		"simplified_points", len(pbRoute),
		"climbs", len(pbClimbs),
		"distance_km", res.DistanceKm,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return stream.SendAndClose(&telemetryv1.RideAnalysis{
		DistanceKm:      res.DistanceKm,
		MovingTimeSec:   res.MovingTimeSec,
		ElapsedTimeSec:  res.ElapsedTimeSec,
		ElevationGainM:  res.ElevationGainM,
		ElevationLossM:  res.ElevationLossM,
		AvgSpeedKmh:     res.AvgSpeedKmh,
		MaxSpeedKmh:     res.MaxSpeedKmh,
		KmSplits:        pbSplits,
		SimplifiedRoute: pbRoute,
		Climbs:          pbClimbs,
	})
}

func requestIDFromContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get(RequestIDHeader)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
