package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL     string
	SessionDuration time.Duration
	CookieName      string
	CookieSecure    bool
	Env             string
	Port            string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	env := getEnv("ENV", "development")

	return &Config{
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://forecasts:forecasts@localhost:5433/forecasts?sslmode=disable"),
		SessionDuration: 7 * 24 * time.Hour,
		CookieName:      "session_token",
		CookieSecure:    env == "production",
		Env:             env,
		Port:            getEnv("PORT", "8080"),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
