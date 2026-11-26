package agent_auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	domainagentauth "github.com/pl3lee/chipin/api/internal/domain/agent_auth"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	repositorydb "github.com/pl3lee/chipin/api/internal/repository/db"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

type AgentAuthRepositoryImpl struct {
	queries    *sqlc.Queries
	transactor repositorydb.Transactor
}

func NewAgentAuthRepository(queries *sqlc.Queries, transactor repositorydb.Transactor) *AgentAuthRepositoryImpl {
	return &AgentAuthRepositoryImpl{queries: queries, transactor: transactor}
}

func (r *AgentAuthRepositoryImpl) CreateRegistration(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
	row, err := r.queries.CreateAgentRegistration(ctx, sqlc.CreateAgentRegistrationParams{
		ID:                  pgtypeUUID(input.ID),
		RegistrationType:    string(input.RegistrationType),
		Status:              string(input.Status),
		LoginHint:           input.LoginHint,
		ClaimTokenHash:      input.ClaimTokenHash,
		ClaimTokenExpiresAt: pgtypeTimestamptz(input.ClaimTokenExpiresAt),
		ClientIp:            input.ClientIP,
		ClientUserAgent:     input.ClientUserAgent,
		CreatedAt:           pgtypeTimestamptz(input.CreatedAt),
	})
	if err != nil {
		return domainagentauth.Registration{}, fmt.Errorf("create agent registration: %w", err)
	}

	return toDomainRegistration(row), nil
}

func (r *AgentAuthRepositoryImpl) GetRegistrationByClaimTokenHash(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
	row, err := r.queries.GetAgentRegistrationByClaimTokenHash(ctx, input.ClaimTokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.Registration{}, fmt.Errorf("get agent registration by claim token hash: %w", domainagentauth.ErrRegistrationNotFound)
		}

		return domainagentauth.Registration{}, fmt.Errorf("get agent registration by claim token hash: %w", err)
	}

	return toDomainRegistration(row), nil
}

func (r *AgentAuthRepositoryImpl) GetRegistrationByID(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
	row, err := r.queries.GetAgentRegistrationByID(ctx, pgtypeUUID(input.ID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.Registration{}, fmt.Errorf("get agent registration by id: %w", domainagentauth.ErrRegistrationNotFound)
		}

		return domainagentauth.Registration{}, fmt.Errorf("get agent registration by id: %w", err)
	}

	return toDomainRegistration(row), nil
}

