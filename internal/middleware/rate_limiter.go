package middleware

import (
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/AmandaIsrael/rate-limiter/internal/limiter"
)

const (
	tokenHeader    = "API_KEY"
	blockedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"
)

func New(l *limiter.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			token := r.Header.Get(tokenHeader)

			decision, err := l.Allow(r.Context(), ip, token)
			if err != nil {
				log.Printf("[RATE-LIMITER] storage error, allowing request: %v", err)
				next.ServeHTTP(w, r)
				return
			}

			if !decision.Allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(blockedMessage))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		return strings.TrimSpace(first)
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
