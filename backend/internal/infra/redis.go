package infra

import (
	"context"
	"fmt"
	"time"

	"papers-agent/backend/internal/config"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

func InitRedis(cfg config.RedisConfig, log zerolog.Logger) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	log.Info().Msg("Redis connected")
	return rdb, nil
}
