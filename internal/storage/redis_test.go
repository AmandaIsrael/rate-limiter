package storage

import (
	"context"
	"testing"
	"time"

	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compile-time guarantee that RedisStorage satisfies the limiter port.
var _ limiter.Storage = (*RedisStorage)(nil)

func newTestRedis(t *testing.T) (*RedisStorage, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewRedisStorage(client), mr
}

func TestRedisIncrementCountsAndSetsWindowTTL(t *testing.T) {
	s, mr := newTestRedis(t)
	ctx := context.Background()

	c1, err := s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	require.NoError(t, err)
	c2, _ := s.Increment(ctx, "ip:1.1.1.1", time.Minute)

	assert.Equal(t, int64(1), c1)
	assert.Equal(t, int64(2), c2)

	ttl := mr.TTL("ip:1.1.1.1")
	assert.Greater(t, ttl, time.Duration(0), "TTL must be set on the first increment")
	assert.LessOrEqual(t, ttl, time.Minute)
}

func TestRedisIncrementResetsAfterWindowExpires(t *testing.T) {
	s, mr := newTestRedis(t)
	ctx := context.Background()

	_, _ = s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	_, _ = s.Increment(ctx, "ip:1.1.1.1", time.Minute)

	mr.FastForward(time.Minute + time.Second) // window elapses

	c3, err := s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(1), c3, "counter must reset after the window expires")
}

func TestRedisBlockAndIsBlocked(t *testing.T) {
	s, mr := newTestRedis(t)
	ctx := context.Background()

	blocked, err := s.IsBlocked(ctx, "ip:1.1.1.1")
	require.NoError(t, err)
	assert.False(t, blocked)

	require.NoError(t, s.Block(ctx, "ip:1.1.1.1", time.Minute))

	blocked, _ = s.IsBlocked(ctx, "ip:1.1.1.1")
	assert.True(t, blocked, "should be blocked within the block duration")

	mr.FastForward(time.Minute + time.Second) // block elapses

	blocked, _ = s.IsBlocked(ctx, "ip:1.1.1.1")
	assert.False(t, blocked, "block should expire after its duration")
}

func TestRedisBlockDoesNotClobberTheCounter(t *testing.T) {
	s, _ := newTestRedis(t)
	ctx := context.Background()

	_, _ = s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	require.NoError(t, s.Block(ctx, "ip:1.1.1.1", time.Minute))

	// The counter must still increment normally; block lives under its own key.
	c, err := s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(2), c)
}
