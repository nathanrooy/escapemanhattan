package routes

import (
	"bytes"
	"escapemanhattan/internal/leaderboard"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type CachedPage struct {
	HTML       bytes.Buffer
	LastUpdate int64
}

type LeaderboardHTMLCache struct {
	Bike struct {
		Page []CachedPage
	}
	Run struct {
		Page []CachedPage
	}
}

var LBCache LeaderboardHTMLCache

func InitializeLeaderboardCache() {
	LBCache.Bike.Page = make([]CachedPage, 10)
	for i := range LBCache.Bike.Page {
		LBCache.Bike.Page[i].LastUpdate = 0
	}
}

func assembleDataForTemplate(sport string, page int64) {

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

	// debug
	log.Printf("leaderboard/%s/page-%d\n", activityType, pageNum)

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

	// determine if the leaderboard cache is still valid by checking against the current leaderboard results
	switch activityType {
	case "bike":
		if LBCache.Bike.Page[pageNum].LastUpdate < leaderboard.LB.Bike.LastUpdate {
			log.Println("Update the leaderboard cache!")
			// mutex.lock()
			// update html
			// update leaderboard with new html
			// unlock()

			// prepare template and return to user
			t, err := template.ParseFiles("web/templates/leaderboard.html")
			err = t.Execute(&LBCache.Bike.Page[pageNum].HTML, data)
			if err != nil {
				log.Printf("> error rendering template")
			}
			LBCache.Bike.Page[pageNum].LastUpdate = leaderboard.LB.Bike.LastUpdate
		} else {
			log.Println("cache is still valid")
		}
	}

	switch activityType {
	case "bike":
		w.Write(LBCache.Bike.Page[pageNum].HTML.Bytes())
	}
}
