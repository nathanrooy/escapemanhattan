package strava

type Tokens struct {
	AccessToken  string `json:"access_token"`
	AthleteId    int64
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
}

type Streams struct {
	LatLng struct {
		Data         [][2]float64 `json:"data"`
		SeriesType   string       `json:"series_type"`
		OriginalSize int64        `json:"original_size"`
		Resolution   string       `json:"resolution"`
	} `json:"latlng"`
	Time struct {
		Data         []int64 `json:"data"`
		SeriesType   string  `json:"series_type"`
		OriginalSize int64   `json:"original_size"`
		Resolution   string  `json:"resolution"`
	} `json:"time"`
}

type StravaPost struct {
	AspectType     string `json:"aspect_type"`
	EventTime      int64  `json:"event_time"`
	ObjectId       int64  `json:"object_id"`
	ObjectType     string `json:"object_type"`
	OwnerId        int64  `json:"owner_id"`
	SubscriptionId int64  `json:"subscription_id"`
	Updates        struct {
		Authorized string `json:"authorized"`
	} `json:"updates"`
}

type Activity struct {
	Name               string  `json:"name"`
	Distance           float64 `json:"distance"`
	TotalElevationGain float64 `json:"total_elevation_gain"`
	Id                 int64   `json:"id"`
	IsManual           bool    `json:"manual"`
	StartDate          string  `json:"start_date"`
	StartDateLocal     string  `json:"start_date_local"`
	Trainer            bool    `json:"trainer"`
	SportType          string  `json:"sport_type"`
	Map                struct {
		Id              string `json:"id"`
		Polyline        string `json:"polyline"`
		PolylineSummary string `json:"summary_polyline"`
	} `json:"map"`
}
