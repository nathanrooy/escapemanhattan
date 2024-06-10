package utils

import (
	"fmt"
)

type Point struct {
	X float64
	Y float64
	T int64
}

type Path struct {
	Points []Point
}

type Polygon []Point

func pointInPolygon(point Point, polygon Polygon) bool {
	var inside, t1, t2 bool = false, false, false
	var x, y float64 = point.X, point.Y

	// Iterate through each edge of the polygon
	for i, j := 0, 1; i < len(polygon); i, j = i+1, (j+1)%len(polygon) {
		fmt.Printf("%v %v\n", i, j)
		xi, yi := polygon[i].X, polygon[i].Y
		xj, yj := polygon[j].X, polygon[j].Y

		// Is the points y-coordinate within the current edges y-range?
		if (yi > y) != (yj > y) {
			t1 = true
		} else {
			t1 = false
		}

		// Is the current point in the half-plane left of the extended edge?
		if x < ((xj - xi) * (y - yi) / (yj - yi) + xi) {
			t2 = true
		} else {
			t2 = false
		}

		// If both tests pass, flip the inside bit
		if t1 && t2 {
			inside = !inside
		}
	}
	return inside
}

// func loadPolygon() {

// }

// func triangleOrientation() {

// }

// func polygonWindingOrder() {

// }

// func nearestPointOnPolygon(point Point, polygon Polygon) {
// 	var minDist float64 = 1000000
// 	var minIdx   uint64 = 0

// 	// Cycle through each point in polygon.
// 	for idx := 0; idx < len(polygon.Points); idx++ {
// 		dist = dist.Haversine(point, polygon.Points[idx])
// 		if dist < minDist {
// 			minDist = dist
// 			minIdx  = idx
// 		}
// 	}
// 	// return minDist, minIdx
// }

// func main() {

// 	var poly Polygon = []Point{
// 		{ X: 0, Y: 0, T: 0  },
// 		{ X: 1, Y: 0, T: 0  },
// 		{ X: 1, Y: 1, T: 0  },
// 		{ X: 0, Y: 1, T: 0  },
// 	}

// 	p := Point{ X: 0.5, Y: 0.5, T:0 }
// 	fmt.Printf(" poly: %v\n", poly)
// 	fmt.Printf("point: %v\n", p)

// 	inside := pointInPolygon(p, poly)
// 	fmt.Printf("inside: %t\n", inside)

// }
