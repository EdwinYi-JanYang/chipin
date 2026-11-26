package agent_auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
)

type RegistrationRepository interface {
	CreateRegistration(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error)
	GetRegistrationByClaimTokenHash(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error)
	GetRegistrationByID(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error)
	CompleteClaim(ctx context.Context, attempt domainagentauth.ClaimAttempt, registration domainagentauth.Registration) (domainagentauth.Registration, error)
	ReplaceClaimAttempt(ctx context.Context, registration domainagentauth.Registration, attempt domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error)
	IssueCredential(ctx context.Context, registration domainagentauth.Registration, apiKey domainapikey.APIKey) (domainagentauth.Registration, error)
	TouchRegistrationPoll(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error)
}

type ClaimAttemptRepository interface {
	CreateClaimAttempt(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error)
	GetClaimAttemptByTokenHash(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error)
	GetLatestClaimAttemptByRegistration(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error)
	ConsumeClaimAttemptGuess(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error)
}

type APIKeyRepository interface {
	CreateAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
	GetAPIKeyByTokenHash(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
	RevokeAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error)
}

// RateLimiter counts calls per key in a time window. Implementations report
// their own failures; callers fail open so a flaky store cannot block
// registration.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

type RegisterInput struct {
	RegistrationType domainagentauth.RegistrationType
	LoginHint        string
	ClientIP         string
	ClientUserAgent  string
}

type RegisterOutput struct {
	Registration      domainagentauth.Registration
	ClaimToken        string
	ClaimAttempt      domainagentauth.ClaimAttempt
	ClaimAttemptToken string
	UserCode          string
}

type StartClaimInput struct {
	ClaimToken string
	Email      string
	ClientIP   string
}

type StartClaimOutput struct {
	Registration      domainagentauth.Registration
	ClaimAttempt      domainagentauth.ClaimAttempt
	ClaimAttemptToken string
	UserCode          string
}

type ViewClaimInput struct {
	ClaimAttemptToken string
	UserEmail         string
}

type ViewClaimOutput struct {
	Registration domainagentauth.Registration
	ClaimAttempt domainagentauth.ClaimAttempt
	EmailMatches bool
}

type CompleteClaimInput struct {
	ClaimAttemptToken string
	UserCode          string
	UserID            uuid.UUID
	UserEmail         string
}

type CompleteClaimOutput struct {
	Registration domainagentauth.Registration
}

type PollClaimInput struct {
	ClaimToken string
}

type PollClaimStatus string

const (
	PollClaimStatusPending  PollClaimStatus = "pending"
	PollClaimStatusSlowDown PollClaimStatus = "slow_down"
	PollClaimStatusIssued   PollClaimStatus = "issued"
)

type PollClaimOutput struct {
	Status       PollClaimStatus
	Registration domainagentauth.Registration
	APIKey       domainapikey.APIKey
	RawAPIKey    string
}

type RevokeCredentialInput struct {
	Token string
}

type RevokeCredentialOutput struct{}
