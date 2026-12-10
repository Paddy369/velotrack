package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/core/internal/db"
	"github.com/Paddy369/velotrack/services/core/internal/gpx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type memRepo struct {
	rides map[uuid.UUID]db.Ride
	bikes map[uuid.UUID]db.Bike
	comps map[uuid.UUID]db.BikeComponent
}

func newMemRepo() *memRepo {
	return &memRepo{
		rides: make(map[uuid.UUID]db.Ride),
		bikes: make(map[uuid.UUID]db.Bike),
		comps: make(map[uuid.UUID]db.BikeComponent),
	}
}

func (m *memRepo) CreateRide(_ context.Context, arg db.CreateRideParams) (db.Ride, error) {
	r := db.Ride{
		ID:              arg.ID,
		Title:           arg.Title,
		Description:     arg.Description,
		ActivityType:    arg.ActivityType,
		DeviceName:      arg.DeviceName,
		BikeID:          arg.BikeID,
		StartedAt:       arg.StartedAt,
		GpxObjectKey:    arg.GpxObjectKey,
		DistanceKm:      arg.DistanceKm,
		MovingTimeSec:   arg.MovingTimeSec,
		ElapsedTimeSec:  arg.ElapsedTimeSec,
		ElevationGainM:  arg.ElevationGainM,
		ElevationLossM:  arg.ElevationLossM,
		AvgSpeedKmh:     arg.AvgSpeedKmh,
		MaxSpeedKmh:     arg.MaxSpeedKmh,
		KmSplits:        arg.KmSplits,
		SimplifiedRoute: arg.SimplifiedRoute,
		Climbs:          arg.Climbs,
		SensorSummary:   arg.SensorSummary,
	}
	m.rides[r.ID] = r
	return r, nil
}

func (m *memRepo) GetRide(_ context.Context, id uuid.UUID) (db.Ride, error) {
	r, ok := m.rides[id]
	if !ok {
		return db.Ride{}, pgx.ErrNoRows
	}
	return r, nil
}

func (m *memRepo) ListRides(_ context.Context, _ db.ListRidesParams) ([]db.ListRidesRow, error) {
	out := make([]db.ListRidesRow, 0, len(m.rides))
	for _, r := range m.rides {
		out = append(out, db.ListRidesRow{
			ID:             r.ID,
			Title:          r.Title,
			ActivityType:   r.ActivityType,
			DistanceKm:     r.DistanceKm,
			MovingTimeSec:  r.MovingTimeSec,
			ElevationGainM: r.ElevationGainM,
			AvgSpeedKmh:    r.AvgSpeedKmh,
		})
	}
	return out, nil
}

func (m *memRepo) DeleteRide(_ context.Context, id uuid.UUID) error {
	delete(m.rides, id)
	return nil
}

func (m *memRepo) ListHeatmapRoutes(_ context.Context, _ pgtype.Text) ([]db.ListHeatmapRoutesRow, error) {
	out := make([]db.ListHeatmapRoutesRow, 0, len(m.rides))
	for _, r := range m.rides {
		out = append(out, db.ListHeatmapRoutesRow{
			ID:              r.ID,
			Title:           r.Title,
			ActivityType:    r.ActivityType,
			StartedAt:       r.StartedAt,
			DistanceKm:      r.DistanceKm,
			SimplifiedRoute: r.SimplifiedRoute,
		})
	}
	return out, nil
}

func (m *memRepo) CreateBike(_ context.Context, arg db.CreateBikeParams) (db.Bike, error) {
	b := db.Bike{ID: arg.ID, Name: arg.Name, Brand: arg.Brand, Model: arg.Model, BikeType: arg.BikeType, WeightKg: arg.WeightKg}
	m.bikes[b.ID] = b
	return b, nil
}

func (m *memRepo) ListBikes(_ context.Context) ([]db.Bike, error) {
	out := make([]db.Bike, 0, len(m.bikes))
	for _, b := range m.bikes {
		out = append(out, b)
	}
	return out, nil
}

func (m *memRepo) DeleteBike(_ context.Context, id uuid.UUID) error {
	delete(m.bikes, id)
	return nil
}

func (m *memRepo) AdjustBikeDistance(_ context.Context, arg db.AdjustBikeDistanceParams) error {
	if b, ok := m.bikes[arg.ID]; ok {
		b.TotalDistanceKm += arg.TotalDistanceKm
		if b.TotalDistanceKm < 0 {
			b.TotalDistanceKm = 0
		}
		m.bikes[arg.ID] = b
	}
	return nil
}

func (m *memRepo) CreateBikeComponent(_ context.Context, arg db.CreateBikeComponentParams) (db.BikeComponent, error) {
	c := db.BikeComponent{
		ID:            arg.ID,
		BikeID:        arg.BikeID,
		Name:          arg.Name,
		ComponentType: arg.ComponentType,
		DistanceKm:    arg.DistanceKm,
		MaxDistanceKm: arg.MaxDistanceKm,
	}
	m.comps[c.ID] = c
	return c, nil
}

func (m *memRepo) ListAllBikeComponents(_ context.Context) ([]db.BikeComponent, error) {
	out := make([]db.BikeComponent, 0, len(m.comps))
	for _, c := range m.comps {
		out = append(out, c)
	}
	return out, nil
}

