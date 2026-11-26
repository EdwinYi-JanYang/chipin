package token

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHashIsDeterministicAndDoesNotEchoPlaintext(t *testing.T) {
	t.Parallel()

	require.Equal(t, Hash("cik_abc"), Hash("cik_abc"))
	require.NotEqual(t, Hash("cik_abc"), Hash("cik_abd"))
	require.NotContains(t, Hash("cik_abc"), "cik_abc")
}

func TestNewWithPrefix(t *testing.T) {
	t.Parallel()

	first, err := NewWithPrefix("clm_")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(first.Raw, "clm_"))
	require.Equal(t, Hash(first.Raw), first.Hash)
	require.Len(t, first.Raw, len("clm_")+43)

	second, err := NewWithPrefix("clm_")
	require.NoError(t, err)
	require.NotEqual(t, first.Raw, second.Raw)
	require.NotEqual(t, first.Hash, second.Hash)
}

func TestNewHasNoPrefix(t *testing.T) {
	t.Parallel()

	secret, err := New()
	require.NoError(t, err)
	require.Len(t, secret.Raw, 43)
	require.Equal(t, Hash(secret.Raw), secret.Hash)
}
