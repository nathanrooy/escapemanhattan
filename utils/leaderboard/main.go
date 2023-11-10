package leaderboard

import (
	"log"
)

// max frequency we'll query the database for frontpage results
const minQueryPauseSec int8 = 5
const resultsPerPage int8 = 50
const maxResults int16 = 1000

type Leaderboard struct {
	ActivityType 	string  // bike / run / rollerblade / etc...
	TimeWindow 		string  // "month"/"year"/"all_time"
	Results			map[uint16]Result
}

type Result struct {
	EMID			string	// escape manhattan athlete id
	EscapeDistM		uint64	// escape distance in meters
	EscapeTimeS 	uint64	// escape duration in seconds
	ActivityURL		string
	ActivityDT		string
	ActivityServ	string 	// activity service (strava, etc...)
	ActivityPath	string  // polyline or path to polyline?
}

func updateLeaderboard() {

}

func getLeaderboard() {

}