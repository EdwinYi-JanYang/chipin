-- name: CreateAgentRegistration :one
INSERT INTO agent_registrations (
    id,
    registration_type,
    status,
    login_hint,
    claim_token_hash,
    claim_token_expires_at,
    client_ip,
    client_user_agent,
    created_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9
)
RETURNING id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
          client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
          last_polled_at, api_key_id, created_at;

-- name: GetAgentRegistrationByClaimTokenHash :one
SELECT id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
       client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
       last_polled_at, api_key_id, created_at
FROM agent_registrations
WHERE claim_token_hash = $1;

-- name: GetAgentRegistrationByID :one
SELECT id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
       client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
       last_polled_at, api_key_id, created_at
FROM agent_registrations
WHERE id = $1;

-- name: ClaimAgentRegistration :one
UPDATE agent_registrations
SET status = 'claimed',
    claimed_at = $2,
    claimed_by_user_id = $3
WHERE id = $1
  AND status = 'pending'
RETURNING id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
          client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
          last_polled_at, api_key_id, created_at;

-- name: IssueAgentRegistrationCredential :one
UPDATE agent_registrations
SET status = 'issued',
    credential_issued_at = $2,
    api_key_id = $3
WHERE id = $1
  AND status = 'claimed'
RETURNING id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
          client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
          last_polled_at, api_key_id, created_at;

-- name: TouchAgentRegistrationPoll :one
UPDATE agent_registrations
SET last_polled_at = $2
WHERE id = $1
RETURNING id, registration_type, status, login_hint, claim_token_hash, claim_token_expires_at,
          client_ip, client_user_agent, claimed_by_user_id, claimed_at, credential_issued_at,
          last_polled_at, api_key_id, created_at;

-- name: LockAgentRegistrationByID :one
-- Takes the registration's row lock so callers can serialize state changes that
-- have to look at the row first (replacing a live claim attempt, for example).
SELECT id FROM agent_registrations
WHERE id = $1
FOR UPDATE;
