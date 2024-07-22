package database

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"escapemanhattan/internal/geo"
)

var Pool *pgxpool.Pool = initializePool()

var mutex sync.Mutex

const charset string = "abcdefghijklmnopqrstuvwxyz0123456789"

func initializePool() *pgxpool.Pool {

	// Prepare database connection string
	var dsn string = "postgresql://"
	dsn += os.Getenv("DB_USER") + ":"
	dsn += os.Getenv("DB_PSWD") + "@"
	dsn += os.Getenv("DB_HOST") + ":"
	dsn += os.Getenv("DB_PORT") + "/"
	dsn += os.Getenv("DB_DATABASE") + "?sslmode=verify-full"

	// Add pooling configs
	dsn += "&pool_max_conns=40"
	dsn += "&pool_max_conn_lifetime=300s"
	dsn += "&pool_max_conn_lifetime_jitter=30s"

	// Establish connection pool
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("error configuring database", err)
	}
	dbPool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err == nil {
		log.Println("database connection pool established.")
	} else {
		log.Fatal("error connecting to database", err)
	}
	return dbPool
}

// determine the next escape manhattan user id
func NextEMID() string {
	mutex.Lock()
	defer mutex.Unlock()

	// Begin trying to generate a new EMID
	var emidFinal string
	var counter int = 0
	for {
		// construct random string
		emid := make([]byte, 6)
		rand.Read(emid)
		for i := range emid {
			emid[i] = charset[int(emid[i])%len(charset)]

		}

		// query strava users
		sql := fmt.Sprintf(
			`select count(*) from %s.subscribers.strava where emid = $1`,
			os.Getenv("DB_DATABASE"),
		)
		row := Pool.QueryRow(context.Background(), sql, emid)
		var strava_count int = 1
		err := row.Scan(&strava_count)
		if err != nil {
			log.Println("error getting user count: %w", err)
		}

		// Ensure the current escape manhattan id is unique
		if strava_count == 0 {
			emidFinal = string(emid)
			break
		} else {
			counter += 1
		}

		// Safety
		if counter >= 20 {
			panic("Unable to generate a unique EMID!")
		}

	}
	return emidFinal
}

func SaveEscape(platform string, platformId string, activityId string, path geo.Path, startIdx int64, endIdx int64) {

	// platform
	// platform_user_id
	// platform_activity_id
	// compute distance
	// compute duration
	//
	// case platform
	// "strava"
	// "garmin"
	// activity type (running biking)

}

func DeleteEscape() {

}

func GetEscape() {

}
