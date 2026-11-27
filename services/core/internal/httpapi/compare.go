package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	telemetryv1 "github.com/Paddy369/velotrack/gen/go/telemetry/v1"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type compareRequest struct {
	BaseRideID   string `json:"base_ride_id"`
	TargetRideID string `json:"target_ride_id"`
}

type splitDeltaDTO struct {
	KmIndex            int32   `json:"km_index"`
	BaseDurationSec    int64   `json:"base_duration_sec"`
	TargetDurationSec  int64   `json:"target_duration_sec"`
	DeltaSec           int64   `json:"delta_sec"`
	CumulativeDeltaSec int64   `json:"cumulative_delta_sec"`
	SpeedDiffKmh       float64 `json:"speed_diff_kmh"`
}

type compareResponse struct {
	BaseRide           rideDetailResponse `json:"base_ride"`
	TargetRide         rideDetailResponse `json:"target_ride"`
	DistanceDiffKm     float64            `json:"distance_diff_km"`
	MovingTimeDiffSec  int64              `json:"moving_time_diff_sec"`
	AvgSpeedDiffKmh    float64            `json:"avg_speed_diff_kmh"`
	ElevationGainDiffM float64            `json:"elevation_gain_diff_m"`
	FasterRideID       string             `json:"faster_ride_id"`
	SplitDeltas        []splitDeltaDTO    `json:"split_deltas"`
}

func (s *Server) handleCompareRides(w http.ResponseWriter, r *http.Request) {
	var req compareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	baseID, err := uuid.Parse(req.BaseRideID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid base_ride_id")
		return
	}
	targetID, err := uuid.Parse(req.TargetRideID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid target_ride_id")
		return
	}

	baseRide, err := s.repo.GetRide(r.Context(), baseID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "base ride not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load base ride")
		return
	}

	targetRide, err := s.repo.GetRide(r.Context(), targetID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "target ride not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load target ride")
		return
	}

	pbResp, err := s.telemetry.CompareRides(r.Context(), RequestIDFromContext(r.Context()), &telemetryv1.CompareRequest{
		BaseRideId:          baseRide.ID.String(),
		TargetRideId:        targetRide.ID.String(),
		BaseDistanceKm:      baseRide.DistanceKm,
		TargetDistanceKm:    targetRide.DistanceKm,
		BaseMovingTimeSec:   baseRide.MovingTimeSec,
		TargetMovingTimeSec: targetRide.MovingTimeSec,
		BaseAvgSpeedKmh:     baseRide.AvgSpeedKmh,
		TargetAvgSpeedKmh:   targetRide.AvgSpeedKmh,
		BaseElevationGainM:  baseRide.ElevationGainM,
		TargetElevationGainM: targetRide.ElevationGainM,
		BaseSplits:          unmarshalSplitsToPB(baseRide.KmSplits),
		TargetSplits:        unmarshalSplitsToPB(targetRide.KmSplits),
	})
	if err != nil {
		s.log.Error("compare rides rpc failed", "request_id", RequestIDFromContext(r.Context()), "error", err)
		writeError(w, http.StatusBadGateway, "failed to compare rides")
		return
	}

	deltas := make([]splitDeltaDTO, len(pbResp.GetSplitDeltas()))
	for i, d := range pbResp.GetSplitDeltas() {
		deltas[i] = splitDeltaDTO{
			KmIndex:            d.GetKmIndex(),
			BaseDurationSec:    d.GetBaseDurationSec(),
			TargetDurationSec:  d.GetTargetDurationSec(),
			DeltaSec:           d.GetDeltaSec(),
			CumulativeDeltaSec: d.GetCumulativeDeltaSec(),
			SpeedDiffKmh:       d.GetSpeedDiffKmh(),
		}
	}

	writeJSON(w, http.StatusOK, compareResponse{
		BaseRide:           toRideDetailResponse(baseRide),
		TargetRide:         toRideDetailResponse(targetRide),
		DistanceDiffKm:     pbResp.GetDistanceDiffKm(),
		MovingTimeDiffSec:  pbResp.GetMovingTimeDiffSec(),
		AvgSpeedDiffKmh:    pbResp.GetAvgSpeedDiffKmh(),
		ElevationGainDiffM: pbResp.GetElevationGainDiffM(),
		FasterRideID:       pbResp.GetFasterRideId(),
		SplitDeltas:        deltas,
	})
}

func unmarshalSplitsToPB(raw []byte) []*telemetryv1.Split {
	var dtos []splitDTO
	if err := json.Unmarshal(raw, &dtos); err != nil {
		return nil
	}
	out := make([]*telemetryv1.Split, len(dtos))
	for i, d := range dtos {
		out[i] = &telemetryv1.Split{
			KmIndex:        d.KmIndex,
			DistanceKm:     d.DistanceKm,
			DurationSec:    d.DurationSec,
			AvgSpeedKmh:    d.AvgSpeedKmh,
			ElevationDiffM: d.ElevationDiffM,
		}
	}
	return out
}
