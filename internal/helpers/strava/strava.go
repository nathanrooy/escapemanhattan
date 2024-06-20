package strava

import (
	"context"
	"fmt"
	"log"
	"os"

	"escapemanhattan/internal/database"
)

type Tokens struct {
	AccessToken  string `json:"access_token"`
	AthleteId    int64
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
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
