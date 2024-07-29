package routes

import (
	"html/template"
	"net/http"
	"strconv"
)

type CachedPage struct {
	HTML       string
	LastUpdate int64
}

type LeaderboardCache struct {
	Bike struct {
		Page []CachedPage
	}
	Run struct {
		Page []CachedPage
	}
}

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

	// Check leaderboard cache against latest leaderboard results
	// switch activityType {
	// case "bike":
	// 	if leaderboard.bike.page[pageNum].LastUpdate < LB.bike.LastUpdate
	// }

	//leaderboard.Update()
	//log.Println(leaderboard.LB.Config.LastUpdateTime)

	// dev
	//getTopEscapes(100, "bike")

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
