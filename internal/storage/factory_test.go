package storage

import (
	"testing"

	"github.com/AmandaIsrael/rate-limiter/configs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewShouldReturnMemoryStorageWhenConfigured(t *testing.T) {
	s, err := New(&configs.Config{Storage: "memory"})

	require.NoError(t, err)
	assert.IsType(t, &MemoryStorage{}, s)
}

func TestNewShouldReturnRedisStorageByDefault(t *testing.T) {
	s, err := New(&configs.Config{Storage: "redis", RedisAddr: "localhost:6379"})

	require.NoError(t, err)
	assert.IsType(t, &RedisStorage{}, s)
}

func TestNewShouldErrorOnUnknownStorage(t *testing.T) {
	s, err := New(&configs.Config{Storage: "postgres"})

	assert.Error(t, err)
	assert.Nil(t, s)
}
