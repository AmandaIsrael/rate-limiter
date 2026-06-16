package storage

import (
	"fmt"

	"github.com/AmandaIsrael/rate-limiter/configs"
	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
	"github.com/redis/go-redis/v9"
)

func New(cfg *configs.Config) (limiter.Storage, error) {
	switch cfg.Storage {
	case "memory":
		return NewMemoryStorage(), nil
	case "redis":
		client := redis.NewClient(&redis.Options{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		return NewRedisStorage(client), nil
	default:
		return nil, fmt.Errorf("unknown storage %q (expected \"redis\" or \"memory\")", cfg.Storage)
	}
}
