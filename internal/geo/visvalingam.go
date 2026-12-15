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

// split the activity into simplified before, escape, and after segments
// so the exact exit and farthest endpoints stay anchored for visualization.
func SimplifyEscape(esc Escape, points []Point) (before, escape, after []Point) {
	if len(points) == 0 || esc.EndIdx <= esc.StartIdx || esc.StartIdx < 0 || esc.EndIdx >= int64(len(points)) {
		return nil, nil, nil
	}

	if esc.StartIdx > 0 {
		before = Simplify(points[:esc.StartIdx+1], VisvalingamThreshold)
	}
	escape = Simplify(points[esc.StartIdx:esc.EndIdx+1], VisvalingamThreshold)
	if esc.EndIdx < int64(len(points)-1) {
		after = Simplify(points[esc.EndIdx:], VisvalingamThreshold)
	}
	return before, escape, after
}
