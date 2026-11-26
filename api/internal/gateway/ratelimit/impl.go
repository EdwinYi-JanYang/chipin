package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRateLimiter is a fixed-window counter: the first call in a window sets
// the window's TTL, every call until it lapses increments the count.
type RedisRateLimiter struct {
	client *redis.Client
}

func NewRedisRateLimiter(client *redis.Client) *RedisRateLimiter {
	return &RedisRateLimiter{client: client}
}

func (l *RedisRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	count, err := l.client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("increment rate limit counter: %w", err)
	}

	// NX sets the TTL only when the key has none, so the window stays fixed
	// and a lost TTL from an earlier failure self-heals on the next call.
	if _, err := l.client.ExpireNX(ctx, key, window).Result(); err != nil {
		return false, fmt.Errorf("set rate limit window: %w", err)
	}

	return count <= int64(limit), nil
}
