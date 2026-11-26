package me

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

type Handler struct {
	authService sharedapi.AuthService
}

// MeResponseBody is the Person shape plus the person's default currency.
type MeResponseBody struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Email           *string `json:"email"`
	AvatarURL       string  `json:"avatar_url"`
	IsPlaceholder   bool    `json:"is_placeholder"`
	DefaultCurrency string  `json:"default_currency"`
}

type UpdateMeRequestBody struct {
	Name            *string `json:"name,omitempty"`
	DefaultCurrency *string `json:"default_currency,omitempty"`
}

type MeInput struct {
	Authorization string `header:"Authorization"`
	XAPIKey       string `header:"X-API-Key"`
}

type MeOutput struct {
	Body MeResponseBody
}

type UpdateMeInput struct {
	Authorization string `header:"Authorization"`
	XAPIKey       string `header:"X-API-Key"`
	Body          UpdateMeRequestBody
}

type UpdateMeOutput struct {
	Body MeResponseBody
}

func RegisterRoutes(api huma.API, authService sharedapi.AuthService) {
	h := Handler{authService: authService}
	me := map[string]any{
		"id":               sharedapi.ExampleUserID,
		"name":             "Alex Rivera",
		"email":            "alex@example.com",
		"avatar_url":       "",
		"is_placeholder":   false,
		"default_currency": "USD",
	}
	huma.Get(api, "/v1/me", h.me, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Response: me,
	}))
	huma.Patch(api, "/v1/me", h.updateMe, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Request:  map[string]any{"name": "Alex R.", "default_currency": "EUR"},
		Response: me,
	}))
}

func (h Handler) me(ctx context.Context, input *MeInput) (*MeOutput, error) {
	authenticated, authErr := sharedapi.AuthenticateMixed(ctx, h.authService, input.Authorization, input.XAPIKey)
	if authErr != nil {
		return nil, authErr
	}

	return &MeOutput{Body: toMeResponseBody(authenticated.User)}, nil
}

func (h Handler) updateMe(ctx context.Context, input *UpdateMeInput) (*UpdateMeOutput, error) {
	authenticated, authErr := sharedapi.AuthenticateMixed(ctx, h.authService, input.Authorization, input.XAPIKey)
	if authErr != nil {
		return nil, authErr
	}

	result, updateErr := h.authService.UpdateMe(ctx, authservice.UpdateMeInput{
		UserID:          authenticated.User.ID,
		Name:            input.Body.Name,
		DefaultCurrency: input.Body.DefaultCurrency,
	})
	if updateErr != nil {
		switch {
		case errors.Is(updateErr, domainuser.ErrInvalidCurrency):
			return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidCurrency, "default_currency must be three uppercase letters")
		case errors.Is(updateErr, domainuser.ErrInvalidName):
			return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidName, "name must be between 1 and 80 characters")
		default:
			return nil, sharedapi.InternalError(ctx, updateErr)
		}
	}

	return &UpdateMeOutput{Body: toMeResponseBody(result.User)}, nil
}

func toMeResponseBody(user domainuser.User) MeResponseBody {
	person := sharedapi.NewPerson(user)

	return MeResponseBody{
		ID:              person.ID,
		Name:            person.Name,
		Email:           person.Email,
		AvatarURL:       person.AvatarURL,
		IsPlaceholder:   person.IsPlaceholder,
		DefaultCurrency: user.NormalizedDefaultCurrency(),
	}
}
