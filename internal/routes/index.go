package routes

import (
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
)

// func renderResponse(resultSet, )

func Index(w http.ResponseWriter, r *http.Request) {

	log.Printf("> home\n")

	// populate template data
	data := map[string]interface{}{
		"stravaAuthorizationLink": createStravaAuthorizationLink(),
	}

	// prepare template and return to user
	t, err := template.ParseFiles("web/templates/index.html")
	err = t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func createStravaAuthorizationLink() string {
	params := url.Values{}
	params.Add("response_type", "code")
	params.Add("client_id", os.Getenv("STRAVA_CLIENT_ID"))
	params.Add("scope", "read,activity:write,activity:read_all")
	params.Add("approval_prompt", "auto")
	params.Add("redirect_uri", "https://escapemanhattan.fun/api/strava/authorization-successful")
	return "https://www.strava.com/oauth/authorize?" + params.Encode()
}
