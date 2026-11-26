package agent_auth

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	"github.com/pl3lee/chipin/api/internal/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testRegistrationTTL = 24 * time.Hour

var (
	testNow          = time.Date(2026, 9, 26, 16, 0, 0, 0, time.UTC)
	testUserID       = uuid.MustParse("019d37b8-7303-7aaa-8aaa-333333333333")
	otherUserID      = uuid.MustParse("019d37b8-7304-7aaa-8aaa-444444444444")
	testRegistration = domainagentauth.Registration{
		ID:                  uuid.MustParse("019d37b8-7301-7aaa-8aaa-111111111111"),
		RegistrationType:    domainagentauth.RegistrationTypeServiceAuth,
		Status:              domainagentauth.RegistrationStatusPending,
		LoginHint:           "billy@example.com",
		ClaimTokenHash:      token.Hash("clm_test-token"),
		ClaimTokenExpiresAt: testNow.Add(24 * time.Hour),
		ClientIP:            "203.0.113.10",
		CreatedAt:           testNow,
	}
	testClaimAttempt = domainagentauth.ClaimAttempt{
		ID:                    uuid.MustParse("019d37b8-7302-7aaa-8aaa-222222222222"),
		RegistrationID:        testRegistration.ID,
		ClaimAttemptTokenHash: token.Hash("cla_test-attempt"),
		UserCodeHash:          domainagentauth.HashUserCode("123456"),
		ExpiresAt:             testNow.Add(10 * time.Minute),
		CreatedAt:             testNow,
	}
)

type testService struct {
	service                *AgentAuthServiceImpl
	registrationRepository *RegistrationRepositoryMock
	claimAttemptRepository *ClaimAttemptRepositoryMock
	apiKeyRepository       *APIKeyRepositoryMock
	rateLimiter            *RateLimiterMock
	now                    time.Time
	registrationFixture    domainagentauth.Registration
	attemptFixture         domainagentauth.ClaimAttempt
}

func newTestService(t *testing.T) *testService {
	t.Helper()

	registrationRepository := NewRegistrationRepositoryMock(t)
	claimAttemptRepository := NewClaimAttemptRepositoryMock(t)
	apiKeyRepository := NewAPIKeyRepositoryMock(t)
	rateLimiter := NewRateLimiterMock(t)

	service := NewAgentAuthService(registrationRepository, claimAttemptRepository, apiKeyRepository, rateLimiter, testRegistrationTTL)
	service.now = func() time.Time { return testNow }

	return &testService{
		service:                service,
		registrationRepository: registrationRepository,
		claimAttemptRepository: claimAttemptRepository,
		apiKeyRepository:       apiKeyRepository,
		rateLimiter:            rateLimiter,
		now:                    testNow,
	}
}

func (ts *testService) allowRateLimits() {
	ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:ip:203.0.113.10", perIPRateLimit, rateLimitWindow).Return(true, nil)
	ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:global", globalRateLimit, rateLimitWindow).Return(true, nil)
}

func (ts *testService) expectGuessConsumed(attempt domainagentauth.ClaimAttempt, consumed domainagentauth.ClaimAttempt) {
	ts.claimAttemptRepository.EXPECT().ConsumeClaimAttemptGuess(mock.Anything, mock.MatchedBy(func(input domainagentauth.ClaimAttempt) bool {
		return input.ID == attempt.ID && input.ClaimAttemptTokenHash == attempt.ClaimAttemptTokenHash
	})).Return(consumed, nil)
}

func (ts *testService) expectRegistrationCreate() {
	ts.registrationRepository.EXPECT().CreateRegistration(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
			return input, nil
		},
	)
}

func (ts *testService) expectClaimAttemptCreate() {
	ts.claimAttemptRepository.EXPECT().CreateClaimAttempt(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
			return input, nil
		},
	)
}

func (ts *testService) expectRegistrationLookupByClaimToken() {
	ts.registrationRepository.EXPECT().GetRegistrationByClaimTokenHash(mock.Anything, mock.MatchedBy(func(input domainagentauth.Registration) bool {
		return input.ClaimTokenHash != ""
	})).Return(ts.registrationFixture, nil)
}

func (ts *testService) expectAttemptLookupAndRegistrationLookup() {
	ts.claimAttemptRepository.EXPECT().GetClaimAttemptByTokenHash(mock.Anything, mock.MatchedBy(func(input domainagentauth.ClaimAttempt) bool {
		return input.ClaimAttemptTokenHash != ""
	})).Return(ts.attemptFixture, nil)
	ts.registrationRepository.EXPECT().GetRegistrationByID(mock.Anything, domainagentauth.Registration{ID: ts.attemptFixture.RegistrationID}).Return(ts.registrationFixture, nil)
}

