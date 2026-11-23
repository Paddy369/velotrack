package metrics

import "testing"

func TestComputeSensors(t *testing.T) {
	pts := []Point{
		{Timestamp: 1000, HeartRate: 110, Cadence: 80, Power: 120},
		{Timestamp: 1010, HeartRate: 130, Cadence: 85, Power: 180},
		{Timestamp: 1020, HeartRate: 155, Cadence: 90, Power: 240},
		{Timestamp: 1030, HeartRate: 175, Cadence: 95, Power: 300},
	}

	got := ComputeSensors(pts)
	if got.MaxHeartRateBpm != 175 {
		t.Fatalf("MaxHeartRateBpm = %d, want 175", got.MaxHeartRateBpm)
	}
	if got.AvgHeartRateBpm != 142 {
		t.Fatalf("AvgHeartRateBpm = %d, want 142", got.AvgHeartRateBpm)
	}
	if got.AvgCadenceRpm != 87 {
		t.Fatalf("AvgCadenceRpm = %d, want 87", got.AvgCadenceRpm)
	}
	if got.MaxPowerWatts != 300 {
		t.Fatalf("MaxPowerWatts = %d, want 300", got.MaxPowerWatts)
	}
	if len(got.HRZones) != 5 || len(got.PowerZones) != 5 {
		t.Fatalf("expected 5 HR and 5 power zones, got %d / %d", len(got.HRZones), len(got.PowerZones))
	}
}

func TestComputeSensorsHandlesMissingExtensions(t *testing.T) {
	pts := []Point{
		{Timestamp: 1000, HeartRate: 145},
		{Timestamp: 1005, HeartRate: 150},
	}
	got := ComputeSensors(pts)
	if len(got.HRZones) != 5 {
		t.Fatalf("expected HR zones for Wear OS HR-only track")
	}
	if len(got.PowerZones) != 0 || got.AvgPowerWatts != 0 {
		t.Fatalf("expected empty power summary when no power meter data present")
	}
}
