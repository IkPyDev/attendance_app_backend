package main

import (
	"log"
	"os"

	_ "ikrombek-backend/docs"

	"ikrombek-backend/config"
	"ikrombek-backend/db"
	"ikrombek-backend/routes"

	"github.com/gin-gonic/gin"
)

// @title           Ikrombek Backend API
// @version         1.0
// @description     Attendance management system
// @BasePath        /api
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	cfg := config.Load()

	if err := os.MkdirAll("./uploads", 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll("./data", 0755); err != nil {
		log.Fatal(err)
	}

	db.Init(cfg.DBPath)

	r := gin.Default()
	routes.Setup(r, cfg.JWTSecret, cfg.RefreshSecret, cfg.UploadDir)

	log.Printf("server running on :%s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal(err)
	}
}
