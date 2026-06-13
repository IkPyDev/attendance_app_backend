package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "./data/app.db")
	if err != nil {
		log.Fatal(err)
	}

	var checkInTime sql.NullTime
	err = db.QueryRow(`SELECT check_in FROM attendances LIMIT 1`).Scan(&checkInTime)
	fmt.Printf("err: %v, valid: %v, time: %v\n", err, checkInTime.Valid, checkInTime.Time)
}
