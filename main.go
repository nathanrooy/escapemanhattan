package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"escapemanhattan/handlers"
	"escapemanhattan/api/strava"
	// "escapemanhattan/leaderboard"
)

// var lastDBUpdate int64 = 0
// var leaderboardBike Leaderboard = getLeaderboard()
// var leaderboardRun  Leaderboard = getLeaderboard()

// func init() {
// 	// get initial leaderboard results


// }

func main() {
	http.HandleFunc("/", handlers.Index)
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/garmin/webhook", handlers.Index)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// "/integrations/strava/authorization-successful"
	// "/integrations/strava/final"
	// "/integrations/strava/"

	var port string = os.Getenv("PORT")
	log.Printf("> service started on %v", port)
	err := http.ListenAndServe(fmt.Sprintf(":%v", port), nil)
	if err != nil {
		log.Fatal(err)
	}
}
