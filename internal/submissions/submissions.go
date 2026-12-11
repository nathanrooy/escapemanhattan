package submissions

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"escapemanhattan/internal/geo"
)

// raw lat/lng and basic metadata
type GPXTrack struct {
	Name string
	Type string
	Date string // YYYY-MM-DD (UTC) of first trackpoint
	Path geo.Path
}

type xmlGPX struct {
	XMLName  xml.Name     `xml:"gpx"`
	Metadata *xmlMetadata `xml:"metadata"`
	Tracks   []xmlTrack   `xml:"trk"`
}

type xmlMetadata struct {
	Name string `xml:"name"`
	Time string `xml:"time"`
}

type xmlTrack struct {
	Name     string        `xml:"name"`
	Type     string        `xml:"type"`
	Segments []xmlTrackSeg `xml:"trkseg"`
}

type xmlTrackSeg struct {
	Points []xmlTrackPt `xml:"trkpt"`
}

type xmlTrackPt struct {
	Lat  float64 `xml:"lat,attr"`
	Lon  float64 `xml:"lon,attr"`
	Time string  `xml:"time"`
}

func ParseGPX(r io.Reader) (GPXTrack, error) {
	var doc xmlGPX
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return GPXTrack{}, fmt.Errorf("invalid GPX XML: %w", err)
	}

	if len(doc.Tracks) == 0 {
		return GPXTrack{}, errors.New("GPX file contains no <trk> tracks")
	}

	var (
		name         string
		activityType string
		points       []geo.Point
	)

	if doc.Metadata != nil {
		name = strings.TrimSpace(doc.Metadata.Name)
	}

	for _, trk := range doc.Tracks {
		if name == "" {
			name = strings.TrimSpace(trk.Name)
		}
		if activityType == "" {
			activityType = strings.TrimSpace(trk.Type)
		}
		for _, seg := range trk.Segments {
			for _, pt := range seg.Points {
				if math.IsNaN(pt.Lat) || math.IsNaN(pt.Lon) || pt.Lat < -90 || pt.Lat > 90 || pt.Lon < -180 || pt.Lon > 180 {
					return GPXTrack{}, fmt.Errorf("invalid GPS coordinates: (%v, %v)", pt.Lat, pt.Lon)
				}
				ts, err := parseGPXTime(pt.Time)
				if err != nil {
					return GPXTrack{}, fmt.Errorf("trackpoint missing or invalid <time> (%q): %w", pt.Time, err)
				}
				points = append(points, geo.Point{
					Lat:  pt.Lat,
					Lng:  pt.Lon,
					Time: ts.Unix(),
				})
			}
		}
	}

	if len(points) < 2 {
		return GPXTrack{}, errors.New("GPX file must contain at least 2 timestamped trackpoints")
	}

	return GPXTrack{
		Name: name,
		Type: activityType,
		Date: time.Unix(points[0].Time, 0).UTC().Format("2006-01-02"),
		Path: geo.Path{Points: points},
	}, nil
}

func parseGPXTime(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, errors.New("empty timestamp")
	}
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z",
		"2006-01-02 15:04:05",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported time format %q", s)
}
