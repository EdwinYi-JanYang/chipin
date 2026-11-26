package api_key

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
)

type Handler struct {
	authService sharedapi.AuthService
}

// APIKeyResponseBody is a key as the settings page shows it: the prefix, never
// the secret, plus when it was last used.
type APIKeyResponseBody struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Prefix     string  `json:"prefix"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
}

type CreateAPIKeyResponseBody struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Prefix     string  `json:"prefix"`
	APIKey     string  `json:"api_key"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
}

type ListAPIKeysResponseBody struct {
	APIKeys []APIKeyResponseBody `json:"api_keys"`
}

type APIKeyRequestBody struct {
	Name string `json:"name" apicheck:"notblank"`
}

type CreateAPIKeyInput struct {
	Authorization string `header:"Authorization"`
	Body          APIKeyRequestBody
}

type CreateAPIKeyOutput struct {
	Body CreateAPIKeyResponseBody
}

type ListAPIKeysInput struct {
	Authorization string `header:"Authorization"`
}

type ListAPIKeysOutput struct {
	Body ListAPIKeysResponseBody
}

type UpdateAPIKeyInput struct {
	Authorization string `header:"Authorization"`
	APIKeyID      string `path:"apiKeyId" apicheck:"required,uuid_not_nil"`
	Body          APIKeyRequestBody
}

type UpdateAPIKeyOutput struct {
	Body APIKeyResponseBody
}

type DeleteAPIKeyInput struct {
	Authorization string `header:"Authorization"`
	APIKeyID      string `path:"apiKeyId" apicheck:"required,uuid_not_nil"`
}

type DeleteAPIKeyOutput struct {
	Body struct{}
}

func RegisterRoutes(api huma.API, authService sharedapi.AuthService) {
	h := Handler{authService: authService}
	apiKey := map[string]any{
		"id":           sharedapi.ExampleAPIKeyID,
		"name":         "Claude Code",
		"prefix":       "cik_live",
		"created_at":   sharedapi.ExampleAPIKeyCreatedAt,
		"last_used_at": sharedapi.ExampleAPIKeyCreatedAt,
	}
	huma.Post(api, "/v1/auth/api-keys", h.createAPIKey, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Request: map[string]any{"name": "Claude Code"},
		Response: map[string]any{
			"id":           sharedapi.ExampleAPIKeyID,
			"name":         "Claude Code",
			"prefix":       "cik_live",
			"api_key":      sharedapi.ExampleAPIKeyFullSecret,
			"created_at":   sharedapi.ExampleAPIKeyCreatedAt,
			"last_used_at": nil,
		},
	}))
	huma.Get(api, "/v1/auth/api-keys", h.listAPIKeys, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Response: map[string]any{"api_keys": []any{apiKey}},
	}))
	huma.Patch(api, "/v1/auth/api-keys/{apiKeyId}", h.updateAPIKey, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Parameters: map[string]any{"apiKeyId": sharedapi.ExampleAPIKeyID},
		Request:    map[string]any{"name": "Claude Desktop"},
		Response:   apiKey,
	}))
	huma.Delete(api, "/v1/auth/api-keys/{apiKeyId}", h.deleteAPIKey, sharedapi.WithOpenAPIExample(sharedapi.OpenAPIExample{
		Parameters: map[string]any{"apiKeyId": sharedapi.ExampleAPIKeyID},
		Response:   map[string]any{},
	}))
}

func (h Handler) createAPIKey(ctx context.Context, input *CreateAPIKeyInput) (*CreateAPIKeyOutput, error) {
	authenticated, err := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if err != nil {
		return nil, err
	}
	if err := sharedapi.ValidateStruct(input); err != nil {
		return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidRequest, err.Error())
	}

	result, createErr := h.authService.CreateAPIKey(ctx, authservice.CreateAPIKeyInput{
		UserID: authenticated.User.ID,
		Name:   input.Body.Name,
	})
	if createErr != nil {
		if errors.Is(createErr, domainapikey.ErrInvalidAPIKeyName) {
			return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidAPIKeyName, "invalid api key name")
		}

		return nil, sharedapi.InternalError(ctx, createErr)
	}

	return &CreateAPIKeyOutput{Body: CreateAPIKeyResponseBody{
		ID:         result.APIKey.ID.String(),
		Name:       result.APIKey.Name,
		Prefix:     result.APIKey.Prefix,
		APIKey:     result.RawAPIKey,
		CreatedAt:  formatTimestamp(result.APIKey.CreatedAt),
		LastUsedAt: formatOptionalTimestamp(result.APIKey.LastUsedAt),
	}}, nil
}

