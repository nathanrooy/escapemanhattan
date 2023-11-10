package main

import (
	"log"
	"net/http"
	"strings"

	"escapemanhattan/handlers"
	"escapemanhattan/api/strava"
	// "escapemanhattan/leaderboard"s
)

// var lastDBUpdate int64 = 0
// var leaderboardBike Leaderboard = getLeaderboard()
// var leaderboardRun  Leaderboard = getLeaderboard()

// func init() {
// 	// get initial leaderboard results


// }

// func handler(h http.HandlerFunc) {
// 	return func
// }

func mux(w http.ResponseWriter, r *http.Request) {
	log.Printf("> mux\n")
	var h http.HandlerFunc

	// Slit-Switch pattern from: https://benhoyt.com/writings/go-routing/
	p := strings.Split(r.URL.Path, "/")[1:]
    n := len(p)

	log.Print("%v %v\n" ,p, n)

	switch {
	case p[0] == "api" && p[1] == "strava" && p[2] == "webhook": 
		h = strava.Webhook
	default:
		h = handlers.Index
	}
	h.ServeHTTP(w, r)
}

func main() {

	log.Printf("> service started on 8080")
	
	err := http.ListenAndServe(":8080", http.HandlerFunc(mux))
	if err != nil {
		log.Fatal(err)
	}
}