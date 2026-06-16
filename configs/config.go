package configs

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServerPort    string
	IPMaxRequests int
	Window        time.Duration
	BlockDuration time.Duration
	TokenLimits   map[string]int
	Storage       string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", ":8080"),
		IPMaxRequests: getInt("RATE_LIMIT_IP_MAX_REQUESTS", 10),
		Window:        getDuration("RATE_LIMIT_WINDOW", time.Second),
		BlockDuration: getDuration("RATE_LIMIT_BLOCK_DURATION", 5*time.Minute),
		TokenLimits:   parseTokenLimits(os.Getenv("TOKEN_LIMITS")),
		Storage:       getEnv("STORAGE", "redis"),
		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getInt("REDIS_DB", 0),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getInt(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return value
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return value
}

// parseTokenLimits turns "tokenA:100,tokenB:200" into {tokenA:100, tokenB:200}.
// Malformed entries (missing colon, empty token, non-numeric limit) are skipped.
func parseTokenLimits(raw string) map[string]int {
	limits := map[string]int{}
	for entry := range strings.SplitSeq(raw, ",") {
		token, limit, ok := strings.Cut(entry, ":")
		if !ok {
			continue
		}
		token = strings.TrimSpace(token)
		max, err := strconv.Atoi(strings.TrimSpace(limit))
		if token == "" || err != nil {
			continue
		}
		limits[token] = max
	}
	return limits
}
