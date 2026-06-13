package handlers

import (
	"net/http"

	"ikrombek-backend/db"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

// ListPendingUsers godoc
// @Summary      List users by status
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        status  query  string  false  "Filter by status: pending, approved, rejected (default: pending)"
// @Success      200  {array}   map[string]interface{}
// @Router       /admin/users [get]
func (h *AdminHandler) ListUsers(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")

	rows, err := db.DB.Query(
		`SELECT id, username, phone, email, photo_url, status, created_at FROM users WHERE status = ? AND is_admin = 0`,
		status,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}
	defer rows.Close()

	users := []gin.H{}
	for rows.Next() {
		var id int64
		var username, phone, email, photoURL, st, createdAt string
		if err := rows.Scan(&id, &username, &phone, &email, &photoURL, &st, &createdAt); err != nil {
			continue
		}
		users = append(users, gin.H{
			"id":         id,
			"username":   username,
			"phone":      phone,
			"email":      email,
			"photo_url":  photoURL,
			"status":     st,
			"created_at": createdAt,
		})
	}

	c.JSON(http.StatusOK, users)
}

// ApproveUser godoc
// @Summary      Approve a user
// @Tags         admin
// @Security     BearerAuth
// @Param        id  path  int  true  "User ID"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /admin/approve/{id} [post]
func (h *AdminHandler) Approve(c *gin.Context) {
	h.setStatus(c, "approved")
}

// RejectUser godoc
// @Summary      Reject a user
// @Tags         admin
// @Security     BearerAuth
// @Param        id  path  int  true  "User ID"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /admin/reject/{id} [post]
func (h *AdminHandler) Reject(c *gin.Context) {
	h.setStatus(c, "rejected")
}

func (h *AdminHandler) setStatus(c *gin.Context, status string) {
	id := c.Param("id")
	res, err := db.DB.Exec(`UPDATE users SET status = ? WHERE id = ? AND is_admin = 0`, status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user " + status})
}
