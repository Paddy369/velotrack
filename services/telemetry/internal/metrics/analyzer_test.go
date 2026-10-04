package metrics

import (
	"math"
	"testing"
)

func TestAnalyzeAutoPauseAndSplits(t *testing.T) {
	// Simulate a 2.5km ride at ~27 km/h (7.5 m/s) with a 60s traffic light pause in the middle.
	// 1 degree lat ~= 111195 m -> 7.5m is ~0.00006745 deg.
	const stepLat = 0.00006745
	baseTime := int64(1727600000)

	var pts []Point
	lat := 48.10
	ele := 500.0
	ts := baseTime

	// First 160 seconds moving (~1.2km)
	for i := 0; i <= 160; i++ {
		pts = append(pts, Point{
			Lat:       lat,
			Lon:       11.55,
			Elevation: ele,
			Timestamp: ts,
		})
		lat += stepLat
		ele += 0.2
		ts++
	}

	// 60 seconds stopped at traffic light (same coords)
	for i := 0; i < 60; i++ {
		pts = append(pts, Point{
			Lat:       lat,
			Lon:       11.55,
			Elevation: ele,
			Timestamp: ts,
		})
		ts++
	}

	// Next 175 seconds moving (~1.3km)
	for i := 0; i < 175; i++ {
		lat += stepLat
		ele += 0.2
		pts = append(pts, Point{
			Lat:       lat,
			Lon:       11.55,
			Elevation: ele,
			Timestamp: ts,
		})
		ts++
	}

	res := Analyze(pts)

	if res.DistanceKm < 2.4 || res.DistanceKm > 2.65 {
		t.Fatalf("DistanceKm = %.3f, want ~2.5", res.DistanceKm)
	}
	if res.ElapsedTimeSec-res.MovingTimeSec < 55 {
		t.Fatalf("expected ~60s pause removed: elapsed=%d moving=%d", res.ElapsedTimeSec, res.MovingTimeSec)
	}
	if math.Abs(res.AvgSpeedKmh-27.0) > 1.5 {
		t.Fatalf("AvgSpeedKmh = %.2f, want ~27.0", res.AvgSpeedKmh)
	}
	if len(res.Splits) != 3 {
		t.Fatalf("len(Splits) = %d, want 3 (2 full km + partial)", len(res.Splits))
	}
	if res.ElevationGainM < 60 || res.ElevationGainM > 72 {
		t.Fatalf("ElevationGainM = %.1f, want ~67", res.ElevationGainM)
	}
	if len(res.SimplifiedRoute) < 2 {
		t.Fatalf("expected simplified route points, got %d", len(res.SimplifiedRoute))
	}
}

func TestAnalyzeFiltersGPSSpike(t *testing.T) {
	pts := []Point{
		{Lat: 48.1000, Lon: 11.5000, Elevation: 500, Timestamp: 1000},
		{Lat: 48.1001, Lon: 11.5000, Elevation: 500, Timestamp: 1001},
		{Lat: 48.5000, Lon: 11.9000, Elevation: 500, Timestamp: 1002}, // impossible jump
		{Lat: 48.1002, Lon: 11.5000, Elevation: 500, Timestamp: 1003},
	}

	res := Analyze(pts)
	if res.MaxSpeedKmh > maxPlausibleSpeed {
		t.Fatalf("GPS spike leaked into MaxSpeedKmh: %.2f", res.MaxSpeedKmh)
	}
}
