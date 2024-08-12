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
	"strconv"
	"time"

	"escapemanhattan/internal/database"
	"escapemanhattan/internal/geo"
	"escapemanhattan/internal/leaderboard"
)

func AddNewUser(athleteId int64, accessToken string, refreshToken string, expiresAt int64, firstName string, lastName string) {
	log.Printf("> adding new strava user: %d\n", athleteId)

	// Format the timestamp in the desired SQL format (YYYY-MM-DD HH:MM:SS)
	joinTimeStamp := time.Now().UTC().Format("2006-01-02 15:04:05")

	// Prepare SQL
	sql := fmt.Sprintf(
		`INSERT INTO %s.subscribers.strava (id, emid, first_name, last_name, join_datetime, access_token, refresh_token, expires_at) VALUES($1, $2, $3, $4, $5, $6, $7, $8)`,
		os.Getenv("DB_DATABASE"),
	)

	// Add new user
	emid := database.NextEMID()
	result, err := database.Pool.Exec(context.Background(), sql, athleteId, emid, firstName, lastName, joinTimeStamp, accessToken, refreshToken, expiresAt)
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
		log.Printf("> successfully updated tokens for strava user: %d\n", tokens.AthleteId)
	} else {
		log.Printf("> failed to update tokens for strava user: %d\n", tokens.AthleteId)
	}
}

func getUserTokens(athleteId int64) Tokens {
	log.Printf("> getting user tokens for strava user: %d", athleteId)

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

	// Check to see if the current tokens are expired
	if tokens.ExpiresAt > time.Now().Unix() {
		log.Printf("> current user tokens are still valid\n")
		return tokens
	} else {
		log.Printf("> current user tokens have expired. contacting strava for updated tokens\n")
		refreshedTokens := refreshUserTokens(tokens)
		return refreshedTokens
	}
}

func refreshUserTokens(tokens Tokens) Tokens {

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
		updateUserTokens(refreshedTokens)
	}

	return refreshedTokens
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

func getStream(activityId int64, tokens Tokens) Streams {
	log.Printf("> getting data streams for activity: %d for strava user: %d", activityId, tokens.AthleteId)

	// create a new http request
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://www.strava.com/api/v3/activities/%d/streams?keys=latlng,time&key_by_type=true", activityId), nil)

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
	var streams Streams
	_ = json.Unmarshal(body, &streams)
	return streams
}

func ProcessNewActivity(stravaPost StravaPost) geo.Escape {

	log.Printf("> processing new activity: %d from strava user: %d", stravaPost.ObjectId, stravaPost.OwnerId)

	// Get user tokens and update if needed.
	tokens := getUserTokens(stravaPost.OwnerId)

	// Get the actual activity from Strava
	activity := getActivity(stravaPost.ObjectId, tokens)

	// We only want biking and running events for now...
	if !activity.IsManual && (activity.SportType == "Ride" || activity.SportType == "Run") {

		// We can reduce the number of api requests we make to strava by first
		// checking the activity type and the polyline for a potential escape.
		polylinePath := geo.DecodePolyline(activity.Map.Polyline)
		if geo.EscapePotential(polylinePath) {
			log.Printf("> the current activity has escape potential!")

			// If the polyline shows a potential escape attempt, we need to
			// make a second api request to strava. This is because the
			// polyline only includes details about position, not time. In
			// order to determine the validity of the escape attempt, we need
			// to get the full gps stream.
			streams := getStream(stravaPost.ObjectId, tokens)

			// Munge stream data into a usable path
			var streamPath geo.Path
			if streams.LatLng.OriginalSize != streams.Time.OriginalSize {
				log.Printf("> streams are not the same size!")
			} else {
				streamPath.Points = make([]geo.Point, streams.LatLng.OriginalSize)
				for i := range streams.Time.Data {
					streamPath.Points[i] = geo.Point{
						Lat:  streams.LatLng.Data[i][0],
						Lng:  streams.LatLng.Data[i][1],
						Time: streams.Time.Data[i],
					}
				}
			}

			// Compute best escape attempt (if any)
			startTime := time.Now()
			escapeAttempt := geo.FindBestEscape(streamPath)
			elapsed := time.Since(startTime)

			// If an actual escape attempt has been found, do some more processing
			if escapeAttempt.StartIdx != escapeAttempt.EndIdx {

				// Simplify the full gps stream using visvalingam
				startIdxSimplified, endIdxSimplified, pathSimplified := geo.SimplifyEscape(
					escapeAttempt.StartIdx,
					escapeAttempt.EndIdx,
					escapeAttempt.Path,
				)
				escapeAttempt.StartIdx = startIdxSimplified
				escapeAttempt.EndIdx = endIdxSimplified

				// dev only
				escapeAttempt.Path.Points = pathSimplified

				// Add some additional details to the escape attempt object
				escapeAttempt.Platform = "strava"
				escapeAttempt.ActivityName = activity.Name
				escapeAttempt.ActivityDistanceMeters = geo.PathDistance(streamPath)
				escapeAttempt.PlatformActivityId = strconv.FormatInt(stravaPost.ObjectId, 10)
				escapeAttempt.PlatformAthleteId = strconv.FormatInt(stravaPost.OwnerId, 10)
				escapeAttempt.Polyline = geo.EncodePolyline(pathSimplified)
				escapeAttempt.Date = activity.StartDateLocal
				switch activity.SportType {
				case "Ride":
					escapeAttempt.ActivityType = "bike"
				case "Run":
					escapeAttempt.ActivityType = "run"
				}

				// We just need to get the EMID now
				EMID, err := database.GetEMID(strconv.FormatInt(stravaPost.OwnerId, 10), "strava")
				if err != nil {
					log.Panicf("> COULD NOT NET EMID FOR STRAVA USER: %v", stravaPost.OwnerId)
				}
				escapeAttempt.EMID = EMID

				// Persist results
				database.SaveEscape(escapeAttempt)

				// If the current escape makes it onto the leaderboard, let's update the leaderboard
				if escapeAttempt.DistanceMeters > leaderboard.FindShortestEscapeDist(escapeAttempt.ActivityType) {
					leaderboard.Update()
				}

				log.Printf("> we found an escape attempt!")
				log.Printf("%d, %d, %0.2f", escapeAttempt.StartIdx, escapeAttempt.EndIdx, escapeAttempt.DistanceMeters)
				log.Printf("Function execution time: %0.4f", float64(elapsed.Seconds()))

				// dev
				return escapeAttempt

			}
		} else {
			log.Printf("> no escape potential detected in polyline...")
		}

	} else {
		log.Printf("> activity is either manual or something other than biking or running...")
	}

	// return escape object (dev only)
	var escapeAttempt geo.Escape
	return escapeAttempt
}
