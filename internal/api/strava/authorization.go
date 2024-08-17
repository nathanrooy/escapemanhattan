package strava

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"text/template"

	"escapemanhattan/internal/helpers/strava"
)

type StravaResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	Athlete      struct {
		ID        int64  `json:"id"`
		FirstName string `json:"firstname"`
		LastName  string `json:"lastname"`
	} `json:"athlete"`
}

func getTokensFromCode(code string) StravaResponse {

	// get user tokens from strava
	params := url.Values{}
	params.Add("client_id", os.Getenv("STRAVA_CLIENT_ID"))
	params.Add("client_secret", os.Getenv("STRAVA_CLIENT_SECRET"))
	params.Add("code", code)
	params.Add("grant_type", "authorization_code")
	resp, err := http.PostForm("https://www.strava.com/oauth/token", params)
	if err != nil {
		log.Printf("error getting user tokens from strava")
	}
	defer resp.Body.Close()

	// parse response from strava
	body, err := io.ReadAll(resp.Body)
	log.Printf("> body: %v", string(body))
	if err != nil {
		// handle error
		log.Println("failed to parse strava response")
	}
	var stravaResponse StravaResponse
	err = json.Unmarshal(body, &stravaResponse)
	if err != nil {
		// handle error
		log.Println("unmarshal strava response error")
	}
	return stravaResponse
}

func AuthorizationSuccessful(w http.ResponseWriter, r *http.Request) {
	log.Println("authorizing new strava user...")
	if r.Method == "GET" {

		// https://escapemanhattan.fun/api/strava/authorization-successful?state=&error=access_denied
		if r.URL.Query().Get("error") == "access_denied" {
			log.Printf("access denied")
		}

		var code string = r.URL.Query().Get("code")
		if code == "" {
			// when we failed to authenticate the new user
			log.Println("> failed to authenticate new user (no code from Strava)")

			return
		} else {

			// get tokens from Strava
			stravaResponse := getTokensFromCode(code)

			// persist new user credentials
			strava.AddNewUser(
				stravaResponse.Athlete.ID,
				stravaResponse.AccessToken,
				stravaResponse.RefreshToken,
				stravaResponse.ExpiresAt,
				stravaResponse.Athlete.FirstName,
				stravaResponse.Athlete.LastName,
			)

			// prepare template and return to user
			t, err := template.ParseFiles("web/templates/authorization-successful.html")
			err = t.Execute(
				w,
				map[string]interface{}{
					"firstName": stravaResponse.Athlete.FirstName,
					"lastName":  stravaResponse.Athlete.LastName,
				},
			)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	}
}
