//go:build integration
// +build integration

package auth_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pl3lee/chipin/api/internal/api/apitest"
	authapi "github.com/pl3lee/chipin/api/internal/api/auth"
	"github.com/pl3lee/chipin/api/internal/api/me"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRoutes_Integration_TestSessionCookieFlow(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)

	var sessionBody authapi.TestSessionResponseBody
	resp := server.RequestJSON(t, nil, http.MethodPost, "/test/auth/session", map[string]string{
		"email": "e2e@example.com",
		"name":  "E2E User",
	}, &sessionBody, apitest.WithHeader("X-Test-Auth-Secret", apitest.IntegrationSecret))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotEmpty(t, sessionBody.UserID)
	require.NotEmpty(t, sessionBody.SessionToken)
	require.Empty(t, cmp.Diff(authapi.TestSessionResponseBody{
		UserID:       sessionBody.UserID,
		Email:        "e2e@example.com",
		Name:         "E2E User",
		SessionToken: sessionBody.SessionToken,
	}, sessionBody))

	var meBody me.MeResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, &meBody, apitest.WithHeader("Authorization", "Bearer "+sessionBody.SessionToken))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, sessionBody.UserID, meBody.ID)
	assert.Equal(t, domainuser.DefaultCurrency, meBody.DefaultCurrency)

	resp = server.RequestJSON(t, nil, http.MethodPost, "/v1/auth/logout", nil, nil, apitest.WithHeader("Authorization", "Bearer "+sessionBody.SessionToken))
	require.Equal(t, http.StatusOK, resp.StatusCode)

	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, nil, apitest.WithHeader("Authorization", "Bearer "+sessionBody.SessionToken))
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthRoutes_Integration_TestSessionRequiresTestModeAndSecret(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)

	resp := server.RequestJSON(t, nil, http.MethodPost, "/test/auth/session", map[string]string{
		"email": "e2e@example.com",
		"name":  "E2E User",
	}, nil, apitest.WithHeader("X-Test-Auth-Secret", "wrong-secret"))
	apitest.AssertStatus(t, resp, http.StatusUnauthorized)
}

func TestAuthRoutes_Integration_AuthRouteEdges(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)

	resp := server.RequestRaw(t, nil, http.MethodPost, "/test/auth/session", strings.NewReader("{"), apitest.WithHeader("Content-Type", "application/json"), apitest.WithHeader("X-Test-Auth-Secret", apitest.IntegrationSecret))
	apitest.AssertStatus(t, resp, http.StatusBadRequest)

	resp = server.RequestJSON(t, nil, http.MethodPost, "/test/auth/session", map[string]string{
		"email": "not-an-email",
		"name":  "Bad Email",
	}, nil, apitest.WithHeader("X-Test-Auth-Secret", apitest.IntegrationSecret))
	apitest.AssertStatus(t, resp, http.StatusBadRequest)

	resp = server.RequestJSON(t, nil, http.MethodPost, "/v1/auth/logout", nil, nil)
	apitest.AssertStatus(t, resp, http.StatusUnauthorized)

	resp = server.RequestJSON(t, nil, http.MethodPost, "/v1/auth/logout", nil, nil, apitest.WithHeader("Authorization", "Bearer invalid-session"))
	apitest.AssertStatus(t, resp, http.StatusUnauthorized)
}

func TestAuthRoutes_Integration_GoogleStartWithoutConfigurationFailsClosed(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	resp := server.RequestRaw(t, client, http.MethodGet, "/v1/auth/google/start", nil)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Contains(t, resp.Header.Get("Location"), "error=google_auth_failed")
}
