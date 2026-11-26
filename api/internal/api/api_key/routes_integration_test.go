//go:build integration
// +build integration

package api_key_test

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	apikeyapi "github.com/pl3lee/chipin/api/internal/api/api_key"
	"github.com/pl3lee/chipin/api/internal/api/apitest"
	meapi "github.com/pl3lee/chipin/api/internal/api/me"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyRoutes_Integration_KeyWorksForREST(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)
	owner := server.NewAuthenticatedClient(t, "owner@example.com", "Owner User")

	var created apikeyapi.CreateAPIKeyResponseBody
	resp := owner.RequestJSON(t, http.MethodPost, "/v1/auth/api-keys", map[string]string{"name": "Claude Code"}, &created)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotEmpty(t, created.ID)
	require.NotEmpty(t, created.APIKey)
	require.Nil(t, created.LastUsedAt)

	var me meapi.MeResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, &me, apitest.WithHeader("X-API-Key", created.APIKey))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, owner.UserID, me.ID)

	var bearerMe meapi.MeResponseBody
	resp = server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, &bearerMe, apitest.WithHeader("Authorization", "Bearer "+created.APIKey))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, owner.UserID, bearerMe.ID)

	var listed apikeyapi.ListAPIKeysResponseBody
	resp = owner.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &listed)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Len(t, listed.APIKeys, 1)
	require.Equal(t, created.ID, listed.APIKeys[0].ID)
	require.NotNil(t, listed.APIKeys[0].LastUsedAt)

	response := owner.RequestJSON(t, http.MethodDelete, "/v1/auth/api-keys/"+created.ID, nil, nil)
	require.Equal(t, http.StatusOK, response.StatusCode)

	apitest.AssertStatus(t, server.RequestJSON(t, nil, http.MethodGet, "/v1/me", nil, nil, apitest.WithHeader("X-API-Key", created.APIKey)), http.StatusUnauthorized)

	listed = apikeyapi.ListAPIKeysResponseBody{}
	resp = owner.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &listed)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, listed.APIKeys)
}

func TestAPIKeyRoutes_Integration_KeysAreScopedToTheirOwner(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)
	owner := server.NewAuthenticatedClient(t, "scope-owner@example.com", "Scope Owner")
	other := server.NewAuthenticatedClient(t, "scope-other@example.com", "Scope Other")

	var created apikeyapi.CreateAPIKeyResponseBody
	resp := other.RequestJSON(t, http.MethodPost, "/v1/auth/api-keys", map[string]string{"name": "Other Key"}, &created)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	apitest.AssertStatus(t, owner.RequestJSON(t, http.MethodDelete, "/v1/auth/api-keys/"+created.ID, nil, nil), http.StatusNotFound)

	var listed apikeyapi.ListAPIKeysResponseBody
	resp = owner.RequestJSON(t, http.MethodGet, "/v1/auth/api-keys", nil, &listed)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, listed.APIKeys)
}

func TestAPIKeyRoutes_Integration_PatchName(t *testing.T) {
	t.Parallel()

	server := apitest.NewServer(t)
	owner := server.NewAuthenticatedClient(t, "rename@example.com", "Rename User")

	var created apikeyapi.CreateAPIKeyResponseBody
	resp := owner.RequestJSON(t, http.MethodPost, "/v1/auth/api-keys", map[string]string{"name": "First Name"}, &created)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var updated apikeyapi.APIKeyResponseBody
	resp = owner.RequestJSON(t, http.MethodPatch, "/v1/auth/api-keys/"+created.ID, map[string]string{"name": "Second Name"}, &updated)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Empty(t, cmp.Diff(apikeyapi.APIKeyResponseBody{
		ID:         created.ID,
		Name:       "Second Name",
		Prefix:     created.Prefix,
		CreatedAt:  created.CreatedAt,
		LastUsedAt: nil,
	}, updated))
}
