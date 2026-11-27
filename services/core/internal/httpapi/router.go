package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Paddy369/velotrack/services/core/internal/db"
	"github.com/Paddy369/velotrack/services/core/internal/storage"
	"github.com/Paddy369/velotrack/services/core/internal/telemetryclient"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type RideRepository interface {
	CreateRide(ctx context.Context, arg db.CreateRideParams) (db.Ride, error)
	GetRide(ctx context.Context, id uuid.UUID) (db.Ride, error)
	ListRides(ctx context.Context, arg db.ListRidesParams) ([]db.ListRidesRow, error)
	DeleteRide(ctx context.Context, id uuid.UUID) error
	ListHeatmapRoutes(ctx context.Context, activityType pgtype.Text) ([]db.ListHeatmapRoutesRow, error)
	CreateBike(ctx context.Context, arg db.CreateBikeParams) (db.Bike, error)
	ListBikes(ctx context.Context) ([]db.Bike, error)
	DeleteBike(ctx context.Context, id uuid.UUID) error
	AdjustBikeDistance(ctx context.Context, arg db.AdjustBikeDistanceParams) error
	CreateBikeComponent(ctx context.Context, arg db.CreateBikeComponentParams) (db.BikeComponent, error)
	ListAllBikeComponents(ctx context.Context) ([]db.BikeComponent, error)
	AdjustBikeComponentsDistance(ctx context.Context, arg db.AdjustBikeComponentsDistanceParams) error
	ResetBikeComponent(ctx context.Context, arg db.ResetBikeComponentParams) (db.BikeComponent, error)
	DeleteBikeComponent(ctx context.Context, arg db.DeleteBikeComponentParams) error
}

type Server struct {
	log       *slog.Logger
	repo      RideRepository
	store     storage.Store
	telemetry telemetryclient.Analyzer
}

func NewServer(log *slog.Logger, repo RideRepository, store storage.Store, telemetry telemetryclient.Analyzer) *Server {
	return &Server{
		log:       log,
		repo:      repo,
		store:     store,
		telemetry: telemetry,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/v1/rides", s.handleUploadRide)
	mux.HandleFunc("POST /api/v1/rides/compare", s.handleCompareRides)
	mux.HandleFunc("GET /api/v1/rides", s.handleListRides)
	mux.HandleFunc("GET /api/v1/rides/{id}", s.handleGetRide)
	mux.HandleFunc("DELETE /api/v1/rides/{id}", s.handleDeleteRide)
	mux.HandleFunc("GET /api/v1/rides/{id}/gpx", s.handleDownloadGPX)
	mux.HandleFunc("GET /api/v1/heatmap", s.handleHeatmap)

	mux.HandleFunc("GET /api/v1/bikes", s.handleListBikes)
	mux.HandleFunc("POST /api/v1/bikes", s.handleCreateBike)
	mux.HandleFunc("DELETE /api/v1/bikes/{id}", s.handleDeleteBike)
	mux.HandleFunc("POST /api/v1/bikes/{id}/components", s.handleAddBikeComponent)
	mux.HandleFunc("POST /api/v1/bikes/{id}/components/{componentId}/reset", s.handleResetBikeComponent)
	mux.HandleFunc("DELETE /api/v1/bikes/{id}/components/{componentId}", s.handleDeleteBikeComponent)

	return withMiddleware(s.log, mux)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
