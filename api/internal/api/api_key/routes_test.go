package api_key_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	apikeyapi "github.com/pl3lee/chipin/api/internal/api/api_key"
	"github.com/pl3lee/chipin/api/internal/api/apitest"
	sharedapi "github.com/pl3lee/chipin/api/internal/api/shared"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newAPIKeyHandler(t *testing.T, authService sharedapi.AuthService) http.Handler {
	t.Helper()

	return apitest.NewHumaHandler(func(api huma.API) {
		apikeyapi.RegisterRoutes(api, authService)
	})
}

func TestAPIKeyRoutes_Lifecycle(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("0195df03-b401-7000-8000-000000007010")
	apiKeyID := uuid.MustParse("0195df03-b401-7000-8000-000000007011")
	createdAt := time.Date(2026, 4, 19, 17, 0, 0, 0, time.UTC)
	lastUsedAt := createdAt.Add(time.Hour)

	authSvc := sharedapi.NewAuthServiceMock(t)
	authSvc.EXPECT().AuthenticateSession(mock.Anything, authservice.AuthenticateSessionInput{SessionToken: "session-token"}).Return(authservice.AuthenticateOutput{User: domainuser.User{ID: userID}}, nil).Times(4)
	authSvc.EXPECT().CreateAPIKey(mock.Anything, authservice.CreateAPIKeyInput{UserID: userID, Name: "Claude Code"}).Return(authservice.CreateAPIKeyOutput{
		APIKey:    domainapikey.APIKey{ID: apiKeyID, UserID: userID, Name: "Claude Code", Prefix: "cik_abcd1234", CreatedAt: createdAt},
		RawAPIKey: "cik_abcd123456789",
	}, nil)
	authSvc.EXPECT().ListAPIKeys(mock.Anything, authservice.ListAPIKeysInput{UserID: userID}).Return(authservice.ListAPIKeysOutput{
		APIKeys: []domainapikey.APIKey{
			{ID: apiKeyID, UserID: userID, Name: "Claude Code", Prefix: "cik_abcd1234", CreatedAt: createdAt, LastUsedAt: &lastUsedAt},
		},
	}, nil)
	authSvc.EXPECT().UpdateAPIKeyName(mock.Anything, authservice.UpdateAPIKeyNameInput{UserID: userID, APIKeyID: apiKeyID, Name: "Claude Desktop"}).Return(authservice.UpdateAPIKeyNameOutput{
		APIKey: domainapikey.APIKey{ID: apiKeyID, UserID: userID, Name: "Claude Desktop", Prefix: "cik_abcd1234", CreatedAt: createdAt, LastUsedAt: &lastUsedAt},
	}, nil)
	authSvc.EXPECT().RevokeAPIKey(mock.Anything, authservice.RevokeAPIKeyInput{UserID: userID, APIKeyID: apiKeyID}).Return(authservice.RevokeAPIKeyOutput{
		APIKey: domainapikey.APIKey{ID: apiKeyID, UserID: userID, Name: "Claude Code"},
	}, nil)

	handler := newAPIKeyHandler(t, authSvc)

	var createBody apikeyapi.CreateAPIKeyResponseBody
	resp := apitest.DoJSON(t, handler, http.MethodPost, "/v1/auth/api-keys", map[string]string{
		"name": "Claude Code",
	}, &createBody, apitest.WithHeader("Authorization", "Bearer session-token"))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(apikeyapi.CreateAPIKeyResponseBody{
		ID:         apiKeyID.String(),
		Name:       "Claude Code",
		Prefix:     "cik_abcd1234",
		APIKey:     "cik_abcd123456789",
		CreatedAt:  "2026-04-19T17:00:00Z",
		LastUsedAt: nil,
	}, createBody))

	var listBody apikeyapi.ListAPIKeysResponseBody
	resp = apitest.DoJSON(t, handler, http.MethodGet, "/v1/auth/api-keys", nil, &listBody, apitest.WithHeader("Authorization", "Bearer session-token"))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(apikeyapi.ListAPIKeysResponseBody{
		APIKeys: []apikeyapi.APIKeyResponseBody{
			{ID: apiKeyID.String(), Name: "Claude Code", Prefix: "cik_abcd1234", CreatedAt: "2026-04-19T17:00:00Z", LastUsedAt: stringPtr("2026-04-19T18:00:00Z")},
		},
	}, listBody))

	var updateBody apikeyapi.APIKeyResponseBody
	resp = apitest.DoJSON(t, handler, http.MethodPatch, "/v1/auth/api-keys/"+apiKeyID.String(), map[string]string{
		"name": "Claude Desktop",
	}, &updateBody, apitest.WithHeader("Authorization", "Bearer session-token"))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(apikeyapi.APIKeyResponseBody{
		ID:         apiKeyID.String(),
		Name:       "Claude Desktop",
		Prefix:     "cik_abcd1234",
		CreatedAt:  "2026-04-19T17:00:00Z",
		LastUsedAt: stringPtr("2026-04-19T18:00:00Z"),
	}, updateBody))

	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodDelete, "/v1/auth/api-keys/"+apiKeyID.String(), nil, nil, apitest.WithHeader("Authorization", "Bearer session-token")), http.StatusOK)
}

