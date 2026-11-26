package agent_auth

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	agentauthservice "github.com/pl3lee/chipin/api/internal/service/agent_auth"
)

// claimGrantType is the profile-specific polling grant (see auth.md Step 4c).
// A dedicated URN keeps the claim ceremony from colliding with a service that
// also implements RFC 8628 device authorization at the token endpoint.
const (
	claimGrantType           = "urn:workos:agent-auth:grant-type:claim"
	maxAgentRequestBodyBytes = 16 << 10
)

// AgentHandler serves the agent-facing surface: register, re-mint a code, poll
// for the credential and revoke it, plus the discovery documents an agent reads
// before it can do any of that.
type AgentHandler struct {
	agentAuthService sharedapi.AgentAuthService
	baseURL          string
	scopes           []string
}

// NewAgentHandler wires the agent-facing handlers. baseURL is the public origin
// agents reach (empty means "derive it from each request", the local-dev case).
func NewAgentHandler(agentAuthService sharedapi.AgentAuthService, baseURL string, scopes []string) AgentHandler {
	return AgentHandler{
		agentAuthService: agentAuthService,
		baseURL:          strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		scopes:           scopes,
	}
}

func RegisterAgentRoutes(router chi.Router, handler AgentHandler) {
	router.Post("/agent/identity", handler.registerIdentity)
	router.Post("/agent/identity/claim", handler.startClaim)
	router.Post("/oauth2/token", handler.token)
	router.Post("/oauth2/revoke", handler.revoke)
	router.Get("/auth.md", handler.skill)
	router.Get("/.well-known/oauth-protected-resource", handler.protectedResourceMetadata)
	router.Get("/.well-known/oauth-authorization-server", handler.authorizationServerMetadata)
}

type registerRequestBody struct {
	Type      string `json:"type"`
	LoginHint string `json:"login_hint"`
}

type registrationResponseBody struct {
	RegistrationID    string     `json:"registration_id"`
	RegistrationType  string     `json:"registration_type"`
	ClaimURL          string     `json:"claim_url"`
	ClaimToken        string     `json:"claim_token"`
	ClaimTokenExpires time.Time  `json:"claim_token_expires"`
	PostClaimScopes   []string   `json:"post_claim_scopes"`
	Claim             claimBlock `json:"claim"`
}

type claimBlock struct {
	UserCode        string `json:"user_code"`
	ExpiresIn       int    `json:"expires_in"`
	VerificationURI string `json:"verification_uri"`
	Interval        int    `json:"interval"`
}

type claimAttemptResponseBody struct {
	RegistrationID string     `json:"registration_id"`
	ClaimAttemptID string     `json:"claim_attempt_id"`
	Status         string     `json:"status"`
	ExpiresAt      time.Time  `json:"expires_at"`
	ClaimAttempt   claimBlock `json:"claim_attempt"`
}

type tokenResponseBody struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

