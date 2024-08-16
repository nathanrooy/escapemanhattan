package routes

import (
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

	temp := strava.StravaPost{
		ObjectId: 2728848601, // valid escape
		// ObjectId: 12090559152, // no escape
		// ObjectId: 9628479797, // escape with no path after maximum point
		OwnerId: 3677740,
	}

	// processess "new" activity
	escapeAttempt := strava.ProcessNewActivity(temp)

	//strava.BackfillActivities(temp.OwnerId)

	// get EMID
	// EMID, _ := database.GetEMID(strconv.FormatInt(temp.OwnerId, 10), "strava")

	// // persist results
	// //database.SaveEscape(escapeAttempt)

	// Get previously processed activity
	// escapeAttempt := database.GetEscape(EMID, "2728848601")

	// Munge polyline string back to an array of points
	//coords := geo.DecodePolyline(escapeAttempt.Polyline)
	//escapeAttempt.Path.Points = coords.Points

	// simplify the escape paths
	// pathSimple := geo.Simplify(escapeAttempt.Path.Points, geo.VisvalingamThreshold)
	// log.Printf("  original path: %d", len(escapeAttempt.Path.Points))
	// log.Printf("simplified path: %d (%.2f%%)", len(pathSimple), 100*float64(len(pathSimple))/float64(len(escapeAttempt.Path.Points)))

	// construct geojson feature
	// geojsonFeature := map[string]interface{}{
	// 	"type": "FeatureCollection",
	// 	"crs": map[string]interface{}{
	// 		"type": "escapemanhattan.fun",
	// 		"properties": map[string]string{
	// 			"name": "urn:ogc:def:crs:OGC:1.3:CRS84",
	// 		},
	// 	},
	// 	"features": []map[string]interface{}{
	// 		createLineString(escapeAttempt.Path.Points[:escapeAttempt.StartIdx+1], "pathid=123", "escape_extra"),
	// 		createLineString(escapeAttempt.Path.Points[escapeAttempt.EndIdx-1:], "pathid=123", "escape_extra"),
	// 		createLineString(escapeAttempt.Path.Points[escapeAttempt.StartIdx:escapeAttempt.EndIdx], "pathid=123", "escape_path"),
	// 		// createLineString(escapeAttempt.Path.Points, "pathid=123", "escape_path"),
	// 		// createLineString(pathSimple, "pathid=123", "escape_path_simple"),
	// 	},
	// }

	// // marshal into json
	// geoJSON, err := json.Marshal(geojsonFeature)
	// if err != nil {
	// 	fmt.Println("Error marshalling GeoJSON:", err)
	// 	return
	// }

	// prepare data for template
	data := map[string]interface{}{
		"Title":      "DEV",
		"ActivityId": escapeAttempt.PlatformActivityId,
		"AthleteId":  escapeAttempt.PlatformAthleteId,
		// "GeoJSON":    template.JS(string(geoJSON)),
		"GeoJSON": template.JS(geo.EscapesToGeoJSON([]geo.Escape{escapeAttempt})),
	}

	// prepare template and return to user
	t, err := template.ParseFiles("web/templates/dev.html")
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
