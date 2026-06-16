package limiter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakeStorage struct {
	counts       map[string]int64
	blocked      map[string]bool
	blockCalls   []string
	incrCalls    int
	incrErr      error
	blockErr     error
	isBlockedErr error
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{counts: map[string]int64{}, blocked: map[string]bool{}}
}

func (f *fakeStorage) Increment(_ context.Context, key string, _ time.Duration) (int64, error) {
	f.incrCalls++
	if f.incrErr != nil {
		return 0, f.incrErr
	}
	f.counts[key]++
	return f.counts[key], nil
}

func (f *fakeStorage) Block(_ context.Context, key string, _ time.Duration) error {
	if f.blockErr != nil {
		return f.blockErr
	}
	f.blockCalls = append(f.blockCalls, key)
	f.blocked[key] = true
	return nil
}

func (f *fakeStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	if f.isBlockedErr != nil {
		return false, f.isBlockedErr
	}
	return f.blocked[key], nil
}

func ipConfig(max int) LimitConfig {
	return LimitConfig{MaxRequests: max, Window: time.Second, BlockDuration: time.Minute}
}

func TestAllowShouldPermitWhenUnderLimit(t *testing.T) {
	storage := newFakeStorage()
	l := New(storage, ipConfig(2), nil)

	decision, err := l.Allow(context.Background(), "1.1.1.1", "")

	assert.NoError(t, err)
	assert.True(t, decision.Allowed)
	assert.Equal(t, 2, decision.Limit)
	assert.Equal(t, 1, decision.Remaining)
	assert.Equal(t, int64(1), storage.counts["ip:1.1.1.1"])
}

func TestAllowShouldBlockWhenExceedingLimit(t *testing.T) {
	storage := newFakeStorage()
	l := New(storage, ipConfig(2), nil)
	ctx := context.Background()

	_, _ = l.Allow(ctx, "1.1.1.1", "")
	_, _ = l.Allow(ctx, "1.1.1.1", "")
	decision, err := l.Allow(ctx, "1.1.1.1", "") // 3rd > limit of 2

	assert.NoError(t, err)
	assert.False(t, decision.Allowed)
	assert.Equal(t, 0, decision.Remaining)
	assert.Contains(t, storage.blockCalls, "ip:1.1.1.1")
}

func TestAllowShouldUseTokenLimitOverIPLimit(t *testing.T) {
	storage := newFakeStorage()
	tokenLimits := map[string]LimitConfig{"vip-token": ipConfig(5)}
	l := New(storage, ipConfig(2), tokenLimits)
	ctx := context.Background()

	// 3 requests: would exceed the IP limit (2) but is within the token limit (5).
	_, _ = l.Allow(ctx, "1.1.1.1", "vip-token")
	_, _ = l.Allow(ctx, "1.1.1.1", "vip-token")
	decision, err := l.Allow(ctx, "1.1.1.1", "vip-token")

	assert.NoError(t, err)
	assert.True(t, decision.Allowed)
	assert.Equal(t, 5, decision.Limit)
	assert.Equal(t, int64(3), storage.counts["token:vip-token"])
	assert.Empty(t, storage.counts["ip:1.1.1.1"], "must count against the token key, not the IP")
}

func TestAllowShouldFallBackToIPWhenTokenIsUnknown(t *testing.T) {
	storage := newFakeStorage()
	tokenLimits := map[string]LimitConfig{"known": ipConfig(100)}
	l := New(storage, ipConfig(2), tokenLimits)

	decision, err := l.Allow(context.Background(), "1.1.1.1", "unknown-token")

	assert.NoError(t, err)
	assert.True(t, decision.Allowed)
	assert.Equal(t, 2, decision.Limit)
	assert.Equal(t, int64(1), storage.counts["ip:1.1.1.1"])
}

func TestAllowShouldDenyWhenAlreadyBlockedWithoutIncrementing(t *testing.T) {
	storage := newFakeStorage()
	storage.blocked["ip:1.1.1.1"] = true
	l := New(storage, ipConfig(2), nil)

	decision, err := l.Allow(context.Background(), "1.1.1.1", "")

	assert.NoError(t, err)
	assert.False(t, decision.Allowed)
	assert.Equal(t, 0, storage.incrCalls, "must not increment a key that is already blocked")
}

func TestAllowShouldReturnErrorWhenStorageFails(t *testing.T) {
	storage := newFakeStorage()
	storage.incrErr = errors.New("redis down")
	l := New(storage, ipConfig(2), nil)

	_, err := l.Allow(context.Background(), "1.1.1.1", "")

	assert.Error(t, err)
}
