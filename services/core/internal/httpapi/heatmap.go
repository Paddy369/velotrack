package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type heatmapRouteDTO struct {
	ID           uuid.UUID       `json:"id"`
	Title        string          `json:"title"`
	ActivityType string          `json:"activity_type"`
	StartedAt    time.Time       `json:"started_at"`
	DistanceKm   float64         `json:"distance_km"`
	Points       json.RawMessage `json:"points"`
}

func (s *Server) handleHeatmap(w http.ResponseWriter, r *http.Request) {
	var actType pgtype.Text
	if raw := strings.TrimSpace(r.URL.Query().Get("activity_type")); raw != "" {
		actType = pgtype.Text{String: raw, Valid: true}
	}

	rows, err := s.repo.ListHeatmapRoutes(r.Context(), actType)
	if err != nil {
		s.log.Error("failed loading heatmap routes", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load heatmap")
		return
	}

	routes := make([]heatmapRouteDTO, len(rows))
	for i, row := range rows {
		routes[i] = heatmapRouteDTO{
			ID:           row.ID,
			Title:        row.Title,
			ActivityType: row.ActivityType,
			StartedAt:    row.StartedAt,
			DistanceKm:   row.DistanceKm,
			Points:       json.RawMessage(row.SimplifiedRoute),
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"routes": routes})
}
