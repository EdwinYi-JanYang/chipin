package expense

import (
	"time"

	"github.com/google/uuid"
	domaincategory "github.com/pl3lee/chipin/api/internal/domain/category"
)

// Cursor is the keyset position of the last row of a list page: expense date,
// then creation time, then id, all descending.
type Cursor struct {
	Date      time.Time
	CreatedAt time.Time
	ID        uuid.UUID
}

// ListQuery is one filtered page of the expenses a person can see. Zero values
// mean the filter is not applied.
type ListQuery struct {
	ActorUserID    uuid.UUID
	GroupID        uuid.UUID
	PersonID       uuid.UUID
	Search         string
	Category       domaincategory.ID
	Kind           Kind
	FromDate       time.Time
	ToDate         time.Time
	IncludeDeleted bool
	Limit          int
	Cursor         *Cursor
}

// Page is one page of expenses plus the cursor of the next page when more rows
// exist.
type Page struct {
	Expenses   []Expense
	NextCursor *Cursor
}

// GetInput identifies one expense the actor wants to read.
type GetInput struct {
	ActorUserID    uuid.UUID
	ExpenseID      uuid.UUID
	IncludeDeleted bool
}

// Deletion soft deletes (DeletedAt set) or restores (zero DeletedAt) one
// expense.
type Deletion struct {
	ActorUserID uuid.UUID
	ExpenseID   uuid.UUID
	Deleted     bool
	DeletedAt   time.Time
	UpdatedAt   time.Time
}

// ReceiptUpdate attaches or clears (empty Path) the receipt of one expense.
type ReceiptUpdate struct {
	ActorUserID uuid.UUID
	ExpenseID   uuid.UUID
	Path        string
	ContentType string
	UpdatedAt   time.Time
}
