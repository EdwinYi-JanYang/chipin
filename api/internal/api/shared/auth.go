package shared

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	domainsession "github.com/pl3lee/chipin/api/internal/domain/session"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

var (
	ErrMissingCredentials   = errors.New("missing credentials")
	ErrAmbiguousCredentials = errors.New("ambiguous credentials")
)

type Credentials struct {
	SessionToken string
	APIKey       string
}

// Principal is the authenticated caller of a request: the person, the session
// when the call came from a browser, and the API key when it came from an agent
// or script.
type Principal struct {
	User    domainuser.User
	Session domainsession.Session
	APIKey  domainapikey.APIKey
}

// ViaAgent reports whether the request authenticated with an API key rather
// than a browser session, which is what activities record as via_agent.
func (p Principal) ViaAgent() bool {
	return p.APIKey.ID != uuid.Nil
}

// SessionOnly reports whether the caller signed in through the browser. Flows
// that need a human, such as the agent claim ceremony, require it.
func (p Principal) SessionOnly() bool {
	return p.Session.ID != uuid.Nil
}

func BearerToken(value string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(value, prefix) {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(value, prefix))
}

func MixedCredentials(authorization string, apiKey string) (Credentials, error) {
	sessionToken := BearerToken(authorization)
	trimmedAPIKey := strings.TrimSpace(apiKey)

	if sessionToken != "" && strings.HasPrefix(sessionToken, domainapikey.TokenPrefix) {
		if trimmedAPIKey != "" {
			return Credentials{}, ErrAmbiguousCredentials
		}

		return Credentials{APIKey: sessionToken}, nil
	}

	switch {
	case sessionToken != "" && trimmedAPIKey != "":
		return Credentials{}, ErrAmbiguousCredentials
	case sessionToken != "":
		return Credentials{SessionToken: sessionToken}, nil
	case trimmedAPIKey != "":
		return Credentials{APIKey: trimmedAPIKey}, nil
	default:
		return Credentials{}, ErrMissingCredentials
	}
}

func SessionCredentials(authorization string) (Credentials, error) {
	sessionToken := BearerToken(authorization)
	if sessionToken == "" {
		return Credentials{}, ErrMissingCredentials
	}

	return Credentials{SessionToken: sessionToken}, nil
}

// AuthenticateMixed resolves the caller from either a session or an API key.
// Feature handlers use it when both people and agents may call the endpoint.
func AuthenticateMixed(ctx context.Context, authService AuthService, authorization string, apiKey string) (Principal, error) {
	credentials, err := MixedCredentials(authorization, apiKey)
	if err != nil {
		switch {
		case errors.Is(err, ErrAmbiguousCredentials):
			return Principal{}, BadRequest(ErrorKeyMultipleCredentials, "multiple credentials provided")
		default:
			return Principal{}, Unauthorized(ErrorKeyMissingCredentials, "missing credentials")
		}
	}

	result, authErr := authService.Authenticate(ctx, authservice.AuthenticateInput{
		SessionToken: credentials.SessionToken,
		APIKey:       credentials.APIKey,
	})
	if authErr != nil {
		if errors.Is(authErr, domainsession.ErrInvalidSession) || errors.Is(authErr, domainapikey.ErrInvalidAPIKey) {
			return Principal{}, Unauthorized(ErrorKeyInvalidCredentials, "invalid credentials")
		}

		return Principal{}, InternalError(ctx, authErr)
	}

	return principalFrom(result), nil
}

// AuthenticateSession resolves the caller from a browser session only. Endpoints
// that act on the signed-in person, such as key management or the claim page,
// use it so an API key cannot manage itself.
func AuthenticateSession(ctx context.Context, authService AuthService, authorization string) (Principal, error) {
	credentials, err := SessionCredentials(authorization)
	if err != nil {
		return Principal{}, Unauthorized(ErrorKeyMissingSession, "missing session")
	}

	result, authErr := authService.AuthenticateSession(ctx, authservice.AuthenticateSessionInput{
		SessionToken: credentials.SessionToken,
	})
	if authErr != nil {
		if errors.Is(authErr, domainsession.ErrInvalidSession) {
			return Principal{}, Unauthorized(ErrorKeyInvalidSession, "invalid session")
		}

		return Principal{}, InternalError(ctx, authErr)
	}

	return principalFrom(result), nil
}

func principalFrom(result authservice.AuthenticateOutput) Principal {
	return Principal{
		User:    result.User,
		Session: result.Session,
		APIKey:  result.APIKey,
	}
}
