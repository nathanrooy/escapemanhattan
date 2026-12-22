package submissions

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"escapemanhattan/internal/geo"
)

const (
	maxAthleteNameRunes = 80
	maxTitleRunes       = 120
	maxURLBytes         = 512
)

func cleanSingleLine(s string) string {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(cleaned), " ")
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// raw lat/lng and basic metadata
type GPXTrack struct {
	Name   string
	Type   string
	Date   string // YYYY-MM-DD (UTC) of first trackpoint
	Points []geo.Point
}

// holds user-supplied form details accompanying a GPX upload
type Metadata struct {
	AthleteName     string
	Category        string // "bike" | "foot"
	Title           string
	VerificationURL string
}

// full-resolution record committed to the submissions repo via PR.
type Submission struct {
	AthleteName      string    `json:"athlete_name"`
	Category         string    `json:"category"`
	Title            string    `json:"title"`
	Date             string    `json:"date"`
	VerificationURL  string    `json:"verification_url"`
	StartTime        int64     `json:"start_time"`
	DtRLE            string    `json:"dt_rle"`
	Polyline         string    `json:"polyline"`
	EscapeMeters     float64   `json:"escape_meters"`
	EscapePathMeters float64   `json:"escape_path_meters"`
	DurationSeconds  int64     `json:"duration_seconds"`
	PointManhattan   []float64 `json:"point_manhattan,omitempty"`
	PathBefore       string    `json:"path_before,omitempty"`
	PathEscape       string    `json:"path_escape,omitempty"`
	PathAfter        string    `json:"path_after,omitempty"`
}

// validate basic metadata and encode the full-resolution GPX track
func Build(track GPXTrack, meta Metadata) (Submission, error) {

	// validate category
	cat := strings.ToLower(strings.TrimSpace(meta.Category))
	if cat != "bike" && cat != "foot" {
		return Submission{}, fmt.Errorf("invalid category %q: must be 'bike' or 'foot'", meta.Category)
	}

	// validate that a name is present and within length limits
	athlete := cleanSingleLine(meta.AthleteName)
	if athlete == "" {
		return Submission{}, errors.New("athlete_name is required")
	}
	if utf8.RuneCountInString(athlete) > maxAthleteNameRunes {
		return Submission{}, fmt.Errorf("athlete_name must be %d characters or fewer", maxAthleteNameRunes)
	}

	// validate that a verification url is present and well-formed
	verURL := strings.TrimSpace(meta.VerificationURL)
	if len(verURL) > maxURLBytes {
		return Submission{}, fmt.Errorf("verification_url must be %d characters or fewer", maxURLBytes)
	}
	u, err := url.Parse(verURL)
	if err != nil || strings.ContainsAny(verURL, " \t\r\n") || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Submission{}, errors.New("verification_url must be a valid http(s) URL")
	}

	// build the title from user input, falling back to the GPX track name
	title := cleanSingleLine(meta.Title)
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return Submission{}, fmt.Errorf("title must be %d characters or fewer", maxTitleRunes)
	}
	if title == "" {
		title = truncateRunes(cleanSingleLine(track.Name), maxTitleRunes)
	}
	if title == "" {
		title = "Untitled Submission"
	}

	// track is too short...
	if len(track.Points) < 2 {
		return Submission{}, errors.New("track must contain at least 2 points")
	}

	// compute best escape and reject non-qualifying tracks
	esc := geo.FindBestEscape(track.Points)
	if esc.DistanceMeters == 0 {
		return Submission{}, errors.New("GPX track does not exit Manhattan")
	}
	// reject escape attempts less than 0.5 miles (804... meters)
	if esc.DistanceMeters < 804.672 {
		return Submission{}, fmt.Errorf("escape distance (%.2f m) is below the %.2f m minimum", esc.DistanceMeters, 804.672)
	}

	// simplify visualization segments
	beforePts, escapePts, afterPts := geo.SimplifyEscape(esc, track.Points)

	// encode the full-resolution GPX track and timestamp
	pline := geo.EncodePolyline(track.Points)
	startTime := track.Points[0].Time
	dtRLE := EncodeTimeDeltas(track.Points)

	return Submission{
		AthleteName:      athlete,
		Category:         cat,
		Title:            title,
		Date:             track.Date,
		VerificationURL:  verURL,
		StartTime:        startTime,
		DtRLE:            dtRLE,
		Polyline:         pline,
		EscapeMeters:     esc.DistanceMeters,
		EscapePathMeters: esc.PathDistanceMeters,
		DurationSeconds:  esc.DurationSeconds,
		PointManhattan:   []float64{esc.PointManhattan.Lng, esc.PointManhattan.Lat},
		PathBefore:       geo.EncodePolyline(beforePts),
		PathEscape:       geo.EncodePolyline(escapePts),
		PathAfter:        geo.EncodePolyline(afterPts),
	}, nil
}

// encodes per-point timestamp deltas in seconds (lossless).
func EncodeTimeDeltas(points []geo.Point) string {
	if len(points) <= 1 {
		return ""
	}
	var b strings.Builder
	curDelta := points[1].Time - points[0].Time
	count := 1

	flush := func(d int64, c int) {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(d, 10))
		if c > 1 {
			b.WriteByte('x')
			b.WriteString(strconv.Itoa(c))
		}
	}

	for i := 2; i < len(points); i++ {
		dt := points[i].Time - points[i-1].Time
		if dt == curDelta {
			count++
		} else {
			flush(curDelta, count)
			curDelta = dt
			count = 1
		}
	}
	flush(curDelta, count)
	return b.String()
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
		Name:   name,
		Type:   activityType,
		Date:   time.Unix(points[0].Time, 0).UTC().Format("2006-01-02"),
		Points: points,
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
