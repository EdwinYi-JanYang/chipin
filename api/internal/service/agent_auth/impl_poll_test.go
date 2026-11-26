package agent_auth

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAgentAuthServiceImplPollClaim(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	claimedAt := testNow.Add(-time.Minute)

	tests := []struct {
		name         string
		claimToken   string
		registration domainagentauth.Registration
		setup        func(*testService)
		assertion    func(*testing.T, *testService, PollClaimOutput, error)
		wantError    error
	}{
		{
			name:         "blank claim token",
			claimToken:   " ",
			registration: testRegistration,
			wantError:    domainagentauth.ErrClaimTokenInvalid,
		},
		{
			name:         "unknown claim token",
			claimToken:   "clm_unknown",
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.registrationRepository.EXPECT().GetRegistrationByClaimTokenHash(mock.Anything, mock.Anything).Return(domainagentauth.Registration{}, domainagentauth.ErrRegistrationNotFound)
			},
			wantError: domainagentauth.ErrClaimTokenInvalid,
		},
		{
			name:       "credential already issued",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusIssued
				r.ClaimedByUserID = testUserID
				r.ClaimedAt = &claimedAt
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
			},
			wantError: domainagentauth.ErrCredentialIssued,
		},
		{
			name:       "registration window closed",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.ClaimTokenExpiresAt = testNow.Add(-time.Minute)
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
			},
			wantError: domainagentauth.ErrRegistrationExpired,
		},
		{
			name:       "claimed registration past its grace",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
				expiredAt := testNow.Add(-time.Hour)
				claimedLongAgo := testNow.Add(-2 * time.Hour)
				r.ClaimTokenExpiresAt = expiredAt
				r.ClaimedAt = &claimedLongAgo
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
			},
			wantError: domainagentauth.ErrRegistrationExpired,
		},
		{
			name:         "pending claim touches the poll time",
			claimToken:   "clm_test-token",
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.registrationRepository.EXPECT().TouchRegistrationPoll(mock.Anything, mock.MatchedBy(func(input domainagentauth.Registration) bool {
					return input.ID == testRegistration.ID && input.LastPolledAt.Equal(ts.now)
				})).RunAndReturn(func(_ context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
					polled := ts.registrationFixture
					polled.LastPolledAt = input.LastPolledAt
					return polled, nil
				})
				ts.claimAttemptRepository.EXPECT().GetLatestClaimAttemptByRegistration(mock.Anything, mock.Anything).Return(testClaimAttempt, nil)
			},
			assertion: func(t *testing.T, _ *testService, out PollClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, PollClaimStatusPending, out.Status)
				require.Equal(t, &testNow, out.Registration.LastPolledAt)
			},
		},
		{
			name:       "polling faster than the interval slows down",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				lastPolledAt := testNow.Add(-time.Second)
				r.LastPolledAt = &lastPolledAt
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
			},
			assertion: func(t *testing.T, _ *testService, out PollClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, PollClaimStatusSlowDown, out.Status)
			},
		},
		{
			name:       "a poll a fraction of the interval early is still served",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				lastPolledAt := testNow.Add(-(PollInterval - pollGrace))
				r.LastPolledAt = &lastPolledAt
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectPollTouch()
				ts.claimAttemptRepository.EXPECT().GetLatestClaimAttemptByRegistration(mock.Anything, mock.Anything).Return(testClaimAttempt, nil)
			},
			assertion: func(t *testing.T, _ *testService, out PollClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, PollClaimStatusPending, out.Status)
			},
		},
		{
			name:         "user code window closed",
			claimToken:   "clm_test-token",
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectPollTouch()
				ts.claimAttemptRepository.EXPECT().GetLatestClaimAttemptByRegistration(mock.Anything, mock.Anything).Return(
					claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.ExpiresAt = testNow.Add(-time.Second) }), nil,
				)
			},
			wantError: domainagentauth.ErrClaimAttemptExpired,
		},
		{
			name:         "locked user code",
			claimToken:   "clm_test-token",
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectPollTouch()
				ts.claimAttemptRepository.EXPECT().GetLatestClaimAttemptByRegistration(mock.Anything, mock.Anything).Return(
					claimAttemptWith(func(a *domainagentauth.ClaimAttempt) { a.FailedAttemptCount = domainagentauth.MaxUserCodeAttempts }), nil,
				)
			},
			wantError: domainagentauth.ErrClaimAttemptExpired,
		},
		{
			name:         "missing claim attempt",
			claimToken:   "clm_test-token",
			registration: testRegistration,
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectPollTouch()
				ts.claimAttemptRepository.EXPECT().GetLatestClaimAttemptByRegistration(mock.Anything, mock.Anything).Return(
					domainagentauth.ClaimAttempt{}, domainagentauth.ErrClaimAttemptNotFound,
				)
			},
			wantError: domainagentauth.ErrClaimAttemptExpired,
		},
		{
			name:       "issued credential after the user confirmed",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
				r.ClaimedAt = &claimedAt
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectCredentialIssue()
			},
			assertion: func(t *testing.T, _ *testService, out PollClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, PollClaimStatusIssued, out.Status)
				require.True(t, strings.HasPrefix(out.RawAPIKey, "cik_"))
				require.Equal(t, testUserID, out.APIKey.UserID)
				require.Equal(t, "Agent registration "+testRegistration.ID.String()[:8], out.APIKey.Name)
				require.Equal(t, out.RawAPIKey[:len(out.APIKey.Prefix)], out.APIKey.Prefix)
				require.NotEmpty(t, out.APIKey.TokenHash)
				require.NotEqual(t, out.RawAPIKey, out.APIKey.TokenHash)
			},
		},
		{
			name:       "issues inside the claimed grace window",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
				expiredAt := testNow.Add(-5 * time.Minute)
				claimedRecently := testNow.Add(-10 * time.Minute)
				r.ClaimTokenExpiresAt = expiredAt
				r.ClaimedAt = &claimedRecently
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.expectCredentialIssue()
			},
			assertion: func(t *testing.T, _ *testService, out PollClaimOutput, err error) {
				require.NoError(t, err)
				require.Equal(t, PollClaimStatusIssued, out.Status)
			},
		},
		{
			name:       "loses the credential race",
			claimToken: "clm_test-token",
			registration: registrationWith(func(r *domainagentauth.Registration) {
				r.Status = domainagentauth.RegistrationStatusClaimed
				r.ClaimedByUserID = testUserID
				r.ClaimedAt = &claimedAt
			}),
			setup: func(ts *testService) {
				ts.expectRegistrationLookupByClaimToken()
				ts.registrationRepository.EXPECT().IssueCredential(mock.Anything, mock.Anything, mock.Anything).Return(domainagentauth.Registration{}, domainagentauth.ErrCredentialIssued)
			},
			wantError: domainagentauth.ErrCredentialIssued,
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

			out, err := ts.service.PollClaim(ctx, PollClaimInput{ClaimToken: tt.claimToken})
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

func (ts *testService) expectPollTouch() {
	ts.registrationRepository.EXPECT().TouchRegistrationPoll(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
			polled := ts.registrationFixture
			polled.LastPolledAt = input.LastPolledAt
			return polled, nil
		},
	)
}

