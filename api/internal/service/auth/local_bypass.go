package auth

import (
	"context"
	"fmt"
	"time"

	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

// LocalBypassEmail and LocalBypassName describe the stand-in user that local
// development authenticates as while LOCAL_AUTH_BYPASS is enabled.
const (
	LocalBypassEmail = "dev@chipin.local"
	LocalBypassName  = "Dev User"
)

const localBypassSubjectPrefix = "local-bypass:"

// EnsureLocalBypassUser resolves the local bypass stand-in user, creating it on
// first use. The fixed Google subject keeps repeated calls on the same user row.
func EnsureLocalBypassUser(ctx context.Context, userRepository LocalBypassUserRepository) (domainuser.User, error) {
	now := time.Now().UTC()
	user, err := userRepository.ResolveGoogleAccount(ctx, domainuser.User{
		ID:              newID(),
		GoogleSubject:   localBypassSubjectPrefix + LocalBypassEmail,
		Email:           LocalBypassEmail,
		Name:            LocalBypassName,
		DefaultCurrency: domainuser.DefaultCurrency,
		CreatedAt:       now,
		UpdatedAt:       now,
	})
	if err != nil {
		return domainuser.User{}, fmt.Errorf("resolve local bypass user: %w", err)
	}

	return user, nil
}

// LocalBypassServiceImpl issues sessions for the stand-in user so local
// development does not need Google sign-in.
type LocalBypassServiceImpl struct {
	userRepository    LocalBypassUserRepository
	sessionRepository SessionRepository
	sessionTTL        time.Duration
	now               func() time.Time
}

func NewLocalBypassService(
	userRepository LocalBypassUserRepository,
	sessionRepository SessionRepository,
	sessionTTL time.Duration,
) *LocalBypassServiceImpl {
	return &LocalBypassServiceImpl{
		userRepository:    userRepository,
		sessionRepository: sessionRepository,
		sessionTTL:        sessionTTL,
		now:               func() time.Time { return time.Now().UTC() },
	}
}

// EnsureUser resolves the stand-in user, creating it on first use.
func (s *LocalBypassServiceImpl) EnsureUser(ctx context.Context) (domainuser.User, error) {
	return EnsureLocalBypassUser(ctx, s.userRepository)
}

// CreateSession returns a fresh authenticated session for the stand-in user.
func (s *LocalBypassServiceImpl) CreateSession(ctx context.Context) (LocalBypassSession, error) {
	user, err := s.EnsureUser(ctx)
	if err != nil {
		return LocalBypassSession{}, err
	}

	now := s.now()
	sessionToken, tokenHash, err := newSessionToken()
	if err != nil {
		return LocalBypassSession{}, fmt.Errorf("new local bypass session token: %w", err)
	}

	createdSession, sessionErr := s.sessionRepository.CreateSession(ctx, domainsession.Session{
		ID:        newID(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: now.Add(s.sessionTTL),
		CreatedAt: now,
	})
	if sessionErr != nil {
		return LocalBypassSession{}, fmt.Errorf("create local bypass session: %w", sessionErr)
	}

	return LocalBypassSession{User: user, Session: createdSession, Token: sessionToken}, nil
}
