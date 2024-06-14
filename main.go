package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"escapemanhattan/internal/api/strava"
	"escapemanhattan/internal/routes"

	"github.com/jackc/pgx/v5/pgxpool"
)

var dbpool *sql.DB

func init() {

	// construct connection string
	var dsn string = "postgresql://"
	dsn += os.Getenv("DB_USER") + ":"
	dsn += os.Getenv("DB_PSWD") + "@"
	dsn += os.Getenv("DB_HOST") + ":"
	dsn += os.Getenv("DB_PORT") + "/"
	dsn += os.Getenv("DB_DATABASE") + "?sslmode=verify-full"

	// add pooling configs
	dsn += "&pool_max_conns=40"
	dsn += "&pool_max_conn_lifetime=300s"
	dsn += "&pool_max_conn_lifetime_jitter=30s"

	log.Println(dsn)
	log.Println("test")
	log.Println(os.Getenv("DB_USER"))

	// establish connection pool
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("error configuring database", err)
	}
	dbpool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err == nil {
		log.Println("database connection pool established.")
	} else {
		log.Fatal("error connecting to database", err)
	}
	defer dbpool.Close()

	// establish leaderboard results

}

func main() {

	// Main routes
	http.HandleFunc("/", routes.Index)
	http.HandleFunc("/results", routes.Results)
	http.Handle("/web/static/", http.StripPrefix("/web/static/", http.FileServer(http.Dir("web/static/"))))

	// Strava integration
	http.HandleFunc("/api/strava/webhook", strava.Webhook)
	http.HandleFunc("/api/strava/authorization-successful", strava.AuthorizationSuccessful)

	//var port string = "3030"
	log.Printf("> service started...")
	http.ListenAndServe("0.0.0.0:"+os.Getenv("PORT"), nil)
}
