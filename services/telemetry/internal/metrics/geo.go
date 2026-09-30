package metrics

import "math"

const earthRadiusM = 6371000.0

func HaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := degToRad(lat2 - lat1)
	dLon := degToRad(lon2 - lon1)

	rLat1 := degToRad(lat1)
	rLat2 := degToRad(lat2)

	sinLat := math.Sin(dLat / 2)
	sinLon := math.Sin(dLon / 2)

	a := sinLat*sinLat + math.Cos(rLat1)*math.Cos(rLat2)*sinLon*sinLon
	if a > 1 {
		a = 1
	}
	return 2 * earthRadiusM * math.Asin(math.Sqrt(a))
}

func degToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func SegmentSpeedKmh(distMeters float64, deltaSec int64) float64 {
	if deltaSec <= 0 || distMeters <= 0 {
		return 0
	}
	return (distMeters / float64(deltaSec)) * 3.6
}
