package geo

import (
	"encoding/csv"
	"log"
	"os"
	"strconv"
)

var geoFence Polygon = loadPolygonCSV("internal/assets/geofence.csv")

func loadPolygonCSV(polyPath string) Polygon {

	// load csv
	file, err := os.Open(polyPath)
	if err != nil {
		log.Println("Error opening file:", err)
	}
	defer file.Close()

	// parse csv contents
	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()

	// muge into polygon object
	var poly Polygon
	poly.Perimeter = make([]Point, len(records))
	for i := range records {
		lng, _ := strconv.ParseFloat(records[i][0], 64)
		lat, _ := strconv.ParseFloat(records[i][1], 64)
		poly.Perimeter[i] = Point{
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

func isCCW(polygon Polygon) bool {
	// https://stackoverflow.com/questions/1165647/how-to-determine-if-a-list-of-polygon-points-are-in-clockwise-order

	var sum float64 = 0
	for i, j := 0, 1; i < len(polygon.Perimeter); i, j = i+1, (j+1)%len(polygon.Perimeter) {
		sum += (polygon.Perimeter[i].Lng - polygon.Perimeter[j].Lng) * (polygon.Perimeter[i].Lat + polygon.Perimeter[j].Lat)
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
func distanceFromManhattan(point Point, poly Polygon) (float64, int64) {
	var dist float64 = 0
	var shortestDist float64 = Haversine(point, poly.Perimeter[0])
	var shortestIdx int64
	for i := 1; i < len(poly.Perimeter); i++ {
		dist = Haversine(point, poly.Perimeter[i])
		if dist < shortestDist {
			shortestDist = dist
			shortestIdx = int64(i)
		}
	}
	return shortestDist, shortestIdx
}

func EscapePotential(path Path) bool {
	// Check a path to see if it exists the manhattan perimeter. This tells us
	// that there is definitely an escape attempt present, but since we don't
	// have time details, we can't say for certain that it is valid.

	lastPoint, currentPoint := false, false
	for i := range path.Points {
		currentPoint = pointInPolygon(path.Points[i], geoFence)
		if lastPoint == true && currentPoint == false {
			return true
		}
		lastPoint = currentPoint
	}
	return false
}

// change polygon to polygon pointer
func pointInPolygon(point Point, polygon Polygon) bool {
	var inside, t1, t2 bool = false, false, false
	var x, y float64 = point.Lng, point.Lat

	// iterate through each edge of the polygon
	for i, j := 0, 1; i < len(polygon.Perimeter); i, j = i+1, (j+1)%len(polygon.Perimeter) {
		xi, yi := polygon.Perimeter[i].Lng, polygon.Perimeter[i].Lat
		xj, yj := polygon.Perimeter[j].Lng, polygon.Perimeter[j].Lat

		// is the points y-coordinate within the current edges y-range?
		if (yi > y) != (yj > y) {
			t1 = true
		} else {
			t1 = false
		}

		// is the current point in the half-plane left of the extended edge?
		if x < ((xj-xi)*(y-yi)/(yj-yi) + xi) {
			t2 = true
		} else {
			t2 = false
		}

		// ff both tests pass, flip the inside bit
		if t1 && t2 {
			inside = !inside
		}
	}
	return inside
}

// change path to path pointer
func FindBestEscape(path Path) Escape {
	var escapeStartIdx int64
	var escapeInProgress bool = false

	// cycle through each point in activity and precompute whether it is inside
	// or outside of manhattan
	for i := range path.Points {
		path.Points[i].InsidePolygon = pointInPolygon(path.Points[i], geoFence)
	}

	// iterate through each point in activity and find the best escape
	var bestEscapeDistance float64 = 0
	var bestEscapeStartIdx int64 = 0
	var bestEscapeEndIdx int64 = 0
	var bestEscapeGeoFenceIdx int64
	for i := int64(1); i < int64(len(path.Points)); i++ {

		// only comute additional metrics after the path has escaped manhattan
		if path.Points[i].InsidePolygon == false {

			// determine if this is the starting point of the escape (crosses geofence)
			if path.Points[i-1].InsidePolygon == true && path.Points[i].InsidePolygon == false {

				// when a geofence exit is detected, set some initial escape values
				escapeStartIdx = i + 1
				escapeInProgress = true
			}

			// only compute additional metrics if we have an escape currently in progress
			if escapeInProgress {

				// compute current escape duration (seconds)
				if path.Points[i].Time-path.Points[escapeStartIdx].Time <= 86400 {

					// compare current escape metrics against best known attempt
					currentEscapeDistance, geoFenceContactIdx := distanceFromManhattan(path.Points[i], geoFence)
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
	}

	log.Printf("best escape:\n")
	log.Printf("    start position: (%f, %f)", path.Points[escapeStartIdx].Lat, path.Points[escapeStartIdx].Lng)
	log.Printf("      end position: (%f, %f)", path.Points[bestEscapeEndIdx].Lat, path.Points[bestEscapeEndIdx].Lng)
	log.Printf("          distance: %0.2f", bestEscapeDistance)
	log.Printf("          duration: %0.2f (hours)", float64(path.Points[bestEscapeEndIdx].Time-path.Points[bestEscapeStartIdx].Time)/3600)

	// munge into Escape object and return
	return Escape{
		DistanceMeters:     bestEscapeDistance,
		DurationSeconds:    path.Points[bestEscapeEndIdx].Time - path.Points[bestEscapeStartIdx].Time,
		Path:               path,
		StartIdx:           bestEscapeStartIdx,
		EndIdx:             bestEscapeEndIdx,
		GeoFenceContactIdx: bestEscapeGeoFenceIdx,
	}
}

// 	// iterate through the entire path (starting with the second point)
// 	for idx := 1; idx < len(path.Points); idx++ {

// 		// only compute additional metrics after the path has touched manhattan
// 		if path.Points[idx].InsidePolygon == false {

// 			// determine if the current point represents the first point
// 			// outside of the Manhattan perimeter. If it is, set all starting values.
// 			if path.Points[idx-1].InsidePolygon == true && path.Points[idx].InsidePolygon == false {
// 				exitedPerimeter = true
// 				currentEscapeStartIdx := idx - 1
// 			}

// 			// Only compute distance / time metrics if we are in the middle of
// 			// a valid escape attempt.
// 			if exitedPerimeter == true {

// 				// compute current escape duration
// 				escapeDurationSec := path.Points[currentEscapeStartIdx].Time - path.Points[idx].Time
// 				if escapeDurationSec < secondsInDay {

// 					// compute the current escape distance

// 				} else {

// 				}

// 				// determine if the current escape is the best escape so far

// 			}
// 		} else {

// 			// reset some escape flags
// 			exitedPerimeter = false
// 		}
// 	}
// }
