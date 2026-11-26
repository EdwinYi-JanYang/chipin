package agent_auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewUserCodeShape(t *testing.T) {
	t.Parallel()

	for range 50 {
		code, err := NewUserCode()
		require.NoError(t, err)
		require.Len(t, code, UserCodeDigits)
		require.True(t, IsValidUserCode(code), "generated code %q must validate", code)
	}
}

func TestHashUserCodeIgnoresSeparators(t *testing.T) {
	t.Parallel()

	require.Equal(t, HashUserCode("123456"), HashUserCode("123 456"))
	require.Equal(t, HashUserCode("123456"), HashUserCode(" 123-456 \t"))
	require.NotEqual(t, HashUserCode("123456"), HashUserCode("654321"))
}

func TestNewClaimTokensCarryPrefixes(t *testing.T) {
	t.Parallel()

	claimToken, err := NewClaimToken()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(claimToken.Raw, "clm_"))
	require.NotContains(t, claimToken.Hash, claimToken.Raw)

	attemptToken, err := NewClaimAttemptToken()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(attemptToken.Raw, "cla_"))
	require.NotEqual(t, claimToken.Raw, attemptToken.Raw)
}

func TestIsValidUserCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "six digits", value: "123456", want: true},
		{name: "digits with separators", value: "123-456", want: true},
		{name: "too short", value: "12345"},
		{name: "too long", value: "1234567"},
		{name: "letters", value: "12a456"},
		{name: "empty", value: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, IsValidUserCode(tt.value))
		})
	}
}

func TestIsValidLoginHint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "plain email", value: "billy@example.com", want: true},
		{name: "mixed case with space", value: " Billy@Example.COM ", want: true},
		{name: "empty", value: ""},
		{name: "missing at", value: "billy.example.com"},
		{name: "missing local part", value: "@example.com"},
		{name: "missing domain", value: "billy@"},
		{name: "domain without dot", value: "billy@example"},
		{name: "two at signs", value: "billy@@example.com"},
		{name: "embedded space", value: "bil ly@example.com"},
		{name: "leading dot in domain", value: "billy@.example.com"},
		{name: "trailing dot in domain", value: "billy@example.com."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, IsValidLoginHint(tt.value))
		})
	}
}
