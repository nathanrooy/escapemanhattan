package cache

import ()

// Cache the leaderboard pages so as to minimize the number of queries
// made to the database while also ensuring a lower latency when serving
// results to the user.

// activity types: [ bike | run ]
// timeframe: [ this month | this year | all time ]
// top 1k results per activity per timeframe

// Note that when an expired page is requested, the expired page is still served
// to the user who requested it. Simultaneously, the cache for that expired page 
// is refreshed in the background and will be served to the next user who 
// requests it. Speed is the priority.

type Cache map[string]Document
type Document struct {
	ExpiresAt 	int64
	Contents 	string
	Update      func
}

func main() {

}