//go:build integration
// +build integration

// Package agent_auth_test drives the full agent registration ceremony against
// the real router and a real Postgres: register, claim, poll for the credential,
// use it and revoke it. It is an external test package because the apitest
// harness imports the router, which imports internal/api/agent_auth; an
// in-package test could not import it.
package agent_auth_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	apikeyapi "github.com/pl3lee/chipin/api/internal/api/api_key"
	"github.com/pl3lee/chipin/api/internal/api/apitest"
	meapi "github.com/pl3lee/chipin/api/internal/api/me"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	"github.com/stretchr/testify/require"
)

const (
	agentOwnerEmail = "agent-owner@example.com"
	agentOwnerName  = "Agent Owner"

	// claimGrantType is the polling grant the agent uses at the token endpoint.
	claimGrantType = "urn:workos:agent-auth:grant-type:claim"
)

// The wire shapes below mirror the JSON the service promises agents; keeping
// them local to the test means a rename in the API surface fails here loudly.
type claimBlockBody struct {
	UserCode        string `json:"user_code"`
	ExpiresIn       int    `json:"expires_in"`
	VerificationURI string `json:"verification_uri"`
	Interval        int    `json:"interval"`
}

type registrationResponseBody struct {
	RegistrationID    string         `json:"registration_id"`
	RegistrationType  string         `json:"registration_type"`
	ClaimURL          string         `json:"claim_url"`
	ClaimToken        string         `json:"claim_token"`
	ClaimTokenExpires time.Time      `json:"claim_token_expires"`
	PostClaimScopes   []string       `json:"post_claim_scopes"`
	Claim             claimBlockBody `json:"claim"`
}

type claimViewResponseBody struct {
	RegistrationID    string    `json:"registration_id"`
	RegistrationType  string    `json:"registration_type"`
	LoginHint         string    `json:"login_hint"`
	SignedInEmail     string    `json:"signed_in_email"`
	EmailMatches      bool      `json:"email_matches"`
	Status            string    `json:"status"`
	ClaimExpiresAt    time.Time `json:"claim_expires_at"`
	UserCodeExpiresAt time.Time `json:"user_code_expires_at"`
}

type completeClaimResponseBody struct {
	RegistrationID string `json:"registration_id"`
	Status         string `json:"status"`
}

type tokenResponseBody struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

