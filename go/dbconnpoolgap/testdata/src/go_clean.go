package main

import (
	"database/sql"
	"time"
)

func connectClean() {
	db, err := sql.Open("postgres", "dsn")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(25)
	db.SetConnMaxLifetime(30 * time.Minute)
	_ = db
}
