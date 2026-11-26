package shared

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBearerToken(t *testing.T) {
	t.Parallel()

	t.Run("returns bearer token", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, "header-token", BearerToken("Bearer header-token"))
	})

	t.Run("returns empty string for non-bearer values", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, BearerToken("header-token"))
	})
}

func TestMixedCredentials(t *testing.T) {
	t.Parallel()

	t.Run("returns bearer token credentials", func(t *testing.T) {
		t.Parallel()

		credentials, err := MixedCredentials("Bearer header-token", "")
		require.NoError(t, err)
		require.Empty(t, cmp.Diff(Credentials{SessionToken: "header-token"}, credentials))
	})

	t.Run("returns api key credentials", func(t *testing.T) {
		t.Parallel()

		credentials, err := MixedCredentials("", "unit-api-key")
		require.NoError(t, err)
		require.Empty(t, cmp.Diff(Credentials{APIKey: "unit-api-key"}, credentials))
	})

	t.Run("rejects multiple credentials", func(t *testing.T) {
		t.Parallel()

		_, err := MixedCredentials("Bearer header-token", "unit-api-key")
		require.ErrorIs(t, err, ErrAmbiguousCredentials)
	})

	t.Run("treats a cik_ bearer token as an api key", func(t *testing.T) {
		t.Parallel()

		rawAPIKey := domainapikey.TokenPrefix + "unit-bearer-key"
		credentials, err := MixedCredentials("Bearer "+rawAPIKey, "")
		require.NoError(t, err)
		require.Empty(t, cmp.Diff(Credentials{APIKey: rawAPIKey}, credentials))
	})

	t.Run("rejects a bearer api key sent with an api key header", func(t *testing.T) {
		t.Parallel()

		_, err := MixedCredentials("Bearer "+domainapikey.TokenPrefix+"unit-bearer-key", "unit-api-key")
		require.ErrorIs(t, err, ErrAmbiguousCredentials)
	})

	t.Run("rejects missing credentials", func(t *testing.T) {
		t.Parallel()

		_, err := MixedCredentials("", "")
		require.ErrorIs(t, err, ErrMissingCredentials)
	})
}

func TestAuthenticateMixed(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userID := uuid.MustParse("0195df03-b401-7000-8000-00000000c001")
	apiKeyID := uuid.MustParse("0195df03-b401-7000-8000-00000000c002")
	sessionID := uuid.MustParse("0195df03-b401-7000-8000-00000000c003")

	authSvc := NewAuthServiceMock(t)
	authSvc.EXPECT().Authenticate(mock.Anything, authservice.AuthenticateInput{APIKey: "unit-api-key"}).Return(authservice.AuthenticateOutput{
		User:   domainuser.User{ID: userID},
		APIKey: domainapikey.APIKey{ID: apiKeyID, UserID: userID},
	}, nil)
	authSvc.EXPECT().Authenticate(mock.Anything, authservice.AuthenticateInput{SessionToken: "unit-session"}).Return(authservice.AuthenticateOutput{
		User:    domainuser.User{ID: userID},
		Session: domainsession.Session{ID: sessionID, UserID: userID},
	}, nil)
	authSvc.EXPECT().Authenticate(mock.Anything, authservice.AuthenticateInput{APIKey: "bad-api-key"}).Return(authservice.AuthenticateOutput{}, domainapikey.ErrInvalidAPIKey)

	principal, err := AuthenticateMixed(ctx, authSvc, "", "unit-api-key")
	require.NoError(t, err)
	require.True(t, principal.ViaAgent())
	require.False(t, principal.SessionOnly())
	require.Empty(t, cmp.Diff(Principal{
		User:   domainuser.User{ID: userID},
		APIKey: domainapikey.APIKey{ID: apiKeyID, UserID: userID},
	}, principal))

	principal, err = AuthenticateMixed(ctx, authSvc, "Bearer unit-session", "")
	require.NoError(t, err)
	require.False(t, principal.ViaAgent())
	require.True(t, principal.SessionOnly())

	_, err = AuthenticateMixed(ctx, authSvc, "Bearer session-token", "unit-api-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "multiple credentials provided")

	_, err = AuthenticateMixed(ctx, authSvc, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing credentials")

	_, err = AuthenticateMixed(ctx, authSvc, "", "bad-api-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")
}

func TestAuthenticateSessionRejectsAPIKeys(t *testing.T) {
	t.Parallel()

	authSvc := NewAuthServiceMock(t)
	authSvc.EXPECT().AuthenticateSession(mock.Anything, authservice.AuthenticateSessionInput{SessionToken: domainapikey.TokenPrefix + "unit-key"}).Return(authservice.AuthenticateOutput{}, domainsession.ErrInvalidSession)

	_, err := AuthenticateSession(context.Background(), authSvc, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing session")

	_, err = AuthenticateSession(context.Background(), authSvc, "Bearer "+domainapikey.TokenPrefix+"unit-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid session")
}
