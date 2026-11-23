package metrics

import (
	"math"
	"sync"
)

const (
	autoPauseSpeedKmh   = 2.0
	maxPlausibleSpeed   = 110.0 // discard single-sample GPS jumps
	elevationWindow     = 5
	elevationDeadbandM  = 2.5
	maxSimplifiedPoints = 1000
)

// Analyze computes ride metrics from an ordered slice of GPS trackpoints.
// Independent post-processing stages run concurrently with goroutines.
func Analyze(points []Point) Analysis {
	n := len(points)
	if n == 0 {
		return Analysis{}
	}
	if n == 1 {
		return Analysis{
			SimplifiedRoute: []GeoPoint{{
				Lat:       points[0].Lat,
				Lon:       points[0].Lon,
				Elevation: points[0].Elevation,
			}},
		}
	}

	cumDistM := make([]float64, n)
	segSpeeds := make([]float64, n)
	rawEle := make([]float64, n)
	rawEle[0] = points[0].Elevation

	var movingSec int64
	var maxSpeed float64

	for i := 1; i < n; i++ {
		prev, cur := points[i-1], points[i]
		rawEle[i] = cur.Elevation

		dt := cur.Timestamp - prev.Timestamp
		dist := HaversineMeters(prev.Lat, prev.Lon, cur.Lat, cur.Lon)
		speed := SegmentSpeedKmh(dist, dt)

		// Filter obvious GPS teleports while preserving timeline progression.
		if speed > maxPlausibleSpeed && dt > 0 && dt <= 10 {
			dist = 0
			speed = 0
		}

		cumDistM[i] = cumDistM[i-1] + dist
		segSpeeds[i] = speed

		if dt > 0 && speed >= autoPauseSpeedKmh {
			movingSec += dt
			if speed > maxSpeed {
				maxSpeed = speed
			}
		}
	}

	totalDistKm := cumDistM[n-1] / 1000.0
	elapsedSec := points[n-1].Timestamp - points[0].Timestamp
	if elapsedSec < 0 {
		elapsedSec = 0
	}

	var avgSpeed float64
	if movingSec > 0 {
		avgSpeed = totalDistKm / (float64(movingSec) / 3600.0)
	}

	smoothedEle := SmoothElevations(rawEle, elevationWindow)
	grades := ComputeGrades(cumDistM, smoothedEle)

	var (
		gainM      float64
		lossM      float64
		splits     []Split
		climbs     []Climb
		sensors    SensorSummary
		simplified []GeoPoint
		wg         sync.WaitGroup
	)

	wg.Add(5)
	go func() {
		defer wg.Done()
		gainM, lossM = ComputeElevationGainLoss(smoothedEle, elevationDeadbandM)
	}()

	go func() {
		defer wg.Done()
		splits = computeKmSplits(points, cumDistM, smoothedEle)
	}()

	go func() {
		defer wg.Done()
		climbs = DetectClimbs(cumDistM, smoothedEle, grades)
	}()

	go func() {
		defer wg.Done()
		sensors = ComputeSensors(points)
	}()

	go func() {
		defer wg.Done()
		route := make([]GeoPoint, n)
		for i := range points {
			route[i] = GeoPoint{
				Lat:        points[i].Lat,
				Lon:        points[i].Lon,
				Elevation:  round1(smoothedEle[i]),
				DistanceKm: round3(cumDistM[i] / 1000.0),
				GradePct:   grades[i],
				SpeedKmh:   round1(segSpeeds[i]),
				HeartRate:  points[i].HeartRate,
				Cadence:    points[i].Cadence,
				Power:      points[i].Power,
			}
		}
		simplified = SimplifyToTarget(route, maxSimplifiedPoints)
	}()

	wg.Wait()

	return Analysis{
		DistanceKm:      round3(totalDistKm),
		MovingTimeSec:   movingSec,
		ElapsedTimeSec:  elapsedSec,
		ElevationGainM:  round1(gainM),
		ElevationLossM:  round1(lossM),
		AvgSpeedKmh:     round2(avgSpeed),
		MaxSpeedKmh:     round2(maxSpeed),
		Splits:          splits,
		SimplifiedRoute: simplified,
		Climbs:          climbs,
		Sensors:         sensors,
	}
}

func computeKmSplits(points []Point, cumDistM, smoothedEle []float64) []Split {
	n := len(points)
	if n < 2 || cumDistM[n-1] < 100 {
		return nil
	}

	var splits []Split
	splitStartIdx := 0
	splitStartDist := 0.0
	nextTargetM := 1000.0
	kmIdx := int32(1)

	for i := 1; i < n; i++ {
		if cumDistM[i] >= nextTargetM {
			segDistKm := (cumDistM[i] - splitStartDist) / 1000.0
			dur := points[i].Timestamp - points[splitStartIdx].Timestamp
			speed := 0.0
			if dur > 0 {
				speed = segDistKm / (float64(dur) / 3600.0)
			}
			splits = append(splits, Split{
				KmIndex:       kmIdx,
				DistanceKm:    round3(segDistKm),
				DurationSec:   dur,
				AvgSpeedKmh:   round2(speed),
				ElevationDiff: round1(smoothedEle[i] - smoothedEle[splitStartIdx]),
			})
			splitStartIdx = i
			splitStartDist = cumDistM[i]
			nextTargetM += 1000.0
			kmIdx++
		}
	}

	remDistM := cumDistM[n-1] - splitStartDist
	if remDistM >= 50 {
		segDistKm := remDistM / 1000.0
		dur := points[n-1].Timestamp - points[splitStartIdx].Timestamp
		speed := 0.0
		if dur > 0 {
			speed = segDistKm / (float64(dur) / 3600.0)
		}
		splits = append(splits, Split{
			KmIndex:       kmIdx,
			DistanceKm:    round3(segDistKm),
			DurationSec:   dur,
			AvgSpeedKmh:   round2(speed),
			ElevationDiff: round1(smoothedEle[n-1] - smoothedEle[splitStartIdx]),
		})
	}

	return splits
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
