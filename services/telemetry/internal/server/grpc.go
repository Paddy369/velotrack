package server

import (
	"context"
	"io"
	"log/slog"
	"time"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/telemetry/internal/metrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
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

	_, span := otel.Tracer("velotrack-telemetry").Start(stream.Context(), "metrics.Analyze")
	res := metrics.Analyze(points)
	span.SetAttributes(
		attribute.Int("track.raw_points", len(points)),
		attribute.Int("track.simplified_points", len(res.SimplifiedRoute)),
		attribute.Float64("track.distance_km", res.DistanceKm),
		attribute.Int("track.climbs_count", len(res.Climbs)),
	)
	span.End()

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
			Latitude:     pt.Lat,
			Longitude:    pt.Lon,
			ElevationM:   pt.Elevation,
			DistanceKm:   pt.DistanceKm,
			GradePct:     pt.GradePct,
			SpeedKmh:     pt.SpeedKmh,
			HeartRateBpm: pt.HeartRate,
			CadenceRpm:   pt.Cadence,
			PowerWatts:   pt.Power,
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

	pbSensors := &telemetryv1.SensorSummary{
		AvgHeartRateBpm: res.Sensors.AvgHeartRateBpm,
		MaxHeartRateBpm: res.Sensors.MaxHeartRateBpm,
		AvgCadenceRpm:   res.Sensors.AvgCadenceRpm,
		AvgPowerWatts:   res.Sensors.AvgPowerWatts,
		MaxPowerWatts:   res.Sensors.MaxPowerWatts,
		HrZones:         toPBZones(res.Sensors.HRZones),
		PowerZones:      toPBZones(res.Sensors.PowerZones),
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
		Sensors:         pbSensors,
	})
}

func (s *TelemetryServer) CompareRides(ctx context.Context, req *telemetryv1.CompareRequest) (*telemetryv1.CompareResult, error) {
	reqID := requestIDFromContext(ctx)
	if req.GetBaseRideId() == "" || req.GetTargetRideId() == "" {
		return nil, status.Error(codes.InvalidArgument, "base_ride_id and target_ride_id are required")
	}

	res := metrics.Compare(
		metrics.RideCompareInput{
			RideID:         req.GetBaseRideId(),
			DistanceKm:     req.GetBaseDistanceKm(),
			MovingTimeSec:  req.GetBaseMovingTimeSec(),
			AvgSpeedKmh:    req.GetBaseAvgSpeedKmh(),
			ElevationGainM: req.GetBaseElevationGainM(),
			Splits:         fromPBSplits(req.GetBaseSplits()),
		},
		metrics.RideCompareInput{
			RideID:         req.GetTargetRideId(),
			DistanceKm:     req.GetTargetDistanceKm(),
			MovingTimeSec:  req.GetTargetMovingTimeSec(),
			AvgSpeedKmh:    req.GetTargetAvgSpeedKmh(),
			ElevationGainM: req.GetTargetElevationGainM(),
			Splits:         fromPBSplits(req.GetTargetSplits()),
		},
	)

	deltas := make([]*telemetryv1.SplitDelta, len(res.SplitDeltas))
	for i, d := range res.SplitDeltas {
		deltas[i] = &telemetryv1.SplitDelta{
			KmIndex:            d.KmIndex,
			BaseDurationSec:    d.BaseDurationSec,
			TargetDurationSec:  d.TargetDurationSec,
			DeltaSec:           d.DeltaSec,
			CumulativeDeltaSec: d.CumulativeDeltaSec,
			SpeedDiffKmh:       d.SpeedDiffKmh,
		}
	}

	s.log.Info("compared rides",
		"request_id", reqID,
		"base_ride_id", req.GetBaseRideId(),
		"target_ride_id", req.GetTargetRideId(),
		"splits_compared", len(deltas),
	)

	return &telemetryv1.CompareResult{
		DistanceDiffKm:     res.DistanceDiffKm,
		MovingTimeDiffSec:  res.MovingTimeDiffSec,
		AvgSpeedDiffKmh:    res.AvgSpeedDiffKmh,
		ElevationGainDiffM: res.ElevationGainDiffM,
		FasterRideId:       res.FasterRideID,
		SplitDeltas:        deltas,
	}, nil
}

func fromPBSplits(in []*telemetryv1.Split) []metrics.Split {
	out := make([]metrics.Split, len(in))
	for i, sp := range in {
		out[i] = metrics.Split{
			KmIndex:       sp.GetKmIndex(),
			DistanceKm:    sp.GetDistanceKm(),
			DurationSec:   sp.GetDurationSec(),
			AvgSpeedKmh:   sp.GetAvgSpeedKmh(),
			ElevationDiff: sp.GetElevationDiffM(),
		}
	}
	return out
}

func toPBZones(buckets []metrics.ZoneBucket) []*telemetryv1.ZoneBucket {
	out := make([]*telemetryv1.ZoneBucket, len(buckets))
	for i, b := range buckets {
		out[i] = &telemetryv1.ZoneBucket{
			Label:       b.Label,
			DurationSec: b.DurationSec,
			Percentage:  b.Percentage,
		}
	}
	return out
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
