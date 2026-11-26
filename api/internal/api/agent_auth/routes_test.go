// Package agent_auth_test exercises the claim page over HTTP. It is an
// external test package so the integration harness (which imports the router,
// and therefore internal/api/agent_auth) can also be linked when the
// integration tag is enabled.
package agent_auth_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	agentauthapi "github.com/pl3lee/chipin/api/internal/api/agent_auth"
	"github.com/pl3lee/chipin/api/internal/api/apitest"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	agentauthservice "github.com/pl3lee/chipin/api/internal/service/agent_auth"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	testUserID   = uuid.MustParse("0195df03-b401-7000-8000-000000009003")
	testViewUser = domainuser.User{ID: testUserID, Email: "billy@example.com"}

	// Claim page fixtures. They mirror the raw handler fixtures because this
	// file is an external test package and cannot share them.
	claimPageNow          = time.Date(2026, 9, 26, 16, 0, 0, 0, time.UTC)
	claimPageRegistration = domainagentauth.Registration{
		ID:                  uuid.MustParse("0195df03-b401-7000-8000-000000009001"),
		RegistrationType:    domainagentauth.RegistrationTypeServiceAuth,
		Status:              domainagentauth.RegistrationStatusPending,
		LoginHint:           "billy@example.com",
		ClaimTokenExpiresAt: claimPageNow.Add(24 * time.Hour),
		CreatedAt:           claimPageNow,
	}
	claimPageClaimAttempt = domainagentauth.ClaimAttempt{
		ID:             uuid.MustParse("0195df03-b401-7000-8000-000000009002"),
		RegistrationID: claimPageRegistration.ID,
		ExpiresAt:      claimPageNow.Add(10 * time.Minute),
		CreatedAt:      claimPageNow,
	}
)

func newClaimPageHandler(t *testing.T, authService sharedapi.AuthService, agentAuthService sharedapi.AgentAuthService) http.Handler {
	t.Helper()

	return apitest.NewHumaHandler(func(api huma.API) {
		agentauthapi.RegisterRoutes(api, authService, agentAuthService)
	})
}

func expectSession(t *testing.T, authService *sharedapi.AuthServiceMock) {
	t.Helper()

	authService.EXPECT().AuthenticateSession(mock.Anything, authservice.AuthenticateSessionInput{SessionToken: "unit-token"}).Return(
		authservice.AuthenticateOutput{User: testViewUser}, nil,
	)
}

func requestOptions(unauthenticated bool) []apitest.RequestOption {
	if unauthenticated {
		return nil
	}

	return []apitest.RequestOption{apitest.WithHeader("Authorization", "Bearer unit-token")}
}

func TestClaimPageView(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		setupAgentAuth    func(*sharedapi.AgentAuthServiceMock)
		withSession       bool
		unauthenticated   bool
		status            int
		want              map[string]any
		expectSessionCall bool
	}{
		{
			name:        "shows the pending claim to the signed-in user",
			withSession: true,
			setupAgentAuth: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().ViewClaim(mock.Anything, agentauthservice.ViewClaimInput{
					ClaimAttemptToken: "cla_test-attempt",
					UserEmail:         "billy@example.com",
				}).Return(agentauthservice.ViewClaimOutput{
					Registration: claimPageRegistration,
					ClaimAttempt: claimPageClaimAttempt,
					EmailMatches: true,
				}, nil)
			},
			status: http.StatusOK,
			want: map[string]any{
				"$schema":              "https://example.com/schemas/ClaimViewResponseBody.json",
				"registration_id":      "reg_" + claimPageRegistration.ID.String(),
				"registration_type":    "service_auth",
				"login_hint":           "billy@example.com",
				"signed_in_email":      "billy@example.com",
				"email_matches":        true,
				"status":               "pending",
				"claim_expires_at":     "2026-09-27T16:00:00Z",
				"user_code_expires_at": "2026-09-26T16:10:00Z",
			},
		},
		{
			name:            "requires a session",
			unauthenticated: true,
			status:          http.StatusUnauthorized,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Unauthorized",
				"status":  float64(http.StatusUnauthorized),
				"detail":  "missing session",
				"key":     "missing_session",
			},
		},
		{
			name:        "reports an unknown claim link",
			withSession: true,
			setupAgentAuth: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().ViewClaim(mock.Anything, mock.Anything).Return(agentauthservice.ViewClaimOutput{}, domainagentauth.ErrClaimAttemptNotFound)
			},
			status: http.StatusNotFound,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Not Found",
				"status":  float64(http.StatusNotFound),
				"detail":  "this claim link is not valid",
				"key":     "claim_attempt_not_found",
			},
		},
		{
			name:        "reports an expired claim",
			withSession: true,
			setupAgentAuth: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().ViewClaim(mock.Anything, mock.Anything).Return(agentauthservice.ViewClaimOutput{}, domainagentauth.ErrRegistrationExpired)
			},
			status: http.StatusNotFound,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Not Found",
				"status":  float64(http.StatusNotFound),
				"detail":  "this claim request expired; ask the agent to start a new one",
				"key":     "claim_expired",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			authService := sharedapi.NewAuthServiceMock(t)
			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.withSession {
				expectSession(t, authService)
			}
			if tt.setupAgentAuth != nil {
				tt.setupAgentAuth(agentAuthService)
			}

			handler := newClaimPageHandler(t, authService, agentAuthService)
			body := map[string]any{}
			resp := apitest.DoJSON(t, handler, http.MethodGet, "/v1/agent/claims/cla_test-attempt", nil, &body, requestOptions(tt.unauthenticated)...)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
		})
	}
}

