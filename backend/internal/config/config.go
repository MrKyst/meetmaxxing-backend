package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr, DatabaseURL, JWTSecret, CORSOrigin string
	JWTTTL                                   time.Duration
}

func Load() Config {
	hours, _ := strconv.Atoi(env("JWT_TTL_HOURS", "168"))
	return Config{
		Addr:        env("APP_ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://app:app@localhost:5432/meetplanner?sslmode=disable"),
		JWTSecret:   env("JWT_SECRET", "local-development-secret-change-me"),
		CORSOrigin:  env("CORS_ORIGIN", "http://localhost:5173"),
		JWTTTL:      time.Duration(hours) * time.Hour,
	}
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
