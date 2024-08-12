package geo

import (
	"github.com/fogleman/visvalingam"
)

func Simplify(points []Point, threshold float64) []Point {

	// Munge geo.path points into visvalingam points
	var coords = make([]visvalingam.Point, len(points))
	for i := range points {
		coords[i] = visvalingam.Point{
			X: points[i].Lng,
			Y: points[i].Lat,
		}
	}

	// Simplify path
	coordsSimple := visvalingam.Simplify(coords, threshold)

	// Munge visvalingam points back into geo.points
	pointsSimple := make([]Point, len(coordsSimple))
	for i := range coordsSimple {
		pointsSimple[i] = Point{
			Lat: coordsSimple[i].Y,
			Lng: coordsSimple[i].X,
		}
	}

	return pointsSimple
}

func SimplifyEscape(startIdx int64, endIdx int64, path Path) (int64, int64, []Point) {

	// Split the escape attempt into the before/during/after segments so we
	// preserve the correct endpoints
	escapeBefore := Simplify(path.Points[:startIdx+1], VisvalingamThreshold)
	escapeDuring := Simplify(path.Points[startIdx:endIdx], VisvalingamThreshold)
	escapeAfter := Simplify(path.Points[endIdx-1:], VisvalingamThreshold)

	// Join segments back together into a single path while also eliminating
	// overlapping edges
	var simplifiedPath = make([]Point, len(escapeBefore)+len(escapeDuring)+len(escapeAfter)-2)
	copy(simplifiedPath[:len(escapeBefore)], escapeBefore)
	copy(simplifiedPath[len(escapeBefore):len(escapeBefore)+len(escapeDuring)-1], escapeDuring[1:])
	copy(simplifiedPath[len(escapeBefore)+len(escapeDuring)-1:], escapeAfter[1:])

	return int64(len(escapeBefore) - 1), int64(len(escapeBefore) + len(escapeDuring) - 1), simplifiedPath
}
