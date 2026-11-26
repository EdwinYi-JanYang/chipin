package agent_auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	agentauthservice "github.com/pl3lee/chipin/api/internal/service/agent_auth"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testBaseURL = "https://money.example.test"

var (
	testNow             = time.Date(2026, 9, 26, 16, 0, 0, 0, time.UTC)
	testRegistrationID  = uuid.MustParse("0195df03-b401-7000-8000-000000009001")
	testClaimAttemptID  = uuid.MustParse("0195df03-b401-7000-8000-000000009002")
	testRegistrationOut = domainagentauth.Registration{
		ID:                  testRegistrationID,
		RegistrationType:    domainagentauth.RegistrationTypeServiceAuth,
		Status:              domainagentauth.RegistrationStatusPending,
		LoginHint:           "billy@example.com",
		ClaimTokenExpiresAt: testNow.Add(24 * time.Hour),
		CreatedAt:           testNow,
	}
	testClaimAttemptOut = domainagentauth.ClaimAttempt{
		ID:             testClaimAttemptID,
		RegistrationID: testRegistrationID,
		ExpiresAt:      testNow.Add(10 * time.Minute),
		CreatedAt:      testNow,
	}
)

func newAgentTestRouter(t *testing.T, agentAuthService sharedapi.AgentAuthService) http.Handler {
	t.Helper()

	router := chi.NewRouter()
	RegisterAgentRoutes(router, NewAgentHandler(agentAuthService, testBaseURL, SupportedScopes))

	return router
}

func doForm(t *testing.T, handler http.Handler, path string, values url.Values) (map[string]any, *http.Response) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	resp := rec.Result()

	body := map[string]any{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		require.NoError(t, err)
	}
	require.NoError(t, resp.Body.Close())

	return body, resp
}

func TestAgentHandlerRegisterIdentity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   map[string]any
		setup  func(*sharedapi.AgentAuthServiceMock)
		want   map[string]any
		status int
	}{
		{
			name: "registers a service_auth registration",
			body: map[string]any{"type": "service_auth", "login_hint": "billy@example.com"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input agentauthservice.RegisterInput) bool {
					return input.RegistrationType == domainagentauth.RegistrationTypeServiceAuth &&
						input.LoginHint == "billy@example.com" &&
						input.ClientIP == "192.0.2.1"
				})).Return(agentauthservice.RegisterOutput{
					Registration:      testRegistrationOut,
					ClaimToken:        "clm_raw-token",
					ClaimAttempt:      testClaimAttemptOut,
					ClaimAttemptToken: "cla_test-attempt",
					UserCode:          "123456",
				}, nil)
			},
			status: http.StatusOK,
			want: map[string]any{
				"registration_id":     "reg_" + testRegistrationID.String(),
				"registration_type":   "service_auth",
				"claim_url":           testBaseURL + "/agent/identity/claim",
				"claim_token":         "clm_raw-token",
				"claim_token_expires": "2026-09-27T16:00:00Z",
				"post_claim_scopes":   []any{"api.read", "api.write"},
				"claim": map[string]any{
					"user_code":        "123456",
					"expires_in":       float64(600),
					"verification_uri": testBaseURL + "/auth/google/start?return_to=%2Fclaim%3Fclaim_attempt_token%3Dcla_test-attempt",
					"interval":         float64(5),
				},
			},
		},
		{
			name:   "rejects anonymous registrations",
			body:   map[string]any{"type": "anonymous"},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error": errorCodeAnonymousNotEnabled,
				"error_description": "this service does not accept anonymous registrations; " +
					"register with service_auth and your user's email",
			},
		},
		{
			name:   "rejects identity assertions",
			body:   map[string]any{"type": "identity_assertion", "assertion": "jwt"},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error": errorCodeIssuerNotEnabled,
				"error_description": "this service has no identity provider trust list; " +
					"register with service_auth and your user's email",
			},
		},
		{
			name:   "rejects an unknown registration type",
			body:   map[string]any{"type": "device_code"},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": `type must be "service_auth"`,
			},
		},
		{
			name:   "rejects a malformed body",
			body:   nil,
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": "request body must be a JSON object",
			},
		},
		{
			name: "maps an invalid login hint",
			body: map[string]any{"type": "service_auth", "login_hint": "not-an-email"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().Register(mock.Anything, mock.Anything).Return(agentauthservice.RegisterOutput{}, domainagentauth.ErrInvalidLoginHint)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": "login_hint must be an email address",
			},
		},
		{
			name: "maps a rate limit",
			body: map[string]any{"type": "service_auth", "login_hint": "billy@example.com"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().Register(mock.Anything, mock.Anything).Return(agentauthservice.RegisterOutput{}, domainagentauth.ErrRateLimited)
			},
			status: http.StatusTooManyRequests,
			want: map[string]any{
				"error":             errorCodeRateLimited,
				"error_description": "too many requests; back off and retry",
			},
		},
		{
			name: "hides internal failures",
			body: map[string]any{"type": "service_auth", "login_hint": "billy@example.com"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().Register(mock.Anything, mock.Anything).Return(agentauthservice.RegisterOutput{}, errors.New("database is on fire"))
			},
			status: http.StatusInternalServerError,
			want: map[string]any{
				"error":             errorCodeServerError,
				"error_description": "internal error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.setup != nil {
				tt.setup(agentAuthService)
			}
			router := newAgentTestRouter(t, agentAuthService)

			body, resp := doJSONRequest(t, router, "/agent/identity", tt.body)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
		})
	}
}

