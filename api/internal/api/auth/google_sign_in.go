package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/pl3lee/chipin/api/internal/config"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

const googleOAuthStateTTL = 10 * time.Minute

type googleSignInCallback struct {
	State      string
	Code       string
	OAuthError string
}

type googleSignInProtocol interface {
	Begin(webState string) string
	Complete(ctx context.Context, callback googleSignInCallback) string
}

type googleLogin interface {
	LoginWithGoogle(ctx context.Context, input authservice.LoginWithGoogleInput) (authservice.LoginWithGoogleOutput, error)
}

type googleStateStore interface {
	Store(state, webState string)
	Consume(state string) (string, bool)
}

type googleSignIn struct {
	failureRedirect string
	generateState   func() (string, error)
	login           googleLogin
	provider        googleIdentityProvider
	stateStore      googleStateStore
	successRedirect string
}

func newGoogleSignIn(cfg config.Config, login googleLogin) *googleSignIn {
	return &googleSignIn{
		failureRedirect: cfg.GoogleAuthFailureRedirect,
		generateState:   func() (string, error) { return randomToken(24) },
		login:           login,
		provider:        newGoogleOAuthProvider(cfg),
		stateStore:      newOAuthStateStore(googleOAuthStateTTL),
		successRedirect: cfg.GoogleAuthSuccessRedirect,
	}
}

func (s *googleSignIn) Begin(webState string) string {
	if !s.provider.Configured() {
		slog.Warn("google sign-in start missing oauth config")
		return s.failureURL()
	}

	state, err := s.generateState()
	if err != nil || state == "" {
		slog.Warn("google sign-in start failed to generate state", "error", err)
		return s.failureURL()
	}

	s.stateStore.Store(state, webState)
	return s.provider.AuthorizationURL(state)
}

func (s *googleSignIn) Complete(ctx context.Context, callback googleSignInCallback) string {
	webState, ok := s.stateStore.Consume(callback.State)
	if !ok {
		slog.Warn(
			"google sign-in callback rejected state",
			"has_state", callback.State != "",
			"has_code", callback.Code != "",
			"oauth_error", callback.OAuthError,
		)
		return s.failureURL()
	}

	if callback.OAuthError != "" {
		slog.Warn("google sign-in provider denied callback", "oauth_error", callback.OAuthError)
		return s.failureURL()
	}
	if !s.provider.Configured() || strings.TrimSpace(callback.Code) == "" {
		slog.Warn("google sign-in callback missing provider configuration or code")
		return s.failureURL()
	}

	identity, err := s.provider.ExchangeIdentity(ctx, callback.Code)
	if err != nil {
		slog.Warn("google sign-in identity exchange failed", "error", err)
		return s.failureURL()
	}
	if strings.TrimSpace(identity.Subject) == "" || strings.TrimSpace(identity.Email) == "" {
		slog.Warn("google sign-in callback returned incomplete identity")
		return s.failureURL()
	}

	loginResult, err := s.login.LoginWithGoogle(ctx, authservice.LoginWithGoogleInput{
		GoogleSubject: identity.Subject,
		Email:         identity.Email,
		Name:          identity.Name,
		AvatarURL:     identity.AvatarURL,
	})
	if err != nil {
		slog.Warn("google sign-in application login failed", "error", err)
		return s.failureURL()
	}
	if strings.TrimSpace(loginResult.SessionToken) == "" {
		slog.Warn("google sign-in application login returned empty session token")
		return s.failureURL()
	}

	target := s.successRedirect
	if webState != "" {
		target = appendRedirectQuery(target, "state", webState)
	}
	return appendRedirectQuery(target, "sessionToken", loginResult.SessionToken)
}

func (s *googleSignIn) failureURL() string {
	return appendRedirectQuery(s.failureRedirect, "error", "google_auth_failed")
}

func randomToken(size int) (string, error) {
	if size <= 0 {
		return "", errors.New("random token size must be positive")
	}
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func appendRedirectQuery(target, key, value string) string {
	if target == "" {
		target = "/"
	}

	parsedURL, err := url.Parse(target)
	if err != nil {
		if !strings.Contains(target, "?") {
			return target + "?" + key + "=" + url.QueryEscape(value)
		}
		if !strings.Contains(target, key+"=") {
			return target + "&" + key + "=" + url.QueryEscape(value)
		}
		return target
	}

	query := parsedURL.Query()
	query.Set(key, value)
	parsedURL.RawQuery = query.Encode()
	return parsedURL.String()
}
