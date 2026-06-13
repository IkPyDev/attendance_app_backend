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

	var checkInStr sql.NullString
	err = db.QueryRow(`SELECT check_in FROM attendances LIMIT 1`).Scan(&checkInStr)
	fmt.Printf("err: %v, valid: %v, string: %v\n", err, checkInStr.Valid, checkInStr.String)
}