func (m *memRepo) AdjustBikeComponentsDistance(_ context.Context, arg db.AdjustBikeComponentsDistanceParams) error {
	for id, c := range m.comps {
		if c.BikeID == arg.BikeID {
			c.DistanceKm += arg.DistanceKm
			if c.DistanceKm < 0 {
				c.DistanceKm = 0
			}
			m.comps[id] = c
		}
	}
	return nil
}

func (m *memRepo) ResetBikeComponent(_ context.Context, arg db.ResetBikeComponentParams) (db.BikeComponent, error) {
	c, ok := m.comps[arg.ID]
	if !ok || c.BikeID != arg.BikeID {
		return db.BikeComponent{}, pgx.ErrNoRows
	}
	c.DistanceKm = 0
	m.comps[arg.ID] = c
	return c, nil
}

func (m *memRepo) DeleteBikeComponent(_ context.Context, arg db.DeleteBikeComponentParams) error {
	delete(m.comps, arg.ID)
	return nil
}

type memStore struct {
	files map[string][]byte
}

func (s *memStore) PutGPX(_ context.Context, key string, data []byte) error {
	s.files[key] = append([]byte(nil), data...)
	return nil
}

func (s *memStore) GetGPX(_ context.Context, key string) ([]byte, error) {
	return s.files[key], nil
}

func (s *memStore) DeleteGPX(_ context.Context, key string) error {
	delete(s.files, key)
	return nil
}

type stubTelemetry struct{}

func (stubTelemetry) AnalyzeTrack(_ context.Context, _ string, pts []gpx.TrackPoint) (*telemetryv1.RideAnalysis, error) {
	return &telemetryv1.RideAnalysis{
		DistanceKm:     6.25,
		MovingTimeSec:  900,
		ElapsedTimeSec: 945,
		ElevationGainM: 72.5,
		AvgSpeedKmh:    25.0,
		MaxSpeedKmh:    39.4,
		SimplifiedRoute: []*telemetryv1.GeoPoint{
			{Latitude: pts[0].Lat, Longitude: pts[0].Lon, ElevationM: pts[0].Elevation},
		},
	}, nil
}

func (stubTelemetry) CompareRides(_ context.Context, _ string, req *telemetryv1.CompareRequest) (*telemetryv1.CompareResult, error) {
	return &telemetryv1.CompareResult{
		DistanceDiffKm:    req.GetTargetDistanceKm() - req.GetBaseDistanceKm(),
		MovingTimeDiffSec: req.GetTargetMovingTimeSec() - req.GetBaseMovingTimeSec(),
		FasterRideId:      req.GetTargetRideId(),
	}, nil
}

func TestUploadRideAndTrackBikeWear(t *testing.T) {
	repo := newMemRepo()
	store := &memStore{files: map[string][]byte{}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := NewServer(logger, repo, store, stubTelemetry{})
	handler := srv.Handler()

	// Create a bike first
	bikeBody := bytes.NewBufferString(`{"name":"Canyon Grail","brand":"Canyon","bike_type":"gravel","weight_kg":9.1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bikes", bikeBody)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create bike status = %d, want 201", rec.Code)
	}
	var bike bikeResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &bike)

	// Upload sample OnePlus Watch GPX linked to the bike
	gpxBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "oneplus_watch_ride.gpx"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "oneplus_watch_ride.gpx")
	_, _ = fw.Write(gpxBytes)
	_ = mw.WriteField("bike_id", bike.ID.String())
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/rides", &buf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRec := httptest.NewRecorder()
	handler.ServeHTTP(upRec, upReq)

	if upRec.Code != http.StatusCreated {
		t.Fatalf("upload ride status = %d, body=%s", upRec.Code, upRec.Body.String())
	}
	if upRec.Header().Get("X-Request-ID") == "" {
		t.Fatalf("expected X-Request-ID response header")
	}

	var created rideDetailResponse
	_ = json.Unmarshal(upRec.Body.Bytes(), &created)
	if created.DistanceKm != 6.25 {
		t.Fatalf("DistanceKm = %.2f, want 6.25", created.DistanceKm)
	}

	// Verify bike distance and default components were incremented
	if repo.bikes[bike.ID].TotalDistanceKm != 6.25 {
		t.Fatalf("bike distance = %.2f, want 6.25", repo.bikes[bike.ID].TotalDistanceKm)
	}
	for _, c := range repo.comps {
		if c.BikeID == bike.ID && c.DistanceKm != 6.25 {
			t.Fatalf("component %s distance = %.2f, want 6.25", c.Name, c.DistanceKm)
		}
	}

	// Deleting the ride should roll back bike distance and remove GPX object
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/rides/"+created.ID.String(), nil)
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete ride status = %d, want 204", delRec.Code)
	}
	if repo.bikes[bike.ID].TotalDistanceKm != 0 {
		t.Fatalf("bike distance after delete = %.2f, want 0", repo.bikes[bike.ID].TotalDistanceKm)
	}
	if len(store.files) != 0 {
		t.Fatalf("expected GPX object removed from storage")
	}
}
