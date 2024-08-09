package routes

import (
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
		ObjectId: 2728848601,
		OwnerId:  3677740,
	}

	// processess "new" activity
	escapeAttempt := strava.ProcessNewActivity(temp)
	log.Printf("%v", escapeAttempt)

	// get EMID
	// EMID, _ := database.GetEMID(strconv.FormatInt(temp.OwnerId, 10), "strava")

	// // persist results
	// //database.SaveEscape(escapeAttempt)

	// // Get previously processed activity
	// escapeAttempt := database.GetEscape(EMID, "2728848601")

	// // Munge polyline string back to an array of points
	// coords := geo.DecodePolyline(escapeAttempt.Polyline)
	// escapeAttempt.Path.Points = make([]geo.Point, len(coords))
	// for i := range coords {
	// 	escapeAttempt.Path.Points[i] = geo.Point{
	// 		Lat: coords[i][0],
	// 		Lng: coords[i][1],
	// 	}
	// }

	// // construct geojson feature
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
	// 	},
	// }

	// // marshal into json
	// geoJSON, err := json.Marshal(geojsonFeature)
	// if err != nil {
	// 	fmt.Println("Error marshalling GeoJSON:", err)
	// 	return
	// }

	// // prepare data for template
	// data := map[string]interface{}{
	// 	"Title":      "DEV",
	// 	"ActivityId": escapeAttempt.PlatformActivityId,
	// 	"AthleteId":  escapeAttempt.PlatformAthleteId,
	// 	"GeoJSON":    template.JS(string(geoJSON)),
	// }

	// // prepare template and return to user
	// t, err := template.ParseFiles("web/templates/dev.html")
	// err = t.Execute(w, data)
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// }
}
