package metrics

import (
	"math"
	"testing"
)

func TestHaversineMeters(t *testing.T) {
	tests := []struct {
		name      string
		lat1      float64
		lon1      float64
		lat2      float64
		lon2      float64
		wantM     float64
		tolerance float64
	}{
		{
			name:      "identical points",
			lat1:      48.137154,
			lon1:      11.576124,
			lat2:      48.137154,
			lon2:      11.576124,
			wantM:     0,
			tolerance: 0.001,
		},
		{
			name:      "munich marienplatz to english garden approx 1.5km",
			lat1:      48.137154,
			lon1:      11.576124,
			lat2:      48.149500,
			lon2:      11.586500,
			wantM:     1573,
			tolerance: 25,
		},
		{
			name:      "one degree latitude approx 111.19km",
			lat1:      48.0,
			lon1:      11.0,
			lat2:      49.0,
			lon2:      11.0,
			wantM:     111195,
			tolerance: 50,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HaversineMeters(tc.lat1, tc.lon1, tc.lat2, tc.lon2)
			if math.Abs(got-tc.wantM) > tc.tolerance {
				t.Fatalf("HaversineMeters() = %.2f, want %.2f +/- %.2f", got, tc.wantM, tc.tolerance)
			}
		})
	}
}

func TestSegmentSpeedKmh(t *testing.T) {
	tests := []struct {
		name  string
		distM float64
		dt    int64
		want  float64
	}{
		{name: "zero time", distM: 100, dt: 0, want: 0},
		{name: "negative time", distM: 100, dt: -2, want: 0},
		{name: "10m/s is 36km/h", distM: 10, dt: 1, want: 36.0},
		{name: "25km in 1h", distM: 25000, dt: 3600, want: 25.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SegmentSpeedKmh(tc.distM, tc.dt)
			if math.Abs(got-tc.want) > 0.01 {
				t.Fatalf("SegmentSpeedKmh(%v, %v) = %.2f, want %.2f", tc.distM, tc.dt, got, tc.want)
			}
		})
	}
}
