package geo

import (
	"github.com/twpayne/go-polyline"
)

func EncodePolyline(points []Point) string {
	coords := make([][]float64, len(points))
	for i, p := range points {
		coords[i] = []float64{p.Lat, p.Lng}
	}
	return string(polyline.EncodeCoords(coords))
}

func DecodePolyline(pline string) [][]float64 {
	buf := []byte(pline)
	coords, _, _ := polyline.DecodeCoords(buf)
	return coords
}
