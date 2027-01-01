package http

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type limitEntry struct {
	count int
	until time.Time
}
type limiter struct {
	mu      sync.Mutex
	entries map[string]limitEntry
}

func newLimiter() *limiter { return &limiter{entries: make(map[string]limitEntry)} }

func (l *limiter) allow(key string, maximum int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	entry := l.entries[key]
	if !entry.until.After(now) {
		if len(l.entries) >= 10000 {
			for key, item := range l.entries {
				if !item.until.After(now) {
					delete(l.entries, key)
				}
			}
			if len(l.entries) >= 10000 {
				return false
			}
		}
		entry = limitEntry{until: now.Add(window)}
	}
	if entry.count >= maximum {
		return false
	}
	entry.count++
	l.entries[key] = entry
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
