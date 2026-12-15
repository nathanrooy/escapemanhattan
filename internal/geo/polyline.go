package geo

import (
	"github.com/twpayne/go-polyline"
)

var polylineCodec = polyline.Codec{Dim: 2, Scale: 1e6}

func EncodePolyline(points []Point) string {
	coords := make([][]float64, len(points))
	for i, p := range points {
		coords[i] = []float64{p.Lat, p.Lng}
	}
	return string(polylineCodec.EncodeCoords(nil, coords))
}

func DecodePolyline(pline string) Path {
	coords, _, _ := polylineCodec.DecodeCoords([]byte(pline))
	points := make([]Point, len(coords))
	for i := range coords {
		points[i] = Point{
			Lat: coords[i][0],
			Lng: coords[i][1],
		}
	}
	return Path{Points: points}
}