func (r *AgentAuthRepositoryImpl) ClaimRegistration(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
	row, err := r.queries.ClaimAgentRegistration(ctx, sqlc.ClaimAgentRegistrationParams{
		ID:              pgtypeUUID(input.ID),
		ClaimedAt:       pgtypeTimestamptz(*input.ClaimedAt),
		ClaimedByUserID: pgtypeUUID(input.ClaimedByUserID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.Registration{}, fmt.Errorf("claim agent registration: %w", domainagentauth.ErrClaimAlreadyInFlight)
		}

		return domainagentauth.Registration{}, fmt.Errorf("claim agent registration: %w", err)
	}

	return toDomainRegistration(row), nil
}

// IssueCredential marks the registration as issued and stores the API key the
// agent will pick up, in one transaction. The guarded status transition makes
// the credential single-winner: concurrent polls that lose the race fail with
// ErrCredentialIssued and no API key row is written for them.
func (r *AgentAuthRepositoryImpl) IssueCredential(ctx context.Context, registration domainagentauth.Registration, apiKey domainapikey.APIKey) (domainagentauth.Registration, error) {
	var issued domainagentauth.Registration

	txErr := r.transactor.InTx(ctx, r.queries, func(queries *sqlc.Queries) error {
		if _, err := queries.CreateAPIKey(ctx, sqlc.CreateAPIKeyParams{
			ID:         pgtypeUUID(apiKey.ID),
			UserID:     pgtypeUUID(apiKey.UserID),
			Name:       apiKey.NormalizedName(),
			TokenHash:  apiKey.TokenHash,
			Prefix:     apiKey.Prefix,
			CreatedAt:  pgtypeTimestamptz(apiKey.CreatedAt),
			LastUsedAt: pgtype.Timestamptz{},
			RevokedAt:  pgtype.Timestamptz{},
		}); err != nil {
			return err
		}

		// The guarded transition runs after the key insert so the foreign key
		// resolves, and rolls the insert back when another poll already issued.
		issuedRow, err := queries.IssueAgentRegistrationCredential(ctx, sqlc.IssueAgentRegistrationCredentialParams{
			ID:                 pgtypeUUID(registration.ID),
			CredentialIssuedAt: pgtypeTimestamptz(*registration.CredentialIssuedAt),
			ApiKeyID:           pgtypeUUID(apiKey.ID),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domainagentauth.ErrCredentialIssued
			}

			return err
		}

		issued = toDomainRegistration(issuedRow)
		return nil
	})
	if txErr != nil {
		return domainagentauth.Registration{}, fmt.Errorf("issue agent registration credential: %w", txErr)
	}

	return issued, nil
}

// CompleteClaim completes the claim attempt and marks the registration as
// claimed by the confirming user in one transaction. Doing both together means
// a failure cannot leave a confirmed code with a registration that is still
// pending, which would strand the ceremony: the user could not retry, and the
// agent would keep polling a registration that never issues.
func (r *AgentAuthRepositoryImpl) CompleteClaim(ctx context.Context, attempt domainagentauth.ClaimAttempt, registration domainagentauth.Registration) (domainagentauth.Registration, error) {
	var claimed domainagentauth.Registration

	txErr := r.transactor.InTx(ctx, r.queries, func(queries *sqlc.Queries) error {
		// Same lock order as ReplaceClaimAttempt (registration first): a user
		// confirming while the agent asks for a fresh code must not deadlock.
		if _, err := queries.LockAgentRegistrationByID(ctx, pgtypeUUID(registration.ID)); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domainagentauth.ErrRegistrationNotFound
			}

			return err
		}

		if _, err := queries.CompleteAgentClaimAttempt(ctx, sqlc.CompleteAgentClaimAttemptParams{
			ID:          pgtypeUUID(attempt.ID),
			CompletedAt: pgtypeTimestamptz(*attempt.CompletedAt),
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domainagentauth.ErrAlreadyClaimed
			}

			return err
		}

		claimedRow, err := queries.ClaimAgentRegistration(ctx, sqlc.ClaimAgentRegistrationParams{
			ID:              pgtypeUUID(registration.ID),
			ClaimedAt:       pgtypeTimestamptz(*registration.ClaimedAt),
			ClaimedByUserID: pgtypeUUID(registration.ClaimedByUserID),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domainagentauth.ErrClaimAlreadyInFlight
			}

			return err
		}

		claimed = toDomainRegistration(claimedRow)
		return nil
	})
	if txErr != nil {
		return domainagentauth.Registration{}, fmt.Errorf("complete agent claim: %w", txErr)
	}

	return claimed, nil
}

// ReplaceClaimAttempt expires the registration's live claim attempt and stores
// its replacement in one transaction. The registration row is locked first, so
// two retries holding the same claim token cannot both expire the previous
// attempt and then both insert a replacement: that would leave two codes and two
// verification links live at once, each with its own guess budget.
func (r *AgentAuthRepositoryImpl) ReplaceClaimAttempt(ctx context.Context, registration domainagentauth.Registration, attempt domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	var created domainagentauth.ClaimAttempt

	txErr := r.transactor.InTx(ctx, r.queries, func(queries *sqlc.Queries) error {
		if _, err := queries.LockAgentRegistrationByID(ctx, pgtypeUUID(registration.ID)); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domainagentauth.ErrRegistrationNotFound
			}

			return err
		}

		if _, err := queries.ExpireAgentClaimAttempts(ctx, sqlc.ExpireAgentClaimAttemptsParams{
			RegistrationID: pgtypeUUID(registration.ID),
			ExpiresAt:      pgtypeTimestamptz(attempt.CreatedAt),
		}); err != nil {
			return err
		}

		row, err := queries.CreateAgentClaimAttempt(ctx, sqlc.CreateAgentClaimAttemptParams{
			ID:                    pgtypeUUID(attempt.ID),
			RegistrationID:        pgtypeUUID(attempt.RegistrationID),
			ClaimAttemptTokenHash: attempt.ClaimAttemptTokenHash,
			UserCodeHash:          attempt.UserCodeHash,
			ExpiresAt:             pgtypeTimestamptz(attempt.ExpiresAt),
			CreatedAt:             pgtypeTimestamptz(attempt.CreatedAt),
		})
		if err != nil {
			return err
		}

		created = toDomainClaimAttempt(row)
		return nil
	})
	if txErr != nil {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("replace agent claim attempt: %w", txErr)
	}

	return created, nil
}

