package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	agentauthapi "github.com/pl3lee/chipin/api/internal/api/agent_auth"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	mcpserver "github.com/pl3lee/chipin/api/internal/mcp"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

const testAPIKey = "cik_testkeyvalue"

func TestAPIKeyCredential(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		authorization string
		headerKey     string
		want          string
	}{
		{name: "bearer key", authorization: "Bearer " + testAPIKey, want: testAPIKey},
		{name: "header key", headerKey: testAPIKey, want: testAPIKey},
		{name: "trims header key", headerKey: " " + testAPIKey + " ", want: testAPIKey},
		{name: "session token is not accepted", authorization: "Bearer session-token"},
		{name: "no credentials"},
		{
			name:          "two credentials are ambiguous",
			authorization: "Bearer " + testAPIKey,
			headerKey:     testAPIKey,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			if test.authorization != "" {
				req.Header.Set("Authorization", test.authorization)
			}
			if test.headerKey != "" {
				req.Header.Set("X-API-Key", test.headerKey)
			}

			got, ok := apiKeyCredential(req)
			require.Equal(t, test.want != "", ok)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("credential mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAuthenticate(t *testing.T) {
	t.Parallel()

	user := domainuser.User{ID: uuid.MustParse("0195df03-b401-7000-8000-0000000d0001"), Name: "Alex Rivera", Email: "alex@example.com", DefaultCurrency: "USD"}

	t.Run("valid key hands the principal to the handler", func(t *testing.T) {
		t.Parallel()

		authService := sharedapi.NewAuthServiceMock(t)
		authService.EXPECT().Authenticate(mock.Anything, authservice.AuthenticateInput{APIKey: testAPIKey}).
			Return(authservice.AuthenticateOutput{User: user}, nil)
		var principal domainuser.User
		handler := agentauthapi.WWWAuthenticateMiddleware("https://chipin.test")(authenticate(authService, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authenticated, err := mcpserver.PrincipalFromContext(r.Context())
			require.NoError(t, err)
			principal = authenticated
			w.WriteHeader(http.StatusNoContent)
		})))

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		req.Header.Set("Authorization", "Bearer "+testAPIKey)
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		if diff := cmp.Diff(user, principal); diff != "" {
			t.Errorf("principal mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("missing key is rejected with the challenge header", func(t *testing.T) {
		t.Parallel()

		authService := sharedapi.NewAuthServiceMock(t)
		handler := agentauthapi.WWWAuthenticateMiddleware("https://chipin.test")(authenticate(authService, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("the handler must not run without a credential")
		})))

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.Equal(t, `Bearer resource_metadata="https://chipin.test/.well-known/oauth-protected-resource"`, rec.Header().Get("WWW-Authenticate"))
		var body sharedapi.ErrorModel
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
		want := sharedapi.ErrorModel{
			Status: http.StatusUnauthorized,
			Title:  "Unauthorized",
			Detail: "send a ChipIn API key as Authorization: Bearer cik_... or as the X-API-Key header",
			Key:    sharedapi.ErrorKeyInvalidCredentials,
		}
		if diff := cmp.Diff(want, body); diff != "" {
			t.Errorf("body mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("revoked key is rejected", func(t *testing.T) {
		t.Parallel()

		authService := sharedapi.NewAuthServiceMock(t)
		authService.EXPECT().Authenticate(mock.Anything, authservice.AuthenticateInput{APIKey: testAPIKey}).
			Return(authservice.AuthenticateOutput{}, domainapikey.ErrInvalidAPIKey)
		handler := authenticate(authService, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("the handler must not run with an invalid key")
		}))

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		req.Header.Set("X-API-Key", testAPIKey)
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}
