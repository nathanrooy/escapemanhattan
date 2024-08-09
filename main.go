package main

import (
	"log"
	"net/http"
	"os"

	"escapemanhattan/internal/api/strava"
	"escapemanhattan/internal/leaderboard"
	"escapemanhattan/internal/routes"
)

func main() {

	// Populate leaderboard with results
	leaderboard.Update()

	log.Printf("%v", leaderboard.LB.Bike)

	// Initialize leaderboard cache
	routes.InitializeLeaderboardCache()

	// Main routes
	http.HandleFunc("/", routes.Index)
	http.HandleFunc("/athlete/", routes.Athlete)
	http.HandleFunc("/leaderboard", routes.Leaderboard)
	http.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static/"))))

	// local dev/debug only
	http.HandleFunc("/dev", routes.Dev)

	// Strava integration
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/strava/authorization-successful", strava.AuthorizationSuccessful)

	log.Printf("> service started on port:" + os.Getenv("PORT"))
	http.ListenAndServe("0.0.0.0:"+os.Getenv("PORT"), nil)
}
