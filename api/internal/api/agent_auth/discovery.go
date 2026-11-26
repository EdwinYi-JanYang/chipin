package agent_auth

import (
	"net/http"
	"strings"
)

// SupportedScopes are the scopes this service advertises. Credentials are
// full-access today: the claim ceremony issues both scopes as one API key.
var SupportedScopes = []string{"api.read", "api.write"}

const resourceName = "ChipIn"

type protectedResourceMetadataBody struct {
	Resource               string   `json:"resource"`
	ResourceName           string   `json:"resource_name"`
	AuthorizationServers   []string `json:"authorization_servers"`
	ScopesSupported        []string `json:"scopes_supported"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
}

type agentAuthMetadataBody struct {
	Skill                  string   `json:"skill"`
	IdentityEndpoint       string   `json:"identity_endpoint"`
	ClaimEndpoint          string   `json:"claim_endpoint"`
	IdentityTypesSupported []string `json:"identity_types_supported"`
}

type authorizationServerMetadataBody struct {
	Issuer                   string                `json:"issuer"`
	TokenEndpoint            string                `json:"token_endpoint"`
	RevocationEndpoint       string                `json:"revocation_endpoint"`
	GrantTypesSupported      []string              `json:"grant_types_supported"`
	ResponseTypesSupported   []string              `json:"response_types_supported"`
	TokenEndpointAuthMethods []string              `json:"token_endpoint_auth_methods_supported"`
	ScopesSupported          []string              `json:"scopes_supported"`
	Resource                 string                `json:"resource"`
	AuthorizationServers     []string              `json:"authorization_servers"`
	BearerMethodsSupported   []string              `json:"bearer_methods_supported"`
	AgentAuth                agentAuthMetadataBody `json:"agent_auth"`
}

func (h AgentHandler) protectedResourceMetadata(w http.ResponseWriter, r *http.Request) {
	origin := h.origin(r)

	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, protectedResourceMetadataBody{
		Resource:               origin + "/",
		ResourceName:           resourceName,
		AuthorizationServers:   []string{origin},
		ScopesSupported:        h.scopes,
		BearerMethodsSupported: []string{"header"},
	})
}

func (h AgentHandler) authorizationServerMetadata(w http.ResponseWriter, r *http.Request) {
	origin := h.origin(r)

	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, authorizationServerMetadataBody{
		Issuer:              origin,
		TokenEndpoint:       origin + "/oauth2/token",
		RevocationEndpoint:  origin + "/oauth2/revoke",
		GrantTypesSupported: []string{claimGrantType},
		// No authorization-code or implicit flows here, so the required
		// response_types_supported field is an empty list.
		ResponseTypesSupported:   []string{},
		TokenEndpointAuthMethods: []string{"none"},
		ScopesSupported:          h.scopes,
		Resource:                 origin + "/",
		AuthorizationServers:     []string{origin},
		BearerMethodsSupported:   []string{"header"},
		AgentAuth: agentAuthMetadataBody{
			Skill:                  origin + "/auth.md",
			IdentityEndpoint:       origin + "/agent/identity",
			ClaimEndpoint:          origin + "/agent/identity/claim",
			IdentityTypesSupported: []string{"service_auth"},
		},
	})
}

// origin is the public base URL agents use: the configured public origin, or
// the request's own origin when nothing is configured (local development).
func (h AgentHandler) origin(r *http.Request) string {
	if h.baseURL != "" {
		return h.baseURL
	}

	return requestOrigin(r)
}

func requestOrigin(r *http.Request) string {
	scheme := "https"
	switch {
	case r.Header.Get("X-Forwarded-Proto") != "":
		forwarded, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
		scheme = strings.TrimSpace(forwarded)
	case r.TLS == nil:
		scheme = "http"
	}

	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}

	return scheme + "://" + host
}

// WWWAuthenticateMiddleware adds the protected-resource-metadata challenge to
// 401 responses: it is how an agent that calls the API without a credential
// finds the registration flow.
func WWWAuthenticateMiddleware(baseURL string) func(http.Handler) http.Handler {
	configuredBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := configuredBaseURL
			if origin == "" {
				origin = requestOrigin(r)
			}

			challenge := `Bearer resource_metadata="` + origin + "/.well-known/oauth-protected-resource" + `"`
			next.ServeHTTP(&challengeWriter{ResponseWriter: w, challenge: challenge}, r)
		})
	}
}

type challengeWriter struct {
	http.ResponseWriter
	challenge   string
	wroteHeader bool
}

func (w *challengeWriter) WriteHeader(status int) {
	if status == http.StatusUnauthorized && !w.wroteHeader {
		w.wroteHeader = true
		if w.Header().Get("WWW-Authenticate") == "" {
			w.Header().Set("WWW-Authenticate", w.challenge)
		}
	}

	w.ResponseWriter.WriteHeader(status)
}

const skillDocumentTemplate = `# auth.md — {{resource_name}}

You are an agent. This service issues a personal API key so you can act on a
user's behalf in ChipIn. The user confirms your request with a 6-digit code, so
you never handle their password.

ChipIn records who paid for shared costs and who owes whom, for friends,
households and trips: groups, expenses and payments, net balances, settle-up
suggestions, activity, and a Splitwise-style CSV import and export. One API key
works for both surfaces:

- REST JSON under {{base_url}}/v1 (amounts are integer minor units plus an ISO
  4217 currency code, for example {"currency": "USD", "amount_minor": 1234})
- MCP over Streamable HTTP at {{base_url}}/mcp (amounts are decimal strings
  such as "12.34")

- Resource server: {{base_url}}/
- Authorization server: {{base_url}}
- Scopes issued: {{scopes}} (issued together as one full-access credential)
- Supported registration type: service_auth (the user's email plus their confirmation)

## Step 1 — Discover

1. Fetch the protected resource metadata: GET {{base_url}}/.well-known/oauth-protected-resource
2. Fetch the authorization server metadata: GET {{base_url}}/.well-known/oauth-authorization-server
   Read the agent_auth block for the identity and claim endpoints.

## Step 2 — Register

POST {{base_url}}/agent/identity with Content-Type: application/json:

    {"type": "service_auth", "login_hint": "<the user's email address>"}

The response carries claim_token, claim_token_expires and a claim block:

    {
      "registration_id": "reg_...",
      "registration_type": "service_auth",
      "claim_url": "{{base_url}}/agent/identity/claim",
      "claim_token": "clm_...",
      "claim_token_expires": "...",
      "post_claim_scopes": [{{scopes_json}}],
      "claim": {
        "user_code": "123456",
        "expires_in": 600,
        "verification_uri": "{{base_url}}/auth/google/start?return_to=...",
        "interval": 5
      }
    }

Hold claim_token in memory for the ceremony only: it is shown once and cannot
be recovered.

## Step 3 — Ask the user to confirm

Send the user one message with the link and the code:

> Open {{base_url}}/auth/google/start... , sign in, and enter this code: 123456

They sign in with Google, land on this service's claim page, see which account
they are signed in as, and type the code there. The code goes into the page,
not back to you.

## Step 4 — Poll for the credential

POST {{base_url}}/oauth2/token, form-encoded:

    grant_type=urn:workos:agent-auth:grant-type:claim&claim_token=<clm_...>

- While the user has not finished: 400 {"error": "authorization_pending"}
- Polling faster than the interval: 400 {"error": "slow_down"} — wait at least
  {{interval}} seconds between polls
- The code window (10 minutes) or the registration window (24 hours) closed:
  400 {"error": "expired_token"} — re-call {{base_url}}/agent/identity/claim
  with the same claim_token to mint a fresh user_code, and surface the new code
  to the user:

      POST {{base_url}}/agent/identity/claim
      Content-Type: application/json

      {"claim_token": "clm_..."}

  The response hands the claim block back as a claim_attempt object:

      {"registration_id": "reg_...", "claim_attempt_id": "cla_...",
       "status": "initiated", "expires_at": "...",
       "claim_attempt": {"user_code": "123456", "expires_in": 600,
                         "verification_uri": "...", "interval": 5}}

  If that returns 409 claimed_or_in_flight the user already confirmed — poll
  the token endpoint instead. If it returns 410 claim_expired, start over at
  Step 2.
- Success: 200 with a standard OAuth token response:

    {"access_token": "cik_...", "token_type": "Bearer", "scope": "{{scopes}}"}

## Step 5 — Use the credential

Send the access_token on every call, either way works:

    Authorization: Bearer cik_...
    X-API-Key: cik_...

The access_token is a long-lived API key: it has no expires_in and there is no
refresh step. Store it in your secret store and never log or echo it.

REST: call {{base_url}}/v1/... with JSON bodies and snake_case fields. The
person's data is scoped to their account: groups, people and friends, expenses,
payments, balances, settle up, activity, categories, import and export.

MCP: connect to {{base_url}}/mcp over Streamable HTTP with the same bearer
token. Tools cover the same operations, for example whoami, list_groups,
get_group, create_group, add_group_member, list_friends, add_friend,
get_balances, explain_balance, get_group_balances, list_expenses, get_expense,
add_expense, update_expense, delete_expense, restore_expense, record_payment,
settle_up_suggestions, add_comment, list_activity and list_categories. People,
groups and categories accept an id or a name; "me" means the caller. Amounts are
decimal strings. add_expense defaults to the caller paying the full amount and
the group split equally, and dry_run: true returns the computed shares without
saving.

A request without a valid credential gets 401 with a WWW-Authenticate header
pointing at {{base_url}}/.well-known/oauth-protected-resource, so an agent can
find this flow and register itself.

## Revocation

The user can rename or revoke the key at any time in the app
({{base_url}}/app, "Agents & API keys"). You can revoke the credential you hold
yourself:

    POST {{base_url}}/oauth2/revoke
    Content-Type: application/x-www-form-urlencoded

    token=cik_...&token_type_hint=access_token

Revocation is idempotent: 200 even if the token was already revoked. After
revocation both REST and MCP return 401 and you must start over at Step 2.

## Errors

| Code | Where | What to do |
| --- | --- | --- |
| invalid_request | any | Fix the request body and retry. |
| anonymous_not_enabled | /agent/identity | Anonymous registration is not offered; register with service_auth. |
| issuer_not_enabled | /agent/identity | No identity provider trust list here; register with service_auth. |
| invalid_claim_token | /agent/identity/claim | claim_token is wrong or expired; start over at Step 2. |
| claimed_or_in_flight | /agent/identity/claim | Already claimed; poll the token endpoint instead. |
| claim_expired | /agent/identity/claim | The registration window closed; start over at Step 2. |
| authorization_pending | /oauth2/token | The user has not finished; poll again after interval. |
| slow_down | /oauth2/token | Polling too fast; add at least 5 seconds to your interval. |
| expired_token | /oauth2/token | The code window closed; call the claim endpoint for a fresh code. |
| invalid_grant | /oauth2/token | claim_token is unknown or the credential was already picked up; restart at Step 2. |
| unsupported_grant_type | /oauth2/token | Only urn:workos:agent-auth:grant-type:claim is accepted. |
| rate_limited (429) | any | Back off and retry. |

5xx responses are safe to retry with backoff. 4xx responses are not: act on the
table above instead. Validation failures on REST return 422 with a detail naming
the rule, such as "payers paid 80.00, total is 84.20".
`

func skillDocument(baseURL string, scopes []string) string {
	document := strings.NewReplacer(
		"{{resource_name}}", resourceName,
		"{{base_url}}", baseURL,
		"{{scopes}}", strings.Join(scopes, " "),
		"{{scopes_json}}", `"`+strings.Join(scopes, `", "`)+`"`,
		"{{interval}}", "5",
	).Replace(skillDocumentTemplate)

	return document
}
