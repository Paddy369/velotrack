package metrics

type ZoneBucket struct {
	Label       string
	DurationSec int64
	Percentage  float64
}

type SensorSummary struct {
	AvgHeartRateBpm int32
	MaxHeartRateBpm int32
	AvgCadenceRpm   int32
	AvgPowerWatts   int32
	MaxPowerWatts   int32
	HRZones         []ZoneBucket
	PowerZones      []ZoneBucket
}

// ComputeSensors aggregates heart rate, cadence, and power averages plus time-in-zone
// distributions using standard 5-zone cycling thresholds (190 bpm max HR, 250W FTP).
func ComputeSensors(points []Point) SensorSummary {
	if len(points) == 0 {
		return SensorSummary{}
	}

	var (
		hrSum, hrCount   int64
		maxHR            int32
		cadSum, cadCount int64
		pwrSum, pwrCount int64
		maxPwr           int32

		hrZoneSec  [5]int64
		hrTotalSec int64

		pwrZoneSec  [5]int64
		pwrTotalSec int64
	)

	for i, pt := range points {
		dt := int64(1)
		if i > 0 {
			diff := pt.Timestamp - points[i-1].Timestamp
			if diff > 0 && diff <= 30 {
				dt = diff
			} else if diff <= 0 {
				dt = 0
			}
		}

		if pt.HeartRate > 0 {
			hrSum += int64(pt.HeartRate)
			hrCount++
			if pt.HeartRate > maxHR {
				maxHR = pt.HeartRate
			}
			if dt > 0 {
				idx := hrZoneIndex(pt.HeartRate)
				hrZoneSec[idx] += dt
				hrTotalSec += dt
			}
		}

		if pt.Cadence > 0 {
			cadSum += int64(pt.Cadence)
			cadCount++
		}

		if pt.Power > 0 {
			pwrSum += int64(pt.Power)
			pwrCount++
			if pt.Power > maxPwr {
				maxPwr = pt.Power
			}
			if dt > 0 {
				idx := powerZoneIndex(pt.Power)
				pwrZoneSec[idx] += dt
				pwrTotalSec += dt
			}
		}
	}

	var summary SensorSummary
	if hrCount > 0 {
		summary.AvgHeartRateBpm = int32(hrSum / hrCount)
		summary.MaxHeartRateBpm = maxHR
		summary.HRZones = buildZoneBuckets(
			[]string{"Z1 Recovery", "Z2 Endurance", "Z3 Tempo", "Z4 Threshold", "Z5 VO2max"},
			hrZoneSec[:],
			hrTotalSec,
		)
	}
	if cadCount > 0 {
		summary.AvgCadenceRpm = int32(cadSum / cadCount)
	}
	if pwrCount > 0 {
		summary.AvgPowerWatts = int32(pwrSum / pwrCount)
		summary.MaxPowerWatts = maxPwr
		summary.PowerZones = buildZoneBuckets(
			[]string{"Z1 Active Rec", "Z2 Endurance", "Z3 Tempo", "Z4 Threshold", "Z5 VO2max+"},
			pwrZoneSec[:],
			pwrTotalSec,
		)
	}

	return summary
}

func hrZoneIndex(bpm int32) int {
	switch {
	case bpm < 114:
		return 0
	case bpm < 133:
		return 1
	case bpm < 152:
		return 2
	case bpm < 171:
		return 3
	default:
		return 4
	}
}

func powerZoneIndex(watts int32) int {
	switch {
	case watts < 138:
		return 0
	case watts < 188:
		return 1
	case watts < 225:
		return 2
	case watts < 263:
		return 3
	default:
		return 4
	}
}

func buildZoneBuckets(labels []string, secs []int64, total int64) []ZoneBucket {
	out := make([]ZoneBucket, len(labels))
	for i, label := range labels {
		pct := 0.0
		if total > 0 {
			pct = round1((float64(secs[i]) / float64(total)) * 100.0)
		}
		out[i] = ZoneBucket{
			Label:       label,
			DurationSec: secs[i],
			Percentage:  pct,
		}
	}
	return out
}