func TestClaimPageComplete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		body            map[string]any
		withSession     bool
		unauthenticated bool
		setup           func(*sharedapi.AgentAuthServiceMock)
		status          int
		want            map[string]any
	}{
		{
			name:        "confirms the claim",
			withSession: true,
			body:        map[string]any{"user_code": "123456"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().CompleteClaim(mock.Anything, agentauthservice.CompleteClaimInput{
					ClaimAttemptToken: "cla_test-attempt",
					UserCode:          "123456",
					UserID:            testUserID,
					UserEmail:         "billy@example.com",
				}).Return(agentauthservice.CompleteClaimOutput{
					Registration: domainagentauth.Registration{
						ID:              claimPageRegistration.ID,
						Status:          domainagentauth.RegistrationStatusClaimed,
						ClaimedAt:       &claimPageNow,
						LoginHint:       "billy@example.com",
						CreatedAt:       claimPageNow,
						ClaimedByUserID: testUserID,
					},
				}, nil)
			},
			status: http.StatusOK,
			want: map[string]any{
				"$schema":         "https://example.com/schemas/CompleteClaimResponseBody.json",
				"registration_id": "reg_" + claimPageRegistration.ID.String(),
				"status":          "claimed",
			},
		},
		{
			name:            "requires a session",
			unauthenticated: true,
			body:            map[string]any{"user_code": "123456"},
			status:          http.StatusUnauthorized,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Unauthorized",
				"status":  float64(http.StatusUnauthorized),
				"detail":  "missing session",
				"key":     "missing_session",
			},
		},
		{
			// Huma rejects the missing body field before the handler runs.
			name:        "requires a user code",
			withSession: false,
			body:        map[string]any{},
			status:      http.StatusUnprocessableEntity,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Unprocessable Entity",
				"status":  float64(http.StatusUnprocessableEntity),
				"detail":  "validation failed",
				"key":     "invalid_request",
			},
		},
		{
			name:        "reports a wrong code",
			withSession: true,
			body:        map[string]any{"user_code": "654321"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().CompleteClaim(mock.Anything, mock.Anything).Return(agentauthservice.CompleteClaimOutput{}, domainagentauth.ErrUserCodeInvalid)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Bad Request",
				"status":  float64(http.StatusBadRequest),
				"detail":  "that code is not correct",
				"key":     "invalid_user_code",
			},
		},
		{
			name:        "reports a locked code",
			withSession: true,
			body:        map[string]any{"user_code": "654321"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().CompleteClaim(mock.Anything, mock.Anything).Return(agentauthservice.CompleteClaimOutput{}, domainagentauth.ErrUserCodeLocked)
			},
			status: http.StatusConflict,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Conflict",
				"status":  float64(http.StatusConflict),
				"detail":  "too many incorrect codes; ask the agent for a new one",
				"key":     "user_code_locked",
			},
		},
		{
			name:        "reports a mismatched account",
			withSession: true,
			body:        map[string]any{"user_code": "123456"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().CompleteClaim(mock.Anything, mock.Anything).Return(agentauthservice.CompleteClaimOutput{}, domainagentauth.ErrAccountMismatch)
			},
			status: http.StatusConflict,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Conflict",
				"status":  float64(http.StatusConflict),
				"detail":  "sign in with the account this agent asked for",
				"key":     "account_mismatch",
			},
		},
		{
			name:        "reports an already confirmed claim",
			withSession: true,
			body:        map[string]any{"user_code": "123456"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().CompleteClaim(mock.Anything, mock.Anything).Return(agentauthservice.CompleteClaimOutput{}, domainagentauth.ErrAlreadyClaimed)
			},
			status: http.StatusConflict,
			want: map[string]any{
				"$schema": "https://example.com/schemas/ErrorModel.json",
				"title":   "Conflict",
				"status":  float64(http.StatusConflict),
				"detail":  "this claim was already confirmed",
				"key":     "claimed_or_in_flight",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			authService := sharedapi.NewAuthServiceMock(t)
			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.withSession {
				expectSession(t, authService)
			}
			if tt.setup != nil {
				tt.setup(agentAuthService)
			}

			handler := newClaimPageHandler(t, authService, agentAuthService)
			body := map[string]any{}
			resp := apitest.DoJSON(t, handler, http.MethodPost, "/v1/agent/claims/cla_test-attempt/complete", tt.body, &body, requestOptions(tt.unauthenticated)...)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
		})
	}
}
