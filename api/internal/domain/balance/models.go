// Package balance holds the read models the balance and insights services
// build on: ledger entries with the metadata those views need, plus the group
// metadata they show.
package balance

import (
	"time"

	"github.com/google/uuid"
	"github.com/pl3lee/chipin/api/internal/domain/category"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	"github.com/pl3lee/chipin/api/internal/domain/ledger"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	"github.com/pl3lee/chipin/api/internal/domain/split"
)

// Entry is one non-deleted expense or payment with its payers and shares. A
// payment has one payer and one share, both equal to the total.
type Entry struct {
	ID       uuid.UUID
	GroupID  uuid.UUID
	Kind     domainexpense.Kind
	Category category.ID
	Currency money.Currency
	Date     time.Time
	Payers   []split.Payer
	Shares   []split.Share
}

// IsExpense reports whether the entry is an expense rather than a payment.
func (e Entry) IsExpense() bool {
	return e.Kind != domainexpense.KindPayment
}

// LedgerEntry is the entry as pure ledger math sees it, with the empty group
// id marking a direct expense.
func (e Entry) LedgerEntry() ledger.Entry {
	return ledger.Entry{
		ID:       e.ID.String(),
		GroupID:  ledger.GroupID(e.GroupKey()),
		Currency: e.Currency,
		Payers:   e.Payers,
		Shares:   e.Shares,
	}
}

// GroupKey is the entry's group id as a string, or empty for a direct entry.
func (e Entry) GroupKey() string {
	if e.GroupID == uuid.Nil {
		return ""
	}
	return e.GroupID.String()
}
