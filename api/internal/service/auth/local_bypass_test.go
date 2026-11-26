package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLocalBypassServiceImpl_EnsureUser(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	storedUser := domainuser.User{
		ID:              uuid.MustParse("0195df03-b401-7000-8000-0000000000a1"),
		GoogleSubject:   "local-bypass:" + LocalBypassEmail,
		Email:           LocalBypassEmail,
		Name:            LocalBypassName,
		DefaultCurrency: domainuser.DefaultCurrency,
	}

	userRepository := NewUserRepositoryMock(t)
	userRepository.EXPECT().ResolveGoogleAccount(mock.Anything, mock.MatchedBy(func(input domainuser.User) bool {
		return input.ID != uuid.Nil &&
			input.GoogleSubject == "local-bypass:"+LocalBypassEmail &&
			input.Email == LocalBypassEmail &&
			input.Name == LocalBypassName &&
			input.DefaultCurrency == domainuser.DefaultCurrency &&
			!input.CreatedAt.IsZero() &&
			input.UpdatedAt.Equal(input.CreatedAt)
	})).Return(storedUser, nil)

	service := NewLocalBypassService(userRepository, NewSessionRepositoryMock(t), time.Hour)

	user, err := service.EnsureUser(ctx)

	require.NoError(t, err)
	require.Empty(t, cmp.Diff(storedUser, user))
}

func TestLocalBypassServiceImpl_EnsureUserError(t *testing.T) {
	t.Parallel()

	userRepository := NewUserRepositoryMock(t)
	userRepository.EXPECT().ResolveGoogleAccount(mock.Anything, mock.Anything).Return(domainuser.User{}, assert.AnError)

	service := NewLocalBypassService(userRepository, NewSessionRepositoryMock(t), time.Hour)

	_, err := service.EnsureUser(context.Background())

	require.ErrorIs(t, err, assert.AnError)
}

func TestLocalBypassServiceImpl_CreateSession(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sessionTTL := 24 * time.Hour
	bypassUser := domainuser.User{
		ID:              uuid.MustParse("0195df03-b401-7000-8000-0000000000a2"),
		GoogleSubject:   "local-bypass:" + LocalBypassEmail,
		Email:           LocalBypassEmail,
		Name:            LocalBypassName,
		DefaultCurrency: domainuser.DefaultCurrency,
	}

	userRepository := NewUserRepositoryMock(t)
	userRepository.EXPECT().ResolveGoogleAccount(mock.Anything, mock.Anything).Return(bypassUser, nil)

	sessionRepository := NewSessionRepositoryMock(t)
	sessionRepository.EXPECT().CreateSession(mock.Anything, mock.MatchedBy(func(input domainsession.Session) bool {
		return input.ID != uuid.Nil && input.UserID == bypassUser.ID && input.TokenHash != "" && !input.CreatedAt.IsZero()
	})).RunAndReturn(func(_ context.Context, input domainsession.Session) (domainsession.Session, error) {
		return input, nil
	})

	service := NewLocalBypassService(userRepository, sessionRepository, sessionTTL)

	out, err := service.CreateSession(ctx)

	require.NoError(t, err)
	require.NotEmpty(t, out.Token)
	require.Empty(t, cmp.Diff(bypassUser, out.User))
	require.Equal(t, bypassUser.ID, out.Session.UserID)
	require.Equal(t, hashToken(out.Token), out.Session.TokenHash)
	require.Equal(t, sessionTTL, out.Session.ExpiresAt.Sub(out.Session.CreatedAt))
}

func TestLocalBypassServiceImpl_CreateSessionError(t *testing.T) {
	t.Parallel()

	userRepository := NewUserRepositoryMock(t)
	userRepository.EXPECT().ResolveGoogleAccount(mock.Anything, mock.Anything).Return(domainuser.User{ID: uuid.MustParse("0195df03-b401-7000-8000-0000000000a3")}, nil)

	sessionRepository := NewSessionRepositoryMock(t)
	sessionRepository.EXPECT().CreateSession(mock.Anything, mock.Anything).Return(domainsession.Session{}, assert.AnError)

	service := NewLocalBypassService(userRepository, sessionRepository, time.Hour)

	_, err := service.CreateSession(context.Background())

	require.ErrorIs(t, err, assert.AnError)
}
