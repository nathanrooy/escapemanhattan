package main

import (
	"log"
	"net/http"
	"os"

	"escapemanhattan/internal/api/strava"
	stravaHelpers "escapemanhattan/internal/helpers/strava"
	"escapemanhattan/internal/leaderboard"
	"escapemanhattan/internal/routes"
)

func main() {

	// Populate leaderboard with results
	leaderboard.Update()

	// DEV
	stravaHelpers.ProcessNewActivity(3677740, 2728848601)

	// Main routes
	http.HandleFunc("/", routes.Index)
	http.HandleFunc("/results", routes.Results)
	http.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static/"))))

	// Strava integration
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/strava/authorization-successful", strava.AuthorizationSuccessful)

	log.Printf("> service started on port:" + os.Getenv("PORT"))
	http.ListenAndServe("0.0.0.0:"+os.Getenv("PORT"), nil)
}
