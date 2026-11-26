package agent_auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	"github.com/pl3lee/chipin/api/internal/token"
)

const (
	// DefaultRegistrationTTL is the outer claim window: how long an agent has
	// to get a user through the claim ceremony before restarting.
	DefaultRegistrationTTL = 24 * time.Hour

	// PollInterval is how often an agent should poll the token endpoint while
	// the claim ceremony is in flight. Surfaced to agents in the claim block.
	PollInterval = 5 * time.Second
	// pollGrace tolerates clock and network jitter for clients that respect the
	// advertised interval, so they are not pushed into slow_down drift.
	pollGrace = 1 * time.Second

	claimAttemptTTL    = 10 * time.Minute
	rateLimitWindow    = time.Hour
	perIPRateLimit     = 10
	globalRateLimit    = 100
	maxClientIPLength  = 45
	maxUserAgentLength = 256
)

type AgentAuthServiceImpl struct {
	registrationRepository RegistrationRepository
	claimAttemptRepository ClaimAttemptRepository
	apiKeyRepository       APIKeyRepository
	rateLimiter            RateLimiter
	registrationTTL        time.Duration
	now                    func() time.Time
}

func NewAgentAuthService(
	registrationRepository RegistrationRepository,
	claimAttemptRepository ClaimAttemptRepository,
	apiKeyRepository APIKeyRepository,
	rateLimiter RateLimiter,
	registrationTTL time.Duration,
) *AgentAuthServiceImpl {
	if registrationTTL <= 0 {
		registrationTTL = DefaultRegistrationTTL
	}

	return &AgentAuthServiceImpl{
		registrationRepository: registrationRepository,
		claimAttemptRepository: claimAttemptRepository,
		apiKeyRepository:       apiKeyRepository,
		rateLimiter:            rateLimiter,
		registrationTTL:        registrationTTL,
		now:                    func() time.Time { return time.Now().UTC() },
	}
}

func (s *AgentAuthServiceImpl) Register(ctx context.Context, input RegisterInput) (RegisterOutput, error) {
	if input.RegistrationType != domainagentauth.RegistrationTypeServiceAuth {
		return RegisterOutput{}, fmt.Errorf("validate registration type: %w", domainagentauth.ErrUnsupportedRegistrationType)
	}

	loginHint := domainagentauth.NormalizeLoginHint(input.LoginHint)
	if !domainagentauth.IsValidLoginHint(loginHint) {
		return RegisterOutput{}, fmt.Errorf("validate login hint: %w", domainagentauth.ErrInvalidLoginHint)
	}

	clientIP := truncate(strings.TrimSpace(input.ClientIP), maxClientIPLength)
	if !s.withinRateLimits(ctx, clientIP) {
		logEvent(ctx, EventRateLimited, "client_ip", clientIP)
		return RegisterOutput{}, fmt.Errorf("register agent: %w", domainagentauth.ErrRateLimited)
	}

	claimToken, attemptToken, userCode, mintErr := newCeremonySecrets()
	if mintErr != nil {
		return RegisterOutput{}, fmt.Errorf("mint claim ceremony secrets: %w", mintErr)
	}

	now := s.now()
	registration, createErr := s.registrationRepository.CreateRegistration(ctx, domainagentauth.Registration{
		ID:                  newID(),
		RegistrationType:    input.RegistrationType,
		Status:              domainagentauth.RegistrationStatusPending,
		LoginHint:           loginHint,
		ClaimTokenHash:      claimToken.Hash,
		ClaimTokenExpiresAt: now.Add(s.registrationTTL),
		ClientIP:            clientIP,
		ClientUserAgent:     truncate(strings.TrimSpace(input.ClientUserAgent), maxUserAgentLength),
		CreatedAt:           now,
	})
	if createErr != nil {
		return RegisterOutput{}, fmt.Errorf("create agent registration: %w", createErr)
	}

	attempt, attemptErr := s.createClaimAttempt(ctx, registration.ID, attemptToken.Hash, userCode, now)
	if attemptErr != nil {
		return RegisterOutput{}, attemptErr
	}

	logEvent(ctx, EventRegistrationCreated,
		"registration_id", registration.ID.String(),
		"registration_type", string(registration.RegistrationType),
		"client_ip", clientIP,
	)
	logEvent(ctx, EventUserCodeGenerated, "registration_id", registration.ID.String())

	return RegisterOutput{
		Registration:      registration,
		ClaimToken:        claimToken.Raw,
		ClaimAttempt:      attempt,
		ClaimAttemptToken: attemptToken.Raw,
		UserCode:          userCode,
	}, nil
}

