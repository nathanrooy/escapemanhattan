package database

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool = initializePool()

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
