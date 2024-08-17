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

func GetEMID(athleteId string, platform string) (string, error) {
	var sql, emid string
	switch platform {
	case "strava":
		sql = fmt.Sprintf(
			`select emid from %s.subscribers.%s where id = $1 limit 1`,
			os.Getenv("DB_DATABASE"),
			platform,
		)
	}
	err := Pool.QueryRow(context.Background(), sql, athleteId).Scan(&emid)
	if err != nil {
		log.Printf("> Could not find EMID for %v %v: %v", athleteId, platform, err)
	}
	return emid, err
}

func saveEscapeDetails(escape geo.Escape) {

	sql := fmt.Sprintf(
		`INSERT INTO %s.escapes.details 
		(
			emid,
			activity_id,
			activity_date,
			activity_type,
			activity_platform,
			activity_name,
			activity_distance_meters,
			start_idx,
			end_idx,
			geofence_contact_idx,
			distance_meters,
			duration_seconds
		)
		VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (emid, activity_id) DO UPDATE SET 
		activity_date = $3,
		activity_type = $4,
		activity_platform = $5,
		activity_name = $6,
		activity_distance_meters = $7,
		start_idx = $8,
		end_idx = $9,
		geofence_contact_idx = $10,
		distance_meters = $11,
		duration_seconds = $12`,
		os.Getenv("DB_DATABASE"),
	)

	result, err := Pool.Exec(
		context.Background(),
		sql,
		escape.EMID,
		escape.PlatformActivityId,
		escape.Date,
		escape.ActivityType,
		escape.Platform,
		escape.ActivityName,
		escape.ActivityDistanceMeters,
		escape.StartIdx,
		escape.EndIdx,
		escape.GeoFenceContactIdx,
		escape.DistanceMeters,
		escape.DurationSeconds,
	)

	if err != nil {
		log.Printf("error: %s\n", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 1 {
		log.Printf("> successfully added escape details for emid: %s (activity: %s - %s)",
			escape.EMID,
			escape.PlatformActivityId,
			escape.Platform,
		)
	} else {
		log.Printf(
			"> failed to add escape details for emid: %s (activity: %s - %s)",
			escape.EMID,
			escape.PlatformActivityId,
			escape.Platform,
		)
	}
}

func saveEscapePath(escape geo.Escape) {

	sql := fmt.Sprintf(
		`INSERT INTO %s.escapes.paths
		(
			emid,
			activity_id,
			polyline
		)
		VALUES($1, $2, $3)
		ON CONFLICT (emid, activity_id) DO UPDATE SET 
		polyline = $3`,
		os.Getenv("DB_DATABASE"),
	)

	result, err := Pool.Exec(
		context.Background(),
		sql,
		escape.EMID,
		escape.PlatformActivityId,
		escape.Polyline,
	)

	if err != nil {
		log.Printf("error: %s\n", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 1 {
		log.Printf("> successfully added escape path for emid: %s (activity: %s - %s)",
			escape.EMID,
			escape.PlatformActivityId,
			escape.Platform,
		)
	} else {
		log.Printf(
			"> failed to add escape path for emid: %s (activity: %s - %s)",
			escape.EMID,
			escape.PlatformActivityId,
			escape.Platform,
		)
	}

}

func SaveEscape(escape geo.Escape) {
	saveEscapeDetails(escape)
	saveEscapePath(escape)
}

func GetEscape(emid string, activityId string) geo.Escape {
	sql := fmt.Sprintf(`
		select
			emid,
			activity_id,
			to_char(activity_date, 'YYYY-MM-DD') as activity_date,
			activity_type,
			activity_platform,
			start_idx,
			end_idx,
			geofence_contact_idx,
			distance_meters,
			duration_seconds,
			polyline
		from %s. escapes.details
		inner join escapes.paths using(emid, activity_id)
		where activity_id = $1
		and emid = $2`,
		os.Getenv("DB_DATABASE"),
	)

	result := Pool.QueryRow(context.Background(), sql, activityId, emid)

	var escape geo.Escape
	err := result.Scan(
		&escape.EMID,
		&escape.PlatformActivityId,
		&escape.Date,
		&escape.ActivityType,
		&escape.Platform,
		&escape.StartIdx,
		&escape.EndIdx,
		&escape.GeoFenceContactIdx,
		&escape.DistanceMeters,
		&escape.DurationSeconds,
		&escape.Polyline,
	)

	if err != nil {
		log.Println("error:", err)
	}

	return escape
}

func DeleteEscape() {

}
