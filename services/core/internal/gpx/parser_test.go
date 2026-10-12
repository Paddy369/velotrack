package gpx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSampleFiles(t *testing.T) {
	tests := []struct {
		file       string
		wantName   string
		wantType   string
		minPoints  int
		wantHR     bool
		wantPower  bool
		wantEleMin float64
	}{
		{
			file:       "morning_loop.gpx",
			wantName:   "Morning Isar Loop",
			wantType:   "cycling",
			minPoints:  180,
			wantHR:     true,
			wantPower:  true,
			wantEleMin: 500,
		},
		{
			file:       "mountain_climb.gpx",
			wantName:   "Tegernsee Foothills Climb",
			wantType:   "cycling",
			minPoints:  200,
			wantHR:     true,
			wantPower:  true,
			wantEleMin: 700,
		},
		{
			file:       "oneplus_watch_ride.gpx",
			wantName:   "English Garden Gravel Spin",
			wantType:   "cycling",
			minPoints:  140,
			wantHR:     true,
			wantPower:  false,
			wantEleMin: 490,
		},
	}

	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			path := filepath.Join("..", "..", "..", "..", "testdata", tc.file)
			f, err := os.Open(path)
			if err != nil {
				t.Fatalf("open %s: %v", path, err)
			}
			defer f.Close()

			trk, err := Parse(f)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if trk.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", trk.Name, tc.wantName)
			}
			if trk.ActivityType != tc.wantType {
				t.Errorf("ActivityType = %q, want %q", trk.ActivityType, tc.wantType)
			}
			if len(trk.Points) < tc.minPoints {
				t.Errorf("len(Points) = %d, want >= %d", len(trk.Points), tc.minPoints)
			}
			if trk.Points[0].Elevation < tc.wantEleMin {
				t.Errorf("first point elevation = %.1f, expected backfill >= %.1f", trk.Points[0].Elevation, tc.wantEleMin)
			}

			var hasHR, hasPower bool
			for _, pt := range trk.Points {
				if pt.HeartRate > 0 {
					hasHR = true
				}
				if pt.Power > 0 {
					hasPower = true
				}
			}
			if hasHR != tc.wantHR {
				t.Errorf("hasHR = %v, want %v", hasHR, tc.wantHR)
			}
			if hasPower != tc.wantPower {
				t.Errorf("hasPower = %v, want %v", hasPower, tc.wantPower)
			}
		})
	}
}

func TestParseRejectsEmptyGPX(t *testing.T) {
	empty := `<?xml version="1.0"?><gpx version="1.1"><trk><name>Empty</name></trk></gpx>`
	_, err := Parse(strings.NewReader(empty))
	if err != ErrNoTrackPoints {
		t.Fatalf("got err %v, want ErrNoTrackPoints", err)
	}
}
