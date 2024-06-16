package strava

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Tokens struct {
	AccessToken  string `json:"access_token"`
	AthleteId    int64
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
}

func AddNewUser(db *pgxpool.Pool, athleteId int64, accessToken string, refreshToken string, expiresAt int64) {
	log.Printf("adding new strava user: %v\n", athleteId)

	tokens := Tokens{
		AccessToken:  accessToken,
		AthleteId:    athleteId,
		ExpiresAt:    expiresAt,
		RefreshToken: refreshToken,
	}

	updateUserTokens(db, tokens)
	//database.AddEvent(fmt.Sprintf("%d", athleteId), "strava", database.NewUser, db)
}

func updateUserTokens(db *pgxpool.Pool, tokens Tokens) {
	sql := fmt.Sprintf(
		`INSERT INTO %s.subscribers.strava (id, access_token, refresh_token, expires_at) VALUES($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET access_token = $2, refresh_token = $3, expires_at = $4;`,
		os.Getenv("DB_DATABASE"),
	)

	result, err := db.Exec(context.Background(), sql, tokens.AthleteId, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresAt)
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
