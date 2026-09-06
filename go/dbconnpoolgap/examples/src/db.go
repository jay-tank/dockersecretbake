package main

import "database/sql"

func connectBad() {
	// DP001: no SetConnMaxLifetime call anywhere nearby.
	db, err := sql.Open("postgres", "dsn")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	_ = db
}

func main() {
	connectBad()
}