func (s *AgentAuthServiceImpl) StartClaim(ctx context.Context, input StartClaimInput) (StartClaimOutput, error) {
	claimToken := strings.TrimSpace(input.ClaimToken)
	if claimToken == "" {
		return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrClaimTokenInvalid)
	}

	// Re-minting a code replaces the previous attempt, so this endpoint gets the
	// same per-IP and global budget as registration: without it a caller holding
	// one claim token could keep minting attempts for the whole registration
	// lifetime.
	clientIP := truncate(strings.TrimSpace(input.ClientIP), maxClientIPLength)
	if !s.withinRateLimits(ctx, clientIP) {
		logEvent(ctx, EventRateLimited, "client_ip", clientIP)
		return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrRateLimited)
	}

	registration, findErr := s.registrationRepository.GetRegistrationByClaimTokenHash(ctx, domainagentauth.Registration{
		ClaimTokenHash: token.Hash(claimToken),
	})
	if findErr != nil {
		if errors.Is(findErr, domainagentauth.ErrRegistrationNotFound) {
			return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrClaimTokenInvalid)
		}

		return StartClaimOutput{}, fmt.Errorf("start claim: %w", findErr)
	}

	if !registration.IsPending() {
		return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrClaimAlreadyInFlight)
	}

	now := s.now()
	if registration.IsExpired(now) {
		return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrRegistrationExpired)
	}

	if email := domainagentauth.NormalizeLoginHint(input.Email); email != "" && !registration.LoginHintMatches(email) {
		return StartClaimOutput{}, fmt.Errorf("start claim: %w", domainagentauth.ErrInvalidLoginHint)
	}

	attemptToken, userCode, mintErr := newClaimAttemptSecrets()
	if mintErr != nil {
		return StartClaimOutput{}, fmt.Errorf("mint claim attempt secrets: %w", mintErr)
	}

	// Expiring the previous attempt and storing its replacement happen together,
	// so concurrent retries cannot leave two live codes behind.
	attempt, attemptErr := s.registrationRepository.ReplaceClaimAttempt(ctx, registration, domainagentauth.ClaimAttempt{
		ID:                    newID(),
		RegistrationID:        registration.ID,
		ClaimAttemptTokenHash: attemptToken.Hash,
		UserCodeHash:          domainagentauth.HashUserCode(userCode),
		ExpiresAt:             now.Add(claimAttemptTTL),
		CreatedAt:             now,
	})
	if attemptErr != nil {
		return StartClaimOutput{}, fmt.Errorf("replace claim attempt: %w", attemptErr)
	}

	logEvent(ctx, EventClaimRequested,
		"registration_id", registration.ID.String(),
		"email", registration.LoginHint,
	)
	logEvent(ctx, EventUserCodeGenerated, "registration_id", registration.ID.String())

	return StartClaimOutput{
		Registration:      registration,
		ClaimAttempt:      attempt,
		ClaimAttemptToken: attemptToken.Raw,
		UserCode:          userCode,
	}, nil
}

func (s *AgentAuthServiceImpl) ViewClaim(ctx context.Context, input ViewClaimInput) (ViewClaimOutput, error) {
	attempt, registration, findErr := s.findClaimAttempt(ctx, input.ClaimAttemptToken)
	if findErr != nil {
		return ViewClaimOutput{}, findErr
	}

	return ViewClaimOutput{
		Registration: registration,
		ClaimAttempt: attempt,
		EmailMatches: registration.LoginHintMatches(input.UserEmail),
	}, nil
}

