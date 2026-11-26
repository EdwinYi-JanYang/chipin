// Package insights aggregates a person's spending and one group's totals from
// ledger entries, converting foreign currencies with the FX gateway.
package insights

import (
	"context"
	"time"

	"github.com/google/uuid"
	domainbalance "github.com/pl3lee/chipin/api/internal/domain/balance"
	"github.com/pl3lee/chipin/api/internal/domain/category"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	domainfx "github.com/pl3lee/chipin/api/internal/domain/fx"
	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

// LedgerEntryRepository loads the entries and people insights need.
type LedgerEntryRepository interface {
	ListEntriesForPerson(ctx context.Context, personID uuid.UUID) ([]domainbalance.Entry, error)
	ListEntriesByGroup(ctx context.Context, groupID uuid.UUID) ([]domainbalance.Entry, error)
	GetGroup(ctx context.Context, groupID uuid.UUID) (domaingroup.Group, error)
	ListGroupMembers(ctx context.Context, groupID uuid.UUID) ([]domainuser.User, error)
	ListExpenseRecords(ctx context.Context, expenseIDs []uuid.UUID) ([]domainexpense.Expense, error)
	ListPersons(ctx context.Context, personIDs []uuid.UUID) ([]domainuser.User, error)
}

// FXGateway converts one currency into another through exact decimal rates.
type FXGateway interface {
	GetRates(ctx context.Context, base money.Currency) (domainfx.Rates, error)
}

// InsightsInput asks for the signed-in person's spending. GroupID, DateFrom and
// DateTo are optional; without dates the range is the last twelve months.
type InsightsInput struct {
	Me              uuid.UUID
	DefaultCurrency money.Currency
	GroupID         uuid.UUID
	DateFrom        time.Time
	DateTo          time.Time
}

// CategoryAmount is one category's share of my spending.
type CategoryAmount struct {
	Category    category.ID
	AmountMinor int64
}

// MonthAmount is one calendar month's share and payment totals.
type MonthAmount struct {
	Month        string
	MyShareMinor int64
	PaidMinor    int64
}

// InsightsOutput is my spending in my default currency. Approximate is true when
// a foreign currency was converted.
type InsightsOutput struct {
	Currency     money.Currency
	Approximate  bool
	MyShareMinor int64
	PaidMinor    int64
	ByCategory   []CategoryAmount
	ByMonth      []MonthAmount
	TopExpenses  []domainexpense.Expense
}

// GroupTotalsInput asks for one group's spend and member totals.
type GroupTotalsInput struct {
	ViewerID uuid.UUID
	GroupID  uuid.UUID
	DateFrom time.Time
	DateTo   time.Time
}

// GroupTotalMember is one member's paid and share amounts in one currency.
type GroupTotalMember struct {
	Person     domainuser.User
	PaidMinor  int64
	ShareMinor int64
}

// GroupTotal is one currency's group spend plus its member breakdown.
type GroupTotal struct {
	Currency   money.Currency
	SpentMinor int64
	Members    []GroupTotalMember
}

// GroupTotalsOutput is the group totals view, one row per currency.
type GroupTotalsOutput struct {
	Totals []GroupTotal
}
