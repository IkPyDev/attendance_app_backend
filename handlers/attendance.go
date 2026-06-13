package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"ikrombek-backend/db"

	"github.com/gin-gonic/gin"
)

type AttendanceHandler struct{}

// CheckIn godoc
// @Summary      Record check-in time
// @Tags         attendance
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      409  {object}  map[string]string
// @Router       /attendance/checkin [post]
func (h *AttendanceHandler) CheckIn(c *gin.Context) {
	userID, _ := c.Get("user_id")
	today := time.Now().Format("2006-01-02")
	now := time.Now().UTC()

	var existing sql.NullString
	db.DB.QueryRow(
		`SELECT check_in FROM attendances WHERE user_id = ? AND date = ?`, userID, today,
	).Scan(&existing)

	if existing.Valid {
		c.JSON(http.StatusConflict, gin.H{"error": "already checked in today"})
		return
	}

	_, err := db.DB.Exec(
		`INSERT INTO attendances (user_id, date, check_in) VALUES (?, ?, ?)`,
		userID, today, now.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "checked in", "time": now})
}

// CheckOut godoc
// @Summary      Record check-out time
// @Tags         attendance
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /attendance/checkout [post]
func (h *AttendanceHandler) CheckOut(c *gin.Context) {
	userID, _ := c.Get("user_id")
	today := time.Now().Format("2006-01-02")
	now := time.Now().UTC()

	var checkIn sql.NullString
	var checkOut sql.NullString
	db.DB.QueryRow(
		`SELECT check_in, check_out FROM attendances WHERE user_id = ? AND date = ?`, userID, today,
	).Scan(&checkIn, &checkOut)

	if !checkIn.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "not checked in yet"})
		return
	}
	if checkOut.Valid {
		c.JSON(http.StatusConflict, gin.H{"error": "already checked out today"})
		return
	}

	_, err := db.DB.Exec(
		`UPDATE attendances SET check_out = ? WHERE user_id = ? AND date = ?`,
		now.Format("2006-01-02 15:04:05"), userID, today,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "checked out", "time": now})
}

// DailyReport godoc
// @Summary      Get daily attendance report
// @Tags         attendance
// @Security     BearerAuth
// @Produce      json
// @Param        date  query  string  false  "Date in YYYY-MM-DD format (default: today)"
// @Success      200  {array}   map[string]interface{}
// @Router       /attendance/daily [get]
func (h *AttendanceHandler) DailyReport(c *gin.Context) {
	date := c.DefaultQuery("date", time.Now().Format("2006-01-02"))

	rows, err := db.DB.Query(`
		SELECT u.id, u.username, u.photo_url, a.check_in, a.check_out
		FROM users u
		LEFT JOIN attendances a ON a.user_id = u.id AND a.date = ?
		WHERE u.is_admin = 0 AND u.status = 'approved'
		ORDER BY u.username
	`, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}
	defer rows.Close()

	report := []gin.H{}
	for rows.Next() {
		var uid int64
		var username, photoURL string
		var checkIn, checkOut sql.NullString

		if err := rows.Scan(&uid, &username, &photoURL, &checkIn, &checkOut); err != nil {
			continue
		}

		entry := gin.H{
			"user_id":   uid,
			"username":  username,
			"photo_url": photoURL,
			"date":      date,
			"check_in":  nil,
			"check_out": nil,
		}
		if checkIn.Valid {
			entry["check_in"] = checkIn.String
		}
		if checkOut.Valid {
			entry["check_out"] = checkOut.String
		}
		report = append(report, entry)
	}

	c.JSON(http.StatusOK, report)
}
