package app

import (
	"fmt"
	"os"
	"strconv"
)

type config struct {
	databaseURL   string
	redisAddr     string
	redisDB       int
	redisPassword string
}

func loadConfig() (config, error) {
	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return config{}, fmt.Errorf("invalid REDIS_DB value: %w", err)
	}

	return config{
		databaseURL:   databaseURL(),
		redisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		redisDB:       redisDB,
		redisPassword: os.Getenv("REDIS_PASSWORD"),
	}, nil
}

func databaseURL() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}

	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	pass := getEnv("DB_PASS", "postgres")
	name := getEnv("DB_NAME", "cashapp")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
