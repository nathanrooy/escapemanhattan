package main

import (
	"fmt"
	"log"
	"net/http"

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
	http.HandleFunc("/", routes.Index)
	http.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static/"))))

	// Strava integration
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/strava/authorization_successful", strava.AuthorizationSuccessful)
	// "/integrations/strava/authorization-successful"
	// "/integrations/strava/final"

	// var port string = os.Getenv("PORT")
	var port string = "3030"
	log.Printf("> service started on %v", port)
	err := http.ListenAndServe(fmt.Sprintf(":%v", port), nil)
	if err != nil {
		log.Fatal(err)
	}
}
