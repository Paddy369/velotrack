package metrics

import (
	"math"
	"testing"
)

func TestSmoothElevations(t *testing.T) {
	raw := []float64{500, 504, 499, 505, 500, 502}
	smoothed := SmoothElevations(raw, 3)

	if len(smoothed) != len(raw) {
		t.Fatalf("len(smoothed) = %d, want %d", len(smoothed), len(raw))
	}
	// Index 2 should be average of 504, 499, 505 = 502.666...
	want := (504.0 + 499.0 + 505.0) / 3.0
	if math.Abs(smoothed[2]-want) > 0.01 {
		t.Fatalf("smoothed[2] = %.2f, want %.2f", smoothed[2], want)
	}
}

func TestComputeElevationGainLoss(t *testing.T) {
	tests := []struct {
		name     string
		profile  []float64
		deadband float64
		wantGain float64
		wantLoss float64
	}{
		{
			name:     "flat noisy track ignored by deadband",
			profile:  []float64{500, 501.2, 499.5, 501.0, 500.3, 499.8},
			deadband: 2.0,
			wantGain: 0,
			wantLoss: 0,
		},
		{
			name:     "steady climb and descent",
			profile:  []float64{500, 510, 525, 550, 540, 520, 500},
			deadband: 2.0,
			wantGain: 50,
			wantLoss: 50,
		},
		{
			name:     "gradual climb accumulates past deadband",
			profile:  []float64{100, 100.8, 101.6, 102.4, 103.2, 104.0, 104.8},
			deadband: 2.0,
			wantGain: 4.8,
			wantLoss: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gain, loss := ComputeElevationGainLoss(tc.profile, tc.deadband)
			if math.Abs(gain-tc.wantGain) > 0.01 || math.Abs(loss-tc.wantLoss) > 0.01 {
				t.Fatalf("got (gain=%.2f, loss=%.2f), want (%.2f, %.2f)", gain, loss, tc.wantGain, tc.wantLoss)
			}
		})
	}
}
