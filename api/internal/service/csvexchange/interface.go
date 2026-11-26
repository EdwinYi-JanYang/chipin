// Package csvexchange exports expenses as Splitwise CSV files and imports them
// back into a group, reconstructing each row as an expense or a payment.
package csvexchange

import (
	"context"

	domainactivity "github.com/pl3lee/chipin/api/internal/domain/activity"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	groupservice "github.com/pl3lee/chipin/api/internal/service/group"
)

// ExpenseRepository is the expense persistence the exchange needs: the
// visibility-aware list an export reads, and the batch insert that commits a
// whole import in one transaction.
type ExpenseRepository interface {
	ListExpenses(ctx context.Context, query domainexpense.ListQuery) (domainexpense.Page, error)
	CreateExpenses(ctx context.Context, inputs []domainexpense.Expense, record domainactivity.NewActivity) error
}

// GroupService reads the group an export or import targets, which is also the
// membership check, and adds the placeholders an import mapping asks for.
type GroupService interface {
	GetGroup(ctx context.Context, input groupservice.GetGroupInput) (groupservice.GetGroupOutput, error)
	AddMember(ctx context.Context, input groupservice.AddMemberInput) (groupservice.AddMemberOutput, error)
}
