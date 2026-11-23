package metrics

type Point struct {
	Lat       float64
	Lon       float64
	Elevation float64
	Timestamp int64
	HeartRate int32
	Cadence   int32
	Power     int32
}

type Split struct {
	KmIndex       int32
	DistanceKm    float64
	DurationSec   int64
	AvgSpeedKmh   float64
	ElevationDiff float64
}

type GeoPoint struct {
	Lat        float64
	Lon        float64
	Elevation  float64
	DistanceKm float64
	GradePct   float64
	SpeedKmh   float64
	HeartRate  int32
	Cadence    int32
	Power      int32
}

type Analysis struct {
	DistanceKm      float64
	MovingTimeSec   int64
	ElapsedTimeSec  int64
	ElevationGainM  float64
	ElevationLossM  float64
	AvgSpeedKmh     float64
	MaxSpeedKmh     float64
	Splits          []Split
	SimplifiedRoute []GeoPoint
	Climbs          []Climb
	Sensors         SensorSummary
}