func registrationWith(overrides func(*domainagentauth.Registration)) domainagentauth.Registration {
	registration := testRegistration
	if overrides != nil {
		overrides(&registration)
	}

	return registration
}

func claimAttemptWith(overrides func(*domainagentauth.ClaimAttempt)) domainagentauth.ClaimAttempt {
	attempt := testClaimAttempt
	if overrides != nil {
		overrides(&attempt)
	}

	return attempt
}

func TestAgentAuthServiceImplRegister(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name      string
		input     RegisterInput
		setup     func(*testService)
		assertion func(*testing.T, *testService, RegisterOutput, error)
	}{
		{
			name:  "unsupported registration type",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationType("identity_assertion"), LoginHint: "billy@example.com"},
			assertion: func(t *testing.T, _ *testService, _ RegisterOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrUnsupportedRegistrationType)
			},
		},
		{
			name:  "invalid login hint",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: "not-an-email"},
			assertion: func(t *testing.T, _ *testService, _ RegisterOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrInvalidLoginHint)
			},
		},
		{
			name:  "per-ip rate limit reached",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: "billy@example.com", ClientIP: "203.0.113.10"},
			setup: func(ts *testService) {
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:ip:203.0.113.10", perIPRateLimit, rateLimitWindow).Return(false, nil)
			},
			assertion: func(t *testing.T, _ *testService, _ RegisterOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrRateLimited)
			},
		},
		{
			name:  "global rate limit reached",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: "billy@example.com", ClientIP: "203.0.113.10"},
			setup: func(ts *testService) {
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:ip:203.0.113.10", perIPRateLimit, rateLimitWindow).Return(true, nil)
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:global", globalRateLimit, rateLimitWindow).Return(false, nil)
			},
			assertion: func(t *testing.T, _ *testService, _ RegisterOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrRateLimited)
			},
		},
		{
			name:  "rate limiter failure fails open",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: "billy@example.com", ClientIP: "203.0.113.10"},
			setup: func(ts *testService) {
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:ip:203.0.113.10", perIPRateLimit, rateLimitWindow).Return(false, assert.AnError)
				ts.expectRegistrationCreate()
				ts.expectClaimAttemptCreate()
			},
			assertion: func(t *testing.T, _ *testService, out RegisterOutput, err error) {
				require.NoError(t, err)
				require.NotEmpty(t, out.ClaimToken)
			},
		},
		{
			name:  "skips the per-ip check without a client ip",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: "billy@example.com"},
			setup: func(ts *testService) {
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:global", globalRateLimit, rateLimitWindow).Return(true, nil)
				ts.expectRegistrationCreate()
				ts.expectClaimAttemptCreate()
			},
			assertion: func(t *testing.T, _ *testService, out RegisterOutput, err error) {
				require.NoError(t, err)
				require.NotEmpty(t, out.ClaimToken)
			},
		},
		{
			name:  "registers a service_auth registration",
			input: RegisterInput{RegistrationType: domainagentauth.RegistrationTypeServiceAuth, LoginHint: " Billy@Example.COM ", ClientIP: "203.0.113.10", ClientUserAgent: "test-agent/1.0"},
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.expectRegistrationCreate()
				ts.expectClaimAttemptCreate()
			},
			assertion: func(t *testing.T, ts *testService, out RegisterOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, "billy@example.com", out.Registration.LoginHint)
				require.Equal(t, domainagentauth.RegistrationStatusPending, out.Registration.Status)
				require.Equal(t, ts.now, out.Registration.CreatedAt)
				require.Equal(t, ts.now.Add(testRegistrationTTL), out.Registration.ClaimTokenExpiresAt)
				require.Equal(t, "test-agent/1.0", out.Registration.ClientUserAgent)
				require.Equal(t, token.Hash(out.ClaimToken), out.Registration.ClaimTokenHash)
				require.True(t, strings.HasPrefix(out.ClaimToken, "clm_"))
				require.Equal(t, token.Hash(out.ClaimAttemptToken), out.ClaimAttempt.ClaimAttemptTokenHash)
				require.True(t, strings.HasPrefix(out.ClaimAttemptToken, "cla_"))
				require.Equal(t, domainagentauth.HashUserCode(out.UserCode), out.ClaimAttempt.UserCodeHash)
				require.Equal(t, ts.now.Add(claimAttemptTTL), out.ClaimAttempt.ExpiresAt)
				require.True(t, domainagentauth.IsValidUserCode(out.UserCode))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ts := newTestService(t)
			if tt.setup != nil {
				tt.setup(ts)
			}

			out, err := ts.service.Register(ctx, tt.input)
			tt.assertion(t, ts, out, err)
		})
	}
}

