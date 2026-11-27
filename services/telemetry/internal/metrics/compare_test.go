package metrics

import "testing"

func TestCompareRides(t *testing.T) {
	base := RideCompareInput{
		RideID:         "ride-a",
		DistanceKm:     20.0,
		MovingTimeSec:  2400,
		AvgSpeedKmh:    30.0,
		ElevationGainM: 180,
		Splits: []Split{
			{KmIndex: 1, DurationSec: 125, AvgSpeedKmh: 28.8},
			{KmIndex: 2, DurationSec: 120, AvgSpeedKmh: 30.0},
			{KmIndex: 3, DurationSec: 115, AvgSpeedKmh: 31.3},
		},
	}
	target := RideCompareInput{
		RideID:         "ride-b",
		DistanceKm:     20.1,
		MovingTimeSec:  2310,
		AvgSpeedKmh:    31.3,
		ElevationGainM: 185,
		Splits: []Split{
			{KmIndex: 1, DurationSec: 120, AvgSpeedKmh: 30.0},
			{KmIndex: 2, DurationSec: 118, AvgSpeedKmh: 30.5},
			{KmIndex: 3, DurationSec: 117, AvgSpeedKmh: 30.8},
		},
	}

	res := Compare(base, target)
	if res.FasterRideID != "ride-b" {
		t.Fatalf("FasterRideID = %q, want ride-b", res.FasterRideID)
	}
	if len(res.SplitDeltas) != 3 {
		t.Fatalf("len(SplitDeltas) = %d, want 3", len(res.SplitDeltas))
	}
	// km1: -5s, km2: -2s (cum -7s), km3: +2s (cum -5s)
	if res.SplitDeltas[2].CumulativeDeltaSec != -5 {
		t.Fatalf("final cumulative delta = %d, want -5", res.SplitDeltas[2].CumulativeDeltaSec)
	}
}
