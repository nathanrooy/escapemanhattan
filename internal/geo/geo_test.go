package geo

import (
	"math"
	"testing"
)

const TOL float64 = 1e-3

func TestHaversine(t *testing.T) {
	p1 := Point{Lng: -84.4941318, Lat: 39.113223}
	p2 := Point{Lng: -81.4061265, Lat: 41.250386}
	distTrue := 353922.940248
	distTest := Haversine(p1, p2)
	if math.Abs(distTrue-distTest) > TOL {
		t.Errorf("Haversine got %f, expected %f (tol %g)", distTest, distTrue, TOL)
	}
}

func TestPointInPolygon(t *testing.T) {
	// central park -> inside
	if !pointInPolygon(Point{Lat: 40.7829, Lng: -73.9654}, GeoFence) {
		t.Errorf("expected Central Park to be inside GeoFence")
	}
	// fort lee nj -> outside
	if pointInPolygon(Point{Lat: 40.8509, Lng: -73.9701}, GeoFence) {
		t.Errorf("expected Fort Lee NJ to be outside GeoFence")
	}
	// horizontal edge test (must not divide by zero)
	square := []Point{
		{Lng: 0, Lat: 0},
		{Lng: 2, Lat: 0},
		{Lng: 2, Lat: 2},
		{Lng: 0, Lat: 2},
	}
	if !pointInPolygon(Point{Lng: 1, Lat: 1}, square) {
		t.Errorf("expected (1,1) inside square")
	}
	if pointInPolygon(Point{Lng: 3, Lat: 0}, square) {
		t.Errorf("expected (3,0) outside square")
	}
}
