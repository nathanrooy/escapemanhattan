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

type Escape struct {
	EMID                   string
	Path                   Path
	Polyline               string
	Date                   string
	DurationSeconds        int64
	DistanceMeters         float64
	GeoFenceContactIdx     int64
	StartIdx               int64
	EndIdx                 int64
	Platform               string
	PlatformAthleteId      string
	PlatformActivityId     string
	ActivityType           string
	ActivityName           string
	ActivityDistanceMeters float64
	FirstName              string
	LastName               string
}
