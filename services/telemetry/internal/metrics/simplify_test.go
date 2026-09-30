package metrics

import "testing"

func TestSimplifyRoute(t *testing.T) {
	t.Run("straight line collapses to endpoints", func(t *testing.T) {
		pts := make([]GeoPoint, 50)
		for i := range pts {
			pts[i] = GeoPoint{
				Lat: 48.0 + float64(i)*0.001,
				Lon: 11.0 + float64(i)*0.001,
			}
		}

		got := SimplifyRoute(pts, 0.0001)
		if len(got) != 2 {
			t.Fatalf("len(got) = %d, want 2", len(got))
		}
		if got[0].Lat != pts[0].Lat || got[1].Lat != pts[len(pts)-1].Lat {
			t.Fatalf("endpoints were not preserved")
		}
	})

	t.Run("sharp turn is preserved", func(t *testing.T) {
		pts := []GeoPoint{
			{Lat: 48.0, Lon: 11.0},
			{Lat: 48.01, Lon: 11.0},
			{Lat: 48.02, Lon: 11.0},
			{Lat: 48.02, Lon: 11.02},
			{Lat: 48.02, Lon: 11.04},
		}

		got := SimplifyRoute(pts, 0.0005)
		if len(got) != 3 {
			t.Fatalf("len(got) = %d, want 3 (start, corner, end)", len(got))
		}
		if got[1].Lat != 48.02 || got[1].Lon != 11.0 {
			t.Fatalf("corner point mismatch: got %+v", got[1])
		}
	})

	t.Run("simplify to target caps dense route", func(t *testing.T) {
		pts := make([]GeoPoint, 5000)
		for i := range pts {
			offset := 0.0
			if i%50 < 25 {
				offset = float64(i%25) * 0.0001
			} else {
				offset = float64(25-i%25) * 0.0001
			}
			pts[i] = GeoPoint{
				Lat: 48.0 + float64(i)*0.0001,
				Lon: 11.0 + offset,
			}
		}

		got := SimplifyToTarget(pts, 400)
		if len(got) > 400 {
			t.Fatalf("len(got) = %d, expected <= 400", len(got))
		}
		if len(got) < 10 {
			t.Fatalf("len(got) = %d, route over-simplified", len(got))
		}
	})
}
