package api

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	agentauthapi "github.com/pl3lee/chipin/api/internal/api/agent_auth"
	apikeyapi "github.com/pl3lee/chipin/api/internal/api/api_key"
	authapi "github.com/pl3lee/chipin/api/internal/api/auth"
	healthapi "github.com/pl3lee/chipin/api/internal/api/health"
	meapi "github.com/pl3lee/chipin/api/internal/api/me"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	"github.com/pl3lee/chipin/api/internal/config"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// Dependencies are the services the HTTP layer composes. Feature packages add a
// field here and are wired in RegisterRoutes; nothing else in the router changes.
type Dependencies struct {
	AuthService      sharedapi.AuthService
	AgentAuthService sharedapi.AgentAuthService
	LocalSession     LocalSessionCreator
}

// RegisterRoutes registers every feature package's routes. Each package owns its
// own paths and request/response types, so adding a feature is a one-line change
// here plus its Dependencies field.
func RegisterRoutes(api huma.API, cfg config.Config, deps Dependencies) {
	healthapi.RegisterRoutes(api)
	authapi.RegisterRoutesWithConfig(api, cfg, deps.AuthService)
	apikeyapi.RegisterRoutes(api, deps.AuthService)
	meapi.RegisterRoutes(api, deps.AuthService)
	agentauthapi.RegisterRoutes(api, deps.AuthService, deps.AgentAuthService)
	sharedapi.ApplyOpenAPIExamples(api)
}

func New(cfg config.Config, deps Dependencies) http.Handler {
	router := chi.NewRouter()
	if cfg.OtelEnabled {
		router.Use(otelhttp.NewMiddleware(
			"http.server",
			otelhttp.WithFilter(func(r *http.Request) bool {
				return r.URL.Path != "/healthz"
			}),
		))
	}
	router.Use(requestLoggingMiddleware)
	if cfg.LocalAuthBypass && deps.LocalSession != nil {
		router.Use(localAuthBypassMiddleware(deps.LocalSession))
	}
	router.Use(agentauthapi.WWWAuthenticateMiddleware(cfg.PublicAppOrigin))

	apiConfig := huma.DefaultConfig("ChipIn API", "0.1.0")
	publicOrigin := strings.TrimRight(strings.TrimSpace(cfg.PublicAppOrigin), "/")
	publicHost := publicAppHost(publicOrigin)
	if publicHost != "" {
		apiConfig.Servers = []*huma.Server{{URL: publicOrigin}}
		router.Use(publicAppHostMiddleware(publicHost))
	}

	humaAPI := humachi.New(router, apiConfig)
	RegisterRoutes(humaAPI, cfg, deps)
	agentauthapi.RegisterAgentRoutes(router, agentauthapi.NewAgentHandler(deps.AgentAuthService, cfg.PublicAppOrigin, agentauthapi.SupportedScopes))
	return router
}

func publicAppHost(origin string) string {
	parsed, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}

	return parsed.Host
}

func publicAppHostMiddleware(host string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Host = host
			next.ServeHTTP(w, r)
		})
	}
}
