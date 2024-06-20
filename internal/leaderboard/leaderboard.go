package leaderboard

import (
	"errors"
	"log"
	"time"
)

type LeaderboardConfig struct {
	ResultsPerPage uint8
	MaxResults     uint16
	LastUpdateTime int64
	UpdateDelaySec uint16
}

type Leaderboard struct {
	Config LeaderboardConfig
	Bike   []ResultsPage
	Run    []ResultsPage
}

type ResultsPage []Result

type Result struct {
	EscapeAthleteID     string
	EscapeRank          uint64
	EscapeDistMeters    uint64
	EscapeTimeSec       uint64
	EscapeDisplayPath   string
	ActivityDateTime    string
	ActivityPlatform    string // strava, garmin, etc...
	ActivityPlatformURL string
	AthletePlatformURL  string
}

// Initialize empty leaderboard
var LB Leaderboard = Leaderboard{
	Config: LeaderboardConfig{
		ResultsPerPage: 25,
		MaxResults:     1000,
		UpdateDelaySec: 300,
	},
}

func Update() {
	log.Println("updating leaderboard...")
	LB.Config.LastUpdateTime = time.Now().Unix()

}

func GetResults(activityType string, pageNumber int8) (ResultsPage, error) {

	// First, let's check how old the current results are
	Update()

	log.Println(LB.Config.LastUpdateTime)

	switch activityType {
	case "bike":
		return LB.Bike[pageNumber], nil
	case "run":
		return LB.Run[pageNumber], nil
	default:
		return nil, errors.New("incorrect activity type specified")
	}
}