func (h Handler) listAPIKeys(ctx context.Context, input *ListAPIKeysInput) (*ListAPIKeysOutput, error) {
	authenticated, err := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if err != nil {
		return nil, err
	}

	result, listErr := h.authService.ListAPIKeys(ctx, authservice.ListAPIKeysInput{UserID: authenticated.User.ID})
	if listErr != nil {
		return nil, sharedapi.InternalError(ctx, listErr)
	}

	out := &ListAPIKeysOutput{Body: ListAPIKeysResponseBody{APIKeys: make([]APIKeyResponseBody, 0, len(result.APIKeys))}}
	for _, item := range result.APIKeys {
		out.Body.APIKeys = append(out.Body.APIKeys, toAPIKeyResponseBody(item))
	}

	return out, nil
}

func (h Handler) updateAPIKey(ctx context.Context, input *UpdateAPIKeyInput) (*UpdateAPIKeyOutput, error) {
	authenticated, err := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if err != nil {
		return nil, err
	}
	if err := sharedapi.ValidateStruct(input); err != nil {
		return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidRequest, err.Error())
	}

	apiKeyID, err := uuid.Parse(input.APIKeyID)
	if err != nil {
		return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidRequest, "invalid api key id")
	}

	result, updateErr := h.authService.UpdateAPIKeyName(ctx, authservice.UpdateAPIKeyNameInput{
		UserID:   authenticated.User.ID,
		APIKeyID: apiKeyID,
		Name:     input.Body.Name,
	})
	if updateErr != nil {
		if errors.Is(updateErr, domainapikey.ErrInvalidAPIKeyName) {
			return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidAPIKeyName, "invalid api key name")
		}
		if errors.Is(updateErr, domainapikey.ErrAPIKeyNotFound) {
			return nil, sharedapi.NotFound(sharedapi.ErrorKeyAPIKeyNotFound, "api key not found")
		}

		return nil, sharedapi.InternalError(ctx, updateErr)
	}

	return &UpdateAPIKeyOutput{Body: toAPIKeyResponseBody(result.APIKey)}, nil
}

func (h Handler) deleteAPIKey(ctx context.Context, input *DeleteAPIKeyInput) (*DeleteAPIKeyOutput, error) {
	authenticated, err := sharedapi.AuthenticateSession(ctx, h.authService, input.Authorization)
	if err != nil {
		return nil, err
	}
	if err := sharedapi.ValidateStruct(input); err != nil {
		return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidRequest, err.Error())
	}

	apiKeyID, err := uuid.Parse(input.APIKeyID)
	if err != nil {
		return nil, sharedapi.UnprocessableEntity(sharedapi.ErrorKeyInvalidRequest, "invalid api key id")
	}

	_, revokeErr := h.authService.RevokeAPIKey(ctx, authservice.RevokeAPIKeyInput{
		UserID:   authenticated.User.ID,
		APIKeyID: apiKeyID,
	})
	if revokeErr != nil {
		if errors.Is(revokeErr, domainapikey.ErrAPIKeyNotFound) {
			return nil, sharedapi.NotFound(sharedapi.ErrorKeyAPIKeyNotFound, "api key not found")
		}

		return nil, sharedapi.InternalError(ctx, revokeErr)
	}

	return &DeleteAPIKeyOutput{}, nil
}

func toAPIKeyResponseBody(apiKey domainapikey.APIKey) APIKeyResponseBody {
	return APIKeyResponseBody{
		ID:         apiKey.ID.String(),
		Name:       apiKey.Name,
		Prefix:     apiKey.Prefix,
		CreatedAt:  formatTimestamp(apiKey.CreatedAt),
		LastUsedAt: formatOptionalTimestamp(apiKey.LastUsedAt),
	}
}

func formatTimestamp(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func formatOptionalTimestamp(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := formatTimestamp(*value)
	return &formatted
}
