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

func DecodePolyline(pline string) Path {
	buf := []byte(pline)
	coords, _, _ := polyline.DecodeCoords(buf)
	var points = make([]Point, len(coords))
	for i := range coords {
		points[i] = Point{
			Lat: coords[i][0],
			Lng: coords[i][1],
		}
	}
	return Path{Points: points}
}
