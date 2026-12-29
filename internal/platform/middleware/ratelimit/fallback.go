package ratelimit

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	redisRetryInterval = 10 * time.Second
	cleanupInterval    = time.Minute
)

type Limiter struct {
	redis   *redisStore
	memory  *memoryStore
	retryAt atomic.Int64
}

func New(client *redis.Client) *Limiter {
	l := &Limiter{memory: &memoryStore{entries: map[string]entry{}}}
	if client != nil {
		l.redis = &redisStore{client: client}
	}
	return l
}

func (l *Limiter) increment(ctx context.Context, key string, window time.Duration) (int64, time.Duration) {
	if l.redisReady() {
		count, remaining, err := l.redis.increment(ctx, key, window)
		if err == nil {
			return count, remaining
		}
		l.markRedisDown(ctx, err)
	}
	return l.memory.increment(key, window, time.Now())
}

func (l *Limiter) decrement(ctx context.Context, key string) {
	if l.redisReady() {
		err := l.redis.decrement(ctx, key)
		if err == nil {
			return
		}
		l.markRedisDown(ctx, err)
	}
	l.memory.decrement(key, time.Now())
}

func (l *Limiter) markRedisDown(ctx context.Context, err error) {
	if l.retryAt.Swap(time.Now().Add(redisRetryInterval).UnixNano()) == 0 {
		slog.WarnContext(ctx, "redis tidak bisa dipakai, rate limit pindah ke memori", "error", err)
	}
}

func (l *Limiter) redisReady() bool {
	if l.redis == nil {
		return false
	}
	retryAt := l.retryAt.Load()
	if retryAt == 0 {
		return true
	}
	now := time.Now()
	if now.UnixNano() >= retryAt && l.retryAt.CompareAndSwap(retryAt, now.Add(redisRetryInterval).UnixNano()) {
		go l.recoverRedis()
	}
	return false
}

func (l *Limiter) recoverRedis() {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("cek redis gagal", "error", fmt.Errorf("panic: %v", p))
		}
	}()

	if err := l.redis.ping(); err != nil {
		return
	}
	l.retryAt.Store(0)
	slog.Info("redis kembali bisa dipakai untuk rate limit")
}

type entry struct {
	count     int64
	expiresAt time.Time
}

type memoryStore struct {
	mu        sync.Mutex
	entries   map[string]entry
	cleanupAt time.Time
}

func (s *memoryStore) increment(key string, window time.Duration, now time.Time) (int64, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !now.Before(s.cleanupAt) {
		for k, e := range s.entries {
			if !now.Before(e.expiresAt) {
				delete(s.entries, k)
			}
		}
		s.cleanupAt = now.Add(cleanupInterval)
	}

	e, ok := s.entries[key]
	if !ok || !now.Before(e.expiresAt) {
		e = entry{expiresAt: now.Add(window)}
	}
	e.count++
	s.entries[key] = e
	return e.count, e.expiresAt.Sub(now)
}

func (s *memoryStore) decrement(key string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.entries[key]
	if !ok || e.count == 0 || !now.Before(e.expiresAt) {
		return
	}
	e.count--
	s.entries[key] = e
}