func (ts *testService) expectCredentialIssue() {
	ts.registrationRepository.EXPECT().IssueCredential(
		mock.Anything,
		mock.MatchedBy(func(registration domainagentauth.Registration) bool {
			return registration.ID == ts.registrationFixture.ID && registration.CredentialIssuedAt.Equal(ts.now)
		}),
		mock.MatchedBy(func(apiKey domainapikey.APIKey) bool {
			return apiKey.UserID == ts.registrationFixture.ClaimedByUserID && apiKey.ID != uuid.Nil && apiKey.TokenHash != "" && strings.HasPrefix(apiKey.Prefix, "cik_")
		}),
	).RunAndReturn(func(_ context.Context, registration domainagentauth.Registration, _ domainapikey.APIKey) (domainagentauth.Registration, error) {
		issued := ts.registrationFixture
		issued.Status = domainagentauth.RegistrationStatusIssued
		issued.CredentialIssuedAt = registration.CredentialIssuedAt
		return issued, nil
	})
}

func TestAgentAuthServiceImplRevokeCredential(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	activeKey := domainapikey.APIKey{
		ID:        uuid.MustParse("019d37b8-7305-7aaa-8aaa-555555555555"),
		UserID:    testUserID,
		Name:      "Agent registration 019d37b8",
		TokenHash: "agent-api-key-hash",
		Prefix:    "cik_agent123",
		CreatedAt: testNow.Add(-time.Hour),
	}

	tests := []struct {
		name      string
		input     RevokeCredentialInput
		setup     func(*testService)
		assertion func(*testing.T, *testService, RevokeCredentialOutput, error)
	}{
		{
			name:  "blank token is a no-op",
			input: RevokeCredentialInput{Token: " "},
			assertion: func(t *testing.T, _ *testService, _ RevokeCredentialOutput, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "unknown credential is a no-op",
			input: RevokeCredentialInput{Token: "cik_unknown"},
			setup: func(ts *testService) {
				ts.apiKeyRepository.EXPECT().GetAPIKeyByTokenHash(mock.Anything, mock.Anything).Return(domainapikey.APIKey{}, domainapikey.ErrAPIKeyNotFound)
			},
			assertion: func(t *testing.T, _ *testService, _ RevokeCredentialOutput, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "already revoked credential is a no-op",
			input: RevokeCredentialInput{Token: "cik_revoked"},
			setup: func(ts *testService) {
				revokedAt := testNow.Add(-time.Minute)
				revokedKey := activeKey
				revokedKey.RevokedAt = &revokedAt
				ts.apiKeyRepository.EXPECT().GetAPIKeyByTokenHash(mock.Anything, mock.Anything).Return(revokedKey, nil)
			},
			assertion: func(t *testing.T, _ *testService, _ RevokeCredentialOutput, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "revokes an active credential",
			input: RevokeCredentialInput{Token: "cik_agent"},
			setup: func(ts *testService) {
				ts.apiKeyRepository.EXPECT().GetAPIKeyByTokenHash(mock.Anything, mock.Anything).Return(activeKey, nil)
				ts.apiKeyRepository.EXPECT().RevokeAPIKey(mock.Anything, mock.MatchedBy(func(input domainapikey.APIKey) bool {
					return input.ID == activeKey.ID && input.UserID == activeKey.UserID && input.RevokedAt != nil && input.RevokedAt.Equal(ts.now)
				})).RunAndReturn(func(_ context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error) {
					revoked := activeKey
					revoked.RevokedAt = input.RevokedAt
					return revoked, nil
				})
			},
			assertion: func(t *testing.T, _ *testService, _ RevokeCredentialOutput, err error) {
				require.NoError(t, err)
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

			out, err := ts.service.RevokeCredential(ctx, tt.input)
			tt.assertion(t, ts, out, err)
		})
	}
}
