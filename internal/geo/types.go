package geo

type Point struct {
	Lng           float64
	Lat           float64
	Time          int64
	InsidePolygon bool
}

type Path struct {
	Points []Point
}

type Polygon struct {
	Perimeter []Point
}
