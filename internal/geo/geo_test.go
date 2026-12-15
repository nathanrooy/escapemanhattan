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

func TestExitAndCutoffInterpolation(t *testing.T) {
	// unit square: segment from (1,1,t=0) to (3,1,t=100) exits at (2,1,t=50)
	square := []Point{{Lng: 0, Lat: 0}, {Lng: 2, Lat: 0}, {Lng: 2, Lat: 2}, {Lng: 0, Lat: 2}}
	exit := geofenceExitPoint(Point{Lng: 1, Lat: 1, Time: 0}, Point{Lng: 3, Lat: 1, Time: 100}, square)
	if math.Abs(exit.Lng-2) > 1e-9 || math.Abs(exit.Lat-1) > 1e-9 || exit.Time != 50 {
		t.Fatalf("unexpected square exit: %+v", exit)
	}

	// real geofence: exit + long edge straddling the 24h cutoff
	pts := []Point{
		{Lat: 40.7829, Lng: -73.9654, Time: 0},      // inside manhattan
		{Lat: 40.8400, Lng: -73.9400, Time: 1000},   // inside manhattan
		{Lat: 40.8550, Lng: -73.9700, Time: 1200},   // outside (nj)
		{Lat: 40.9200, Lng: -73.9600, Time: 4000},   // ~5 mi north
		{Lat: 41.5000, Lng: -73.9600, Time: 100000}, // >24h later -> interpolated at 24h
	}
	esc := FindBestEscape(pts)
	if esc.DistanceMeters <= 0 || esc.DurationSeconds != EscapeWindowSeconds {
		t.Fatalf("expected 24h-capped escape, got %+v", esc)
	}
	if esc.PathDistanceMeters < esc.DistanceMeters {
		t.Fatalf("expected PathDistanceMeters (%.2f) >= DistanceMeters (%.2f)", esc.PathDistanceMeters, esc.DistanceMeters)
	}
	if math.Abs(Haversine(esc.PointManhattan, esc.PointFurthest)-esc.DistanceMeters) > 1e-6 {
		t.Fatalf("PointManhattan %+v distance to PointFurthest does not match DistanceMeters %.2f", esc.PointManhattan, esc.DistanceMeters)
	}
	if esc.PointExit.Time <= pts[1].Time || esc.PointExit.Time >= pts[2].Time {
		t.Fatalf("expected interpolated exit time between %d and %d, got %d", pts[1].Time, pts[2].Time, esc.PointExit.Time)
	}

	before, escape, after := SimplifyEscape(esc, pts)
	if len(before) < 2 || len(escape) < 2 || len(after) < 2 {
		t.Fatalf("expected non-empty segments, got %d/%d/%d", len(before), len(escape), len(after))
	}
	if !sameCoords(before[len(before)-1], esc.PointExit) || !sameCoords(escape[0], esc.PointExit) {
		t.Errorf("before/escape do not meet at PointExit: beforeEnd=%+v escapeStart=%+v exit=%+v", before[len(before)-1], escape[0], esc.PointExit)
	}
	if !sameCoords(escape[len(escape)-1], esc.PointFurthest) || !sameCoords(after[0], esc.PointFurthest) {
		t.Errorf("escape/after do not meet at PointFurthest: escapeEnd=%+v afterStart=%+v furthest=%+v", escape[len(escape)-1], after[0], esc.PointFurthest)
	}
}
