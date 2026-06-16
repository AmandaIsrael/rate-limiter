package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/AmandaIsrael/rate-limiter/configs"
	"github.com/AmandaIsrael/rate-limiter/internal/infra/web/webserver"
	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
	"github.com/AmandaIsrael/rate-limiter/internal/middleware"
	"github.com/AmandaIsrael/rate-limiter/internal/storage"
)

func main() {
	cfg := configs.Load()

	store, err := storage.New(cfg)
	if err != nil {
		log.Fatalf("failed to build storage: %v", err)
	}

	if pinger, ok := store.(interface {
		Ping(context.Context) error
	}); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := pinger.Ping(ctx); err != nil {
			log.Fatalf("failed to connect to storage: %v", err)
		}
	}

	rl := limiter.New(store, ipLimitConfig(cfg), tokenLimitConfigs(cfg))

	server := webserver.NewWebServer(cfg.ServerPort)
	server.Use(middleware.New(rl))
	server.Router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	log.Printf("rate limiter listening on %s (storage=%s)", cfg.ServerPort, cfg.Storage)
	if err := server.Start(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func ipLimitConfig(cfg *configs.Config) limiter.LimitConfig {
	return limiter.LimitConfig{
		MaxRequests:   cfg.IPMaxRequests,
		Window:        cfg.Window,
		BlockDuration: cfg.BlockDuration,
	}
}

func tokenLimitConfigs(cfg *configs.Config) map[string]limiter.LimitConfig {
	limits := make(map[string]limiter.LimitConfig, len(cfg.TokenLimits))
	for token, max := range cfg.TokenLimits {
		limits[token] = limiter.LimitConfig{
			MaxRequests:   max,
			Window:        cfg.Window,
			BlockDuration: cfg.BlockDuration,
		}
	}
	return limits
}
