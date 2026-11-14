package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Paddy369/velotrack/services/core/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type bikeResponse struct {
	ID              uuid.UUID          `json:"id"`
	Name            string             `json:"name"`
	Brand           string             `json:"brand"`
	Model           string             `json:"model"`
	BikeType        string             `json:"bike_type"`
	WeightKg        float64            `json:"weight_kg"`
	TotalDistanceKm float64            `json:"total_distance_km"`
	CreatedAt       time.Time          `json:"created_at"`
	Components      []db.BikeComponent `json:"components"`
}

type createBikeRequest struct {
	Name     string  `json:"name"`
	Brand    string  `json:"brand"`
	Model    string  `json:"model"`
	BikeType string  `json:"bike_type"`
	WeightKg float64 `json:"weight_kg"`
}

type createComponentRequest struct {
	Name          string  `json:"name"`
	ComponentType string  `json:"component_type"`
	DistanceKm    float64 `json:"distance_km"`
	MaxDistanceKm float64 `json:"max_distance_km"`
}

func (s *Server) handleListBikes(w http.ResponseWriter, r *http.Request) {
	bikes, err := s.repo.ListBikes(r.Context())
	if err != nil {
		s.log.Error("failed listing bikes", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list bikes")
		return
	}

	components, err := s.repo.ListAllBikeComponents(r.Context())
	if err != nil {
		s.log.Error("failed listing bike components", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load bike components")
		return
	}

	byBike := make(map[uuid.UUID][]db.BikeComponent, len(bikes))
	for _, c := range components {
		byBike[c.BikeID] = append(byBike[c.BikeID], c)
	}

	resp := make([]bikeResponse, len(bikes))
	for i, b := range bikes {
		comps := byBike[b.ID]
		if comps == nil {
			comps = []db.BikeComponent{}
		}
		resp[i] = bikeResponse{
			ID:              b.ID,
			Name:            b.Name,
			Brand:           b.Brand,
			Model:           b.Model,
			BikeType:        b.BikeType,
			WeightKg:        b.WeightKg,
			TotalDistanceKm: b.TotalDistanceKm,
			CreatedAt:       b.CreatedAt,
			Components:      comps,
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"bikes": resp})
}

func (s *Server) handleCreateBike(w http.ResponseWriter, r *http.Request) {
	var req createBikeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "bike name is required")
		return
	}
	if req.BikeType == "" {
		req.BikeType = "road"
	}

	bike, err := s.repo.CreateBike(r.Context(), db.CreateBikeParams{
		ID:       uuid.New(),
		Name:     req.Name,
		Brand:    strings.TrimSpace(req.Brand),
		Model:    strings.TrimSpace(req.Model),
		BikeType: strings.TrimSpace(req.BikeType),
		WeightKg: req.WeightKg,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create bike")
		return
	}

	// Pre-populate typical wear parts so a new bike immediately tracks wear.
	defaults := []struct {
		name     string
		compType string
		maxKm    float64
	}{
		{"Chain", "chain", 3500},
		{"Tires (Front & Rear)", "tires", 5000},
		{"Brake Pads", "brake_pads", 4000},
	}

	comps := make([]db.BikeComponent, 0, len(defaults))
	for _, d := range defaults {
		c, err := s.repo.CreateBikeComponent(r.Context(), db.CreateBikeComponentParams{
			ID:            uuid.New(),
			BikeID:        bike.ID,
			Name:          d.name,
			ComponentType: d.compType,
			DistanceKm:    0,
			MaxDistanceKm: d.maxKm,
		})
		if err == nil {
			comps = append(comps, c)
		}
	}

	writeJSON(w, http.StatusCreated, bikeResponse{
		ID:              bike.ID,
		Name:            bike.Name,
		Brand:           bike.Brand,
		Model:           bike.Model,
		BikeType:        bike.BikeType,
		WeightKg:        bike.WeightKg,
		TotalDistanceKm: bike.TotalDistanceKm,
		CreatedAt:       bike.CreatedAt,
		Components:      comps,
	})
}

func (s *Server) handleDeleteBike(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid bike id")
		return
	}
	if err := s.repo.DeleteBike(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete bike")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAddBikeComponent(w http.ResponseWriter, r *http.Request) {
	bikeID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid bike id")
		return
	}

	var req createComponentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "component name is required")
		return
	}
	if req.ComponentType == "" {
		req.ComponentType = "other"
	}
	if req.MaxDistanceKm <= 0 {
		req.MaxDistanceKm = 3000
	}

	comp, err := s.repo.CreateBikeComponent(r.Context(), db.CreateBikeComponentParams{
		ID:            uuid.New(),
		BikeID:        bikeID,
		Name:          req.Name,
		ComponentType: req.ComponentType,
		DistanceKm:    req.DistanceKm,
		MaxDistanceKm: req.MaxDistanceKm,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add component")
		return
	}
	writeJSON(w, http.StatusCreated, comp)
}

func (s *Server) handleResetBikeComponent(w http.ResponseWriter, r *http.Request) {
	bikeID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid bike id")
		return
	}
	compID, err := uuid.Parse(r.PathValue("componentId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid component id")
		return
	}

	comp, err := s.repo.ResetBikeComponent(r.Context(), db.ResetBikeComponentParams{
		ID:     compID,
		BikeID: bikeID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "component not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reset component")
		return
	}
	writeJSON(w, http.StatusOK, comp)
}

func (s *Server) handleDeleteBikeComponent(w http.ResponseWriter, r *http.Request) {
	bikeID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid bike id")
		return
	}
	compID, err := uuid.Parse(r.PathValue("componentId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid component id")
		return
	}

	if err := s.repo.DeleteBikeComponent(r.Context(), db.DeleteBikeComponentParams{
		ID:     compID,
		BikeID: bikeID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete component")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
