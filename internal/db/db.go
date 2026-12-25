package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(databaseURL string) (*sql.DB, error) {
	// Database connection logic goes here
	db, err := sql.Open("pgx", databaseURL) // creates the pool (*sql.DB) but doesn't connect yet;
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)                 // max connections in use at the same time; extra queries wait for a free one
	db.SetMaxIdleConns(25)                 // max open but unused connections kept ready for the next query
	db.SetConnMaxLifetime(5 * time.Minute) // replace each connection with a fresh one once it's 5 minutes old

	//fail fast
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil { // PingContext establishes a connection to the database and verifies that it's alive
		db.Close() // close the pool if ping fails
		return nil, fmt.Errorf("failed to ping/connect to database: %w", err)
	}

	return db, nil
}
