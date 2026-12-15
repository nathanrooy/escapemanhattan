package geo

import (
	"github.com/fogleman/visvalingam"
)

const VisvalingamThreshold float64 = 0.000000005

func Simplify(points []Point, threshold float64) []Point {
	if len(points) <= 2 {
		out := make([]Point, len(points))
		copy(out, points)
		return out
	}

	// munge geo points into visvalingam points
	coords := make([]visvalingam.Point, len(points))
	for i := range points {
		coords[i] = visvalingam.Point{
			X: points[i].Lng,
			Y: points[i].Lat,
		}
	}

	// simplify path
	coordsSimple := visvalingam.Simplify(coords, threshold)

	// munge visvalingam points back into geo points
	simplifiedPath := make([]Point, len(coordsSimple))
	for i := range coordsSimple {
		simplifiedPath[i] = Point{
			Lat: coordsSimple[i].Y,
			Lng: coordsSimple[i].X,
		}
	}

	return simplifiedPath
}

func sameCoords(a, b Point) bool {
	return a.Lat == b.Lat && a.Lng == b.Lng
}

// split the activity into simplified before, escape, and after segments,
// anchoring exact geofence exit and furthest points as shared endpoints.
func SimplifyEscape(esc Escape, points []Point) (before, escape, after []Point) {
	if len(points) == 0 || esc.DistanceMeters <= 0 || esc.StartIdx < 1 || esc.StartIdx >= int64(len(points)) || esc.EndIdx < esc.StartIdx-1 || esc.EndIdx >= int64(len(points)) {
		return nil, nil, nil
	}

	// before: points[:StartIdx] + [PointExit]
	beforeRaw := make([]Point, 0, esc.StartIdx+1)
	beforeRaw = append(beforeRaw, points[:esc.StartIdx]...)
	if !sameCoords(beforeRaw[len(beforeRaw)-1], esc.PointExit) {
		beforeRaw = append(beforeRaw, esc.PointExit)
	}
	if len(beforeRaw) >= 2 {
		before = Simplify(beforeRaw, VisvalingamThreshold)
	}

	// escape: [PointExit] + points[StartIdx:EndIdx+1] + [PointFurthest]
	mid := points[esc.StartIdx : esc.EndIdx+1]
	escapeRaw := make([]Point, 0, len(mid)+2)
	escapeRaw = append(escapeRaw, esc.PointExit)
	if len(mid) > 0 && sameCoords(esc.PointExit, mid[0]) {
		escapeRaw = append(escapeRaw, mid[1:]...)
	} else {
		escapeRaw = append(escapeRaw, mid...)
	}
	if !sameCoords(escapeRaw[len(escapeRaw)-1], esc.PointFurthest) {
		escapeRaw = append(escapeRaw, esc.PointFurthest)
	}
	escape = Simplify(escapeRaw, VisvalingamThreshold)

	// after: [PointFurthest] + points[EndIdx+1:]
	if esc.EndIdx < int64(len(points)-1) {
		tail := points[esc.EndIdx+1:]
		afterRaw := make([]Point, 0, len(tail)+1)
		afterRaw = append(afterRaw, esc.PointFurthest)
		if sameCoords(esc.PointFurthest, tail[0]) {
			afterRaw = append(afterRaw, tail[1:]...)
		} else {
			afterRaw = append(afterRaw, tail...)
		}
		if len(afterRaw) >= 2 {
			after = Simplify(afterRaw, VisvalingamThreshold)
		}
	}

	return before, escape, after
}
