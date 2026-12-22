package geo

import (
	"math"
)

const DTOR float64 = math.Pi / 180.0 // degrees to radians
const R float64 = 6371000            // radius of earth in meters

// Compute the distance between two points on the surface of a sphere.
func Haversine(p1 Point, p2 Point) float64 {
	var half_delta_phi float64 = ((p2.Lat - p1.Lat) * DTOR) / 2.0
	var half_delta_lambda float64 = ((p2.Lng - p1.Lng) * DTOR) / 2.0

	var a float64 = (math.Pow(math.Sin(half_delta_phi), 2) +
		math.Cos(p1.Lat*DTOR)*
			math.Cos(p2.Lat*DTOR)*
			math.Pow(math.Sin(half_delta_lambda), 2))

	// clamp to valid domain for sqrt
	if a > 1.0 {
		a = 1.0
	}
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
