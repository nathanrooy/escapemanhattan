package main

import (
	"log"
	"net/http"
	"os"

	"escapemanhattan/internal/api/strava"
	"escapemanhattan/internal/routes"
)

// var lastDBUpdate int64 = 0
// var leaderboardBike Leaderboard = getLeaderboard()
// var leaderboardRun  Leaderboard = getLeaderboard()

// func init() {
// 	// get initial leaderboard results

// }

func main() {

	// Main routes
	http.HandleFunc("/", routes.Index)
	http.HandleFunc("/results", routes.Results)
	http.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static/"))))

	// Strava integration
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/strava/authorization-successful", strava.AuthorizationSuccessful)

	//var port string = "3030"
	log.Printf("> service started...")
	http.ListenAndServe("0.0.0.0:"+os.Getenv("PORT"), nil)
}
