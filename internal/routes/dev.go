package routes

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"escapemanhattan/internal/geo"
	"escapemanhattan/internal/helpers/strava"
)

func createLineString(points []geo.Point, pathId string, pathType string) map[string]interface{} {
	lineString := map[string]interface{}{
		"type": "Feature",
		"properties": map[string]interface{}{
			"id":   pathId,
			"type": pathType,
		},
		"geometry": map[string]interface{}{
			"type": "LineString",
			"coordinates": func() [][]float64 {
				_coordinates := make([][]float64, len(points))
				for i, p := range points {
					_coordinates[i] = []float64{p.Lng, p.Lat}
				}
				return _coordinates
			}(),
		},
	}

	return lineString
}

func Dev(w http.ResponseWriter, r *http.Request) {

	log.Printf("> dev\n")

	var activityId int64 = 2728848601
	var athleteId int64 = 3677740

	// processess "new" activity
	startIdx, endIdx, path := strava.ProcessNewActivity(athleteId, activityId)

	// construct geojson feature
	geojsonFeature := map[string]interface{}{
		"type": "FeatureCollection",
		"crs": map[string]interface{}{
			"type": "escapemanhattan.fun",
			"properties": map[string]string{
				"name": "urn:ogc:def:crs:OGC:1.3:CRS84",
			},
		},
		"features": []map[string]interface{}{
			createLineString(path.Points[:startIdx+1], "pathid=123", "escape_extra"),
			createLineString(path.Points[endIdx-1:], "pathid=123", "escape_extra"),
			createLineString(path.Points[startIdx:endIdx], "pathid=123", "escape_path"),
		},
	}

	// marshal into json
	geoJSON, err := json.Marshal(geojsonFeature)
	if err != nil {
		fmt.Println("Error marshalling GeoJSON:", err)
		return
	}

	// prepare data for template
	data := map[string]interface{}{
		"Title":      "DEV",
		"ActivityId": activityId,
		"AthleteId":  athleteId,
		"GeoJSON":    template.JS(string(geoJSON)),
	}

	// prepare template and return to user
	t, err := template.ParseFiles("web/templates/dev.html")
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
