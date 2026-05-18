package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func Load() Config {
    _ = godotenv.Load()

    return Config {
        Port: getEnv("PORT", "8080"),
        DatabaseURL: os.Getenv("DATABASE_URL"),
    }
}

func getEnv(key string, fallback string) string {
    value := os.Getenv(key)
    if value == "" {
        return fallback
    }

    return value
}