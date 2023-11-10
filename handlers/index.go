package handlers

import (
	"io"
	"log"
	"net/http"
	"strconv"
)

// func renderResponse(resultSet, )

func Index(w http.ResponseWriter, r *http.Request) {

	log.Printf("> home\n")

	// Parse out url parameters.
	urlParams := r.URL.Query()
	activityType := urlParams.Get("type")
	pageNum, err := strconv.ParseUint(urlParams.Get("page"), 10, 8)
	if err != nil {
		log.Printf("> failed to parse page number from url\n")
	}
	switch activityType {
	case "bike":
		log.Printf("> bike: page = %v\n", pageNum)

	case "run":
		log.Printf("> run: page = %v\n", pageNum)
	}

	// Refresh leaderboard (if necessary)
	// note that if the leaderboard is outdated, it will still be served to the
	// user because we are prioritizing speed over accuracy. Since leaderboard
	// refreshing should take less than a second, the next user to visit will
	// likey see the refreshed results.
	// need to account for concurrency, etc... don't refresh the leaderboard
	// if it's currrently in the process of refreshing the leaderboard!
	// defer utils.RefreshLeaderboard(leaderboard)

	w.Header().Add("Content-Type", "application/json")
	io.WriteString(w, `{"status":"ok"}`)
}