package api_key

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewTokenMintsPrefixedKey(t *testing.T) {
	t.Parallel()

	raw, hash, err := NewToken()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(raw, TokenPrefix))
	require.NotContains(t, hash, raw)
	require.Equal(t, DisplayPrefix(raw), raw[:DisplayPrefixLength])

	otherRaw, otherHash, err := NewToken()
	require.NoError(t, err)
	require.NotEqual(t, raw, otherRaw)
	require.NotEqual(t, hash, otherHash)
}

func TestDisplayPrefix(t *testing.T) {
	t.Parallel()

	require.Equal(t, "short", DisplayPrefix("short"))
	require.Equal(t, "cik_12345678", DisplayPrefix("cik_1234567890abc"))
}

func TestAPIKeyState(t *testing.T) {
	t.Parallel()

	revokedAt := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	active := APIKey{ID: uuid.New(), Name: "  Claude Code  "}

	require.Equal(t, "Claude Code", active.NormalizedName())
	require.True(t, active.IsActive())
	require.False(t, APIKey{RevokedAt: &revokedAt}.IsActive())
}
