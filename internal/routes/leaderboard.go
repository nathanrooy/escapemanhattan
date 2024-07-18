package routes

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"escapemanhattan/internal/leaderboard"
)

func Leaderboard(w http.ResponseWriter, r *http.Request) {

	// Parse out url parameters.
	urlParams := r.URL.Query()
	activityType := urlParams.Get("type")
	if activityType != "bike" && activityType != "run" {
		activityType = "bike"
	}

	// if no page number is present, we're probably on page 1
	pageNum, err := strconv.ParseInt(urlParams.Get("page"), 10, 8)
	if err != nil {
		pageNum = 1
	}

	// Refresh leaderboard (if necessary)
	// note that if the leaderboard is outdated, it will still be served to the
	// user because we are prioritizing speed over accuracy. Since the
	// leaderboard refreshing should take less than a second, the next user to
	// visit will likey see the refreshed results.

	leaderboard.Update()
	log.Println(leaderboard.LB.Config.LastUpdateTime)

	// prepare data for template
	data := map[string]interface{}{
		"activityType": activityType,
		"pageNum":      pageNum,
	}

	// pagination
	if 1 <= pageNum && pageNum < 10 {
		data["nextPage"] = pageNum + 1
	}
	if 1 < pageNum && pageNum <= 10 {
		data["lastPage"] = pageNum - 1
	}

	// prepare template and return to user
	t, err := template.ParseFiles("web/templates/leaderboard.html")
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
