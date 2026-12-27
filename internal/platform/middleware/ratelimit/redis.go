package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	redisTimeout     = 300 * time.Millisecond
	redisPingTimeout = 3 * time.Second
)

var incrementScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 then
    redis.call('PEXPIRE', KEYS[1], ARGV[1])
    ttl = tonumber(ARGV[1])
end
return {count, ttl}
`)

var decrementScript = redis.NewScript(`
if tonumber(redis.call('GET', KEYS[1]) or '0') > 0 then
    redis.call('DECR', KEYS[1])
end
return 0
`)

type redisStore struct {
	client *redis.Client
}

func (s *redisStore) increment(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), redisTimeout)
	defer cancel()

	result, err := incrementScript.Run(ctx, s.client, []string{key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, 0, fmt.Errorf("hitung rate limit di redis: %w", err)
	}
	if len(result) != 2 {
		return 0, 0, fmt.Errorf("hasil rate limit dari redis tidak sesuai: %v", result)
	}
	return result[0], time.Duration(result[1]) * time.Millisecond, nil
}

func (s *redisStore) decrement(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), redisTimeout)
	defer cancel()

	if err := decrementScript.Run(ctx, s.client, []string{key}).Err(); err != nil {
		return fmt.Errorf("kurangi rate limit di redis: %w", err)
	}
	return nil
}

func (s *redisStore) ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), redisPingTimeout)
	defer cancel()

	err := s.client.Ping(ctx).Err()
	for range s.client.Options().PoolSize {
		if err == nil || ctx.Err() != nil {
			break
		}
		err = s.client.Ping(ctx).Err()
	}
	return err
}