func TestAgentHandlerRegisterIdentityForwardsClientMetadata(t *testing.T) {
	t.Parallel()

	agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
	agentAuthService.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input agentauthservice.RegisterInput) bool {
		// The last hop is the one our own proxy appended; earlier entries are
		// caller-controlled.
		return input.ClientIP == "198.51.100.7" && input.ClientUserAgent == "test-agent/1.0"
	})).Return(agentauthservice.RegisterOutput{
		Registration: testRegistrationOut,
		ClaimToken:   "clm_raw-token",
		ClaimAttempt: testClaimAttemptOut,
		UserCode:     "123456",
	}, nil)

	payload, err := json.Marshal(map[string]any{"type": "service_auth", "login_hint": "billy@example.com"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/agent/identity", strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 198.51.100.7")
	req.Header.Set("User-Agent", "test-agent/1.0")
	rec := httptest.NewRecorder()

	newAgentTestRouter(t, agentAuthService).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAgentHandlerRegisterIdentityRejectsNonJSONBody(t *testing.T) {
	t.Parallel()

	router := newAgentTestRouter(t, sharedapi.NewAgentAuthServiceMock(t))

	req := httptest.NewRequest(http.MethodPost, "/agent/identity", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)

	body := map[string]any{}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Empty(t, cmp.Diff(map[string]any{
		"error":             errorCodeInvalidRequest,
		"error_description": "request body must be a JSON object",
	}, body))
}

func TestAgentHandlerStartClaim(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   map[string]any
		setup  func(*sharedapi.AgentAuthServiceMock)
		status int
		want   map[string]any
	}{
		{
			name: "mints a fresh claim attempt",
			body: map[string]any{"claim_token": "clm_raw-token", "email": "billy@example.com"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().StartClaim(mock.Anything, mock.MatchedBy(func(input agentauthservice.StartClaimInput) bool {
					return input.ClaimToken == "clm_raw-token" &&
						input.Email == "billy@example.com" &&
						input.ClientIP == "192.0.2.1"
				})).Return(agentauthservice.StartClaimOutput{
					Registration:      testRegistrationOut,
					ClaimAttempt:      testClaimAttemptOut,
					ClaimAttemptToken: "cla_test-attempt",
					UserCode:          "654321",
				}, nil)
			},
			status: http.StatusOK,
			want: map[string]any{
				"registration_id":  "reg_" + testRegistrationID.String(),
				"claim_attempt_id": "cla_" + testClaimAttemptID.String(),
				"status":           "initiated",
				"expires_at":       "2026-09-27T16:00:00Z",
				"claim_attempt": map[string]any{
					"user_code":        "654321",
					"expires_in":       float64(600),
					"verification_uri": testBaseURL + "/auth/google/start?return_to=%2Fclaim%3Fclaim_attempt_token%3Dcla_test-attempt",
					"interval":         float64(5),
				},
			},
		},
		{
			name:   "requires a claim token",
			body:   map[string]any{"email": "billy@example.com"},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": "claim_token is required",
			},
		},
		{
			name: "maps an unknown claim token",
			body: map[string]any{"claim_token": "clm_unknown"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().StartClaim(mock.Anything, mock.Anything).Return(agentauthservice.StartClaimOutput{}, domainagentauth.ErrClaimTokenInvalid)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidClaimToken,
				"error_description": "claim_token is unknown or expired; restart at registration",
			},
		},
		{
			name: "maps an already claimed registration",
			body: map[string]any{"claim_token": "clm_raw-token"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().StartClaim(mock.Anything, mock.Anything).Return(agentauthservice.StartClaimOutput{}, domainagentauth.ErrClaimAlreadyInFlight)
			},
			status: http.StatusConflict,
			want: map[string]any{
				"error":             errorCodeClaimedOrInFlight,
				"error_description": "this registration is already claimed; poll the token endpoint instead",
			},
		},
		{
			name: "maps an expired registration",
			body: map[string]any{"claim_token": "clm_raw-token"},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().StartClaim(mock.Anything, mock.Anything).Return(agentauthservice.StartClaimOutput{}, domainagentauth.ErrRegistrationExpired)
			},
			status: http.StatusGone,
			want: map[string]any{
				"error":             errorCodeClaimExpired,
				"error_description": "the registration expired before the user finished; restart at registration",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.setup != nil {
				tt.setup(agentAuthService)
			}
			router := newAgentTestRouter(t, agentAuthService)

			body, resp := doJSONRequest(t, router, "/agent/identity/claim", tt.body)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
		})
	}
}

func TestAgentHandlerToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values url.Values
		setup  func(*sharedapi.AgentAuthServiceMock)
		status int
		want   map[string]any
	}{
		{
			name: "returns the credential once the user confirms",
			values: url.Values{
				"grant_type":  {claimGrantType},
				"claim_token": {"clm_raw-token"},
			},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().PollClaim(mock.Anything, agentauthservice.PollClaimInput{ClaimToken: "clm_raw-token"}).Return(
					agentauthservice.PollClaimOutput{Status: agentauthservice.PollClaimStatusIssued, RawAPIKey: "cik_agent-credential"}, nil,
				)
			},
			status: http.StatusOK,
			want: map[string]any{
				"access_token": "cik_agent-credential",
				"token_type":   "Bearer",
				"scope":        "api.read api.write",
			},
		},
		{
			name: "reports pending while the user has not finished",
			values: url.Values{
				"grant_type":  {claimGrantType},
				"claim_token": {"clm_raw-token"},
			},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().PollClaim(mock.Anything, mock.Anything).Return(
					agentauthservice.PollClaimOutput{Status: agentauthservice.PollClaimStatusPending}, nil,
				)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeAuthorizationPending,
				"error_description": "the user has not completed the claim ceremony yet; honor interval and poll again",
			},
		},
		{
			name: "asks a fast poller to slow down",
			values: url.Values{
				"grant_type":  {claimGrantType},
				"claim_token": {"clm_raw-token"},
			},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().PollClaim(mock.Anything, mock.Anything).Return(
					agentauthservice.PollClaimOutput{Status: agentauthservice.PollClaimStatusSlowDown}, nil,
				)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeSlowDown,
				"error_description": "polling too fast; add at least 5 seconds to your interval before retrying",
			},
		},
		{
			name: "reports an expired claim window",
			values: url.Values{
				"grant_type":  {claimGrantType},
				"claim_token": {"clm_raw-token"},
			},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().PollClaim(mock.Anything, mock.Anything).Return(agentauthservice.PollClaimOutput{}, domainagentauth.ErrClaimAttemptExpired)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeExpiredToken,
				"error_description": "the claim window closed; re-call the claim endpoint for a fresh user_code",
			},
		},
		{
			name: "reports an unknown claim token as invalid_grant",
			values: url.Values{
				"grant_type":  {claimGrantType},
				"claim_token": {"clm_unknown"},
			},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().PollClaim(mock.Anything, mock.Anything).Return(agentauthservice.PollClaimOutput{}, domainagentauth.ErrClaimTokenInvalid)
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidGrant,
				"error_description": "claim_token is unknown or was already consumed; restart at registration",
			},
		},
		{
			name: "rejects the jwt-bearer grant",
			values: url.Values{
				"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
				"assertion":  {"jwt"},
			},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeUnsupportedGrantType,
				"error_description": "grant_type must be " + claimGrantType,
			},
		},
		{
			name:   "requires a claim token",
			values: url.Values{"grant_type": {claimGrantType}},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": "claim_token is required",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.setup != nil {
				tt.setup(agentAuthService)
			}
			router := newAgentTestRouter(t, agentAuthService)

			body, resp := doForm(t, router, "/oauth2/token", tt.values)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
			// RFC 6749 section 5.1: responses that carry credentials must not be
			// stored by clients or intermediaries.
			require.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
			require.Equal(t, "no-cache", resp.Header.Get("Pragma"))
		})
	}
}