func (s *AgentAuthServiceImpl) CompleteClaim(ctx context.Context, input CompleteClaimInput) (CompleteClaimOutput, error) {
	attempt, registration, findErr := s.findClaimAttempt(ctx, input.ClaimAttemptToken)
	if findErr != nil {
		return CompleteClaimOutput{}, findErr
	}

	if !registration.LoginHintMatches(input.UserEmail) {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAccountMismatch)
	}

	if !registration.IsPending() {
		if registration.IsClaimedBy(input.UserID) {
			return CompleteClaimOutput{Registration: registration}, nil
		}

		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAlreadyClaimed)
	}

	now := s.now()
	if registration.IsExpired(now) {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrRegistrationExpired)
	}
	if attempt.IsCompleted() {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAlreadyClaimed)
	}
	if attempt.IsExpired(now) {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrClaimAttemptExpired)
	}
	if !attempt.HasAttemptsLeft() {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrUserCodeLocked)
	}
	if !domainagentauth.IsValidUserCode(input.UserCode) {
		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrUserCodeInvalid)
	}

	// The guess is taken from the budget before it is compared, so parallel
	// submissions cannot each read the same pre-limit count and all get their
	// code checked: the attempt hands out at most MaxUserCodeAttempts guesses.
	consumed, consumeErr := s.claimAttemptRepository.ConsumeClaimAttemptGuess(ctx, domainagentauth.ClaimAttempt{
		ID:                    attempt.ID,
		ClaimAttemptTokenHash: attempt.ClaimAttemptTokenHash,
	})
	if consumeErr != nil {
		if errors.Is(consumeErr, domainagentauth.ErrUserCodeLocked) {
			return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrUserCodeLocked)
		}
		if errors.Is(consumeErr, domainagentauth.ErrAlreadyClaimed) {
			return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAlreadyClaimed)
		}

		return CompleteClaimOutput{}, fmt.Errorf("consume claim attempt guess: %w", consumeErr)
	}

	if domainagentauth.HashUserCode(input.UserCode) != attempt.UserCodeHash {
		if !consumed.HasAttemptsLeft() {
			return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrUserCodeLocked)
		}

		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrUserCodeInvalid)
	}

	claimed, claimErr := s.registrationRepository.CompleteClaim(ctx, domainagentauth.ClaimAttempt{
		ID:          attempt.ID,
		CompletedAt: &now,
	}, domainagentauth.Registration{
		ID:              registration.ID,
		ClaimedAt:       &now,
		ClaimedByUserID: input.UserID,
	})
	if claimErr != nil {
		if errors.Is(claimErr, domainagentauth.ErrClaimAlreadyInFlight) {
			current, reReadErr := s.registrationRepository.GetRegistrationByID(ctx, domainagentauth.Registration{ID: registration.ID})
			if reReadErr == nil && current.IsClaimedBy(input.UserID) {
				return CompleteClaimOutput{Registration: current}, nil
			}

			return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAlreadyClaimed)
		}
		if errors.Is(claimErr, domainagentauth.ErrAlreadyClaimed) {
			return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", domainagentauth.ErrAlreadyClaimed)
		}

		return CompleteClaimOutput{}, fmt.Errorf("complete claim: %w", claimErr)
	}

	logEvent(ctx, EventClaimConfirmed,
		"registration_id", claimed.ID.String(),
		"claimed_by_user_id", input.UserID.String(),
	)

	return CompleteClaimOutput{Registration: claimed}, nil
}

func (s *AgentAuthServiceImpl) PollClaim(ctx context.Context, input PollClaimInput) (PollClaimOutput, error) {
	claimToken := strings.TrimSpace(input.ClaimToken)
	if claimToken == "" {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrClaimTokenInvalid)
	}

	registration, findErr := s.registrationRepository.GetRegistrationByClaimTokenHash(ctx, domainagentauth.Registration{
		ClaimTokenHash: token.Hash(claimToken),
	})
	if findErr != nil {
		if errors.Is(findErr, domainagentauth.ErrRegistrationNotFound) {
			return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrClaimTokenInvalid)
		}

		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", findErr)
	}

	now := s.now()
	if registration.IsCredentialIssued() {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrCredentialIssued)
	}
	if !registration.IsPollWindowOpen(now) {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrRegistrationExpired)
	}

	if registration.IsPending() {
		return s.pollPendingClaim(ctx, registration, now)
	}

	apiKey, rawAPIKey, issueErr := s.issueCredential(ctx, registration, now)
	if issueErr != nil {
		return PollClaimOutput{}, issueErr
	}

	return PollClaimOutput{
		Status:       PollClaimStatusIssued,
		Registration: registration,
		APIKey:       apiKey,
		RawAPIKey:    rawAPIKey,
	}, nil
}

