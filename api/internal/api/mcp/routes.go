// Package mcp mounts the ChipIn MCP server on the API's chi router, outside
// Huma like the agent registration routes. Every request authenticates with a
// ChipIn API key; browser sessions are not accepted here.
package mcp

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	mcpserver "github.com/pl3lee/chipin/api/internal/mcp"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

// Path is where the MCP server answers.
const Path = "/mcp"

// RegisterRoutes mounts the MCP server at /mcp. The 401 challenge header comes
// from the router-wide WWWAuthenticateMiddleware, so an agent without a
// credential is pointed at the registration flow exactly like on REST.
func RegisterRoutes(router chi.Router, authService sharedapi.AuthService, services mcpserver.Services) {
	server := mcpserver.NewServer(services)
	handler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{Stateless: true},
	)
	authenticated := authenticate(authService, handler)
	router.Handle(Path, authenticated)
	router.Handle(Path+"/*", authenticated)
}

// authenticate accepts only a ChipIn API key, sent as an Authorization bearer
// token or as X-API-Key, and hands the tool handlers the person it acts as.
func authenticate(authService sharedapi.AuthService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credential, ok := apiKeyCredential(r)
		if !ok {
			writeUnauthorized(w, "send a ChipIn API key as Authorization: Bearer cik_... or as the X-API-Key header")
			return
		}
		result, err := authService.Authenticate(r.Context(), authservice.AuthenticateInput{APIKey: credential})
		if err != nil {
			writeUnauthorized(w, "invalid API key")
			return
		}
		next.ServeHTTP(w, r.WithContext(mcpserver.WithPrincipal(r.Context(), result.User)))
	})
}

// apiKeyCredential extracts the API key of a request. A browser session token
// is not a credential here, and two credentials at once are ambiguous.
func apiKeyCredential(r *http.Request) (string, bool) {
	bearer := sharedapi.BearerToken(r.Header.Get("Authorization"))
	headerKey := strings.TrimSpace(r.Header.Get("X-API-Key"))

	switch {
	case bearer != "" && !strings.HasPrefix(bearer, domainapikey.TokenPrefix):
		return "", false
	case bearer != "" && headerKey != "":
		return "", false
	case bearer != "":
		return bearer, true
	case headerKey != "":
		return headerKey, true
	default:
		return "", false
	}
}

func writeUnauthorized(w http.ResponseWriter, detail string) {
	body := sharedapi.Unauthorized(sharedapi.ErrorKeyInvalidCredentials, detail)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(body.GetStatus())
	_ = json.NewEncoder(w).Encode(body)
}
