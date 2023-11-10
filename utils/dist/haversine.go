package dist

import (
	"math"
	"escapemanhattan/utils/geo"
)

const DTOR float64 = math.Pi / 180.0	// degrees to radians
const R    float64 = 6371000 			// radius of earth in meters

// Compute the distance in meters between two points on the surface of a spherical Earth.
func Haversine(p1 geo.Point, p2 geo.Point) float64 {
	var half_delta_phi    float64 = ((p2.Y - p1.Y) * DTOR) / 2.0
	var half_delta_lambda float64 = ((p2.X - p1.X) * DTOR) / 2.0

	var a float64 = (math.Pow(math.Sin(half_delta_phi), 2) +
		math.Cos(p1.Y * DTOR) *
		math.Cos(p2.Y * DTOR) *
		math.Pow(math.Sin(half_delta_lambda), 2))

	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1 - a))
}