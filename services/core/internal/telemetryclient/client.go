package telemetryclient

import (
	"context"
	"fmt"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/core/internal/gpx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const RequestIDHeader = "x-request-id"

type Analyzer interface {
	AnalyzeTrack(ctx context.Context, requestID string, points []gpx.TrackPoint) (*telemetryv1.RideAnalysis, error)
	CompareRides(ctx context.Context, requestID string, req *telemetryv1.CompareRequest) (*telemetryv1.CompareResult, error)
}

type Client struct {
	conn *grpc.ClientConn
	rpc  telemetryv1.TelemetryServiceClient
}

func Dial(addr string, opts ...grpc.DialOption) (*Client, error) {
	dialOpts := append([]grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}, opts...)

	conn, err := grpc.NewClient(addr, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("dial telemetry %s: %w", addr, err)
	}
	return &Client{
		conn: conn,
		rpc:  telemetryv1.NewTelemetryServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) AnalyzeTrack(ctx context.Context, requestID string, points []gpx.TrackPoint) (*telemetryv1.RideAnalysis, error) {
	if requestID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, RequestIDHeader, requestID)
	}

	stream, err := c.rpc.AnalyzeTrack(ctx)
	if err != nil {
		return nil, fmt.Errorf("open AnalyzeTrack stream: %w", err)
	}

	for _, pt := range points {
		err := stream.Send(&telemetryv1.TrackPoint{
			Latitude:      pt.Lat,
			Longitude:     pt.Lon,
			ElevationM:    pt.Elevation,
			TimestampUnix: pt.Time.Unix(),
			HeartRateBpm:  pt.HeartRate,
			CadenceRpm:    pt.Cadence,
			PowerWatts:    pt.Power,
		})
		if err != nil {
			return nil, fmt.Errorf("stream trackpoint: %w", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return nil, fmt.Errorf("receive analysis: %w", err)
	}
	return resp, nil
}

func (c *Client) CompareRides(ctx context.Context, requestID string, req *telemetryv1.CompareRequest) (*telemetryv1.CompareResult, error) {
	if requestID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, RequestIDHeader, requestID)
	}
	resp, err := c.rpc.CompareRides(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("CompareRides rpc: %w", err)
	}
	return resp, nil
}
