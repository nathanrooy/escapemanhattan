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

	// prepare data for template
	data := map[string]string{
		"StravaAuthorizationLink": make_strava_link_to_get_code(),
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
	params.Add("redirect_uri", "https://escapemanhattan.fun/integrations/strava/authorization-successful")
	return "https://www.strava.com/oauth/authorize?" + params.Encode()
}
