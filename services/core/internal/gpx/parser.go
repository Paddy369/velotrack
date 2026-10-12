package gpx

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type Track struct {
	Name         string
	ActivityType string
	Creator      string
	StartedAt    time.Time
	Points       []TrackPoint
}

type TrackPoint struct {
	Lat       float64
	Lon       float64
	Elevation float64
	HasEle    bool
	Time      time.Time
	HeartRate int32
	Cadence   int32
	Power     int32
}

var ErrNoTrackPoints = errors.New("gpx file contains no valid trackpoints")

// Parse reads a GPX 1.0/1.1 document and extracts trackpoints plus common sensor
// extensions (Garmin gpxtpx, Wear OS / OHealth ns3, Strava/Wahoo power tags).
func Parse(r io.Reader) (*Track, error) {
	dec := xml.NewDecoder(r)

	track := &Track{
		ActivityType: "cycling",
	}

	var (
		inMetadata bool
		inTrk      bool
		inTrkPt    bool
		inExt      bool
		curPt      TrackPoint
		curTag     string
	)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "gpx":
				for _, attr := range t.Attr {
					if strings.EqualFold(attr.Name.Local, "creator") {
						track.Creator = strings.TrimSpace(attr.Value)
					}
				}
			case "metadata":
				inMetadata = true
			case "trk":
				inTrk = true
			case "trkpt":
				inTrkPt = true
				curPt = TrackPoint{}
				for _, attr := range t.Attr {
					switch strings.ToLower(attr.Name.Local) {
					case "lat":
						curPt.Lat, _ = strconv.ParseFloat(attr.Value, 64)
					case "lon":
						curPt.Lon, _ = strconv.ParseFloat(attr.Value, 64)
					}
				}
			case "extensions":
				if inTrkPt {
					inExt = true
				}
			default:
				curTag = local
			}

		case xml.CharData:
			if curTag == "" {
				continue
			}
			val := strings.TrimSpace(string(t))
			if val == "" {
				continue
			}

			if inTrkPt {
				if inExt {
					parseExtensionField(&curPt, curTag, val)
				} else {
					switch curTag {
					case "ele":
						if v, err := strconv.ParseFloat(val, 64); err == nil {
							curPt.Elevation = v
							curPt.HasEle = true
						}
					case "time":
						if ts, err := parseTimestamp(val); err == nil {
							curPt.Time = ts
						}
					}
				}
			} else if inTrk {
				switch curTag {
				case "name":
					if track.Name == "" {
						track.Name = val
					}
				case "type":
					track.ActivityType = normalizeActivityType(val)
				}
			} else if inMetadata && curTag == "name" && track.Name == "" {
				track.Name = val
			}

		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			switch local {
			case "metadata":
				inMetadata = false
			case "trk":
				inTrk = false
			case "extensions":
				inExt = false
			case "trkpt":
				inTrkPt = false
				if isValidCoord(curPt.Lat, curPt.Lon) {
					track.Points = append(track.Points, curPt)
				}
			}
			curTag = ""
		}
	}

	if len(track.Points) == 0 {
		return nil, ErrNoTrackPoints
	}

	fillMissingElevations(track.Points)

	if !track.Points[0].Time.IsZero() {
		track.StartedAt = track.Points[0].Time
	} else {
		track.StartedAt = time.Now().UTC()
	}

	return track, nil
}

func parseExtensionField(pt *TrackPoint, tag, val string) {
	switch tag {
	case "hr", "heartrate", "heart_rate":
		if v, err := parseIntish(val); err == nil && v > 0 && v < 260 {
			pt.HeartRate = v
		}
	case "cad", "cadence":
		if v, err := parseIntish(val); err == nil && v >= 0 && v < 250 {
			pt.Cadence = v
		}
	case "power", "watts", "pwr":
		if v, err := parseIntish(val); err == nil && v >= 0 && v < 3000 {
			pt.Power = v
		}
	}
}

func parseIntish(s string) (int32, error) {
	if i, err := strconv.Atoi(s); err == nil {
		return int32(i), nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int32(f + 0.5), nil
}

func parseTimestamp(raw string) (time.Time, error) {
	if ts, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return ts.UTC(), nil
	}
	return time.Parse("2006-01-02T15:04:05Z", raw)
}

func isValidCoord(lat, lon float64) bool {
	if lat == 0 && lon == 0 {
		return false
	}
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// fillMissingElevations avoids artificial 0m -> actual-altitude spikes that show
// up when a watch (e.g. Wear OS) hasn't locked barometric/GPS altitude on fix 1.
func fillMissingElevations(pts []TrackPoint) {
	firstValid := -1
	for i := range pts {
		if pts[i].HasEle {
			firstValid = i
			break
		}
	}
	if firstValid == -1 {
		return
	}
	for i := 0; i < firstValid; i++ {
		pts[i].Elevation = pts[firstValid].Elevation
		pts[i].HasEle = true
	}
	last := pts[firstValid].Elevation
	for i := firstValid + 1; i < len(pts); i++ {
		if pts[i].HasEle {
			last = pts[i].Elevation
		} else {
			pts[i].Elevation = last
			pts[i].HasEle = true
		}
	}
}

func normalizeActivityType(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(s, "cycl") || strings.Contains(s, "bik") || strings.Contains(s, "ride") || s == "1":
		return "cycling"
	case strings.Contains(s, "run") || strings.Contains(s, "jog") || s == "9":
		return "running"
	case strings.Contains(s, "hik") || strings.Contains(s, "walk"):
		return "hiking"
	default:
		return "other"
	}
}
