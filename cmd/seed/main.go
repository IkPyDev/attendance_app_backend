// Bir marta ishga tushiriladi: admin user va lokatsiya yaratadi
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func main() {
	dbPath := "./data/app.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	hash, _ := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	_, err = db.Exec(`
		INSERT OR IGNORE INTO users (username, password, phone, email, photo_url, status, is_admin)
		VALUES ('ikpydev', ?, '+998993451812', 'ikpydev@gmail.com', '', 'approved', 1)
	`, string(hash))
	if err != nil {
		log.Fatal("admin insert:", err)
	}
	fmt.Println("admin user created — username: ikpydev, password: 12345678")

	// Default lokatsiya (Toshkent markazi, 100m radius)
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM locations`).Scan(&count)
	if count == 0 {
		_, err = db.Exec(`INSERT INTO locations (lat, lng, radius_meters) VALUES (41.3288231, 69.2752801, 20)`)
		if err != nil {
			log.Fatal("location insert:", err)
		}
		fmt.Println("default location set: lat=41.3288231, lng=69.2752801, radius=20m")
	} else {
		fmt.Println("location already exists, skipped")
	}
}
