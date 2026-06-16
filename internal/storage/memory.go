package storage

import (
	"context"
	"sync"
	"time"
)

type counter struct {
	count   int64
	expires time.Time
}

// MemoryStorage is an in-memory implementation of limiter.Storage. It proves the
// persistence can be swapped without touching the limiter, and is handy for
// tests and local runs without Redis. It is safe for concurrent use.
type MemoryStorage struct {
	mu       sync.Mutex
	counters map[string]counter
	blocks   map[string]time.Time
	now      func() time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters: map[string]counter{},
		blocks:   map[string]time.Time{},
		now:      time.Now,
	}
}

func (s *MemoryStorage) Increment(_ context.Context, key string, window time.Duration) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	c, ok := s.counters[key]
	if !ok || !now.Before(c.expires) {
		c = counter{count: 0, expires: now.Add(window)}
	}
	c.count++
	s.counters[key] = c
	return c.count, nil
}

func (s *MemoryStorage) Block(_ context.Context, key string, duration time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.blocks[key] = s.now().Add(duration)
	return nil
}

func (s *MemoryStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	expires, ok := s.blocks[key]
	if !ok {
		return false, nil
	}
	if !s.now().Before(expires) {
		delete(s.blocks, key)
		return false, nil
	}
	return true, nil
}