func (s *AgentAuthServiceImpl) RevokeCredential(ctx context.Context, input RevokeCredentialInput) (RevokeCredentialOutput, error) {
	rawToken := strings.TrimSpace(input.Token)
	if rawToken == "" {
		return RevokeCredentialOutput{}, nil
	}

	apiKey, findErr := s.apiKeyRepository.GetAPIKeyByTokenHash(ctx, domainapikey.APIKey{TokenHash: token.Hash(rawToken)})
	if findErr != nil {
		if errors.Is(findErr, domainapikey.ErrAPIKeyNotFound) {
			return RevokeCredentialOutput{}, nil
		}

		return RevokeCredentialOutput{}, fmt.Errorf("revoke agent credential: %w", findErr)
	}

	if !apiKey.IsActive() {
		return RevokeCredentialOutput{}, nil
	}

	revokedAt := s.now()
	if _, revokeErr := s.apiKeyRepository.RevokeAPIKey(ctx, domainapikey.APIKey{
		ID:        apiKey.ID,
		UserID:    apiKey.UserID,
		RevokedAt: &revokedAt,
	}); revokeErr != nil {
		if errors.Is(revokeErr, domainapikey.ErrAPIKeyNotFound) {
			return RevokeCredentialOutput{}, nil
		}

		return RevokeCredentialOutput{}, fmt.Errorf("revoke agent credential: %w", revokeErr)
	}

	logEvent(ctx, EventCredentialRevoked, "api_key_id", apiKey.ID.String())

	return RevokeCredentialOutput{}, nil
}

func (s *AgentAuthServiceImpl) pollPendingClaim(ctx context.Context, registration domainagentauth.Registration, now time.Time) (PollClaimOutput, error) {
	if registration.LastPolledAt != nil && now.Sub(*registration.LastPolledAt) < PollInterval-pollGrace {
		return PollClaimOutput{Status: PollClaimStatusSlowDown, Registration: registration}, nil
	}

	polled, pollErr := s.registrationRepository.TouchRegistrationPoll(ctx, domainagentauth.Registration{
		ID:           registration.ID,
		LastPolledAt: &now,
	})
	if pollErr != nil {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", pollErr)
	}

	latest, findErr := s.claimAttemptRepository.GetLatestClaimAttemptByRegistration(ctx, domainagentauth.ClaimAttempt{
		RegistrationID: registration.ID,
	})
	if findErr != nil {
		if errors.Is(findErr, domainagentauth.ErrClaimAttemptNotFound) {
			return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrClaimAttemptExpired)
		}

		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", findErr)
	}

	if !latest.HasAttemptsLeft() {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrClaimAttemptExpired)
	}
	if latest.IsExpired(now) && !latest.IsCompleted() {
		return PollClaimOutput{}, fmt.Errorf("poll claim: %w", domainagentauth.ErrClaimAttemptExpired)
	}

	return PollClaimOutput{Status: PollClaimStatusPending, Registration: polled}, nil
}

func (s *AgentAuthServiceImpl) issueCredential(ctx context.Context, registration domainagentauth.Registration, now time.Time) (domainapikey.APIKey, string, error) {
	rawAPIKey, tokenHash, mintErr := domainapikey.NewToken()
	if mintErr != nil {
		return domainapikey.APIKey{}, "", fmt.Errorf("mint agent credential: %w", mintErr)
	}

	apiKey := domainapikey.APIKey{
		ID:        newID(),
		UserID:    registration.ClaimedByUserID,
		Name:      credentialName(registration),
		TokenHash: tokenHash,
		Prefix:    domainapikey.DisplayPrefix(rawAPIKey),
		CreatedAt: now,
	}

	issued, issueErr := s.registrationRepository.IssueCredential(ctx, domainagentauth.Registration{
		ID:                 registration.ID,
		CredentialIssuedAt: &now,
	}, apiKey)
	if issueErr != nil {
		return domainapikey.APIKey{}, "", fmt.Errorf("issue agent credential: %w", issueErr)
	}

	logEvent(ctx, EventCredentialIssued,
		"registration_id", issued.ID.String(),
		"api_key_id", apiKey.ID.String(),
	)

	return apiKey, rawAPIKey, nil
}

