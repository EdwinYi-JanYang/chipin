package ratelimit

import (
	"context"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRedisRateLimiterAllow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	miniRedis := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: miniRedis.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	limiter := NewRedisRateLimiter(client)

	allowed, err := limiter.Allow(ctx, "agent_auth:test", 2, time.Hour)
	require.NoError(t, err)
	require.True(t, allowed)

	allowed, err = limiter.Allow(ctx, "agent_auth:test", 2, time.Hour)
	require.NoError(t, err)
	require.True(t, allowed)

	allowed, err = limiter.Allow(ctx, "agent_auth:test", 2, time.Hour)
	require.NoError(t, err)
	require.False(t, allowed)

	otherKeyAllowed, err := limiter.Allow(ctx, "agent_auth:other", 2, time.Hour)
	require.NoError(t, err)
	require.True(t, otherKeyAllowed)

	miniRedis.FastForward(time.Hour + time.Second)

	allowed, err = limiter.Allow(ctx, "agent_auth:test", 2, time.Hour)
	require.NoError(t, err)
	require.True(t, allowed)
}
