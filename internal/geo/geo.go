package geo

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"log"
	"math"
	"strconv"
)

const MetersInMile float64 = 1609.344
const MinEscapeDistanceMeters float64 = MetersInMile * 0.5

const EscapeWindowSeconds int64 = 86400

type Point struct {
	Lng  float64
	Lat  float64
	Time int64
}

type Escape struct {
	DistanceMeters     float64
	PathDistanceMeters float64
	DurationSeconds    int64
	StartIdx           int64 // index of first GPS point outside geofence
	EndIdx             int64 // index of last GPS point on or before PointFurthest
	PointExit          Point // interpolated geofence exit point
	PointFurthest      Point // farthest point within 24h (trackpoint or 24h interpolated)
	PointManhattan     Point // nearest geofence point to PointFurthest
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
func distanceFromManhattan(point Point, poly []Point) (float64, Point) {
	var dist float64 = 0
	var shortestDist float64 = Haversine(point, poly[0])
	var shortestIdx int
	for i := 1; i < len(poly); i++ {
		dist = Haversine(point, poly[i])
		if dist < shortestDist {
			shortestDist = dist
			shortestIdx = i
		}
	}
	return shortestDist, poly[shortestIdx]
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

func interpolatePoint(a, b Point, t float64) Point {
	return Point{
		Lng:  a.Lng + t*(b.Lng-a.Lng),
		Lat:  a.Lat + t*(b.Lat-a.Lat),
		Time: a.Time + int64(math.Round(t*float64(b.Time-a.Time))),
	}
}

// find where segment a (inside) -> b (outside) last crosses the polygon boundary.
func geofenceExitPoint(a, b Point, poly []Point) Point {
	rx, ry := b.Lng-a.Lng, b.Lat-a.Lat
	bestT := -1.0
	const eps = 1e-12

	for i, j := 0, 1; i < len(poly); i, j = i+1, (j+1)%len(poly) {
		c, d := poly[i], poly[j]
		sx, sy := d.Lng-c.Lng, d.Lat-c.Lat
		denom := rx*sy - ry*sx
		if math.Abs(denom) < 1e-15 {
			continue
		}

		qpx, qpy := c.Lng-a.Lng, c.Lat-a.Lat
		t := (qpx*sy - qpy*sx) / denom
		u := (qpx*ry - qpy*rx) / denom

		if t >= -eps && t <= 1+eps && u >= -eps && u <= 1+eps {
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			if t > bestT {
				bestT = t
			}
		}
	}

	if bestT < 0 {
		return a
	}
	return interpolatePoint(a, b, bestT)
}

func FindBestEscape(points []Point) Escape {
	if len(points) == 0 {
		return Escape{}
	}

	// iterate through each point in activity and find the best escape
	var (
		escapeStartIdx     int64
		escapeExitPt       Point
		escapeInProgress   bool
		bestEscapeDistance float64
		bestEscapeStartIdx int64
		bestEscapeEndIdx   int64
		bestPointExit      Point
		bestPointFurthest  Point
		bestPointManhattan Point
	)

	scoreCandidate := func(pt Point, endIdx int64) {
		dist, nearestPt := distanceFromManhattan(pt, GeoFence)
		if dist > bestEscapeDistance {
			bestEscapeDistance = dist
			bestEscapeStartIdx = escapeStartIdx
			bestEscapeEndIdx = endIdx
			bestPointExit = escapeExitPt
			bestPointFurthest = pt
			bestPointManhattan = nearestPt
		}
	}

	prevInside := pointInPolygon(points[0], GeoFence)
	for i := int64(1); i < int64(len(points)); i++ {
		currInside := pointInPolygon(points[i], GeoFence)

		// only compute additional metrics after the path has escaped manhattan
		if !currInside {

			// detect geofence exit (inside -> outside)
			if prevInside {
				escapeExitPt = geofenceExitPoint(points[i-1], points[i], GeoFence)
				escapeStartIdx = i
				escapeInProgress = true
			}

			// only compute additional metrics if we have an escape currently in progress
			if escapeInProgress {
				cutoffTime := escapeExitPt.Time + EscapeWindowSeconds
				if points[i].Time >= escapeExitPt.Time && points[i].Time <= cutoffTime {
					scoreCandidate(points[i], i)
				} else if points[i].Time > cutoffTime {
					// if this edge straddles the 24h cutoff, score the exact interpolated 24h point
					prevPt := points[i-1]
					if i == escapeStartIdx {
						prevPt = escapeExitPt
					}
					if prevPt.Time < cutoffTime {
						u := float64(cutoffTime-prevPt.Time) / float64(points[i].Time-prevPt.Time)
						cutoffPt := interpolatePoint(prevPt, points[i], u)
						cutoffPt.Time = cutoffTime
						scoreCandidate(cutoffPt, i-1)
					}
					escapeInProgress = false
				}
			}

		} else {
			escapeInProgress = false
		}

		prevInside = currInside
	}

	var (
		durationSeconds    int64
		pathDistanceMeters float64
	)
	if bestEscapeDistance > 0 {
		durationSeconds = bestPointFurthest.Time - bestPointExit.Time
		prev := bestPointExit
		for i := bestEscapeStartIdx; i <= bestEscapeEndIdx; i++ {
			pathDistanceMeters += Haversine(prev, points[i])
			prev = points[i]
		}
		pathDistanceMeters += Haversine(prev, bestPointFurthest)

		log.Printf("best escape:\n")
		log.Printf("    start position: (%f, %f)", bestPointExit.Lat, bestPointExit.Lng)
		log.Printf("      end position: (%f, %f)", bestPointFurthest.Lat, bestPointFurthest.Lng)
		log.Printf("          distance: %0.2f", bestEscapeDistance)
		log.Printf("          duration: %0.2f (hours)", float64(durationSeconds)/3600)
	}

	// munge into Escape object and return
	return Escape{
		DistanceMeters:     bestEscapeDistance,
		PathDistanceMeters: pathDistanceMeters,
		DurationSeconds:    durationSeconds,
		StartIdx:           bestEscapeStartIdx,
		EndIdx:             bestEscapeEndIdx,
		PointExit:          bestPointExit,
		PointFurthest:      bestPointFurthest,
		PointManhattan:     bestPointManhattan,
	}
}

func KeepEscape(escape Escape) bool {
	return escape.DistanceMeters >= MinEscapeDistanceMeters
}
