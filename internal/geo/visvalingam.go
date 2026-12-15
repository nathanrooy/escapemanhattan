package geo

import (
	"log"

	"github.com/fogleman/visvalingam"
)

const VisvalingamThreshold float64 = 0.000000005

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
	var simplifiedPath = make([]Point, len(coordsSimple))
	for i := range coordsSimple {
		simplifiedPath[i] = Point{
			Lat: coordsSimple[i].Y,
			Lng: coordsSimple[i].X,
		}
	}

	return simplifiedPath
}

func SimplifyEscape(startIdx int64, endIdx int64, points []Point) (int64, int64, []Point) {

	// Split the escape attempt into the before/during/after segments so we
	// preserve the correct endpoints
	escapeBefore := Simplify(points[:startIdx+1], VisvalingamThreshold)
	escapeDuring := Simplify(points[startIdx:endIdx+1], VisvalingamThreshold)

	// Edge case: when the last point of the escape is also the last point in
	// the activity path.
	var escapeAfter []Point
	if endIdx+1 != int64(len(points)) {
		escapeAfter = Simplify(points[endIdx:], VisvalingamThreshold)
	} else {
		log.Printf("> escape endpoint is the last point in the activity path!")
	}

	// Determine the number of points in the fully assembled simplified path.
	var simplifiedSize int
	if len(escapeAfter) > 0 {
		simplifiedSize = len(escapeBefore) + len(escapeDuring) + len(escapeAfter) - 2
	} else {
		simplifiedSize = len(escapeBefore) + len(escapeDuring) - 1
	}

	// Join segments back together into a single path while also eliminating
	// overlapping points.
	var simplifiedPath = make([]Point, simplifiedSize)
	copy(simplifiedPath[:len(escapeBefore)], escapeBefore)
	copy(simplifiedPath[len(escapeBefore):len(escapeBefore)+len(escapeDuring)-1], escapeDuring[1:])
	if len(escapeAfter) > 0 {
		copy(simplifiedPath[len(escapeBefore)+len(escapeDuring)-1:], escapeAfter[1:])
	}

	log.Printf("path simplification results: before=%v, after=%v, reduction=%0.2f%%", len(points), simplifiedSize, 100*(float64(len(points)-simplifiedSize)/float64(len(points))))

	startIdxNew := int64(len(escapeBefore))
	endIdxNew := int64(len(escapeBefore) + len(escapeDuring) - 2)
	return startIdxNew, endIdxNew, simplifiedPath
}
