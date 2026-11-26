package expense

import (
	"context"
	"io"

	"github.com/google/uuid"
	domainactivity "github.com/pl3lee/chipin/api/internal/domain/activity"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	"github.com/pl3lee/chipin/api/internal/gateway/receiptstore"
)

// ExpenseRepository is the storage the expense service needs: writes that record
// their activity atomically, visibility-aware reads, and comment storage.
type ExpenseRepository interface {
	CreateExpense(ctx context.Context, input domainexpense.Expense, record domainactivity.NewActivity) (domainexpense.Expense, error)
	UpdateExpense(ctx context.Context, input domainexpense.Expense, record domainactivity.NewActivity) (domainexpense.Expense, error)
	SetExpenseDeleted(ctx context.Context, input domainexpense.Deletion, record domainactivity.NewActivity) (domainexpense.Expense, error)
	SetExpenseReceipt(ctx context.Context, input domainexpense.ReceiptUpdate) (domainexpense.Expense, error)
	GetExpense(ctx context.Context, input domainexpense.GetInput) (domainexpense.Expense, error)
	ListExpenses(ctx context.Context, input domainexpense.ListQuery) (domainexpense.Page, error)
	ListGroupMemberIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
	ListPeopleByIDs(ctx context.Context, ids []uuid.UUID) ([]domainuser.User, error)
	ListComments(ctx context.Context, expenseID uuid.UUID) ([]domainexpense.Comment, error)
	GetComment(ctx context.Context, expenseID uuid.UUID, commentID uuid.UUID) (domainexpense.Comment, error)
	CreateComment(ctx context.Context, input domainexpense.NewComment, record domainactivity.NewActivity) (domainexpense.Comment, error)
	DeleteComment(ctx context.Context, input domainexpense.CommentDeletion) error
}

// ScheduleRepository stores recurring schedules and their next due date.
type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, input domainexpense.ScheduleInput) (domainexpense.Schedule, error)
	GetActiveScheduleByTemplate(ctx context.Context, templateExpenseID uuid.UUID) (domainexpense.Schedule, error)
	UpdateScheduleFrequency(ctx context.Context, input domainexpense.ScheduleUpdate) (domainexpense.Schedule, error)
	StopSchedule(ctx context.Context, input domainexpense.ScheduleStop) (domainexpense.Schedule, error)
}

// ReceiptStore keeps receipt files outside PostgreSQL.
type ReceiptStore interface {
	Save(ctx context.Context, input receiptstore.SaveInput) (receiptstore.Saved, error)
	Open(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
}
