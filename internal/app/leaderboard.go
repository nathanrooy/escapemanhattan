package app

// max frequency we'll query the database for frontpage results
const minQueryPauseSec int8 = 5
const resultsPerPage int8 = 50
const maxResults int16 = 1000

type Leaderboard struct {
	ActivityType string // bike or run
	Results      map[uint16]Result
}

type Result struct {
	EMID            string // escape manhattan athlete id
	EscapeDistM     uint64 // escape distance in meters
	EscapeTimeS     uint64 // escape duration in seconds
	ActivityURL     string
	ActivityDT      string
	ActivityService string // activity service (strava, etc...)
	ActivityPath    string
}

func updateLeaderboard() {

}

func getLeaderboard() {

}
