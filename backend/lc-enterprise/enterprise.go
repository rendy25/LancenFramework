// Package enterprise offers optional development primitives. In-memory state is single process only.
package enterprise

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	LC "github.com/rendy25/LancenFramework/backend/lc-go"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Session struct {
	UserID, Role string
	Expires      time.Time
}
type Sessions struct {
	mu     sync.Mutex
	values map[string]Session
	max    int
}

func NewSessions(max int) *Sessions {
	if max < 1 {
		max = 1000
	}
	return &Sessions{values: map[string]Session{}, max: max}
}
func (s *Sessions) Issue(user, role string, ttl time.Duration) (string, error) {
	if user == "" || ttl <= 0 {
		return "", errors.New("invalid session")
	}
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	key := base64.RawURLEncoding.EncodeToString(b)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.values {
		if !now.Before(v.Expires) {
			delete(s.values, k)
		}
	}
	if len(s.values) >= s.max {
		return "", errors.New("session capacity exceeded")
	}
	s.values[key] = Session{user, role, now.Add(ttl)}
	return key, nil
}
func (s *Sessions) Revoke(key string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.values, key) }
func (s *Sessions) RequireRole(role string) LC.Middleware {
	return func(next LC.Handler) LC.Handler {
		return func(c *LC.Context) error {
			raw := c.Request.Header.Get("Authorization")
			scheme, key, ok := strings.Cut(raw, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") {
				return c.Error(401, "unauthorized")
			}
			s.mu.Lock()
			v, ok := s.values[key]
			if ok && !time.Now().Before(v.Expires) {
				delete(s.values, key)
				ok = false
			}
			s.mu.Unlock()
			if !ok {
				return c.Error(401, "unauthorized")
			}
			if role != "" && role != v.Role {
				return c.Error(403, "forbidden")
			}
			return next(c)
		}
	}
}
func SecurityHeaders(next LC.Handler) LC.Handler {
	return func(c *LC.Context) error {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		return next(c)
	}
}

// RateLimit is a process-wide fixed window, not a distributed or per-user limiter.
func RateLimit(limit int, window time.Duration) LC.Middleware {
	var mu sync.Mutex
	var used int
	start := time.Now()
	return func(next LC.Handler) LC.Handler {
		return func(c *LC.Context) error {
			mu.Lock()
			if time.Since(start) >= window {
				used = 0
				start = time.Now()
			}
			if used >= limit {
				mu.Unlock()
				return c.Error(http.StatusTooManyRequests, "rate limit exceeded")
			}
			used++
			mu.Unlock()
			return next(c)
		}
	}
}
func Health(c *LC.Context) error { return c.Success(map[string]string{"status": "up"}) }
