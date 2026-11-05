package metrics

import (
	"math"
	"testing"
)

func TestDetectClimbs(t *testing.T) {
	// 500m flat -> 1200m at 6% -> 600m descent
	var dists []float64
	var eles []float64
	d := 0.0
	e := 500.0

	for i := 0; i < 25; i++ {
		dists = append(dists, d)
		eles = append(eles, e)
		d += 20
	}
	for i := 0; i < 60; i++ {
		dists = append(dists, d)
		eles = append(eles, e)
		d += 20
		e += 1.2 // 6%
	}
	for i := 0; i < 30; i++ {
		dists = append(dists, d)
		eles = append(eles, e)
		d += 20
		e -= 1.5
	}

	grades := ComputeGrades(dists, eles)
	climbs := DetectClimbs(dists, eles, grades)

	if len(climbs) != 1 {
		t.Fatalf("len(climbs) = %d, want 1", len(climbs))
	}
	c := climbs[0]
	if c.LengthM < 1000 || c.LengthM > 1350 {
		t.Fatalf("climb LengthM = %.0f, want ~1200", c.LengthM)
	}
	if math.Abs(c.AvgGradePct-6.0) > 0.8 {
		t.Fatalf("climb AvgGradePct = %.1f, want ~6.0", c.AvgGradePct)
	}
	if c.Category == "" {
		t.Fatalf("expected non-empty climb category")
	}
}

func TestDetectClimbsIgnoresShortBump(t *testing.T) {
	// 250m bump at 7% should not qualify (min 500m)
	var dists, eles []float64
	d, e := 0.0, 400.0
	for i := 0; i < 12; i++ {
		dists = append(dists, d)
		eles = append(eles, e)
		d += 20
		e += 1.4
	}
	for i := 0; i < 15; i++ {
		dists = append(dists, d)
		eles = append(eles, e)
		d += 20
	}

	grades := ComputeGrades(dists, eles)
	climbs := DetectClimbs(dists, eles, grades)
	if len(climbs) != 0 {
		t.Fatalf("expected 0 climbs for short bump, got %d", len(climbs))
	}
}
