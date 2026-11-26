package session

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestSessionRepositoryImpl_CreateSession(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 3, 29, 3, 0, 0, 0, time.UTC)
	input := domainsession.Session{
		ID:        uuid.MustParse("0195df03-b401-7000-8000-000000000101"),
		UserID:    uuid.MustParse("0195df03-b401-7000-8000-000000000102"),
		TokenHash: "token-hash-create",
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}

	tests := []struct {
		name      string
		setup     func(*testing.T) redis.Cmdable
		assertion func(*testing.T, redis.Cmdable, domainsession.Session, error)
	}{
		{
			name: "redis write failure",
			setup: func(t *testing.T) redis.Cmdable {
				client := redis.NewClient(&redis.Options{
					Addr:         "127.0.0.1:1",
					DialTimeout:  10 * time.Millisecond,
					ReadTimeout:  10 * time.Millisecond,
					WriteTimeout: 10 * time.Millisecond,
				})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, _ redis.Cmdable, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "success",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, cmdable redis.Cmdable, out domainsession.Session, err error) {
				require.NoError(t, err)
				require.Empty(t, cmp.Diff(input, out))

				client := cmdable.(*redis.Client)
				payload, getErr := client.Get(ctx, redisSessionKey(input.TokenHash)).Bytes()
				require.NoError(t, getErr)

				var record sessionRecord
				require.NoError(t, json.Unmarshal(payload, &record))
				require.Empty(t, cmp.Diff(sessionRecord{
					ID:        input.ID.String(),
					UserID:    input.UserID.String(),
					TokenHash: input.TokenHash,
					ExpiresAt: input.ExpiresAt,
					CreatedAt: input.CreatedAt,
				}, record))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmdable := tt.setup(t)
			repository := &SessionRepositoryImpl{redisClient: cmdable}
			out, err := repository.CreateSession(ctx, input)
			tt.assertion(t, cmdable, out, err)
		})
	}
}

func TestSessionRepositoryImpl_GetSessionByTokenHash(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 3, 29, 3, 0, 0, 0, time.UTC)
	input := domainsession.Session{TokenHash: "token-hash-get"}
	expected := domainsession.Session{
		ID:        uuid.MustParse("0195df03-b401-7000-8000-000000000103"),
		UserID:    uuid.MustParse("0195df03-b401-7000-8000-000000000104"),
		TokenHash: input.TokenHash,
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}

	tests := []struct {
		name      string
		setup     func(*testing.T) redis.Cmdable
		assertion func(*testing.T, domainsession.Session, error)
	}{
		{
			name: "redis read failure",
			setup: func(t *testing.T) redis.Cmdable {
				client := redis.NewClient(&redis.Options{
					Addr:         "127.0.0.1:1",
					DialTimeout:  10 * time.Millisecond,
					ReadTimeout:  10 * time.Millisecond,
					WriteTimeout: 10 * time.Millisecond,
				})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "not found",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, _ domainsession.Session, err error) {
				require.ErrorIs(t, err, domainsession.ErrSessionNotFound)
			},
		},
		{
			name: "invalid json payload",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				require.NoError(t, client.Set(ctx, redisSessionKey(input.TokenHash), "not-json", time.Hour).Err())
				return client
			},
			assertion: func(t *testing.T, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "invalid session id in payload",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				payload, err := json.Marshal(sessionRecord{
					ID:        "bad-uuid",
					UserID:    expected.UserID.String(),
					TokenHash: expected.TokenHash,
					CreatedAt: expected.CreatedAt,
					ExpiresAt: expected.ExpiresAt,
				})
				require.NoError(t, err)
				require.NoError(t, client.Set(ctx, redisSessionKey(input.TokenHash), payload, time.Hour).Err())
				return client
			},
			assertion: func(t *testing.T, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "invalid user id in payload",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				payload, err := json.Marshal(sessionRecord{
					ID:        expected.ID.String(),
					UserID:    "bad-uuid",
					TokenHash: expected.TokenHash,
					CreatedAt: expected.CreatedAt,
					ExpiresAt: expected.ExpiresAt,
				})
				require.NoError(t, err)
				require.NoError(t, client.Set(ctx, redisSessionKey(input.TokenHash), payload, time.Hour).Err())
				return client
			},
			assertion: func(t *testing.T, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "success",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				payload, err := json.Marshal(sessionRecord{
					ID:        expected.ID.String(),
					UserID:    expected.UserID.String(),
					TokenHash: expected.TokenHash,
					CreatedAt: expected.CreatedAt,
					ExpiresAt: expected.ExpiresAt,
				})
				require.NoError(t, err)
				require.NoError(t, client.Set(ctx, redisSessionKey(input.TokenHash), payload, time.Hour).Err())
				return client
			},
			assertion: func(t *testing.T, out domainsession.Session, err error) {
				require.NoError(t, err)
				require.Empty(t, cmp.Diff(expected, out))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repository := &SessionRepositoryImpl{redisClient: tt.setup(t)}
			out, err := repository.GetSessionByTokenHash(ctx, input)
			tt.assertion(t, out, err)
		})
	}
}

func TestSessionRepositoryImpl_RevokeSession(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 3, 29, 3, 0, 0, 0, time.UTC)
	input := domainsession.Session{
		ID:        uuid.MustParse("0195df03-b401-7000-8000-000000000105"),
		UserID:    uuid.MustParse("0195df03-b401-7000-8000-000000000106"),
		TokenHash: "token-hash-revoke",
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	}

	tests := []struct {
		name      string
		setup     func(*testing.T) redis.Cmdable
		assertion func(*testing.T, redis.Cmdable, domainsession.Session, error)
	}{
		{
			name: "redis write failure",
			setup: func(t *testing.T) redis.Cmdable {
				client := redis.NewClient(&redis.Options{
					Addr:         "127.0.0.1:1",
					DialTimeout:  10 * time.Millisecond,
					ReadTimeout:  10 * time.Millisecond,
					WriteTimeout: 10 * time.Millisecond,
				})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, _ redis.Cmdable, _ domainsession.Session, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "success",
			setup: func(t *testing.T) redis.Cmdable {
				server := miniredis.RunT(t)
				client := redis.NewClient(&redis.Options{Addr: server.Addr()})
				t.Cleanup(func() { _ = client.Close() })
				return client
			},
			assertion: func(t *testing.T, cmdable redis.Cmdable, out domainsession.Session, err error) {
				require.NoError(t, err)
				require.NotNil(t, out.RevokedAt)
				require.Empty(t, cmp.Diff(domainsession.Session{
					ID:        input.ID,
					UserID:    input.UserID,
					TokenHash: input.TokenHash,
					CreatedAt: input.CreatedAt,
					ExpiresAt: input.ExpiresAt,
					RevokedAt: out.RevokedAt,
				}, out))

				client := cmdable.(*redis.Client)
				payload, getErr := client.Get(ctx, redisSessionKey(input.TokenHash)).Bytes()
				require.NoError(t, getErr)

				var record sessionRecord
				require.NoError(t, json.Unmarshal(payload, &record))
				require.NotNil(t, record.RevokedAt)
				require.Empty(t, cmp.Diff(sessionRecord{
					ID:        input.ID.String(),
					UserID:    input.UserID.String(),
					TokenHash: input.TokenHash,
					ExpiresAt: input.ExpiresAt,
					CreatedAt: input.CreatedAt,
					RevokedAt: record.RevokedAt,
				}, record))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmdable := tt.setup(t)
			repository := &SessionRepositoryImpl{redisClient: cmdable}
			out, err := repository.RevokeSession(ctx, input)
			tt.assertion(t, cmdable, out, err)
		})
	}
}
