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
