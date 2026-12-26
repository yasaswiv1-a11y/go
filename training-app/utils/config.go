package utils

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadConfig() Config {
	return Config{
		DBHost:     valueOrDefault("DB_HOST", "127.0.0.1"),
		DBPort:     valueOrDefault("DB_PORT", "5432"),
		DBUser:     valueOrDefault("DB_USER", "training_app"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     valueOrDefault("DB_NAME", "practice_db"),
	}
}

func valueOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
