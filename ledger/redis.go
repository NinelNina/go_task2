package ledger

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func InitRedis() error {
	addr := getEnv("REDIS_ADDR", "localhost:6379")
	pass := getEnv("REDIS_PASSWORD", "")

	dbStr := getEnv("REDIS_DB", "0")
	db, err := strconv.Atoi(dbStr)
	if err != nil {
		return fmt.Errorf("invalid REDIS_DB value: %w", err)
	}

	RDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pass,
		DB:       db,
	})

	if err := RDB.Ping(context.Background()).Err(); err != nil {
		return fmt.Errorf("Redis does not respond: %w", err)
	}

	fmt.Println("Successfully connected to Redis")
	return nil
}