type agentErrorBody struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type protectedResourceMetadataResponseBody struct {
	Resource               string   `json:"resource"`
	ResourceName           string   `json:"resource_name"`
	AuthorizationServers   []string `json:"authorization_servers"`
	ScopesSupported        []string `json:"scopes_supported"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
}

type agentAuthMetadataResponseBody struct {
	Skill                  string   `json:"skill"`
	IdentityEndpoint       string   `json:"identity_endpoint"`
	ClaimEndpoint          string   `json:"claim_endpoint"`
	IdentityTypesSupported []string `json:"identity_types_supported"`
}

type authorizationServerMetadataResponseBody struct {
	Issuer              string                        `json:"issuer"`
	TokenEndpoint       string                        `json:"token_endpoint"`
	RevocationEndpoint  string                        `json:"revocation_endpoint"`
	GrantTypesSupported []string                      `json:"grant_types_supported"`
	ScopesSupported     []string                      `json:"scopes_supported"`
	AgentAuth           agentAuthMetadataResponseBody `json:"agent_auth"`
}

// postAgentForm posts an application/x-www-form-urlencoded body to a raw agent
// endpoint and decodes the JSON response into out when out is not nil.
func postAgentForm(t *testing.T, server *apitest.Server, path string, values url.Values, out any) *http.Response {
	t.Helper()

	resp := server.RequestRaw(t, nil, http.MethodPost, path, strings.NewReader(values.Encode()),
		apitest.WithHeader("Content-Type", "application/x-www-form-urlencoded"))
	defer func() { require.NoError(t, resp.Body.Close()) }()

	if out != nil {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(out))
	}

	return resp
}

// wrongUserCode mints a code that is still six digits but never the real one.
func wrongUserCode(userCode string) string {
	first := userCode[0]
	if first == '9' {
		return "0" + userCode[1:]
	}

	return string(first+1) + userCode[1:]
}

func TestAgentAuthRoutes_Integration_ServiceAuthClaimFlow(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)

	// Before any credential exists, an unauthenticated API call must tell the
	// agent where the protected-resource metadata lives.
	challenge := server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, nil)
	apitest.AssertStatus(t, challenge, http.StatusUnauthorized)
	origin := challenge.Request.URL.Scheme + "://" + challenge.Request.URL.Host
	expectedChallenge := `Bearer resource_metadata="` + origin + "/.well-known/oauth-protected-resource" + `"`
	require.Equal(t, expectedChallenge, challenge.Header.Get("WWW-Authenticate"))

	// (1) the agent registers a service_auth registration for its user.
	var registered registrationResponseBody
	resp := server.RequestJSON(t, nil, http.MethodPost, "/agent/identity", map[string]string{
		"type":       "service_auth",
		"login_hint": agentOwnerEmail,
	}, &registered)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.True(t, strings.HasPrefix(registered.RegistrationID, "reg_"), "registration_id %q", registered.RegistrationID)
	registrationUUID := strings.TrimPrefix(registered.RegistrationID, "reg_")
	_, uuidErr := uuid.Parse(registrationUUID)
	require.NoError(t, uuidErr)
	require.Equal(t, "service_auth", registered.RegistrationType)
	require.True(t, strings.HasPrefix(registered.ClaimToken, "clm_"), "claim_token %q", registered.ClaimToken)
	require.True(t, registered.ClaimTokenExpires.After(time.Now()), "claim_token_expires %s", registered.ClaimTokenExpires)
	require.True(t, registered.ClaimTokenExpires.Before(time.Now().Add(25*time.Hour)), "claim_token_expires %s", registered.ClaimTokenExpires)
	require.Empty(t, cmp.Diff([]string{"api.read", "api.write"}, registered.PostClaimScopes))
	require.Equal(t, origin+"/agent/identity/claim", registered.ClaimURL)
	require.Regexp(t, `^\d{6}$`, registered.Claim.UserCode)
	require.Equal(t, 600, registered.Claim.ExpiresIn)
	require.Equal(t, 5, registered.Claim.Interval)
	require.True(t, strings.HasPrefix(registered.Claim.VerificationURI, origin+"/auth/google/start?return_to="),
		"verification_uri %q", registered.Claim.VerificationURI)

	// The verification link is the only place the claim attempt token appears:
	// follow the handoff the way a user's browser would and recover it.
	verificationURI, err := url.Parse(registered.Claim.VerificationURI)
	require.NoError(t, err)
	require.Equal(t, "/auth/google/start", verificationURI.Path)
	returnTo := verificationURI.Query().Get("return_to")
	require.NotEmpty(t, returnTo)
	returnToURL, err := url.Parse(returnTo)
	require.NoError(t, err)
	require.Equal(t, "/claim", returnToURL.Path)
	claimAttemptToken := returnToURL.Query().Get("claim_attempt_token")
	require.True(t, strings.HasPrefix(claimAttemptToken, "cla_"), "claim_attempt_token %q", claimAttemptToken)

	// The signed-in user is the one the agent asked for in login_hint.
	client := server.NewAuthenticatedClient(t, agentOwnerEmail, agentOwnerName)

	// (2) the signed-in user reviews the pending claim.
	var claimView claimViewResponseBody
	resp = client.RequestJSON(t, http.MethodGet, "/v1/agent/claims/"+claimAttemptToken, nil, &claimView)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, registered.RegistrationID, claimView.RegistrationID)
	require.Equal(t, "service_auth", claimView.RegistrationType)
	require.Equal(t, agentOwnerEmail, claimView.LoginHint)
	require.Equal(t, agentOwnerEmail, claimView.SignedInEmail)
	require.True(t, claimView.EmailMatches)
	require.Equal(t, "pending", claimView.Status)
	require.WithinDuration(t, registered.ClaimTokenExpires, claimView.ClaimExpiresAt, 5*time.Second)
	require.WithinDuration(t, time.Now(), claimView.UserCodeExpiresAt, 11*time.Minute)

	// (8) a wrong user_code is rejected and issues no credential.
	var wrongCodeErr sharedapi.ErrorModel
	resp = client.RequestJSON(t, http.MethodPost, "/v1/agent/claims/"+claimAttemptToken+"/complete", map[string]string{
		"user_code": wrongUserCode(registered.Claim.UserCode),
	}, &wrongCodeErr)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.Equal(t, sharedapi.ErrorKeyInvalidUserCode, wrongCodeErr.Key)

	var keysBeforeClaim apikeyapi.ListAPIKeysResponseBody
	resp = client.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &keysBeforeClaim)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, keysBeforeClaim.APIKeys)

	// The agent polls while the user has not confirmed yet.
	var pendingPoll agentErrorBody
	resp = postAgentForm(t, server, "/oauth2/token", url.Values{
		"grant_type":  {claimGrantType},
		"claim_token": {registered.ClaimToken},
	}, &pendingPoll)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.Equal(t, "authorization_pending", pendingPoll.Error)

	// (3) the user confirms with the code the agent handed them.
	var completed completeClaimResponseBody
	resp = client.RequestJSON(t, http.MethodPost, "/v1/agent/claims/"+claimAttemptToken+"/complete", map[string]string{
		"user_code": registered.Claim.UserCode,
	}, &completed)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, registered.RegistrationID, completed.RegistrationID)
	require.Equal(t, "claimed", completed.Status)

	// (4) the agent picks up the credential.
	var token tokenResponseBody
	resp = postAgentForm(t, server, "/oauth2/token", url.Values{
		"grant_type":  {claimGrantType},
		"claim_token": {registered.ClaimToken},
	}, &token)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.True(t, strings.HasPrefix(token.AccessToken, "cik_"), "access_token %q", token.AccessToken)
	require.Empty(t, cmp.Diff(tokenResponseBody{
		AccessToken: token.AccessToken,
		TokenType:   "Bearer",
		Scope:       "api.read api.write",
	}, token))

	// (9) the credential is issued exactly once: polling again must not mint a
	// second key for the same registration.
	var secondPoll agentErrorBody
	resp = postAgentForm(t, server, "/oauth2/token", url.Values{
		"grant_type":  {claimGrantType},
		"claim_token": {registered.ClaimToken},
	}, &secondPoll)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.Equal(t, "invalid_grant", secondPoll.Error)

	// (6) the credential is a regular API key of the claiming user.
	var listed apikeyapi.ListAPIKeysResponseBody
	resp = client.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &listed)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Len(t, listed.APIKeys, 1)
	listedKey := listed.APIKeys[0]
	require.Equal(t, "Agent registration "+registrationUUID[:8], listedKey.Name)
	require.Equal(t, token.AccessToken[:12], listedKey.Prefix)

	// (5) the credential authenticates the API under X-API-Key.
	ownerEmail := agentOwnerEmail

	var meByKey meapi.MeResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, &meByKey, apitest.WithHeader("X-API-Key", token.AccessToken))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(meapi.MeResponseBody{
		ID:              client.UserID,
		Name:            agentOwnerName,
		Email:           &ownerEmail,
		AvatarURL:       "",
		IsPlaceholder:   false,
		DefaultCurrency: "USD",
	}, meByKey))

	// /auth.md promises the same credential also works as
	// "Authorization: Bearer ...": shared.MixedCredentials routes cik_ bearer
	// tokens to API-key authentication, so both forms resolve to one identity.
	var meByBearer meapi.MeResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, &meByBearer, apitest.WithHeader("Authorization", "Bearer "+token.AccessToken))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(meapi.MeResponseBody{
		ID:              client.UserID,
		Name:            agentOwnerName,
		Email:           &ownerEmail,
		AvatarURL:       "",
		IsPlaceholder:   false,
		DefaultCurrency: "USD",
	}, meByBearer))

	// (7) revoking the credential closes the door, idempotently.
	resp = postAgentForm(t, server, "/oauth2/revoke", url.Values{"token": {token.AccessToken}}, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp = postAgentForm(t, server, "/oauth2/revoke", url.Values{"token": {token.AccessToken}}, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	revoked := server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, nil, apitest.WithHeader("X-API-Key", token.AccessToken))
	apitest.AssertStatus(t, revoked, http.StatusUnauthorized)
	require.Equal(t, expectedChallenge, revoked.Header.Get("WWW-Authenticate"))

	var listedAfterRevoke apikeyapi.ListAPIKeysResponseBody
	resp = client.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &listedAfterRevoke)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, listedAfterRevoke.APIKeys)
}

func TestAgentAuthRoutes_Integration_DiscoveryDocuments(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)

	// GET /auth.md is the skill document an agent reads before registering.
	skill := server.RequestRaw(t, nil, http.MethodGet, "/auth.md", nil)
	require.Equal(t, http.StatusOK, skill.StatusCode)
	require.True(t, strings.HasPrefix(skill.Header.Get("Content-Type"), "text/markdown"), "content type %q", skill.Header.Get("Content-Type"))
	skillBody, err := io.ReadAll(skill.Body)
	require.NoError(t, err)
	require.NoError(t, skill.Body.Close())
	require.True(t, strings.HasPrefix(string(skillBody), "# auth.md"))
	require.Contains(t, string(skillBody), "/agent/identity")
	require.Contains(t, string(skillBody), claimGrantType)

	origin := skill.Request.URL.Scheme + "://" + skill.Request.URL.Host

	var protectedResource protectedResourceMetadataResponseBody
	resp := server.RequestJSON(t, nil, http.MethodGet, "/.well-known/oauth-protected-resource", nil, &protectedResource)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(protectedResourceMetadataResponseBody{
		Resource:               origin + "/",
		ResourceName:           "ChipIn",
		AuthorizationServers:   []string{origin},
		ScopesSupported:        []string{"api.read", "api.write"},
		BearerMethodsSupported: []string{"header"},
	}, protectedResource))

	var authorizationServer authorizationServerMetadataResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/.well-known/oauth-authorization-server", nil, &authorizationServer)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, origin, authorizationServer.Issuer)
	require.Empty(t, cmp.Diff(protectedResource.AuthorizationServers, []string{authorizationServer.Issuer}))
	require.Equal(t, origin+"/oauth2/token", authorizationServer.TokenEndpoint)
	require.Equal(t, origin+"/oauth2/revoke", authorizationServer.RevocationEndpoint)
	require.Empty(t, cmp.Diff([]string{claimGrantType}, authorizationServer.GrantTypesSupported))
	require.Empty(t, cmp.Diff(agentAuthMetadataResponseBody{
		Skill:                  origin + "/auth.md",
		IdentityEndpoint:       origin + "/agent/identity",
		ClaimEndpoint:          origin + "/agent/identity/claim",
		IdentityTypesSupported: []string{"service_auth"},
	}, authorizationServer.AgentAuth))
}
