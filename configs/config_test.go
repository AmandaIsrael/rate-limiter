package configs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLoadShouldReturnDefaultsWhenNoEnvIsSet(t *testing.T) {
	cfg := Load()

	assert.Equal(t, ":8080", cfg.ServerPort)
	assert.Equal(t, 10, cfg.IPMaxRequests)
	assert.Equal(t, time.Second, cfg.Window)
	assert.Equal(t, 5*time.Minute, cfg.BlockDuration)
	assert.Equal(t, "redis", cfg.Storage)
	assert.Equal(t, "redis:6379", cfg.RedisAddr)
	assert.Equal(t, "", cfg.RedisPassword)
	assert.Equal(t, 0, cfg.RedisDB)
	assert.Empty(t, cfg.TokenLimits)
}

func TestLoadShouldOverrideValuesFromEnv(t *testing.T) {
	t.Setenv("SERVER_PORT", ":9090")
	t.Setenv("RATE_LIMIT_IP_MAX_REQUESTS", "25")
	t.Setenv("RATE_LIMIT_WINDOW", "2s")
	t.Setenv("RATE_LIMIT_BLOCK_DURATION", "10m")
	t.Setenv("STORAGE", "memory")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "3")

	cfg := Load()

	assert.Equal(t, ":9090", cfg.ServerPort)
	assert.Equal(t, 25, cfg.IPMaxRequests)
	assert.Equal(t, 2*time.Second, cfg.Window)
	assert.Equal(t, 10*time.Minute, cfg.BlockDuration)
	assert.Equal(t, "memory", cfg.Storage)
	assert.Equal(t, "localhost:6379", cfg.RedisAddr)
	assert.Equal(t, "secret", cfg.RedisPassword)
	assert.Equal(t, 3, cfg.RedisDB)
}

func TestLoadShouldParseTokenLimits(t *testing.T) {
	t.Setenv("TOKEN_LIMITS", "abc123:100,def456:200")

	cfg := Load()

	assert.Equal(t, map[string]int{"abc123": 100, "def456": 200}, cfg.TokenLimits)
}

func TestLoadShouldIgnoreMalformedTokenLimitEntries(t *testing.T) {
	t.Setenv("TOKEN_LIMITS", "abc123:100, ,bad,empty:,def456:200,nan:abc, spaced : 50 ")

	cfg := Load()

	assert.Equal(t, map[string]int{"abc123": 100, "def456": 200, "spaced": 50}, cfg.TokenLimits)
}

func TestLoadShouldFallBackToDefaultsOnInvalidNumericEnv(t *testing.T) {
	t.Setenv("RATE_LIMIT_IP_MAX_REQUESTS", "not-a-number")
	t.Setenv("RATE_LIMIT_WINDOW", "garbage")
	t.Setenv("REDIS_DB", "xyz")

	cfg := Load()

	assert.Equal(t, 10, cfg.IPMaxRequests)
	assert.Equal(t, time.Second, cfg.Window)
	assert.Equal(t, 0, cfg.RedisDB)
}
