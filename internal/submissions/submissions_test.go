package submissions

import (
	"strings"
	"testing"
)

func TestParseGPXValid(t *testing.T) {
	sample := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Escape New York</name>
    <type>cycling</type>
    <trkseg>
      <trkpt lat="40.813081" lon="-73.962638"><time>2019-09-21T11:01:38Z</time></trkpt>
      <trkpt lat="40.850900" lon="-73.970100"><time>2019-09-21T11:25:00Z</time></trkpt>
    </trkseg>
    <trkseg>
      <trkpt lat="40.910000" lon="-73.920000"><time>2019-09-21T12:00:00Z</time></trkpt>
    </trkseg>
  </trk>
</gpx>`

	track, err := ParseGPX(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("ParseGPX unexpected error: %v", err)
	}
	if track.Name != "Escape New York" || track.Type != "cycling" || track.Date != "2019-09-21" {
		t.Fatalf("unexpected track metadata: %+v", track)
	}
	if len(track.Path.Points) != 3 {
		t.Fatalf("expected 3 points, got %d", len(track.Path.Points))
	}
	if track.Path.Points[0].Lat != 40.813081 || track.Path.Points[0].Lng != -73.962638 {
		t.Fatalf("unexpected first point: %+v", track.Path.Points[0])
	}
}

func TestParseGPXErrors(t *testing.T) {
	cases := []struct {
		name string
		xml  string
	}{
		{"malformed xml", `<gpx><trk>`},
		{"no tracks", `<gpx version="1.1"></gpx>`},
		{"missing time", `<gpx><trk><trkseg><trkpt lat="40.8" lon="-73.9"></trkpt><trkpt lat="40.9" lon="-73.9"></trkpt></trkseg></trk></gpx>`},
		{"too few points", `<gpx><trk><trkseg><trkpt lat="40.8" lon="-73.9"><time>2024-06-01T10:00:00Z</time></trkpt></trkseg></trk></gpx>`},
		{"out of range lat", `<gpx><trk><trkseg><trkpt lat="99.0" lon="-73.9"><time>2024-06-01T10:00:00Z</time></trkpt><trkpt lat="40.8" lon="-73.9"><time>2024-06-01T10:01:00Z</time></trkpt></trkseg></trk></gpx>`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseGPX(strings.NewReader(tc.xml)); err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
