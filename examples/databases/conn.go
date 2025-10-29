package main

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"

	"fmt"
	"log"
	"os"
)

var db_path = os.Getenv("DB_PATH")

func connectDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", db_path)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
		return nil, err
	}
	// verify connection
	if err = db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
		return nil, err
	}
	return db, nil
}

func QueryTable(table string) (*sql.Rows, error) {
	db, err := connectDB()
	if err != nil {
		// If connectDB returns a non-fatal error, propagate it to the caller.
		return nil, err
	}

	// Perform the query. Caller is responsible for closing rows.
	rows, qryErr := db.QueryContext(context.Background(), fmt.Sprintf("SELECT * FROM %s", table))
	if qryErr != nil {
		// Close DB on query error since we won't return rows.
		_ = db.Close()
		return nil, qryErr
	}

	return rows, nil
}
