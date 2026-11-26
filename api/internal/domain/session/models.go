package session

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}

func (s Session) IsActive(now time.Time) bool {
	if s.RevokedAt != nil {
		return false
	}

	return now.Before(s.ExpiresAt)
}
