package metrics

import "math"

type Climb struct {
	Index          int32
	StartKm        float64
	EndKm          float64
	LengthM        float64
	ElevationGainM float64
	AvgGradePct    float64
	MaxGradePct    float64
	Category       string
}

const (
	minClimbLengthM   = 500.0
	minClimbAvgGrade  = 4.0
	climbStartGrade   = 3.0
	maxFlatGapMeters  = 150.0
	gradeWindowMeters = 100.0
)

// ComputeGrades returns the local grade (%) at each trackpoint using a centered
// distance window to smooth out short GPS elevation jitter.
func ComputeGrades(cumDistM, smoothedEle []float64) []float64 {
	n := len(cumDistM)
	grades := make([]float64, n)
	if n < 2 {
		return grades
	}

	halfWin := gradeWindowMeters / 2.0
	left, right := 0, 0

	for i := 0; i < n; i++ {
		for left < i && cumDistM[i]-cumDistM[left] > halfWin {
			left++
		}
		for right < n-1 && cumDistM[right]-cumDistM[i] < halfWin {
			right++
		}
		dDist := cumDistM[right] - cumDistM[left]
		if dDist >= 15.0 {
			g := ((smoothedEle[right] - smoothedEle[left]) / dDist) * 100.0
			if g > 30 {
				g = 30
			} else if g < -30 {
				g = -30
			}
			grades[i] = round1(g)
		}
	}
	return grades
}

// DetectClimbs finds sustained climbs of at least 500m length and 4% average gradient.
func DetectClimbs(cumDistM, smoothedEle, grades []float64) []Climb {
	n := len(cumDistM)
	if n < 5 {
		return nil
	}

	var climbs []Climb
	inClimb := false
	startIdx := 0
	peakIdx := 0
	flatStartDist := 0.0
	inFlatGap := false

	finalize := func(sIdx, eIdx int) {
		if eIdx <= sIdx {
			return
		}
		lengthM := cumDistM[eIdx] - cumDistM[sIdx]
		gainM := smoothedEle[eIdx] - smoothedEle[sIdx]
		if lengthM < minClimbLengthM || gainM <= 0 {
			return
		}
		avgGrade := (gainM / lengthM) * 100.0
		if avgGrade < minClimbAvgGrade {
			return
		}
		maxGrade := 0.0
		for k := sIdx; k <= eIdx; k++ {
			if grades[k] > maxGrade {
				maxGrade = grades[k]
			}
		}
		climbs = append(climbs, Climb{
			Index:          int32(len(climbs) + 1),
			StartKm:        round2(cumDistM[sIdx] / 1000.0),
			EndKm:          round2(cumDistM[eIdx] / 1000.0),
			LengthM:        math.Round(lengthM),
			ElevationGainM: round1(gainM),
			AvgGradePct:    round1(avgGrade),
			MaxGradePct:    round1(maxGrade),
			Category:       classifyClimb(lengthM, avgGrade),
		})
	}

	for i := 0; i < n; i++ {
		if !inClimb {
			if grades[i] >= climbStartGrade {
				inClimb = true
				startIdx = i
				peakIdx = i
				inFlatGap = false
			}
			continue
		}

		if smoothedEle[i] >= smoothedEle[peakIdx] {
			peakIdx = i
		}

		if grades[i] >= 1.5 {
			inFlatGap = false
		} else {
			if !inFlatGap {
				inFlatGap = true
				flatStartDist = cumDistM[i]
			} else if cumDistM[i]-flatStartDist > maxFlatGapMeters {
				finalize(startIdx, peakIdx)
				inClimb = false
				inFlatGap = false
			}
		}
	}

	if inClimb {
		finalize(startIdx, peakIdx)
	}

	return climbs
}

func classifyClimb(lengthM, avgGradePct float64) string {
	score := (lengthM / 1000.0) * avgGradePct * avgGradePct
	switch {
	case score >= 800:
		return "HC"
	case score >= 400:
		return "Cat 1"
	case score >= 200:
		return "Cat 2"
	case score >= 80:
		return "Cat 3"
	case score >= 25:
		return "Cat 4"
	default:
		return "Climb"
	}
}
