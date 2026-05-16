package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           string
	JWTSecret      string
	SQLitePath     string
	MongoURI       string
	MongoDB        string
	UploadsDir     string
	AllowedOrigins []string
}

func Load() Config {
	return Config{
		Port:       getEnv("PORT", "8080"),
		JWTSecret:  getEnv("JWT_SECRET", "itstep-dev-secret-change-in-production"),
		SQLitePath: getEnv("SQLITE_PATH", "./data/itstep.db"),
		MongoURI:   getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:    getEnv("MONGO_DB", "itstep_chat"),
		UploadsDir: getEnv("UPLOADS_DIR", "./uploads"),
		AllowedOrigins: []string{
			getEnv("FRONTEND_URL", "http://localhost:5173"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func GetIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
