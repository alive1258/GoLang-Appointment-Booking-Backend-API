package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"

	"appointment-booking-api/config"
)

func Connect(cfg *config.Config) *redis.Client {
    client := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
        Password: cfg.RedisPassword,
        DB:       0,
    })
    if err := client.Ping(context.Background()).Err(); err != nil {
        panic(fmt.Sprintf("redis connection failed: %v", err))
    }
    return client
}