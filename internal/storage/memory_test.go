package storage

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compile-time guarantee that MemoryStorage satisfies the limiter port.
var _ limiter.Storage = (*MemoryStorage)(nil)

func TestMemoryIncrementShouldCountWithinTheSameWindow(t *testing.T) {
	s := NewMemoryStorage()
	ctx := context.Background()

	c1, err := s.Increment(ctx, "ip:1.1.1.1", time.Second)
	require.NoError(t, err)
	c2, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)
	c3, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)

	assert.Equal(t, int64(1), c1)
	assert.Equal(t, int64(2), c2)
	assert.Equal(t, int64(3), c3)
}

func TestMemoryIncrementShouldResetAfterWindowExpires(t *testing.T) {
	now := time.Unix(0, 0)
	s := NewMemoryStorage()
	s.now = func() time.Time { return now }
	ctx := context.Background()

	c1, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)
	c2, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)

	now = now.Add(time.Second + time.Millisecond) // window elapsed
	c3, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)

	assert.Equal(t, int64(1), c1)
	assert.Equal(t, int64(2), c2)
	assert.Equal(t, int64(1), c3, "counter must reset once the window expires")
}

func TestMemoryIncrementShouldKeepDifferentKeysIndependent(t *testing.T) {
	s := NewMemoryStorage()
	ctx := context.Background()

	a, _ := s.Increment(ctx, "ip:1.1.1.1", time.Second)
	b, _ := s.Increment(ctx, "token:abc", time.Second)

	assert.Equal(t, int64(1), a)
	assert.Equal(t, int64(1), b)
}

func TestMemoryBlockAndIsBlocked(t *testing.T) {
	now := time.Unix(0, 0)
	s := NewMemoryStorage()
	s.now = func() time.Time { return now }
	ctx := context.Background()

	blocked, err := s.IsBlocked(ctx, "ip:1.1.1.1")
	require.NoError(t, err)
	assert.False(t, blocked, "should not be blocked before Block is called")

	require.NoError(t, s.Block(ctx, "ip:1.1.1.1", time.Minute))

	blocked, _ = s.IsBlocked(ctx, "ip:1.1.1.1")
	assert.True(t, blocked, "should be blocked within the block duration")

	now = now.Add(time.Minute + time.Millisecond) // block elapsed
	blocked, _ = s.IsBlocked(ctx, "ip:1.1.1.1")
	assert.False(t, blocked, "block should expire after its duration")
}

func TestMemoryIncrementIsConcurrencySafe(t *testing.T) {
	s := NewMemoryStorage()
	ctx := context.Background()
	const goroutines = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			_, _ = s.Increment(ctx, "ip:1.1.1.1", time.Minute)
		}()
	}
	wg.Wait()

	final, _ := s.Increment(ctx, "ip:1.1.1.1", time.Minute)
	assert.Equal(t, int64(goroutines+1), final)
}
