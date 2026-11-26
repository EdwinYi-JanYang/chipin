package api_key

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pl3lee/chipin/api/internal/token"
)

// TokenPrefix marks API key values; DisplayPrefixLength is how much of the raw
// value is stored in `prefix` so keys stay identifiable after creation.
const (
	TokenPrefix         = "cik_"
	DisplayPrefixLength = 12
)

// LastUsedGranularity is how coarsely last_used_at is recorded: a key that is
// used many times a minute must not write a row per request.
const LastUsedGranularity = time.Minute

type APIKey struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	TokenHash  string
	Prefix     string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

func (k APIKey) NormalizedName() string {
	return strings.TrimSpace(k.Name)
}

func (k APIKey) IsActive() bool {
	return k.RevokedAt == nil
}

// NewToken mints a fresh API key: the raw value is handed to its creator once,
// only the hash is persisted.
func NewToken() (string, string, error) {
	secret, err := token.NewWithPrefix(TokenPrefix)
	if err != nil {
		return "", "", err
	}

	return secret.Raw, secret.Hash, nil
}

func DisplayPrefix(rawToken string) string {
	if len(rawToken) <= DisplayPrefixLength {
		return rawToken
	}

	return rawToken[:DisplayPrefixLength]
}
