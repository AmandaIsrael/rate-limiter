package limiter

import (
	"context"
	"time"
)

type Storage interface {
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
	Block(ctx context.Context, key string, duration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
}

type LimitConfig struct {
	MaxRequests   int
	Window        time.Duration
	BlockDuration time.Duration
}

type Decision struct {
	Allowed   bool
	Limit     int
	Remaining int
}
