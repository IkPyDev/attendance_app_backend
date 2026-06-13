package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"ikrombek-backend/db"

	"github.com/gin-gonic/gin"
)

type LocationHandler struct{}

// GetLocation godoc
// @Summary      Get location info with today's attendance
// @Tags         location
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /location [get]
func (h *LocationHandler) GetLocation(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var photoURL string
	err := db.DB.QueryRow(`SELECT photo_url FROM users WHERE id = ?`, userID).Scan(&photoURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	var lat, lng, radius float64
	err = db.DB.QueryRow(`SELECT lat, lng, radius_meters FROM locations LIMIT 1`).Scan(&lat, &lng, &radius)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "location not configured"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	today := time.Now().Format("2006-01-02")
	var checkIn, checkOut *time.Time
	var checkInStr, checkOutStr sql.NullString

	db.DB.QueryRow(
		`SELECT check_in, check_out FROM attendances WHERE user_id = ? AND date = ?`,
		userID, today,
	).Scan(&checkInStr, &checkOutStr)

	if checkInStr.Valid {
		t, err := time.Parse(time.RFC3339, checkInStr.String)
		if err == nil {
			checkIn = &t
		}
	}
	if checkOutStr.Valid {
		t, err := time.Parse(time.RFC3339, checkOutStr.String)
		if err == nil {
			checkOut = &t
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":        userID,
			"photo_url": photoURL,
		},
		"location": gin.H{
			"lat":           lat,
			"lng":           lng,
			"radius_meters": radius,
		},
		"attendance": gin.H{
			"check_in":  checkIn,
			"check_out": checkOut,
		},
	})
}
