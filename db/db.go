package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init(path string) {
	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("failed to open sqlite: %v", err)
	}

	DB.SetMaxOpenConns(1)

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to ping sqlite: %v", err)
	}

	migrate()
	log.Println("database ready:", path)
}

func migrate() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			username    TEXT NOT NULL UNIQUE,
			password    TEXT NOT NULL,
			phone       TEXT NOT NULL,
			email       TEXT NOT NULL UNIQUE,
			photo_url   TEXT NOT NULL DEFAULT '',
			status      TEXT NOT NULL DEFAULT 'pending',
			is_admin    INTEGER NOT NULL DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS locations (
			id             INTEGER PRIMARY KEY AUTOINCREMENT,
			lat            REAL NOT NULL,
			lng            REAL NOT NULL,
			radius_meters  REAL NOT NULL DEFAULT 100
		)`,

		`CREATE TABLE IF NOT EXISTS attendances (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL REFERENCES users(id),
			date       TEXT NOT NULL,
			check_in   DATETIME,
			check_out  DATETIME
		)`,

		`CREATE UNIQUE INDEX IF NOT EXISTS idx_attendance_user_date
			ON attendances(user_id, date)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatalf("migration failed: %v\nquery: %s", err, q)
		}
	}
}
