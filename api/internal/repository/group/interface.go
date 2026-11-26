package group

import (
	"context"

	domainactivity "github.com/pl3lee/chipin/api/internal/domain/activity"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

// ActivityRecorder writes an activity through the caller's transaction so group
// writes and their activity commit or roll back together.
type ActivityRecorder interface {
	RecordTx(ctx context.Context, queries *sqlc.Queries, input domainactivity.NewActivity) (domainactivity.Activity, error)
}
