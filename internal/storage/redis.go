package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStorage is the Redis-backed implementation of limiter.Storage, using a
// fixed-window counter (INCR + EXPIRE) and a separate penalty-box key.
type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{client: client}
}

func (s *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		if err := s.client.Expire(ctx, key, window).Err(); err != nil {
			return 0, err
		}
	}
	return count, nil
}

func (s *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return s.client.Set(ctx, blockKey(key), 1, duration).Err()
}

func (s *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Exists(ctx, blockKey(key)).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (s *RedisStorage) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func blockKey(key string) string {
	return "block:" + key
}
