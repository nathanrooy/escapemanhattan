package geo

import (
	"encoding/json"
	"fmt"
	"log"
)

func createLineString(points []Point, pathId string, pathType string) map[string]interface{} {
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

func EscapesToGeoJSON(escapes []Escape) []byte {

	geoFeature := map[string]interface{}{
		"features": []map[string]interface{}{},
	}

	// add valid escape attempts
	for i := range escapes {
		if escapes[i].DistanceMeters > 0 {
			pathId := fmt.Sprintf("%s-%s", escapes[i].EMID, escapes[i].PlatformActivityId)
			geoFeature["features"] = append(
				geoFeature["features"].([]map[string]interface{}),
				createLineString([]Point{GeoFence.Perimeter[escapes[i].GeoFenceContactIdx], escapes[i].Path.Points[escapes[i].EndIdx]}, pathId, "escape_crow"),
				createLineString(escapes[i].Path.Points[:escapes[i].StartIdx], pathId, "escape_before"),
				createLineString(escapes[i].Path.Points[escapes[i].EndIdx:], pathId, "escape_after"),
				createLineString(escapes[i].Path.Points[escapes[i].StartIdx-1:escapes[i].EndIdx+1], pathId, "escape_path"),
			)
		}
	}

	// convert to json
	geoJSON, err := json.Marshal(geoFeature)
	if err != nil {
		log.Println("Error marshalling geojson:", err)
	}

	return geoJSON
}
