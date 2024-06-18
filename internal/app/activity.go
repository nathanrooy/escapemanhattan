package app

// import (
// 	"math"
// )

// const minPathLengthM float64 = 1000
// const dayMS int64 = 24 * 3600 * 1000

// type Escape struct {
// 	Polyline 	string
// 	Dist		float64
// 	Time     	uint64
// }

// func computeEscape(path, polygon) {

// 	nearestPolygonPt =
// 	timeStart =
// 	timeEnd = path[-1].T
// 	escapeDist = geo.Haversine(path[-1], )

// }

// func exitPerimeter(p1, p2, poly) bool {
// 	if geo.PointInPolygon(p1, poly) == true && geo.PointInPoly(p2, poly) == false {
// 		return true
// 	} else {
// 		return false
// 	}
// }

// func Escape(path Path) Escape {
// 	var escapes = []Escape
// 	var insidePerimeter bool = false
// 	var exitedPerimeter bool = false
// 	var escapeTimeExceeded bool = false

// 	// Iterate through the entire path. (start with the second gps point)
// 	for idx := 1; i < len(path); idx++ {

// 		insidePerimeter = pointInPolygon(path[idx], polygon)
// 		if insidePerimeter == false {

// 			// determine if the current point represents the first point outside
// 			// of the Manhattan perimeter. If it has, set all starting values.
// 			if exitPerimeter(path[idx-1], path[idx]) == true {
// 				exitedPerimeter == true
// 				currentEscapeStartTime :=
// 				currentEscapeStartPt   :=
// 				currentEscapeStarIdx   :=
// 			}

// 			// Only compute distance / time metrics if we have a valid escape attempt
// 			if exitedPerimeter == true {

// 				// If the current path has exited Manhattan and the current point is
// 				// outside of the Manhattan perimeter, compute the current escape distance and time
// 				currentEscapeDuration = path[idx].T - escapeStartTime

// 				if path[idx-1].T <= dayMS && path[idx].T >= dayMS {
// 					currentEscapeFinishPt = interpolateExitPt
// 					currentEscapeDuration = dayMS
// 					currentEscapeDist =
// 				} else if currentEscapeDuration < dayMS {
// 					currentEscapeFinishPt = path[idx]
// 					currentEscapeDuration = path[idx].T - escapeStartTime
// 					currentEscapeDist =
// 				}

// 				// Determine if the current escape distance is the best so far.
// 				if currentEscapeDist > bestEscapeDist && currentEscapeDuration < dayMS {
// 					bestEscapeDist      = currentEscapeDist
// 					bestEscapeDuration  = math.Min(currentEscapeDuration, dayMS)
// 					bestEscapeStartPt   = currentEscapeStartPt
// 					bestEscapeFinishPt  = currentEscapeFinishPt
// 					bestEscapeStartIdx  = currentEscapeStartIdx
// 					bestEscapeFinishIdx = idx
// 				}
// 			}
// 		}
// 	}

// 	// Munge the best escape attempt into a final object
// 	if bestEscapeDist > 0 {

// 	}

// 	// Return the best escape attempt.
// 	log.Printf("> activity: %v has: %d valid attempts. best attempt: %v m (mi) @ %v seconds")

// 	return r
// }
