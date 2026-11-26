package agent_auth

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
)

// Wire error codes for the agent-facing endpoints. These are the profile's own
// vocabulary (see auth.md's error table) plus RFC 6749 / RFC 8628 codes; the
// agents that consume them parse `error`/`error_description`, not this app's
// `key` field.
const (
	errorCodeInvalidRequest       = "invalid_request"
	errorCodeServerError          = "server_error"
	errorCodeRateLimited          = "rate_limited"
	errorCodeAnonymousNotEnabled  = "anonymous_not_enabled"
	errorCodeIssuerNotEnabled     = "issuer_not_enabled"
	errorCodeInvalidClaimToken    = "invalid_claim_token"
	errorCodeClaimedOrInFlight    = "claimed_or_in_flight"
	errorCodeClaimExpired         = "claim_expired"
	errorCodeInvalidGrant         = "invalid_grant"
	errorCodeUnsupportedGrantType = "unsupported_grant_type"
	errorCodeAuthorizationPending = "authorization_pending"
	errorCodeExpiredToken         = "expired_token"
	errorCodeSlowDown             = "slow_down"
)

type errorResponseBody struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.ErrorContext(context.Background(), "write agent auth response", "error", err.Error())
	}
}

func writeError(w http.ResponseWriter, status int, code string, description string) {
	writeJSON(w, status, errorResponseBody{Error: code, ErrorDescription: description})
}

// writeServiceError maps a service error onto the agent-facing vocabulary.
// Internal failures are logged and reported as server_error: the caller may be
// an untrusted agent, so no internal detail leaves the process.
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domainagentauth.ErrRateLimited):
		writeError(w, http.StatusTooManyRequests, errorCodeRateLimited, "too many requests; back off and retry")
	case errors.Is(err, domainagentauth.ErrInvalidLoginHint):
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "login_hint must be an email address")
	case errors.Is(err, domainagentauth.ErrUnsupportedRegistrationType):
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "unsupported registration type")
	case errors.Is(err, domainagentauth.ErrClaimTokenInvalid):
		writeError(w, http.StatusBadRequest, errorCodeInvalidClaimToken, "claim_token is unknown or expired; restart at registration")
	case errors.Is(err, domainagentauth.ErrClaimAlreadyInFlight):
		writeError(w, http.StatusConflict, errorCodeClaimedOrInFlight, "this registration is already claimed; poll the token endpoint instead")
	case errors.Is(err, domainagentauth.ErrAlreadyClaimed):
		writeError(w, http.StatusConflict, errorCodeClaimedOrInFlight, "this registration is already claimed; poll the token endpoint instead")
	case errors.Is(err, domainagentauth.ErrRegistrationExpired), errors.Is(err, domainagentauth.ErrClaimAttemptExpired):
		writeError(w, http.StatusGone, errorCodeClaimExpired, "the registration expired before the user finished; restart at registration")
	case errors.Is(err, domainagentauth.ErrUserCodeInvalid), errors.Is(err, domainagentauth.ErrUserCodeLocked):
		writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "user codes are confirmed by the user on the claim page, not by the agent")
	default:
		sharedapi.LogInternalError(r.Context(), err)
		writeError(w, http.StatusInternalServerError, errorCodeServerError, "internal error")
	}
}

// writeTokenError maps a service error onto the OAuth vocabulary that the spec
// requires at the token endpoint.
func writeTokenError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domainagentauth.ErrRateLimited):
		writeError(w, http.StatusTooManyRequests, errorCodeRateLimited, "too many requests; back off and retry")
	case errors.Is(err, domainagentauth.ErrClaimTokenInvalid):
		writeError(w, http.StatusBadRequest, errorCodeInvalidGrant, "claim_token is unknown or was already consumed; restart at registration")
	case errors.Is(err, domainagentauth.ErrRegistrationExpired), errors.Is(err, domainagentauth.ErrClaimAttemptExpired):
		writeError(w, http.StatusBadRequest, errorCodeExpiredToken, "the claim window closed; re-call the claim endpoint for a fresh user_code")
	case errors.Is(err, domainagentauth.ErrCredentialIssued):
		writeError(w, http.StatusBadRequest, errorCodeInvalidGrant, "the credential for this registration was already issued")
	default:
		sharedapi.LogInternalError(r.Context(), err)
		writeError(w, http.StatusInternalServerError, errorCodeServerError, "internal error")
	}
}
