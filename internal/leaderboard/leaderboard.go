package leaderboard

import (
	"context"
	"escapemanhattan/internal/database"
	"escapemanhattan/internal/geo"
	"log"
	"os"
	"sync"
	"time"
)

type Leaderboard struct {
	sync.Mutex
	Bike struct {
		LastUpdate int64
		Results    []geo.Escape
	}
	Run struct {
		LastUpdate int64
		Results    []geo.Escape
	}
}

// Initialize empty leaderboard object
var LB Leaderboard
var leaderboardSQL string

func init() {
	queryBytes1, _ := os.ReadFile("sql/leaderboard.sql")
	leaderboardSQL = string(queryBytes1)
}

func Update() {
	LB.Lock()
	defer LB.Unlock()

	log.Println("> updating leaderboard...")
	LB.Bike.Results = getTopEscapes(100, "bike")
	LB.Bike.LastUpdate = time.Now().Unix()
	log.Println("> finished updating leaderboard!")
}

func FindShortestEscapeDist(sportType string) float64 {
	LB.Lock()
	defer LB.Unlock()

	switch sportType {
	case "bike":

		// cycle through the biking leaderboard in reverse
		for i := len(LB.Bike.Results) - 1; i >= 0; i-- {
			if LB.Bike.Results[i].DistanceMeters > 0 {
				return LB.Bike.Results[i].DistanceMeters
			}

		}
	case "run":

		log.Printf("> ADD THIS")

	}

	return 0
}

func getTopEscapes(n int64, sport string) []geo.Escape {

	rows, err := database.Pool.Query(context.Background(), leaderboardSQL, sport, n)
	if err != nil {
		log.Printf("error: %s\n", err)
	}
	defer rows.Close()

	var results = make([]geo.Escape, n)
	i := 0
	for rows.Next() {
		log.Printf("> leaderboard - row: %d", i)
		rows.Scan(
			&results[i].EMID,
			&results[i].PlatformActivityId,
			&results[i].Date,
			&results[i].Platform,
			&results[i].ActivityName,
			&results[i].ActivityDistanceMeters,
			&results[i].StartIdx,
			&results[i].EndIdx,
			&results[i].GeoFenceContactIdx,
			&results[i].DistanceMeters,
			&results[i].DurationSeconds,
			&results[i].FirstName,
			&results[i].LastName,
			&results[i].Polyline,
		)

		// sanity check
		if i > 0 {
			if results[i].DistanceMeters <= results[i+1].DistanceMeters {
				panic("bad ordering from database!")
			}
		}

		// munge polyline string back to an array of points
		path := geo.DecodePolyline(results[i].Polyline)
		results[i].Path.Points = path.Points

		i++
	}
	return results
}
