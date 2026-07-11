package config

import (
	"log"
	"os"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	Port        string
	JWTSecret   string
}

func Load() *Config {
	cfg := &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://wolverine:dahiya2809@localhost:5432/execution_service?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		Port:        getEnv("PORT", "8080"),
		JWTSecret:   getEnv("JWT_SECRET", "super-secret-default-key"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	log.Printf("env %s not set, using default", key)
	return fallback
}
