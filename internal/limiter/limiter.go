package limiter

import (
	"context"
	"fmt"
)

type Limiter struct {
	storage     Storage
	ipLimit     LimitConfig
	tokenLimits map[string]LimitConfig
}

func New(storage Storage, ipLimit LimitConfig, tokenLimits map[string]LimitConfig) *Limiter {
	if tokenLimits == nil {
		tokenLimits = map[string]LimitConfig{}
	}
	return &Limiter{
		storage:     storage,
		ipLimit:     ipLimit,
		tokenLimits: tokenLimits,
	}
}

func (l *Limiter) Allow(ctx context.Context, ip, token string) (Decision, error) {
	key, cfg := l.resolve(ip, token)

	blocked, err := l.storage.IsBlocked(ctx, key)
	if err != nil {
		return Decision{}, fmt.Errorf("check blocked for %s: %w", key, err)
	}
	if blocked {
		return Decision{Allowed: false, Limit: cfg.MaxRequests, Remaining: 0}, nil
	}

	count, err := l.storage.Increment(ctx, key, cfg.Window)
	if err != nil {
		return Decision{}, fmt.Errorf("increment %s: %w", key, err)
	}

	if count > int64(cfg.MaxRequests) {
		if err := l.storage.Block(ctx, key, cfg.BlockDuration); err != nil {
			return Decision{}, fmt.Errorf("block %s: %w", key, err)
		}
		return Decision{Allowed: false, Limit: cfg.MaxRequests, Remaining: 0}, nil
	}

	return Decision{
		Allowed:   true,
		Limit:     cfg.MaxRequests,
		Remaining: cfg.MaxRequests - int(count),
	}, nil
}

func (l *Limiter) resolve(ip, token string) (string, LimitConfig) {
	if token != "" {
		if cfg, ok := l.tokenLimits[token]; ok {
			return "token:" + token, cfg
		}
	}
	return "ip:" + ip, l.ipLimit
}
