package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/pl3lee/chipin/api/internal/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	idtoken "google.golang.org/api/idtoken"
)

type googleIdentity struct {
	Subject   string
	Email     string
	Name      string
	AvatarURL string
}

type googleIdentityProvider interface {
	Configured() bool
	AuthorizationURL(state string) string
	ExchangeIdentity(ctx context.Context, code string) (googleIdentity, error)
}

type googleOAuthProvider struct {
	clientID        string
	oauthConfig     oauth2.Config
	validateIDToken func(context.Context, string, string) (*idtoken.Payload, error)
}

func newGoogleOAuthProvider(cfg config.Config) *googleOAuthProvider {
	return &googleOAuthProvider{
		clientID:        cfg.GoogleClientID,
		validateIDToken: idtoken.Validate,
		oauthConfig: oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
	}
}

func (p *googleOAuthProvider) Configured() bool {
	return p.oauthConfig.ClientID != "" && p.oauthConfig.ClientSecret != ""
}

func (p *googleOAuthProvider) AuthorizationURL(state string) string {
	return p.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOnline)
}

func (p *googleOAuthProvider) ExchangeIdentity(ctx context.Context, code string) (googleIdentity, error) {
	token, err := p.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return googleIdentity{}, fmt.Errorf("exchange google authorization code: %w", err)
	}

	rawIDToken, _ := token.Extra("id_token").(string)
	if rawIDToken == "" {
		return googleIdentity{}, errors.New("google token response is missing id_token")
	}

	payload, err := p.validateIDToken(ctx, rawIDToken, p.clientID)
	if err != nil {
		return googleIdentity{}, fmt.Errorf("validate google id token: %w", err)
	}

	email, _ := payload.Claims["email"].(string)
	if verified, _ := payload.Claims["email_verified"].(bool); !verified {
		email = ""
	}
	name, _ := payload.Claims["name"].(string)
	avatarURL, _ := payload.Claims["picture"].(string)
	return googleIdentity{
		Subject:   payload.Subject,
		Email:     email,
		Name:      name,
		AvatarURL: avatarURL,
	}, nil
}