func TestAPIKeyRoutes_Errors(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("0195df03-b401-7000-8000-000000007020")
	authSvc := sharedapi.NewAuthServiceMock(t)
	authSvc.EXPECT().AuthenticateSession(mock.Anything, authservice.AuthenticateSessionInput{SessionToken: "session-token"}).Return(authservice.AuthenticateOutput{User: domainuser.User{ID: userID}}, nil).Times(6)
	authSvc.EXPECT().RevokeAPIKey(mock.Anything, authservice.RevokeAPIKeyInput{
		UserID:   userID,
		APIKeyID: uuid.MustParse("0195df03-b401-7000-8000-000000007021"),
	}).Return(authservice.RevokeAPIKeyOutput{}, domainapikey.ErrAPIKeyNotFound)
	authSvc.EXPECT().UpdateAPIKeyName(mock.Anything, authservice.UpdateAPIKeyNameInput{
		UserID:   userID,
		APIKeyID: uuid.MustParse("0195df03-b401-7000-8000-000000007022"),
		Name:     "Missing Key",
	}).Return(authservice.UpdateAPIKeyNameOutput{}, domainapikey.ErrAPIKeyNotFound)

	handler := newAPIKeyHandler(t, authSvc)

	var blankNameBody sharedapi.ErrorModel
	resp := apitest.DoJSON(t, handler, http.MethodPost, "/v1/auth/api-keys", map[string]string{"name": ""}, &blankNameBody, apitest.WithHeader("Authorization", "Bearer session-token"))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	require.Empty(t, cmp.Diff(sharedapi.ErrorModel{
		Status: http.StatusUnprocessableEntity,
		Title:  "Unprocessable Entity",
		Detail: "validation failed: name failed notblank",
		Key:    sharedapi.ErrorKeyInvalidRequest,
	}, blankNameBody))

	var invalidIDBody sharedapi.ErrorModel
	resp = apitest.DoJSON(t, handler, http.MethodDelete, "/v1/auth/api-keys/not-a-uuid", nil, &invalidIDBody, apitest.WithHeader("Authorization", "Bearer session-token"))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	require.Empty(t, cmp.Diff(sharedapi.ErrorModel{
		Status: http.StatusUnprocessableEntity,
		Title:  "Unprocessable Entity",
		Detail: "validation failed: APIKeyID failed uuid_rfc4122",
		Key:    sharedapi.ErrorKeyInvalidRequest,
	}, invalidIDBody))

	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodDelete, "/v1/auth/api-keys/0195df03-b401-7000-8000-000000007021", nil, nil, apitest.WithHeader("Authorization", "Bearer session-token")), http.StatusNotFound)
	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodPatch, "/v1/auth/api-keys/not-a-uuid", map[string]string{"name": "Claude Desktop"}, nil, apitest.WithHeader("Authorization", "Bearer session-token")), http.StatusUnprocessableEntity)
	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodPatch, "/v1/auth/api-keys/0195df03-b401-7000-8000-000000007021", map[string]string{"name": ""}, nil, apitest.WithHeader("Authorization", "Bearer session-token")), http.StatusUnprocessableEntity)
	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodPatch, "/v1/auth/api-keys/0195df03-b401-7000-8000-000000007022", map[string]string{"name": "Missing Key"}, nil, apitest.WithHeader("Authorization", "Bearer session-token")), http.StatusNotFound)
	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodGet, "/v1/auth/api-keys", nil, nil), http.StatusUnauthorized)
}

func TestAPIKeyRoutes_RequiresSessionNotAPIKey(t *testing.T) {
	t.Parallel()

	authSvc := sharedapi.NewAuthServiceMock(t)
	handler := newAPIKeyHandler(t, authSvc)

	apitest.AssertStatus(t, apitest.DoJSON(t, handler, http.MethodGet, "/v1/auth/api-keys", nil, nil, apitest.WithHeader("X-API-Key", "cik_unit")), http.StatusUnauthorized)
}

func stringPtr(value string) *string {
	return &value
}
