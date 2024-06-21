package strava

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"escapemanhattan/internal/database"
)

type Tokens struct {
	AccessToken  string `json:"access_token"`
	AthleteId    int64
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
}

type Activity struct {
	Name      string
	Id        int64
	Manual    bool
	StartDate string
	Trainer   bool
	Type      string
	Map       struct {
		Id       string
		Polyline string
	}
}

func AddNewUser(athleteId int64, accessToken string, refreshToken string, expiresAt int64, firstName string, lastName string) {
	log.Printf("> adding new strava user: %d\n", athleteId)

	// Prepare SQL
	sql := fmt.Sprintf(
		`INSERT INTO %s.subscribers.strava (id, emid, first_name, last_name, access_token, refresh_token, expires_at) VALUES($1, $2, $3, $4, $5, $6, $7)`,
		os.Getenv("DB_DATABASE"),
	)

	// Add new user
	emid := database.NextEMID()
	result, err := database.Pool.Exec(context.Background(), sql, athleteId, emid, firstName, lastName, accessToken, refreshToken, expiresAt)
	if err != nil {
		log.Printf("> db-err: %s\n", err)
	}

	// Determine if the new row addition was successful
	rowsAffected := result.RowsAffected()
	if rowsAffected == 1 {
		log.Printf("> successfully added strava user: %d\n", athleteId)
	} else {
		log.Printf("> failed to add new strava user: %d\n", athleteId)
	}
}

func DeleteUser(athleteId int64) {
	log.Printf("> Deleting strava user: %d\n", athleteId)
	sql := fmt.Sprintf(
		`DELETE FROM %s.subscribers.strava WHERE id = $1`,
		os.Getenv("DB_DATABASE"),
	)
	result, err := database.Pool.Exec(context.Background(), sql, athleteId)
	if err != nil {
		log.Printf("> db-err: %s\n", err)
	}
	rowsAffected := result.RowsAffected()
	if rowsAffected == 1 {
		log.Printf("> successfully deleted strava user: %d\n", athleteId)
	} else {
		log.Printf("> failed to delete strava user: %d\n", athleteId)
	}
}

func updateUserTokens(tokens Tokens) {
	sql := fmt.Sprintf(
		`INSERT INTO %s.subscribers.strava (id, access_token, refresh_token, expires_at) VALUES($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET access_token = $2, refresh_token = $3, expires_at = $4;`,
		os.Getenv("DB_DATABASE"),
	)

	result, err := database.Pool.Exec(context.Background(), sql, tokens.AthleteId, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresAt)
	if err != nil {
		log.Printf("> db-err: %s\n", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 1 {
		log.Printf("> successfully updated tokens for strava user \"%v\"\n", tokens.AthleteId)
	} else {
		log.Printf("> failed to update tokens for strava user \"%v\"\n", tokens.AthleteId)
	}
}

func getUserTokens(athleteId int64) Tokens {
	log.Printf("> gerring user tokens for strava user: %d", athleteId)

	// Get tokens for current user
	sql := fmt.Sprintf(
		`SELECT id, access_token, refresh_token, expires_at FROM %s.subscribers.strava WHERE id = $1 LIMIT 1`,
		os.Getenv("DB_DATABASE"),
	)
	result := database.Pool.QueryRow(context.Background(), sql, athleteId)

	// Parse results
	var tokens Tokens
	err := result.Scan(&tokens.AthleteId, &tokens.AccessToken, &tokens.RefreshToken, &tokens.ExpiresAt)
	if err != nil {
		log.Println("error getting user count: %w", err)
	}

	return tokens
}

func refreshUserTokens(tokens Tokens) Tokens {

	// Check to see if the current tokens are expired
	if tokens.ExpiresAt > time.Now().Unix() {
		log.Printf("> current user tokens are still valid\n")
		return tokens
	} else {
		log.Printf("> current user tokens have expired. contacting strava for updated tokens\n")

		// construct call for strava
		params := url.Values{}
		params.Add("client_id", os.Getenv("STRAVA_CLIENT_ID"))
		params.Add("client_secret", os.Getenv("STRAVA_CLIENT_SECRET"))
		params.Add("refresh_token", tokens.RefreshToken)
		params.Add("grant_type", "refresh_token")

		// get updated tokens from strava
		resp, err := http.PostForm("https://www.strava.com/oauth/token", params)
		if err != nil {
			log.Printf("error refreshing user tokens from strava")
		}
		defer resp.Body.Close()

		// parse response
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			// handle error
		}
		var refreshedTokens Tokens
		err = json.Unmarshal(body, &refreshedTokens)
		if err != nil {
			log.Printf("> token unmarshal error: %v", err)
		}
		refreshedTokens.AthleteId = tokens.AthleteId

		// persist the updated tokens
		if refreshedTokens.ExpiresAt > tokens.ExpiresAt {
			updateUserTokens(tokens)
		}

		return refreshedTokens
	}
}

func getActivity(activityId int64, tokens Tokens) Activity {
	log.Printf("> getting activity: %d for strava user: %d", activityId, tokens.AthleteId)

	// create a new http request
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://www.strava.com/api/v3/activities/%v", activityId), nil)

	// set the authorization header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %v", tokens.AccessToken))

	// send the request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// Read the response body.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// Munge response body.
	var activity Activity
	_ = json.Unmarshal(body, &activity)
	return activity
}

func ProcessNewActivity(athleteId int64, activityId int64) {

	log.Printf("> processing new activity: %d from strava user: %d", athleteId, activityId)

	// Get user tokens and update if needed.
	oldTokens := getUserTokens(athleteId)
	tokens := refreshUserTokens(oldTokens)

	// Persist the latest tokens (if necessary)
	if tokens.ExpiresAt > oldTokens.ExpiresAt {
		log.Printf("> persisting updated tokens for strava user: %d", athleteId)
		updateUserTokens(tokens)
	}

	// Get the actual activity from Strava
	activity := getActivity(activityId, tokens)

	// Compute escapes (if any)
	log.Printf("> activity title: %s\n", activity.Name)
	log.Printf("> activity polyline: %s\n", activity.Map.Polyline)

	// Persist original polyline fo

}
