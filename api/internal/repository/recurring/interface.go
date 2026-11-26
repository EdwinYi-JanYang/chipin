package recurring

import (
	"context"

	"github.com/google/uuid"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

// ExpenseReader is what the recurring runner needs from the expense repository:
// batched reads of schedule templates and the in-transaction copy that creates
// one due instance.
type ExpenseReader interface {
	ListExpensesForActorByIDs(ctx context.Context, actorID uuid.UUID, expenseIDs []uuid.UUID) ([]domainexpense.Expense, error)
	CreateInstanceTx(ctx context.Context, queries *sqlc.Queries, input domainexpense.Instance) (domainexpense.Expense, error)
}
