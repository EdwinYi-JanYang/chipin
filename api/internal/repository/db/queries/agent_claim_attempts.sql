-- name: CreateAgentClaimAttempt :one
INSERT INTO agent_claim_attempts (
    id,
    registration_id,
    claim_attempt_token_hash,
    user_code_hash,
    expires_at,
    created_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING id, registration_id, claim_attempt_token_hash, user_code_hash, failed_attempt_count,
          expires_at, created_at, completed_at;

-- name: GetAgentClaimAttemptByTokenHash :one
SELECT id, registration_id, claim_attempt_token_hash, user_code_hash, failed_attempt_count,
       expires_at, created_at, completed_at
FROM agent_claim_attempts
WHERE claim_attempt_token_hash = $1;

-- name: GetLatestAgentClaimAttemptByRegistration :one
SELECT id, registration_id, claim_attempt_token_hash, user_code_hash, failed_attempt_count,
       expires_at, created_at, completed_at
FROM agent_claim_attempts
WHERE registration_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: ExpireAgentClaimAttempts :execrows
UPDATE agent_claim_attempts
SET expires_at = $2
WHERE registration_id = $1
  AND completed_at IS NULL
  AND expires_at > $2;

-- name: CompleteAgentClaimAttempt :one
UPDATE agent_claim_attempts
SET completed_at = $2
WHERE id = $1
  AND completed_at IS NULL
RETURNING id, registration_id, claim_attempt_token_hash, user_code_hash, failed_attempt_count,
          expires_at, created_at, completed_at;

-- name: ConsumeAgentClaimAttemptGuess :one
-- Takes one guess from the attempt's budget and returns the updated row. The
-- budget check lives in the update so concurrent guesses cannot read the same
-- count and all compare their code; no rows means the budget is spent (or
-- another request completed the attempt).
UPDATE agent_claim_attempts
SET failed_attempt_count = failed_attempt_count + 1
WHERE id = $1
  AND completed_at IS NULL
  AND failed_attempt_count < $2
RETURNING id, registration_id, claim_attempt_token_hash, user_code_hash, failed_attempt_count,
          expires_at, created_at, completed_at;
