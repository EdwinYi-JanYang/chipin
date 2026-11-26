package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	"github.com/redis/go-redis/v9"
)

type SessionRepositoryImpl struct {
	redisClient redis.Cmdable
}

type sessionRecord struct {
	ID        string     `json:"id"`
	UserID    string     `json:"userId"`
	TokenHash string     `json:"tokenHash"`
	ExpiresAt time.Time  `json:"expiresAt"`
	CreatedAt time.Time  `json:"createdAt"`
	RevokedAt *time.Time `json:"revokedAt"`
}

func NewSessionRepository(redisClient redis.Cmdable) *SessionRepositoryImpl {
	return &SessionRepositoryImpl{redisClient: redisClient}
}

func (r *SessionRepositoryImpl) CreateSession(ctx context.Context, input domainsession.Session) (domainsession.Session, error) {
	record := sessionRecord{
		ID:        input.ID.String(),
		UserID:    input.UserID.String(),
		TokenHash: input.TokenHash,
		ExpiresAt: input.ExpiresAt,
		CreatedAt: input.CreatedAt,
		RevokedAt: input.RevokedAt,
	}

	payload, err := json.Marshal(record)
	if err != nil {
		return domainsession.Session{}, fmt.Errorf("marshal session: %w", err)
	}

	if err := r.redisClient.Set(ctx, redisSessionKey(input.TokenHash), payload, time.Until(input.ExpiresAt)).Err(); err != nil {
		return domainsession.Session{}, fmt.Errorf("create session: %w", err)
	}

	return input, nil
}

func (r *SessionRepositoryImpl) GetSessionByTokenHash(ctx context.Context, input domainsession.Session) (domainsession.Session, error) {
	payload, err := r.redisClient.Get(ctx, redisSessionKey(input.TokenHash)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return domainsession.Session{}, fmt.Errorf("get session by token hash: %w", domainsession.ErrSessionNotFound)
		}

		return domainsession.Session{}, fmt.Errorf("get session by token hash: %w", err)
	}

	var record sessionRecord
	if err := json.Unmarshal(payload, &record); err != nil {
		return domainsession.Session{}, fmt.Errorf("unmarshal session: %w", err)
	}

	sessionValue, parseErr := record.toDomain()
	if parseErr != nil {
		return domainsession.Session{}, fmt.Errorf("parse session: %w", parseErr)
	}

	return sessionValue, nil
}

func (r *SessionRepositoryImpl) RevokeSession(ctx context.Context, input domainsession.Session) (domainsession.Session, error) {
	revokedAt := time.Now().UTC()
	input.RevokedAt = &revokedAt

	record := sessionRecord{
		ID:        input.ID.String(),
		UserID:    input.UserID.String(),
		TokenHash: input.TokenHash,
		ExpiresAt: input.ExpiresAt,
		CreatedAt: input.CreatedAt,
		RevokedAt: input.RevokedAt,
	}

	payload, err := json.Marshal(record)
	if err != nil {
		return domainsession.Session{}, fmt.Errorf("marshal revoked session: %w", err)
	}

	if err := r.redisClient.Set(ctx, redisSessionKey(input.TokenHash), payload, time.Until(input.ExpiresAt)).Err(); err != nil {
		return domainsession.Session{}, fmt.Errorf("revoke session: %w", err)
	}

	return input, nil
}
