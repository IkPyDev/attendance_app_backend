package config

import (
	"os"
)

type Config struct {
	DBPath        string
	JWTSecret     string
	RefreshSecret string
	ServerPort    string
	UploadDir     string
}

func Load() *Config {
	return &Config{
		DBPath:        getEnv("DB_PATH", "./data/app.db"),
		JWTSecret:     getEnv("JWT_SECRET", "access-secret-change-in-prod"),
		RefreshSecret: getEnv("REFRESH_SECRET", "refresh-secret-change-in-prod"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
