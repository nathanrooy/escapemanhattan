package unit

import (
	"math"
	"testing"

	"escapemanhattan/utils/geo"
	"escapemanhattan/utils/dist"
)

const TOL float64 = 1E-8

func TestDistHaversine(t *testing.T) {
	p1 := geo.Point{
		X: -84.4941318,
		Y:  39.113223,
	}
	p2 := geo.Point{
		X: -81.4061265,
		Y:  41.250386,
	}
	var distTrue float64 = 353922.9402484654
	var distTest float64 = Haversine(p1, p2)
	if math.Abs(distTrue - distTest) <= TOL {
		t.Errorf("Haversine distance not within specified tolerance!")
	}
}