func TestAgentAuthServiceImplStartClaim(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name         string
		input        StartClaimInput
		registration domainagentauth.Registration
		setup        func(*testService)
		assertion    func(*testing.T, *testService, StartClaimOutput, error)
	}{
		{
			name:         "unknown claim token",
			input:        StartClaimInput{ClaimToken: "clm_unknown", ClientIP: "203.0.113.10"},
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.registrationRepository.EXPECT().GetRegistrationByClaimTokenHash(mock.Anything, mock.Anything).Return(domainagentauth.Registration{}, domainagentauth.ErrRegistrationNotFound)
			},
			assertion: func(t *testing.T, _ *testService, _ StartClaimOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrClaimTokenInvalid)
			},
		},
		{
			name:  "already claimed",
			input: StartClaimInput{ClaimToken: "clm_test-token", ClientIP: "203.0.113.10"},
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
			}),
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.expectRegistrationLookupByClaimToken()
			},
			assertion: func(t *testing.T, _ *testService, _ StartClaimOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrClaimAlreadyInFlight)
			},
		},
		{
			name:  "expired registration",
			input: StartClaimInput{ClaimToken: "clm_test-token", ClientIP: "203.0.113.10"},
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.ClaimTokenExpiresAt = testNow.Add(-time.Minute)
			}),
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.expectRegistrationLookupByClaimToken()
			},
			assertion: func(t *testing.T, _ *testService, _ StartClaimOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrRegistrationExpired)
			},
		},
		{
			name:         "email mismatch",
			input:        StartClaimInput{ClaimToken: "clm_test-token", Email: "someone@example.com", ClientIP: "203.0.113.10"},
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.expectRegistrationLookupByClaimToken()
			},
			assertion: func(t *testing.T, _ *testService, _ StartClaimOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrInvalidLoginHint)
			},
		},
		{
			name:  "rate limit reached",
			input: StartClaimInput{ClaimToken: "clm_test-token", ClientIP: "203.0.113.10"},
			setup: func(ts *testService) {
				ts.rateLimiter.EXPECT().Allow(mock.Anything, "agent_auth:ip:203.0.113.10", perIPRateLimit, rateLimitWindow).Return(false, nil)
			},
			assertion: func(t *testing.T, _ *testService, _ StartClaimOutput, err error) {
				require.ErrorIs(t, err, domainagentauth.ErrRateLimited)
			},
		},
		{
			name:         "mints a fresh claim attempt",
			input:        StartClaimInput{ClaimToken: "clm_test-token", Email: " Billy@Example.com ", ClientIP: "203.0.113.10"},
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.allowRateLimits()
				ts.expectRegistrationLookupByClaimToken()
				ts.registrationRepository.EXPECT().ReplaceClaimAttempt(mock.Anything, mock.MatchedBy(func(registration domainagentauth.Registration) bool {
					return registration.ID == testRegistration.ID
				}), mock.MatchedBy(func(input domainagentauth.ClaimAttempt) bool {
					return input.RegistrationID == testRegistration.ID &&
						input.ExpiresAt.Equal(ts.now.Add(claimAttemptTTL)) &&
						input.CreatedAt.Equal(ts.now)
				})).RunAndReturn(func(_ context.Context, _ domainagentauth.Registration, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
					return input, nil
				})
			},
			assertion: func(t *testing.T, ts *testService, out StartClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, testRegistration.ID, out.Registration.ID)
				require.Equal(t, token.Hash(out.ClaimAttemptToken), out.ClaimAttempt.ClaimAttemptTokenHash)
				require.Equal(t, domainagentauth.HashUserCode(out.UserCode), out.ClaimAttempt.UserCodeHash)
				require.True(t, domainagentauth.IsValidUserCode(out.UserCode))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ts := newTestService(t)
			ts.registrationFixture = tt.registration
			if tt.setup != nil {
				tt.setup(ts)
			}

			out, err := ts.service.StartClaim(ctx, tt.input)
			tt.assertion(t, ts, out, err)
		})
	}
}

