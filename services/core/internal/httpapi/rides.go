package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/Paddy369/velotrack/services/core/internal/db"
	"github.com/Paddy369/velotrack/services/core/internal/gpx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const maxUploadBytes = 25 << 20 // 25 MiB

type splitDTO struct {
	KmIndex        int32   `json:"km_index"`
	DistanceKm     float64 `json:"distance_km"`
	DurationSec    int64   `json:"duration_sec"`
	AvgSpeedKmh    float64 `json:"avg_speed_kmh"`
	ElevationDiffM float64 `json:"elevation_diff_m"`
}

type geoPointDTO struct {
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	ElevationM float64 `json:"elevation_m"`
	DistanceKm float64 `json:"distance_km"`
	GradePct   float64 `json:"grade_pct"`
	SpeedKmh   float64 `json:"speed_kmh"`
}

type climbDTO struct {
	Index          int32   `json:"index"`
	StartKm        float64 `json:"start_km"`
	EndKm          float64 `json:"end_km"`
	LengthM        float64 `json:"length_m"`
	ElevationGainM float64 `json:"elevation_gain_m"`
	AvgGradePct    float64 `json:"avg_grade_pct"`
	MaxGradePct    float64 `json:"max_grade_pct"`
	Category       string  `json:"category"`
}

type rideDetailResponse struct {
	ID              uuid.UUID       `json:"id"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	ActivityType    string          `json:"activity_type"`
	DeviceName      string          `json:"device_name"`
	BikeID          *uuid.UUID      `json:"bike_id,omitempty"`
	StartedAt       time.Time       `json:"started_at"`
	DistanceKm      float64         `json:"distance_km"`
	MovingTimeSec   int64           `json:"moving_time_sec"`
	ElapsedTimeSec  int64           `json:"elapsed_time_sec"`
	ElevationGainM  float64         `json:"elevation_gain_m"`
	ElevationLossM  float64         `json:"elevation_loss_m"`
	AvgSpeedKmh     float64         `json:"avg_speed_kmh"`
	MaxSpeedKmh     float64         `json:"max_speed_kmh"`
	KmSplits        json.RawMessage `json:"km_splits"`
	SimplifiedRoute json.RawMessage `json:"simplified_route"`
	Climbs          json.RawMessage `json:"climbs"`
	CreatedAt       time.Time       `json:"created_at"`
}

func (s *Server) handleUploadRide(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart upload")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing gpx file field")
		return
	}
	defer file.Close()

	rawGPX, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed reading upload")
		return
	}

	track, err := gpx.Parse(bytes.NewReader(rawGPX))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("invalid GPX file: %v", err))
		return
	}

	rideID := uuid.New()
	objectKey := fmt.Sprintf("rides/%s.gpx", rideID.String())
	if err := s.store.PutGPX(r.Context(), objectKey, rawGPX); err != nil {
		s.log.Error("failed storing raw gpx", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to store GPX file")
		return
	}

	analysis, err := s.telemetry.AnalyzeTrack(r.Context(), RequestIDFromContext(r.Context()), track.Points)
	if err != nil {
		_ = s.store.DeleteGPX(r.Context(), objectKey)
		s.log.Error("telemetry analysis failed", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusBadGateway, "failed to analyze GPX track")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = track.Name
	}
	if title == "" {
		title = strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	}

	activityType := strings.TrimSpace(r.FormValue("activity_type"))
	if activityType == "" {
		activityType = track.ActivityType
	}

	var bikeUUID pgtype.UUID
	var parsedBikeID uuid.UUID
	if rawBikeID := strings.TrimSpace(r.FormValue("bike_id")); rawBikeID != "" {
		uid, err := uuid.Parse(rawBikeID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid bike_id")
			return
		}
		parsedBikeID = uid
		bikeUUID = pgtype.UUID{Bytes: uid, Valid: true}
	}

	splitsJSON, routeJSON, climbsJSON := marshalAnalysisJSON(analysis)

	ride, err := s.repo.CreateRide(r.Context(), db.CreateRideParams{
		ID:              rideID,
		Title:           title,
		Description:     strings.TrimSpace(r.FormValue("description")),
		ActivityType:    activityType,
		DeviceName:      track.Creator,
		BikeID:          bikeUUID,
		StartedAt:       track.StartedAt,
		GpxObjectKey:    objectKey,
		DistanceKm:      analysis.GetDistanceKm(),
		MovingTimeSec:   analysis.GetMovingTimeSec(),
		ElapsedTimeSec:  analysis.GetElapsedTimeSec(),
		ElevationGainM:  analysis.GetElevationGainM(),
		ElevationLossM:  analysis.GetElevationLossM(),
		AvgSpeedKmh:     analysis.GetAvgSpeedKmh(),
		MaxSpeedKmh:     analysis.GetMaxSpeedKmh(),
		KmSplits:        splitsJSON,
		SimplifiedRoute: routeJSON,
		Climbs:          climbsJSON,
	})
	if err != nil {
		_ = s.store.DeleteGPX(r.Context(), objectKey)
		s.log.Error("failed saving ride", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to save ride")
		return
	}

	if bikeUUID.Valid && analysis.GetDistanceKm() > 0 {
		_ = s.repo.AdjustBikeDistance(r.Context(), db.AdjustBikeDistanceParams{
			ID:              parsedBikeID,
			TotalDistanceKm: analysis.GetDistanceKm(),
		})
		_ = s.repo.AdjustBikeComponentsDistance(r.Context(), db.AdjustBikeComponentsDistanceParams{
			BikeID:     parsedBikeID,
			DistanceKm: analysis.GetDistanceKm(),
		})
	}

	writeJSON(w, http.StatusCreated, toRideDetailResponse(ride))
}

func (s *Server) handleListRides(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := int32(50)
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = int32(v)
	}
	offset := int32(0)
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = int32(v)
	}

	params := db.ListRidesParams{
		Limit:  limit,
		Offset: offset,
	}
	if at := strings.TrimSpace(q.Get("activity_type")); at != "" {
		params.ActivityType = pgtype.Text{String: at, Valid: true}
	}
	if md := strings.TrimSpace(q.Get("min_distance_km")); md != "" {
		if f, err := strconv.ParseFloat(md, 64); err == nil && f >= 0 {
			params.MinDistanceKm = pgtype.Float8{Float64: f, Valid: true}
		}
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		params.Search = pgtype.Text{String: search, Valid: true}
	}
	if rawBikeID := strings.TrimSpace(q.Get("bike_id")); rawBikeID != "" {
		if uid, err := uuid.Parse(rawBikeID); err == nil {
			params.BikeID = pgtype.UUID{Bytes: uid, Valid: true}
		}
	}

	rides, err := s.repo.ListRides(r.Context(), params)
	if err != nil {
		s.log.Error("failed listing rides", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list rides")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rides": rides})
}

func (s *Server) handleGetRide(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ride id")
		return
	}

	ride, err := s.repo.GetRide(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "ride not found")
		return
	}
	if err != nil {
		s.log.Error("failed fetching ride", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load ride")
		return
	}

	writeJSON(w, http.StatusOK, toRideDetailResponse(ride))
}

func (s *Server) handleDeleteRide(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ride id")
		return
	}

	ride, err := s.repo.GetRide(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "ride not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load ride")
		return
	}

	if err := s.repo.DeleteRide(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete ride")
		return
	}
	if ride.BikeID.Valid && ride.DistanceKm > 0 {
		bikeUUID := uuid.UUID(ride.BikeID.Bytes)
		_ = s.repo.AdjustBikeDistance(r.Context(), db.AdjustBikeDistanceParams{
			ID:              bikeUUID,
			TotalDistanceKm: -ride.DistanceKm,
		})
		_ = s.repo.AdjustBikeComponentsDistance(r.Context(), db.AdjustBikeComponentsDistanceParams{
			BikeID:     bikeUUID,
			DistanceKm: -ride.DistanceKm,
		})
	}
	_ = s.store.DeleteGPX(r.Context(), ride.GpxObjectKey)

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDownloadGPX(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ride id")
		return
	}

	ride, err := s.repo.GetRide(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "ride not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load ride")
		return
	}

	data, err := s.store.GetGPX(r.Context(), ride.GpxObjectKey)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read GPX object")
		return
	}

	w.Header().Set("Content-Type", "application/gpx+xml")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", ride.ID.String()+".gpx"))
	_, _ = w.Write(data)
}

func marshalAnalysisJSON(a *telemetryv1.RideAnalysis) ([]byte, []byte, []byte) {
	splits := make([]splitDTO, len(a.GetKmSplits()))
	for i, sp := range a.GetKmSplits() {
		splits[i] = splitDTO{
			KmIndex:        sp.GetKmIndex(),
			DistanceKm:     sp.GetDistanceKm(),
			DurationSec:    sp.GetDurationSec(),
			AvgSpeedKmh:    sp.GetAvgSpeedKmh(),
			ElevationDiffM: sp.GetElevationDiffM(),
		}
	}

	route := make([]geoPointDTO, len(a.GetSimplifiedRoute()))
	for i, pt := range a.GetSimplifiedRoute() {
		route[i] = geoPointDTO{
			Lat:        pt.GetLatitude(),
			Lon:        pt.GetLongitude(),
			ElevationM: pt.GetElevationM(),
			DistanceKm: pt.GetDistanceKm(),
			GradePct:   pt.GetGradePct(),
			SpeedKmh:   pt.GetSpeedKmh(),
		}
	}

	climbs := make([]climbDTO, len(a.GetClimbs()))
	for i, cl := range a.GetClimbs() {
		climbs[i] = climbDTO{
			Index:          cl.GetIndex(),
			StartKm:        cl.GetStartKm(),
			EndKm:          cl.GetEndKm(),
			LengthM:        cl.GetLengthM(),
			ElevationGainM: cl.GetElevationGainM(),
			AvgGradePct:    cl.GetAvgGradePct(),
			MaxGradePct:    cl.GetMaxGradePct(),
			Category:       cl.GetCategory(),
		}
	}

	splitsJSON, _ := json.Marshal(splits)
	routeJSON, _ := json.Marshal(route)
	climbsJSON, _ := json.Marshal(climbs)
	return splitsJSON, routeJSON, climbsJSON
}

func toRideDetailResponse(r db.Ride) rideDetailResponse {
	var bikeID *uuid.UUID
	if r.BikeID.Valid {
		uid := uuid.UUID(r.BikeID.Bytes)
		bikeID = &uid
	}
	return rideDetailResponse{
		ID:              r.ID,
		Title:           r.Title,
		Description:     r.Description,
		ActivityType:    r.ActivityType,
		DeviceName:      r.DeviceName,
		BikeID:          bikeID,
		StartedAt:       r.StartedAt,
		DistanceKm:      r.DistanceKm,
		MovingTimeSec:   r.MovingTimeSec,
		ElapsedTimeSec:  r.ElapsedTimeSec,
		ElevationGainM:  r.ElevationGainM,
		ElevationLossM:  r.ElevationLossM,
		AvgSpeedKmh:     r.AvgSpeedKmh,
		MaxSpeedKmh:     r.MaxSpeedKmh,
		KmSplits:        json.RawMessage(r.KmSplits),
		SimplifiedRoute: json.RawMessage(r.SimplifiedRoute),
		Climbs:          json.RawMessage(r.Climbs),
		CreatedAt:       r.CreatedAt,
	}
}