func (h AgentHandler) registerIdentity(w http.ResponseWriter, r *http.Request) {
	var body registerRequestBody
	if !decodeAgentJSON(w, r, &body) {
		return
	}

	switch strings.TrimSpace(body.Type) {
	case string(domainagentauth.RegistrationTypeServiceAuth):
	case "anonymous":
		writeError(w, http.StatusBadRequest, errorCodeAnonymousNotEnabled,
			"this service does not accept anonymous registrations; register with service_auth and your user's email")
		return
	case "identity_assertion":
		writeError(w, http.StatusBadRequest, errorCodeIssuerNotEnabled,
			"this service has no identity provider trust list; register with service_auth and your user's email")
		return
	default:
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, `type must be "service_auth"`)
		return
	}

	out, err := h.agentAuthService.Register(r.Context(), agentauthservice.RegisterInput{
		RegistrationType: domainagentauth.RegistrationTypeServiceAuth,
		LoginHint:        body.LoginHint,
		ClientIP:         clientIP(r),
		ClientUserAgent:  r.UserAgent(),
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	origin := h.origin(r)
	writeJSON(w, http.StatusOK, registrationResponseBody{
		RegistrationID:    registrationID(out.Registration.ID.String()),
		RegistrationType:  string(out.Registration.RegistrationType),
		ClaimURL:          origin + "/agent/identity/claim",
		ClaimToken:        out.ClaimToken,
		ClaimTokenExpires: out.Registration.ClaimTokenExpiresAt,
		PostClaimScopes:   h.scopes,
		Claim:             claimBlockFor(origin, out.ClaimAttempt, out.ClaimAttemptToken, out.UserCode),
	})
}

type claimRequestBody struct {
	ClaimToken string `json:"claim_token"`
	Email      string `json:"email"`
}

func (h AgentHandler) startClaim(w http.ResponseWriter, r *http.Request) {
	var body claimRequestBody
	if !decodeAgentJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.ClaimToken) == "" {
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "claim_token is required")
		return
	}

	out, err := h.agentAuthService.StartClaim(r.Context(), agentauthservice.StartClaimInput{
		ClaimToken: body.ClaimToken,
		Email:      body.Email,
		ClientIP:   clientIP(r),
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	origin := h.origin(r)
	writeJSON(w, http.StatusOK, claimAttemptResponseBody{
		RegistrationID: registrationID(out.Registration.ID.String()),
		ClaimAttemptID: claimAttemptID(out.ClaimAttempt.ID.String()),
		Status:         "initiated",
		ExpiresAt:      out.Registration.ClaimTokenExpiresAt,
		ClaimAttempt:   claimBlockFor(origin, out.ClaimAttempt, out.ClaimAttemptToken, out.UserCode),
	})
}

func (h AgentHandler) token(w http.ResponseWriter, r *http.Request) {
	// RFC 6749 section 5.1: responses that carry credentials must not be stored
	// by clients or intermediaries.
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "request body must be form-encoded")
		return
	}

	if grantType := strings.TrimSpace(r.PostForm.Get("grant_type")); grantType != claimGrantType {
		writeError(w, http.StatusBadRequest, errorCodeUnsupportedGrantType,
			"grant_type must be "+claimGrantType)
		return
	}

	claimToken := strings.TrimSpace(r.PostForm.Get("claim_token"))
	if claimToken == "" {
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "claim_token is required")
		return
	}

	out, err := h.agentAuthService.PollClaim(r.Context(), agentauthservice.PollClaimInput{ClaimToken: claimToken})
	if err != nil {
		writeTokenError(w, r, err)
		return
	}

	switch out.Status {
	case agentauthservice.PollClaimStatusSlowDown:
		writeError(w, http.StatusBadRequest, errorCodeSlowDown,
			"polling too fast; add at least 5 seconds to your interval before retrying")
	case agentauthservice.PollClaimStatusPending:
		writeError(w, http.StatusBadRequest, errorCodeAuthorizationPending,
			"the user has not completed the claim ceremony yet; honor interval and poll again")
	default:
		writeJSON(w, http.StatusOK, tokenResponseBody{
			AccessToken: out.RawAPIKey,
			TokenType:   "Bearer",
			Scope:       strings.Join(h.scopes, " "),
		})
	}
}

func (h AgentHandler) revoke(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "request body must be form-encoded")
		return
	}

	credential := strings.TrimSpace(r.PostForm.Get("token"))
	if credential == "" {
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "token is required")
		return
	}

	if _, err := h.agentAuthService.RevokeCredential(r.Context(), agentauthservice.RevokeCredentialInput{Token: credential}); err != nil {
		writeServiceError(w, r, err)
		return
	}

	// RFC 7009: revocation is idempotent and answers 200 even for an unknown token.
	w.WriteHeader(http.StatusOK)
}

func (h AgentHandler) skill(w http.ResponseWriter, r *http.Request) {
	document := skillDocument(h.origin(r), h.scopes)

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(document)); err != nil {
		sharedapi.LogInternalError(r.Context(), err)
	}
}

// claimBlockFor is the RFC 8628-shaped block the agent hands to its user.
func claimBlockFor(origin string, attempt domainagentauth.ClaimAttempt, claimAttemptToken string, userCode string) claimBlock {
	return claimBlock{
		UserCode:        userCode,
		ExpiresIn:       int(attempt.ExpiresAt.Sub(attempt.CreatedAt).Seconds()),
		VerificationURI: verificationURI(origin, claimAttemptToken),
		Interval:        int(agentauthservice.PollInterval.Seconds()),
	}
}

// verificationURI is the single link the agent hands the user: sign in (if
// needed) and land on the claim page bound to this claim attempt. The
// attempt token is a URL parameter, never the user-typed code.
func verificationURI(origin string, claimAttemptToken string) string {
	returnTo := "/claim?" + url.Values{"claim_attempt_token": {claimAttemptToken}}.Encode()

	return origin + "/auth/google/start?" + url.Values{"return_to": {returnTo}}.Encode()
}

func registrationID(id string) string {
	return "reg_" + id
}

func claimAttemptID(id string) string {
	return "cla_" + id
}

func decodeAgentJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxAgentRequestBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(w, http.StatusRequestEntityTooLarge, errorCodeInvalidRequest, "request body is too large")
			return false
		}

		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "request body must be a JSON object")
		return false
	}

	return true
}

// clientIP prefers the last proxy hop: our own proxy appends the address it saw
// last, so earlier entries are caller-controlled and must not be trusted for
// rate limiting.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if value := strings.TrimSpace(parts[len(parts)-1]); value != "" {
			return value
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}

	return host
}
