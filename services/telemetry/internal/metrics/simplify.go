package metrics

import "math"

// SimplifyRoute reduces a track using Douglas-Peucker, returning the indices of
// kept points so callers can project elevations or distances cleanly.
func SimplifyRoute(points []GeoPoint, epsilonDeg float64) []GeoPoint {
	if len(points) <= 2 || epsilonDeg <= 0 {
		out := make([]GeoPoint, len(points))
		copy(out, points)
		return out
	}

	keep := make([]bool, len(points))
	keep[0] = true
	keep[len(points)-1] = true
	douglasPeucker(points, 0, len(points)-1, epsilonDeg, keep)

	out := make([]GeoPoint, 0, len(points)/4+2)
	for i, ok := range keep {
		if ok {
			out = append(out, points[i])
		}
	}
	return out
}

// SimplifyToTarget iteratively widens epsilon until the track fits under maxPoints.
func SimplifyToTarget(points []GeoPoint, maxPoints int) []GeoPoint {
	if maxPoints < 2 || len(points) <= maxPoints {
		out := make([]GeoPoint, len(points))
		copy(out, points)
		return out
	}

	eps := 0.00004 // ~4m at mid-latitudes
	simplified := points
	for attempt := 0; attempt < 12; attempt++ {
		simplified = SimplifyRoute(points, eps)
		if len(simplified) <= maxPoints {
			return simplified
		}
		eps *= 1.6
	}
	return simplified
}

func douglasPeucker(pts []GeoPoint, start, end int, eps float64, keep []bool) {
	if end <= start+1 {
		return
	}

	maxDist := -1.0
	maxIdx := start

	a := pts[start]
	b := pts[end]
	for i := start + 1; i < end; i++ {
		d := perpDistance(pts[i], a, b)
		if d > maxDist {
			maxDist = d
			maxIdx = i
		}
	}

	if maxDist > eps {
		keep[maxIdx] = true
		douglasPeucker(pts, start, maxIdx, eps, keep)
		douglasPeucker(pts, maxIdx, end, eps, keep)
	}
}

func perpDistance(p, a, b GeoPoint) float64 {
	dx := b.Lon - a.Lon
	dy := b.Lat - a.Lat
	if dx == 0 && dy == 0 {
		return math.Hypot(p.Lon-a.Lon, p.Lat-a.Lat)
	}
	num := math.Abs(dy*p.Lon - dx*p.Lat + b.Lon*a.Lat - b.Lat*a.Lon)
	return num / math.Hypot(dx, dy)
}