func (r *AgentAuthRepositoryImpl) TouchRegistrationPoll(ctx context.Context, input domainagentauth.Registration) (domainagentauth.Registration, error) {
	row, err := r.queries.TouchAgentRegistrationPoll(ctx, sqlc.TouchAgentRegistrationPollParams{
		ID:           pgtypeUUID(input.ID),
		LastPolledAt: pgtypeTimestamptz(*input.LastPolledAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.Registration{}, fmt.Errorf("touch agent registration poll: %w", domainagentauth.ErrRegistrationNotFound)
		}

		return domainagentauth.Registration{}, fmt.Errorf("touch agent registration poll: %w", err)
	}

	return toDomainRegistration(row), nil
}

func (r *AgentAuthRepositoryImpl) CreateClaimAttempt(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	row, err := r.queries.CreateAgentClaimAttempt(ctx, sqlc.CreateAgentClaimAttemptParams{
		ID:                    pgtypeUUID(input.ID),
		RegistrationID:        pgtypeUUID(input.RegistrationID),
		ClaimAttemptTokenHash: input.ClaimAttemptTokenHash,
		UserCodeHash:          input.UserCodeHash,
		ExpiresAt:             pgtypeTimestamptz(input.ExpiresAt),
		CreatedAt:             pgtypeTimestamptz(input.CreatedAt),
	})
	if err != nil {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("create agent claim attempt: %w", err)
	}

	return toDomainClaimAttempt(row), nil
}

func (r *AgentAuthRepositoryImpl) GetClaimAttemptByTokenHash(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	row, err := r.queries.GetAgentClaimAttemptByTokenHash(ctx, input.ClaimAttemptTokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.ClaimAttempt{}, fmt.Errorf("get agent claim attempt by token hash: %w", domainagentauth.ErrClaimAttemptNotFound)
		}

		return domainagentauth.ClaimAttempt{}, fmt.Errorf("get agent claim attempt by token hash: %w", err)
	}

	return toDomainClaimAttempt(row), nil
}

func (r *AgentAuthRepositoryImpl) GetLatestClaimAttemptByRegistration(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	row, err := r.queries.GetLatestAgentClaimAttemptByRegistration(ctx, pgtypeUUID(input.RegistrationID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.ClaimAttempt{}, fmt.Errorf("get latest agent claim attempt by registration: %w", domainagentauth.ErrClaimAttemptNotFound)
		}

		return domainagentauth.ClaimAttempt{}, fmt.Errorf("get latest agent claim attempt by registration: %w", err)
	}

	return toDomainClaimAttempt(row), nil
}

func (r *AgentAuthRepositoryImpl) ExpireClaimAttempts(ctx context.Context, input domainagentauth.ClaimAttempt) (int64, error) {
	expired, err := r.queries.ExpireAgentClaimAttempts(ctx, sqlc.ExpireAgentClaimAttemptsParams{
		RegistrationID: pgtypeUUID(input.RegistrationID),
		ExpiresAt:      pgtypeTimestamptz(input.ExpiresAt),
	})
	if err != nil {
		return 0, fmt.Errorf("expire agent claim attempts: %w", err)
	}

	return expired, nil
}

