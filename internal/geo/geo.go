package geo

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"log"
	"strconv"
)

const MetersInMile float64 = 1609.344
const MinEscapeDistanceMeters float64 = MetersInMile * 0.5

type Point struct {
	Lng  float64
	Lat  float64
	Time int64
}

type Escape struct {
	DistanceMeters     float64
	DurationSeconds    int64
	StartIdx           int64
	EndIdx             int64
	GeoFenceContactIdx int64
}

//go:embed geofence.csv
var geofenceCSV []byte
var GeoFence []Point = loadPolygonCSV(geofenceCSV)

func loadPolygonCSV(data []byte) []Point {

	// parse csv contents
	reader := csv.NewReader(bytes.NewReader(data))
	records, _ := reader.ReadAll()

	// muge into polygon slice
	poly := make([]Point, len(records))
	for i := range records {
		lng, _ := strconv.ParseFloat(records[i][0], 64)
		lat, _ := strconv.ParseFloat(records[i][1], 64)
		poly[i] = Point{
			Lng: lng,
			Lat: lat,
		}
	}

	// validate polygon winding direction
	if isCCW(poly) == false {
		panic("polygon winding order is not CCW")
	}

	return poly
}

func isCCW(poly []Point) bool {
	// https://stackoverflow.com/questions/1165647/how-to-determine-if-a-list-of-polygon-points-are-in-clockwise-order

	var sum float64 = 0
	for i, j := 0, 1; i < len(poly); i, j = i+1, (j+1)%len(poly) {
		sum += (poly[i].Lng - poly[j].Lng) * (poly[i].Lat + poly[j].Lat)
	}

	if sum > 0 {
		// positive = clockwise
		return false
	} else {
		// negative = counter-clockwise
		return true
	}
}

// find the shortest distance from a point to a polygon
func distanceFromManhattan(point Point, poly []Point) (float64, int64) {
	var dist float64 = 0
	var shortestDist float64 = Haversine(point, poly[0])
	var shortestIdx int64
	for i := 1; i < len(poly); i++ {
		dist = Haversine(point, poly[i])
		if dist < shortestDist {
			shortestDist = dist
			shortestIdx = int64(i)
		}
	}
	return shortestDist, shortestIdx
}

func pointInPolygon(point Point, poly []Point) bool {
	inside := false
	x, y := point.Lng, point.Lat

	// iterate through each edge of the polygon
	for i, j := 0, 1; i < len(poly); i, j = i+1, (j+1)%len(poly) {
		xi, yi := poly[i].Lng, poly[i].Lat
		xj, yj := poly[j].Lng, poly[j].Lat

		// short-circuit avoids divide-by-zero on horizontal edges (yi == yj)
		if (yi > y) != (yj > y) && x < ((xj-xi)*(y-yi)/(yj-yi)+xi) {
			inside = !inside
		}
	}
	return inside
}

func FindBestEscape(points []Point) Escape {
	if len(points) == 0 {
		return Escape{}
	}

	// iterate through each point in activity and find the best escape
	var (
		escapeStartIdx        int64
		escapeInProgress      bool
		bestEscapeDistance    float64
		bestEscapeStartIdx    int64
		bestEscapeEndIdx      int64
		bestEscapeGeoFenceIdx int64
	)

	prevInside := pointInPolygon(points[0], GeoFence)
	for i := int64(1); i < int64(len(points)); i++ {
		currInside := pointInPolygon(points[i], GeoFence)

		// only compute additional metrics after the path has escaped manhattan
		if !currInside {

			// detect geofence exit (inside -> outside)
			if prevInside {
				// anchor at the last inside point so the clock starts on exit
				// and the escape leg crosses the shoreline continuously
				escapeStartIdx = i - 1
				escapeInProgress = true
			}

			// only compute additional metrics if we have an escape currently in progress
			if escapeInProgress {

				// compute current escape duration (seconds)
				elapsed := points[i].Time - points[escapeStartIdx].Time
				if elapsed >= 0 && elapsed <= 86400 {

					// compare current escape metrics against best known attempt
					currentEscapeDistance, geoFenceContactIdx := distanceFromManhattan(points[i], GeoFence)
					if currentEscapeDistance > bestEscapeDistance {
						bestEscapeDistance = currentEscapeDistance
						bestEscapeStartIdx = escapeStartIdx
						bestEscapeEndIdx = i
						bestEscapeGeoFenceIdx = geoFenceContactIdx
					}
				}
			}

		} else {
			escapeInProgress = false
		}

		prevInside = currInside
	}

	if bestEscapeDistance > 0 {
		log.Printf("best escape:\n")
		log.Printf("    start position: (%f, %f)", points[bestEscapeStartIdx].Lat, points[bestEscapeStartIdx].Lng)
		log.Printf("      end position: (%f, %f)", points[bestEscapeEndIdx].Lat, points[bestEscapeEndIdx].Lng)
		log.Printf("          distance: %0.2f", bestEscapeDistance)
		log.Printf("          duration: %0.2f (hours)", float64(points[bestEscapeEndIdx].Time-points[bestEscapeStartIdx].Time)/3600)
	}

	// munge into Escape object and return
	return Escape{
		DistanceMeters:     bestEscapeDistance,
		DurationSeconds:    points[bestEscapeEndIdx].Time - points[bestEscapeStartIdx].Time,
		StartIdx:           bestEscapeStartIdx,
		EndIdx:             bestEscapeEndIdx,
		GeoFenceContactIdx: bestEscapeGeoFenceIdx,
	}
}

func KeepEscape(escape Escape) bool {
	return escape.EndIdx > escape.StartIdx && escape.DistanceMeters >= MinEscapeDistanceMeters
}