func TestAgentAuthServiceImplCompleteClaim(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name         string
		input        CompleteClaimInput
		attempt      domainagentauth.ClaimAttempt
		registration domainagentauth.Registration
		setup        func(*testService, domainagentauth.ClaimAttempt)
		wantError    error
		assertion    func(*testing.T, *testService, CompleteClaimOutput, error)
	}{
		{
			name:         "blank attempt token",
			input:        CompleteClaimInput{ClaimAttemptToken: " ", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			wantError:    domainagentauth.ErrClaimAttemptNotFound,
		},
		{
			name:         "unknown attempt token",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_unknown", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.claimAttemptRepository.EXPECT().GetClaimAttemptByTokenHash(mock.Anything, mock.Anything).Return(domainagentauth.ClaimAttempt{}, domainagentauth.ErrClaimAttemptNotFound)
			},
			wantError: domainagentauth.ErrClaimAttemptNotFound,
		},
		{
			name:         "signed-in account does not match the requested account",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: otherUserID, UserEmail: "someone@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrAccountMismatch,
		},
		{
			name:         "expired registration",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: registrationWith(func(r *domainagentauth.Registration) { r.ClaimTokenExpiresAt = testNow.Add(-time.Minute) }),
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrRegistrationExpired,
		},
		{
			name:         "expired user code window",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.ExpiresAt = testNow.Add(-time.Minute) }),
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrClaimAttemptExpired,
		},
		{
			name:  "user code attempts exhausted",
			input: CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt: claimAttemptWith(func(a *domainagentauth.ClaimAttempt) {
				a.FailedAttemptCount = domainagentauth.MaxUserCodeAttempts
			}),
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrUserCodeLocked,
		},
		{
			name:         "malformed user code",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "12a456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrUserCodeInvalid,
		},
		{
			name:         "wrong user code records a failure",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "654321", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, attempt domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
				ts.expectGuessConsumed(attempt, claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.FailedAttemptCount = 1 }))
			},
			wantError: domainagentauth.ErrUserCodeInvalid,
		},
		{
			name:         "wrong user code locks the attempt when it is the last try",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "654321", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.FailedAttemptCount = domainagentauth.MaxUserCodeAttempts - 1 }),
			registration: testRegistration,
			setup: func(ts *testService, attempt domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
				ts.expectGuessConsumed(attempt, claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.FailedAttemptCount = domainagentauth.MaxUserCodeAttempts }))
			},
			wantError: domainagentauth.ErrUserCodeLocked,
		},
		{
			name:    "claimed by another account",
			input:   CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt: testClaimAttempt,
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = otherUserID
			}),
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			wantError: domainagentauth.ErrAlreadyClaimed,
		},
		{
			name:    "re-submitting a completed claim is idempotent",
			input:   CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt: testClaimAttempt,
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
			}),
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
			},
			assertion: func(t *testing.T, _ *testService, out CompleteClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, domainagentauth.RegistrationStatusClaimed, out.Registration.Status)
			},
		},
		{
			name:         "a lost race to complete reports the claim as already made",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123456", UserID: testUserID, UserEmail: "billy@example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, _ domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
				ts.claimAttemptRepository.EXPECT().ConsumeClaimAttemptGuess(mock.Anything, mock.Anything).Return(
					domainagentauth.ClaimAttempt{}, domainagentauth.ErrAlreadyClaimed,
				)
			},
			wantError: domainagentauth.ErrAlreadyClaimed,
		},
		{
			name:         "completes the claim",
			input:        CompleteClaimInput{ClaimAttemptToken: "cla_test-attempt", UserCode: "123 456", UserID: testUserID, UserEmail: "Billy@Example.com"},
			attempt:      testClaimAttempt,
			registration: testRegistration,
			setup: func(ts *testService, attempt domainagentauth.ClaimAttempt) {
				ts.expectAttemptLookupAndRegistrationLookup()
				ts.expectGuessConsumed(attempt, claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.FailedAttemptCount = 1 }))
				ts.registrationRepository.EXPECT().CompleteClaim(mock.Anything, mock.MatchedBy(func(input domainagentauth.ClaimAttempt) bool {
					return input.ID == attempt.ID && input.CompletedAt.Equal(ts.now)
				}), mock.MatchedBy(func(input domainagentauth.Registration) bool {
					return input.ID == testRegistration.ID && input.ClaimedByUserID == testUserID && input.ClaimedAt.Equal(ts.now)
				})).RunAndReturn(func(_ context.Context, _ domainagentauth.ClaimAttempt, input domainagentauth.Registration) (domainagentauth.Registration, error) {
					claimed := testRegistration
					claimed.Status = domainagentauth.RegistrationStatusClaimed
					claimed.ClaimedByUserID = input.ClaimedByUserID
					claimed.ClaimedAt = input.ClaimedAt
					return claimed, nil
				})
			},
			assertion: func(t *testing.T, _ *testService, out CompleteClaimOutput, err error) {
				require.NoError(t, err)
				require.Empty(t, cmp.Diff(registrationWith(func(r *domainagentauth.Registration) {
					r.Status = domainagentauth.RegistrationStatusClaimed
					r.ClaimedByUserID = testUserID
					r.ClaimedAt = &testNow
				}), out.Registration))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ts := newTestService(t)
			ts.attemptFixture = tt.attempt
			ts.registrationFixture = tt.registration
			if tt.setup != nil {
				tt.setup(ts, tt.attempt)
			}

			out, err := ts.service.CompleteClaim(ctx, tt.input)
			if tt.wantError != nil {
				require.ErrorIs(t, err, tt.wantError)
			}
			if tt.assertion != nil {
				tt.assertion(t, ts, out, err)
			}
			if tt.wantError == nil && tt.assertion == nil {
				require.NoError(t, err)
			}
		})
	}
}