func (r *AgentAuthRepositoryImpl) CompleteClaimAttempt(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	row, err := r.queries.CompleteAgentClaimAttempt(ctx, sqlc.CompleteAgentClaimAttemptParams{
		ID:          pgtypeUUID(input.ID),
		CompletedAt: pgtypeTimestamptz(*input.CompletedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainagentauth.ClaimAttempt{}, fmt.Errorf("complete agent claim attempt: %w", domainagentauth.ErrClaimAttemptNotFound)
		}

		return domainagentauth.ClaimAttempt{}, fmt.Errorf("complete agent claim attempt: %w", err)
	}

	return toDomainClaimAttempt(row), nil
}

// ConsumeClaimAttemptGuess takes one guess from the attempt's budget before the
// caller compares the submitted code with the stored hash. Because the budget
// check is part of the update, concurrent guesses cannot all read the same
// pre-limit count: the attempt can hand out at most MaxUserCodeAttempts slots.
func (r *AgentAuthRepositoryImpl) ConsumeClaimAttemptGuess(ctx context.Context, input domainagentauth.ClaimAttempt) (domainagentauth.ClaimAttempt, error) {
	row, err := r.queries.ConsumeAgentClaimAttemptGuess(ctx, sqlc.ConsumeAgentClaimAttemptGuessParams{
		ID:                 pgtypeUUID(input.ID),
		FailedAttemptCount: int32(domainagentauth.MaxUserCodeAttempts),
	})
	if err == nil {
		return toDomainClaimAttempt(row), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("consume agent claim attempt guess: %w", err)
	}

	// No row means the budget is spent or another request already completed the
	// attempt, and the caller reports those differently.
	current, readErr := r.GetClaimAttemptByTokenHash(ctx, domainagentauth.ClaimAttempt{ClaimAttemptTokenHash: input.ClaimAttemptTokenHash})
	if readErr != nil {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("consume agent claim attempt guess: %w", readErr)
	}
	if current.CompletedAt != nil {
		return domainagentauth.ClaimAttempt{}, fmt.Errorf("consume agent claim attempt guess: %w", domainagentauth.ErrAlreadyClaimed)
	}

	return domainagentauth.ClaimAttempt{}, fmt.Errorf("consume agent claim attempt guess: %w", domainagentauth.ErrUserCodeLocked)
}

func toDomainRegistration(row sqlc.AgentRegistration) domainagentauth.Registration {
	return domainagentauth.Registration{
		ID:                  uuidFromPgtype(row.ID),
		RegistrationType:    domainagentauth.RegistrationType(row.RegistrationType),
		Status:              domainagentauth.RegistrationStatus(row.Status),
		LoginHint:           row.LoginHint,
		ClaimTokenHash:      row.ClaimTokenHash,
		ClaimTokenExpiresAt: row.ClaimTokenExpiresAt.Time,
		ClientIP:            row.ClientIp,
		ClientUserAgent:     row.ClientUserAgent,
		ClaimedByUserID:     uuidFromPgtype(row.ClaimedByUserID),
		ClaimedAt:           timePtrFromPgtype(row.ClaimedAt),
		CredentialIssuedAt:  timePtrFromPgtype(row.CredentialIssuedAt),
		LastPolledAt:        timePtrFromPgtype(row.LastPolledAt),
		APIKeyID:            uuidFromPgtype(row.ApiKeyID),
		CreatedAt:           row.CreatedAt.Time,
	}
}

func toDomainClaimAttempt(row sqlc.AgentClaimAttempt) domainagentauth.ClaimAttempt {
	return domainagentauth.ClaimAttempt{
		ID:                    uuidFromPgtype(row.ID),
		RegistrationID:        uuidFromPgtype(row.RegistrationID),
		ClaimAttemptTokenHash: row.ClaimAttemptTokenHash,
		UserCodeHash:          row.UserCodeHash,
		FailedAttemptCount:    int(row.FailedAttemptCount),
		ExpiresAt:             row.ExpiresAt.Time,
		CreatedAt:             row.CreatedAt.Time,
		CompletedAt:           timePtrFromPgtype(row.CompletedAt),
	}
}