func TestAgentHandlerRevoke(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values url.Values
		setup  func(*sharedapi.AgentAuthServiceMock)
		status int
		want   map[string]any
	}{
		{
			name:   "revokes a credential",
			values: url.Values{"token": {"cik_agent-credential"}, "token_type_hint": {"access_token"}},
			setup: func(m *sharedapi.AgentAuthServiceMock) {
				m.EXPECT().RevokeCredential(mock.Anything, agentauthservice.RevokeCredentialInput{Token: "cik_agent-credential"}).Return(
					agentauthservice.RevokeCredentialOutput{}, nil,
				)
			},
			status: http.StatusOK,
			want:   map[string]any{},
		},
		{
			name:   "requires a token",
			values: url.Values{},
			status: http.StatusBadRequest,
			want: map[string]any{
				"error":             errorCodeInvalidRequest,
				"error_description": "token is required",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			agentAuthService := sharedapi.NewAgentAuthServiceMock(t)
			if tt.setup != nil {
				tt.setup(agentAuthService)
			}
			router := newAgentTestRouter(t, agentAuthService)

			body, resp := doForm(t, router, "/oauth2/revoke", tt.values)

			require.Equal(t, tt.status, resp.StatusCode)
			require.Empty(t, cmp.Diff(tt.want, body))
		})
	}
}

// doJSONRequest posts a JSON body and decodes the JSON response. An empty body
// decodes to an empty map so callers can diff the whole response shape.
func doJSONRequest(t *testing.T, handler http.Handler, path string, body map[string]any) (map[string]any, *http.Response) {
	t.Helper()

	var reader *strings.Reader
	if body == nil {
		reader = strings.NewReader("")
	} else {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reader = strings.NewReader(string(payload))
	}

	req := httptest.NewRequest(http.MethodPost, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	resp := rec.Result()

	decoded := map[string]any{}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil && !errors.Is(err, io.EOF) {
		require.NoError(t, err)
	}
	require.NoError(t, resp.Body.Close())

	return decoded, resp
}
