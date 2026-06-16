package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
	"github.com/AmandaIsrael/rate-limiter/internal/storage"
	"github.com/stretchr/testify/assert"
)

const blockedBody = "you have reached the maximum number of requests or actions allowed within a certain time frame"

// errorStorage always fails, to exercise the fail-open path.
type errorStorage struct{}

func (errorStorage) Increment(context.Context, string, time.Duration) (int64, error) {
	return 0, errors.New("storage down")
}
func (errorStorage) Block(context.Context, string, time.Duration) error {
	return errors.New("storage down")
}
func (errorStorage) IsBlocked(context.Context, string) (bool, error) {
	return false, errors.New("storage down")
}

func cfg(max int) limiter.LimitConfig {
	return limiter.LimitConfig{MaxRequests: max, Window: time.Minute, BlockDuration: time.Minute}
}

// wrap builds the middleware around a handler that records it was reached.
func wrap(l *limiter.Limiter) (http.Handler, *bool) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return New(l)(next), &reached
}

func do(handler http.Handler, ip, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = ip + ":12345"
	if token != "" {
		req.Header.Set("API_KEY", token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestShouldAllowRequestUnderLimit(t *testing.T) {
	l := limiter.New(storage.NewMemoryStorage(), cfg(5), nil)
	handler, reached := wrap(l)

	rec := do(handler, "1.1.1.1", "")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "ok", rec.Body.String())
	assert.True(t, *reached, "the next handler must be reached when allowed")
}

func TestShouldReturn429WithExactBodyWhenLimitExceeded(t *testing.T) {
	l := limiter.New(storage.NewMemoryStorage(), cfg(1), nil)
	handler, _ := wrap(l)

	_ = do(handler, "1.1.1.1", "")    // 1st: allowed
	rec := do(handler, "1.1.1.1", "") // 2nd: over the limit

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, blockedBody, rec.Body.String())
}

func TestShouldExtractIPFromXForwardedFor(t *testing.T) {
	l := limiter.New(storage.NewMemoryStorage(), cfg(1), nil)
	handler, _ := wrap(l)

	// Same forwarded client IP, different RemoteAddr — must be counted together.
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.RemoteAddr = "10.0.0.1:1111"
	req1.Header.Set("X-Forwarded-For", "9.9.9.9, 10.0.0.1")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "10.0.0.2:2222"
	req2.Header.Set("X-Forwarded-For", "9.9.9.9, 10.0.0.2")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	assert.Equal(t, http.StatusOK, rec1.Code)
	assert.Equal(t, http.StatusTooManyRequests, rec2.Code, "must key by the forwarded client IP")
}

func TestShouldUseAPIKeyWithPrecedenceOverIP(t *testing.T) {
	tokens := map[string]limiter.LimitConfig{"vip": cfg(5)}
	l := limiter.New(storage.NewMemoryStorage(), cfg(1), tokens)
	handler, _ := wrap(l)

	// IP limit is 1, but the token allows 5 — both requests must pass.
	rec1 := do(handler, "1.1.1.1", "vip")
	rec2 := do(handler, "1.1.1.1", "vip")

	assert.Equal(t, http.StatusOK, rec1.Code)
	assert.Equal(t, http.StatusOK, rec2.Code, "token limit must override the IP limit")
}

func TestShouldFailOpenWhenStorageErrors(t *testing.T) {
	l := limiter.New(errorStorage{}, cfg(1), nil)
	handler, reached := wrap(l)

	rec := do(handler, "1.1.1.1", "")

	assert.Equal(t, http.StatusOK, rec.Code, "must fail open so a storage outage does not break the API")
	assert.True(t, *reached)
}
