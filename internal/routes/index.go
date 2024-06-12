package routes

import (
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

// func renderResponse(resultSet, )

func Index(w http.ResponseWriter, r *http.Request) {

	log.Printf("> home\n")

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

	// prepare data for template
	data := map[string]interface{}{
		"stravaAuthorizationLink": make_strava_link_to_get_code(),
		"activityType":            activityType,
	}

	// pagination
	if 1 <= pageNum && pageNum < 10 {
		data["nextPage"] = pageNum + 1
	}
	if 1 < pageNum && pageNum <= 10 {
		data["lastPage"] = pageNum - 1
	}

	// prepare template and return to user
	t, err := template.ParseFiles("web/templates/index.html")
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func make_strava_link_to_get_code() string {
	params := url.Values{}
	params.Add("response_type", "code")
	params.Add("client_id", os.Getenv("STRAVA_CLIENT_ID"))
	params.Add("scope", "read,activity:write,activity:read_all")
	params.Add("approval_prompt", "auto")
	params.Add("redirect_uri", "https://escapemanhattan.fun/api/strava/authorization-successful")
	return "https://www.strava.com/oauth/authorize?" + params.Encode()
}
