package agent_auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/go-cmp/cmp"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	"github.com/stretchr/testify/require"
)

func doGet(t *testing.T, handler http.Handler, path string, headers map[string]string) (map[string]any, string, *http.Response) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	for key, value := range headers {
		if key == "Host" {
			req.Host = value
			continue
		}
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	resp := rec.Result()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	body := map[string]any{}
	if resp.Header.Get("Content-Type") == "application/json" {
		require.NoError(t, json.Unmarshal(raw, &body))
	}

	return body, string(raw), resp
}

func TestProtectedResourceMetadata(t *testing.T) {
	t.Parallel()

	router := newAgentTestRouter(t, sharedapi.NewAgentAuthServiceMock(t))
	body, _, resp := doGet(t, router, "/.well-known/oauth-protected-resource", nil)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(map[string]any{
		"resource":                 testBaseURL + "/",
		"resource_name":            "ChipIn",
		"authorization_servers":    []any{testBaseURL},
		"scopes_supported":         []any{"api.read", "api.write"},
		"bearer_methods_supported": []any{"header"},
	}, body))
}

func TestAuthorizationServerMetadata(t *testing.T) {
	t.Parallel()

	router := newAgentTestRouter(t, sharedapi.NewAgentAuthServiceMock(t))
	body, _, resp := doGet(t, router, "/.well-known/oauth-authorization-server", nil)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(map[string]any{
		"issuer":                                testBaseURL,
		"token_endpoint":                        testBaseURL + "/oauth2/token",
		"revocation_endpoint":                   testBaseURL + "/oauth2/revoke",
		"grant_types_supported":                 []any{claimGrantType},
		"response_types_supported":              []any{},
		"token_endpoint_auth_methods_supported": []any{"none"},
		"scopes_supported":                      []any{"api.read", "api.write"},
		"resource":                              testBaseURL + "/",
		"authorization_servers":                 []any{testBaseURL},
		"bearer_methods_supported":              []any{"header"},
		"agent_auth": map[string]any{
			"skill":                    testBaseURL + "/auth.md",
			"identity_endpoint":        testBaseURL + "/agent/identity",
			"claim_endpoint":           testBaseURL + "/agent/identity/claim",
			"identity_types_supported": []any{"service_auth"},
		},
	}, body))
}

func TestAuthorizationServerMetadataIsReachableFromTheProtectedResourceDocument(t *testing.T) {
	t.Parallel()

	router := newAgentTestRouter(t, sharedapi.NewAgentAuthServiceMock(t))

	resourceBody, _, resourceResp := doGet(t, router, "/.well-known/oauth-protected-resource", nil)
	require.Equal(t, http.StatusOK, resourceResp.StatusCode)

	servers, ok := resourceBody["authorization_servers"].([]any)
	require.True(t, ok)
	require.Len(t, servers, 1)
	advertised, ok := servers[0].(string)
	require.True(t, ok)

	// Clients compare these as strings, and agents build the authorization
	// server URL by appending the well-known path to the advertised entry, so
	// the two documents have to agree exactly.
	serverBody, _, serverResp := doGet(t, router, "/.well-known/oauth-authorization-server", nil)
	require.Equal(t, http.StatusOK, serverResp.StatusCode)
	require.Equal(t, advertised, serverBody["issuer"])

	_, _, builtResp := doGet(t, router, advertised+"/.well-known/oauth-authorization-server", nil)
	require.Equal(t, http.StatusOK, builtResp.StatusCode)
}

func TestSkillDocument(t *testing.T) {
	t.Parallel()

	router := newAgentTestRouter(t, sharedapi.NewAgentAuthServiceMock(t))
	_, document, resp := doGet(t, router, "/auth.md", nil)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "text/markdown; charset=utf-8", resp.Header.Get("Content-Type"))
	for _, expected := range []string{
		"# auth.md — ChipIn",
		"who paid for shared costs and who owes whom",
		testBaseURL + "/v1",
		testBaseURL + "/mcp",
		testBaseURL + "/agent/identity",
		testBaseURL + "/oauth2/token",
		testBaseURL + "/oauth2/revoke",
		testBaseURL + "/auth/google/start",
		claimGrantType,
		"api.read api.write",
		"cik_",
	} {
		require.Contains(t, document, expected)
	}
}

func TestDiscoveryUsesTheRequestOriginWhenNoPublicOriginIsConfigured(t *testing.T) {
	t.Parallel()

	router := chi.NewRouter()
	RegisterAgentRoutes(router, NewAgentHandler(sharedapi.NewAgentAuthServiceMock(t), "", SupportedScopes))

	body, _, resp := doGet(t, router, "/.well-known/oauth-protected-resource", map[string]string{
		"X-Forwarded-Proto": "https",
		"Host":              "localhost:5173",
	})

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff("https://localhost:5173/", body["resource"]))
}

func TestWWWAuthenticateMiddleware(t *testing.T) {
	t.Parallel()

	router := chi.NewRouter()
	router.Use(WWWAuthenticateMiddleware(testBaseURL))
	router.Get("/v1/example", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	router.Get("/v1/ok", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/example", nil))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t,
		`Bearer resource_metadata="`+testBaseURL+`/.well-known/oauth-protected-resource"`,
		rec.Header().Get("WWW-Authenticate"),
	)

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/ok", nil))
	require.Empty(t, rec.Header().Get("WWW-Authenticate"))
}

func TestWWWAuthenticateMiddlewareKeepsAnExistingChallenge(t *testing.T) {
	t.Parallel()

	router := chi.NewRouter()
	router.Use(WWWAuthenticateMiddleware(testBaseURL))
	router.Get("/v1/example", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		w.WriteHeader(http.StatusUnauthorized)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/example", nil))

	require.Equal(t, `Bearer error="invalid_token"`, rec.Header().Get("WWW-Authenticate"))
}
