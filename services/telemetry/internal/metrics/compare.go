package metrics

type RideCompareInput struct {
	RideID         string
	DistanceKm     float64
	MovingTimeSec  int64
	AvgSpeedKmh    float64
	ElevationGainM float64
	Splits         []Split
}

type SplitDelta struct {
	KmIndex            int32
	BaseDurationSec    int64
	TargetDurationSec  int64
	DeltaSec           int64
	CumulativeDeltaSec int64
	SpeedDiffKmh       float64
}

type CompareResult struct {
	DistanceDiffKm     float64
	MovingTimeDiffSec  int64
	AvgSpeedDiffKmh    float64
	ElevationGainDiffM float64
	FasterRideID       string
	SplitDeltas        []SplitDelta
}

// Compare compares a target ride against a base ride kilometer by kilometer.
// Negative delta values mean the target ride was faster than the base ride.
func Compare(base, target RideCompareInput) CompareResult {
	common := len(base.Splits)
	if len(target.Splits) < common {
		common = len(target.Splits)
	}

	deltas := make([]SplitDelta, 0, common)
	var cumDelta int64
	for i := 0; i < common; i++ {
		bs := base.Splits[i]
		ts := target.Splits[i]
		dSec := ts.DurationSec - bs.DurationSec
		cumDelta += dSec
		deltas = append(deltas, SplitDelta{
			KmIndex:            bs.KmIndex,
			BaseDurationSec:    bs.DurationSec,
			TargetDurationSec:  ts.DurationSec,
			DeltaSec:           dSec,
			CumulativeDeltaSec: cumDelta,
			SpeedDiffKmh:       round2(ts.AvgSpeedKmh - bs.AvgSpeedKmh),
		})
	}

	fasterID := base.RideID
	if target.AvgSpeedKmh > base.AvgSpeedKmh {
		fasterID = target.RideID
	}

	return CompareResult{
		DistanceDiffKm:     round3(target.DistanceKm - base.DistanceKm),
		MovingTimeDiffSec:  target.MovingTimeSec - base.MovingTimeSec,
		AvgSpeedDiffKmh:    round2(target.AvgSpeedKmh - base.AvgSpeedKmh),
		ElevationGainDiffM: round1(target.ElevationGainM - base.ElevationGainM),
		FasterRideID:       fasterID,
		SplitDeltas:        deltas,
	}
}
