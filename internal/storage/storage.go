package storage

import (
	"context"
	"path/filepath"
	"redis-like/internal/models"
	"redis-like/internal/repository"
	"sync"
	"time"
)

type Storage struct {
	data        map[string]*models.Item
	mu          sync.RWMutex
	stopCleanup chan struct{}
}

func NewStorage() repository.KeyValue {
	return &Storage{
		data:        make(map[string]*models.Item),
		stopCleanup: make(chan struct{}),
	}
}

func (s *Storage) Set(ctx context.Context, key, value string) {
	if ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = &models.Item{
		Value:     value,
		ExpiresAt: nil,
	}
}

func (s *Storage) Get(ctx context.Context, key string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return "", false
	}

	if item.IsExpired(time.Now().Unix()) {
		return "", false
	}

	return item.Value, true
}

func (s *Storage) Delete(ctx context.Context, key string) int {
	if ctx.Err() != nil {
		return 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[key]; exists {
		delete(s.data, key)
		return 1
	}

	return 0
}

func (s *Storage) Expire(ctx context.Context, key string, duration int) bool {
	if ctx.Err() != nil {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.data[key]
	if !exists {
		return false
	}

	expiresAt := time.Now().Unix() + int64(duration)
	item.ExpiresAt = &expiresAt

	return true
}

func (s *Storage) TTL(ctx context.Context, key string) int64 {
	if ctx.Err() != nil {
		return 0
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return -1
	}

	if item.ExpiresAt == nil {
		return -1
	}
	now := time.Now().Unix()

	remaining := *item.ExpiresAt - now

	if remaining <= 0 {
		return -1
	}

	return remaining
}

func (s *Storage) Persist(ctx context.Context, key string) bool {
	if ctx.Err() != nil {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.data[key]
	if !exists {
		return false
	}

	item.ExpiresAt = nil

	return true
}

func (s *Storage) Keys(ctx context.Context, pattern string) []string {
	if ctx.Err() != nil {
		return []string{}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()

	var matches []string

	for key, item := range s.data {
		if item.IsExpired(now) {
			continue
		}

		if matchPattern(key, pattern) {
			matches = append(matches, key)
		}
	}
	return matches
}

func (s *Storage) Exists(ctx context.Context, key string) bool {
	if ctx.Err() != nil {
		return false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return false
	}
	return !item.IsExpired(time.Now().Unix())
}

func (s *Storage) Size(ctx context.Context) int {
	if ctx.Err() != nil {
		return 0
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

func (s *Storage) StartCleanup(intervalMs int64) {
	interval := time.Duration(intervalMs) * time.Millisecond
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.cleanupExpired()
			case <-s.stopCleanup:
				return
			}
		}
	}()
}

func (s *Storage) StopCleanup() {
	close(s.stopCleanup)
}

func (s *Storage) cleanupExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()

	for key, item := range s.data {
		if item.IsExpired(now) {
			delete(s.data, key)
		}
	}
}

func matchPattern(key string, pattern string) bool {
	if pattern == "*" {
		return true
	}

	matched, err := filepath.Match(pattern, key)
	if err != nil {
		return key == pattern
	}

	return matched
}
