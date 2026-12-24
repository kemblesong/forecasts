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

	// Pulse worker config
	OpenAIAPIKey  string
	OpenAIModel   string
	TavilyAPIKey  string
	PulseInterval time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	env := getEnv("ENV", "development")

	pulseInterval, err := time.ParseDuration(getEnv("PULSE_INTERVAL", "10m"))
	if err != nil {
		pulseInterval = 10 * time.Minute
	}

	return &Config{
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://forecasts:forecasts@localhost:5433/forecasts?sslmode=disable"),
		SessionDuration: 7 * 24 * time.Hour,
		CookieName:      "session_token",
		CookieSecure:    env == "production",
		Env:             env,
		Port:            getEnv("PORT", "8080"),

		OpenAIAPIKey:  getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:   getEnv("OPENAI_MODEL", "gpt-6-luna"),
		TavilyAPIKey:  getEnv("TAVILY_API_KEY", ""),
		PulseInterval: pulseInterval,
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
