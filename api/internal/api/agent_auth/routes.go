package agent_auth

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	agentauthservice "github.com/pl3lee/chipin/api/internal/service/agent_auth"
)

// Handler backs the claim page: the signed-in user reviews an agent's request
// and confirms it with the code the agent handed them.
type Handler struct {
	authService      sharedapi.AuthService
	agentAuthService sharedapi.AgentAuthService
}

type ClaimViewResponseBody struct {
	RegistrationID    string    `json:"registration_id"`
	RegistrationType  string    `json:"registration_type"`
	LoginHint         string    `json:"login_hint"`
	SignedInEmail     string    `json:"signed_in_email"`
	EmailMatches      bool      `json:"email_matches"`
	Status            string    `json:"status"`
	ClaimExpiresAt    time.Time `json:"claim_expires_at"`
	UserCodeExpiresAt time.Time `json:"user_code_expires_at"`
}

type ClaimViewInput struct {
	Authorization     string `header:"Authorization"`
	ClaimAttemptToken string `path:"claimAttemptToken" apicheck:"required"`
}

type ClaimViewOutput struct {
	Body ClaimViewResponseBody
}

type CompleteClaimRequestBody struct {
	UserCode string `json:"user_code" apicheck:"required"`
}

type CompleteClaimInput struct {
	Authorization     string `header:"Authorization"`
	ClaimAttemptToken string `path:"claimAttemptToken" apicheck:"required"`
	Body              CompleteClaimRequestBody
}

type CompleteClaimResponseBody struct {
	RegistrationID string `json:"registration_id"`
	Status         string `json:"status"`
}

type CompleteClaimOutput struct {
	Body CompleteClaimResponseBody
}

func RegisterRoutes(api huma.API, authService sharedapi.AuthService, agentAuthService sharedapi.AgentAuthService) {
	handler := Handler{authService: authService, agentAuthService: agentAuthService}
	huma.Get(api, "/v1/agent/claims/{claimAttemptToken}", handler.viewClaim, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Response: map[string]any{
			"registration_id":      "reg_0195df03-b401-7000-8000-000000009001",
			"registration_type":    "service_auth",
			"login_hint":           "alex@example.com",
			"signed_in_email":      "alex@example.com",
			"email_matches":        true,
			"status":               "pending",
			"claim_expires_at":     "2026-05-22T17:31:25.994Z",
			"user_code_expires_at": "2026-05-21T17:41:25.994Z",
		},
	}))
	huma.Post(api, "/v1/agent/claims/{claimAttemptToken}/complete", handler.completeClaim, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Request: map[string]any{"user_code": "123456"},
		Response: map[string]any{
			"registration_id": "reg_0195df03-b401-7000-8000-000000009001",
			"status":          "claimed",
		},
	}))
}

func (h Handler) viewClaim(ctx context.Context, input *ClaimViewInput) (*ClaimViewOutput, error) {
	authenticated, authErr := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if authErr != nil {
		return nil, authErr
	}

	result, err := h.agentAuthService.ViewClaim(ctx, agentauthservice.ViewClaimInput{
		ClaimAttemptToken: input.ClaimAttemptToken,
		UserEmail:         authenticated.User.Email,
	})
	if err != nil {
		return nil, claimPageError(ctx, err)
	}

	return &ClaimViewOutput{Body: ClaimViewResponseBody{
		RegistrationID:    registrationID(result.Registration.ID.String()),
		RegistrationType:  string(result.Registration.RegistrationType),
		LoginHint:         result.Registration.LoginHint,
		SignedInEmail:     authenticated.User.Email,
		EmailMatches:      result.EmailMatches,
		Status:            string(result.Registration.Status),
		ClaimExpiresAt:    result.Registration.ClaimTokenExpiresAt,
		UserCodeExpiresAt: result.ClaimAttempt.ExpiresAt,
	}}, nil
}

func (h Handler) completeClaim(ctx context.Context, input *CompleteClaimInput) (*CompleteClaimOutput, error) {
	authenticated, authErr := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if authErr != nil {
		return nil, authErr
	}
	if err := sharedapi.ValidateStruct(input); err != nil {
		return nil, sharedapi.BadRequest(sharedapi.ErrorKeyInvalidRequest, err.Error())
	}

	result, err := h.agentAuthService.CompleteClaim(ctx, agentauthservice.CompleteClaimInput{
		ClaimAttemptToken: input.ClaimAttemptToken,
		UserCode:          input.Body.UserCode,
		UserID:            authenticated.User.ID,
		UserEmail:         authenticated.User.Email,
	})
	if err != nil {
		return nil, claimPageError(ctx, err)
	}

	return &CompleteClaimOutput{Body: CompleteClaimResponseBody{
		RegistrationID: registrationID(result.Registration.ID.String()),
		Status:         string(result.Registration.Status),
	}}, nil
}

// claimPageError maps service errors onto what the claim page can show the
// user: the page owns the user_code vocabulary, the agent never sees it.
func claimPageError(ctx context.Context, err error) huma.StatusError {
	switch {
	case errors.Is(err, domainagentauth.ErrClaimAttemptNotFound):
		return sharedapi.NotFound(sharedapi.ErrorKeyClaimAttemptNotFound, "this claim link is not valid")
	case errors.Is(err, domainagentauth.ErrClaimAttemptExpired), errors.Is(err, domainagentauth.ErrRegistrationExpired):
		return sharedapi.NotFound(sharedapi.ErrorKeyClaimExpired, "this claim request expired; ask the agent to start a new one")
	case errors.Is(err, domainagentauth.ErrUserCodeInvalid):
		return sharedapi.BadRequest(sharedapi.ErrorKeyInvalidUserCode, "that code is not correct")
	case errors.Is(err, domainagentauth.ErrUserCodeLocked):
		return sharedapi.Conflict(sharedapi.ErrorKeyUserCodeLocked, "too many incorrect codes; ask the agent for a new one")
	case errors.Is(err, domainagentauth.ErrAccountMismatch):
		return sharedapi.Conflict(sharedapi.ErrorKeyAccountMismatch, "sign in with the account this agent asked for")
	case errors.Is(err, domainagentauth.ErrClaimAlreadyInFlight), errors.Is(err, domainagentauth.ErrAlreadyClaimed), errors.Is(err, domainagentauth.ErrCredentialIssued):
		return sharedapi.Conflict(sharedapi.ErrorKeyClaimAlreadyInFlight, "this claim was already confirmed")
	default:
		return sharedapi.InternalError(ctx, err)
	}
}
