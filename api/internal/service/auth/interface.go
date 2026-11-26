package auth

import (
	"context"

	"github.com/google/uuid"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

type UserRepository interface {
	ResolveGoogleAccount(ctx context.Context, input domainuser.User) (domainuser.User, error)
	GetUserByID(ctx context.Context, input domainuser.User) (domainuser.User, error)
	UpdateUser(ctx context.Context, input domainuser.User) (domainuser.User, error)
}

type APIKeyRepository interface {
	CreateAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
	ListActiveAPIKeysByUser(ctx context.Context, input domainapikey.APIKey) ([]domainapikey.APIKey, error)
	GetAPIKeyByTokenHash(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
	TouchAPIKeyLastUsed(ctx context.Context, input domainapikey.APIKey) error
	RevokeAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
	UpdateAPIKeyName(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, input domainsession.Session) (domainsession.Session, error)
	GetSessionByTokenHash(ctx context.Context, input domainsession.Session) (domainsession.Session, error)
	RevokeSession(ctx context.Context, input domainsession.Session) (domainsession.Session, error)
}

// LocalBypassUserRepository is the user persistence the local development
// bypass needs to resolve its stand-in user.
type LocalBypassUserRepository interface {
	ResolveGoogleAccount(ctx context.Context, input domainuser.User) (domainuser.User, error)
}

// LocalBypassSession is an authenticated local development session.
type LocalBypassSession struct {
	User    domainuser.User
	Session domainsession.Session
	Token   string
}

type LoginWithGoogleInput struct {
	GoogleSubject string
	Email         string
	Name          string
	AvatarURL     string
}

type LoginWithGoogleOutput struct {
	User         domainuser.User
	Session      domainsession.Session
	SessionToken string
}

type CreateTestSessionInput struct {
	Email string
	Name  string
}

type CreateTestSessionOutput struct {
	User         domainuser.User
	Session      domainsession.Session
	SessionToken string
}

type LogoutInput struct {
	Session domainsession.Session
}

type LogoutOutput struct {
	Session domainsession.Session
}

type AuthenticateInput struct {
	SessionToken string
	APIKey       string
}

type AuthenticateSessionInput struct {
	SessionToken string
}

type AuthenticateOutput struct {
	User    domainuser.User
	Session domainsession.Session
	APIKey  domainapikey.APIKey
}

type CreateAPIKeyInput struct {
	UserID uuid.UUID
	Name   string
}

type CreateAPIKeyOutput struct {
	APIKey    domainapikey.APIKey
	RawAPIKey string
}

type ListAPIKeysInput struct {
	UserID uuid.UUID
}

type ListAPIKeysOutput struct {
	APIKeys []domainapikey.APIKey
}

type RevokeAPIKeyInput struct {
	UserID   uuid.UUID
	APIKeyID uuid.UUID
}

type RevokeAPIKeyOutput struct {
	APIKey domainapikey.APIKey
}

type UpdateAPIKeyNameInput struct {
	UserID   uuid.UUID
	APIKeyID uuid.UUID
	Name     string
}

type UpdateAPIKeyNameOutput struct {
	APIKey domainapikey.APIKey
}

// UpdateMeInput patches the signed-in person. A nil field is left unchanged.
type UpdateMeInput struct {
	UserID          uuid.UUID
	Name            *string
	DefaultCurrency *string
}

type UpdateMeOutput struct {
	User domainuser.User
}