func (s *AgentAuthServiceImpl) findClaimAttempt(ctx context.Context, claimAttemptToken string) (domainagentauth.ClaimAttempt, domainagentauth.Registration, error) {
	tokenValue := strings.TrimSpace(claimAttemptToken)
	if tokenValue == "" {
		return domainagentauth.ClaimAttempt{}, domainagentauth.Registration{}, fmt.Errorf("find claim attempt: %w", domainagentauth.ErrClaimAttemptNotFound)
	}

	attempt, attemptErr := s.claimAttemptRepository.GetClaimAttemptByTokenHash(ctx, domainagentauth.ClaimAttempt{
		ClaimAttemptTokenHash: token.Hash(tokenValue),
	})
	if attemptErr != nil {
		if errors.Is(attemptErr, domainagentauth.ErrClaimAttemptNotFound) {
			return domainagentauth.ClaimAttempt{}, domainagentauth.Registration{}, fmt.Errorf("find claim attempt: %w", domainagentauth.ErrClaimAttemptNotFound)
		}

		return domainagentauth.ClaimAttempt{}, domainagentauth.Registration{}, fmt.Errorf("find claim attempt: %w", attemptErr)
	}

	registration, findErr := s.registrationRepository.GetRegistrationByID(ctx, domainagentauth.Registration{ID: attempt.RegistrationID})
	if findErr != nil {
		if errors.Is(findErr, domainagentauth.ErrRegistrationNotFound) {
			return domainagentauth.ClaimAttempt{}, domainagentauth.Registration{}, fmt.Errorf("find claim attempt: %w", domainagentauth.ErrRegistrationExpired)
		}

		return domainagentauth.ClaimAttempt{}, domainagentauth.Registration{}, fmt.Errorf("find claim attempt: %w", findErr)
	}

	return attempt, registration, nil
}

func (s *AgentAuthServiceImpl) createClaimAttempt(ctx context.Context, registrationID uuid.UUID, attemptTokenHash string, userCode string, now time.Time) (domainagentauth.ClaimAttempt, error) {
	attempt, createErr := s.claimAttemptRepository.CreateClaimAttempt(ctx, domainagentauth.ClaimAttempt{
		ID:                    newID(),
		RegistrationID:        registrationID,
		ClaimAttemptTokenHash: attemptTokenHash,
		UserCodeHash:          domainagentauth.HashUserCode(userCode),
		ExpiresAt:             now.Add(claimAttemptTTL),
		CreatedAt:             now,
	})
	if createErr != nil {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("create agent claim attempt: %w", createErr)
	}

	return attempt, nil
}

func (s *AgentAuthServiceImpl) withinRateLimits(ctx context.Context, clientIP string) bool {
	if s.rateLimiter == nil {
		return true
	}

	if clientIP != "" {
		allowed, err := s.rateLimiter.Allow(ctx, "agent_auth:ip:"+clientIP, perIPRateLimit, rateLimitWindow)
		if err != nil {
			logRateLimiterFailure(ctx, err)
			return true
		}
		if !allowed {
			return false
		}
	}

	allowed, err := s.rateLimiter.Allow(ctx, "agent_auth:global", globalRateLimit, rateLimitWindow)
	if err != nil {
		logRateLimiterFailure(ctx, err)
		return true
	}

	return allowed
}

func credentialName(registration domainagentauth.Registration) string {
	return fmt.Sprintf("Agent registration %s", registration.ID.String()[:8])
}

func newCeremonySecrets() (token.Secret, token.Secret, string, error) {
	claimToken, err := domainagentauth.NewClaimToken()
	if err != nil {
		return token.Secret{}, token.Secret{}, "", err
	}

	attemptToken, userCode, attemptErr := newClaimAttemptSecrets()
	if attemptErr != nil {
		return token.Secret{}, token.Secret{}, "", attemptErr
	}

	return claimToken, attemptToken, userCode, nil
}

func newClaimAttemptSecrets() (token.Secret, string, error) {
	attemptToken, err := domainagentauth.NewClaimAttemptToken()
	if err != nil {
		return token.Secret{}, "", err
	}

	userCode, codeErr := domainagentauth.NewUserCode()
	if codeErr != nil {
		return token.Secret{}, "", codeErr
	}

	return attemptToken, userCode, nil
}

func truncate(value string, maxLength int) string {
	if len(value) <= maxLength {
		return value
	}

	return value[:maxLength]
}

func newID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}

	return id
}
