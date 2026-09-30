package metrics

import "math"

// SmoothElevations applies a centered moving average to dampen GPS altitude noise.
func SmoothElevations(raw []float64, window int) []float64 {
	n := len(raw)
	if n == 0 {
		return nil
	}
	if window <= 1 || n < 3 {
		out := make([]float64, n)
		copy(out, raw)
		return out
	}

	half := window / 2
	out := make([]float64, n)
	for i := range raw {
		start := i - half
		if start < 0 {
			start = 0
		}
		end := i + half
		if end >= n {
			end = n - 1
		}
		var sum float64
		for j := start; j <= end; j++ {
			sum += raw[j]
		}
		out[i] = sum / float64(end-start+1)
	}
	return out
}

// ComputeElevationGainLoss integrates vertical changes once they exceed deadbandM
// relative to the last reference altitude.
func ComputeElevationGainLoss(smoothed []float64, deadbandM float64) (gain, loss float64) {
	if len(smoothed) < 2 {
		return 0, 0
	}
	if deadbandM < 0 {
		deadbandM = 0
	}

	ref := smoothed[0]
	for _, ele := range smoothed[1:] {
		diff := ele - ref
		if math.Abs(diff) >= deadbandM {
			if diff > 0 {
				gain += diff
			} else {
				loss += -diff
			}
			ref = ele
		}
	}
	return gain, loss
}
