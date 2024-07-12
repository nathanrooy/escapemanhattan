package geo

import (
	"log"
	"math"
	"testing"
)

const TOL float64 = 1e-8

func TestHaversine(t *testing.T) {
	p1 := Point{
		Lng: -84.4941318,
		Lat: 39.113223,
	}
	p2 := Point{
		Lng: -81.4061265,
		Lat: 41.250386,
	}
	var distTrue float64 = 353922.940248
	var distTest float64 = Haversine(p1, p2)
	if math.Abs(distTrue-distTest) <= TOL {
		log.Printf("%f", distTest)
		t.Errorf("Haversine distance not within specified tolerance!")
	}
}

func TestPointInPolygon(t *testing.T) {

}
