package database

import (
	"context"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func CreateRedisConnection() (*redis.Client, error) {
	redis_addr := os.Getenv("REDIS_ADDR")
	redis_password := os.Getenv("REDIS_PASSWORD")

	client := redis.NewClient(&redis.Options{
		Addr:     redis_addr,
		Password: redis_password,
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return client, nil
}
