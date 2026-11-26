package api_key

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	domainapikey "github.com/pl3lee/chipin/api/internal/domain/api_key"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

func pgtypeUUID(value uuid.UUID) pgtype.UUID {
	if value == uuid.Nil {
		return pgtype.UUID{}
	}

	return pgtype.UUID{Bytes: value, Valid: true}
}

func uuidFromPgtype(value pgtype.UUID) uuid.UUID {
	if !value.Valid {
		return uuid.Nil
	}

	return uuid.UUID(value.Bytes)
}

func pgtypeTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func timePtrFromPgtype(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}

	timeValue := value.Time
	return &timeValue
}

func toDomainAPIKey(row sqlc.ApiKey) domainapikey.APIKey {
	return domainapikey.APIKey{
		ID:         uuidFromPgtype(row.ID),
		UserID:     uuidFromPgtype(row.UserID),
		Name:       row.Name,
		TokenHash:  row.TokenHash,
		Prefix:     row.Prefix,
		CreatedAt:  row.CreatedAt.Time,
		LastUsedAt: timePtrFromPgtype(row.LastUsedAt),
		RevokedAt:  timePtrFromPgtype(row.RevokedAt),
	}
}
