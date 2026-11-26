package api_key

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

type APIKeyRepositoryImpl struct {
	queries *sqlc.Queries
}

func NewAPIKeyRepository(queries *sqlc.Queries) *APIKeyRepositoryImpl {
	return &APIKeyRepositoryImpl{queries: queries}
}

func (r *APIKeyRepositoryImpl) CreateAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error) {
	row, err := r.queries.CreateAPIKey(ctx, sqlc.CreateAPIKeyParams{
		ID:         pgtypeUUID(input.ID),
		UserID:     pgtypeUUID(input.UserID),
		Name:       input.NormalizedName(),
		TokenHash:  input.TokenHash,
		Prefix:     input.Prefix,
		CreatedAt:  pgtypeTimestamptz(input.CreatedAt),
		LastUsedAt: pgtype.Timestamptz{},
		RevokedAt:  pgtype.Timestamptz{},
	})
	if err != nil {
		return domainapikey.APIKey{}, fmt.Errorf("create api key: %w", err)
	}

	return toDomainAPIKey(row), nil
}

func (r *APIKeyRepositoryImpl) ListActiveAPIKeysByUser(ctx context.Context, input domainapikey.APIKey) ([]domainapikey.APIKey, error) {
	rows, err := r.queries.ListActiveAPIKeysByUser(ctx, pgtypeUUID(input.UserID))
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}

	items := make([]domainapikey.APIKey, 0, len(rows))
	for _, row := range rows {
		items = append(items, toDomainAPIKey(row))
	}

	return items, nil
}

func (r *APIKeyRepositoryImpl) GetAPIKeyByTokenHash(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error) {
	row, err := r.queries.GetAPIKeyByTokenHash(ctx, input.TokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainapikey.APIKey{}, fmt.Errorf("get api key by token hash: %w", domainapikey.ErrAPIKeyNotFound)
		}

		return domainapikey.APIKey{}, fmt.Errorf("get api key by token hash: %w", err)
	}

	return toDomainAPIKey(row), nil
}

// TouchAPIKeyLastUsed records use at most once per key per minute: the query's
// WHERE clause skips writes that would fall inside the previous minute.
func (r *APIKeyRepositoryImpl) TouchAPIKeyLastUsed(ctx context.Context, input domainapikey.APIKey) error {
	if input.LastUsedAt == nil {
		return nil
	}

	if err := r.queries.TouchAPIKeyLastUsed(ctx, sqlc.TouchAPIKeyLastUsedParams{
		ID:         pgtypeUUID(input.ID),
		LastUsedAt: pgtypeTimestamptz(*input.LastUsedAt),
	}); err != nil {
		return fmt.Errorf("touch api key last used: %w", err)
	}

	return nil
}

func (r *APIKeyRepositoryImpl) RevokeAPIKey(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error) {
	if input.RevokedAt == nil {
		return domainapikey.APIKey{}, fmt.Errorf("revoke api key: %w", domainapikey.ErrAPIKeyNotFound)
	}

	row, err := r.queries.RevokeAPIKey(ctx, sqlc.RevokeAPIKeyParams{
		ID:        pgtypeUUID(input.ID),
		UserID:    pgtypeUUID(input.UserID),
		RevokedAt: pgtypeTimestamptz(*input.RevokedAt),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainapikey.APIKey{}, fmt.Errorf("revoke api key: %w", domainapikey.ErrAPIKeyNotFound)
		}

		return domainapikey.APIKey{}, fmt.Errorf("revoke api key: %w", err)
	}

	return toDomainAPIKey(row), nil
}

func (r *APIKeyRepositoryImpl) UpdateAPIKeyName(ctx context.Context, input domainapikey.APIKey) (domainapikey.APIKey, error) {
	row, err := r.queries.UpdateAPIKeyName(ctx, sqlc.UpdateAPIKeyNameParams{
		ID:     pgtypeUUID(input.ID),
		UserID: pgtypeUUID(input.UserID),
		Name:   input.NormalizedName(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domainapikey.APIKey{}, fmt.Errorf("update api key name: %w", domainapikey.ErrAPIKeyNotFound)
		}

		return domainapikey.APIKey{}, fmt.Errorf("update api key name: %w", err)
	}

	return toDomainAPIKey(row), nil
}
