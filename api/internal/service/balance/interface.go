// Package balance answers who owes whom: overall totals, per-group positions,
// friend balance explanations and settle up suggestions, all derived from the
// pure ledger math in internal/domain/ledger.
package balance

import (
	"context"

	"github.com/google/uuid"
	domainbalance "github.com/pl3lee/chipin/api/internal/domain/balance"
	domainfx "github.com/pl3lee/chipin/api/internal/domain/fx"
	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

// LedgerEntryRepository loads the entries and people balance views need.
type LedgerEntryRepository interface {
	ListEntriesByGroup(ctx context.Context, groupID uuid.UUID) ([]domainbalance.Entry, error)
	ListEntriesForPerson(ctx context.Context, personID uuid.UUID) ([]domainbalance.Entry, error)
	GetGroup(ctx context.Context, groupID uuid.UUID) (domaingroup.Group, error)
	ListGroupsForPerson(ctx context.Context, personID uuid.UUID) ([]domaingroup.Group, error)
	ListGroupMembers(ctx context.Context, groupID uuid.UUID) ([]domainuser.User, error)
	ListFriends(ctx context.Context, personID uuid.UUID) ([]domainuser.User, error)
	GetPerson(ctx context.Context, personID uuid.UUID) (domainuser.User, error)
	ListPersons(ctx context.Context, personIDs []uuid.UUID) ([]domainuser.User, error)
}

// FXGateway converts one currency into another through exact decimal rates.
type FXGateway interface {
	GetRates(ctx context.Context, base money.Currency) (domainfx.Rates, error)
}

// BalancesInput asks for the signed-in person's overall position.
type BalancesInput struct {
	Me              uuid.UUID
	DefaultCurrency money.Currency
}

// CurrencyTotal is one currency's owed and owing amounts.
type CurrencyTotal struct {
	Currency      money.Currency
	OwedToMeMinor int64
	IOweMinor     int64
	NetMinor      int64
}

// ConvertedTotal is the overall position in one currency, converted with FX
// rates quoted on RatesDate.
type ConvertedTotal struct {
	Currency      money.Currency
	OwedToMeMinor int64
	IOweMinor     int64
	NetMinor      int64
	RatesDate     string
}

// PersonBalances is one person's balance with me, per currency.
type PersonBalances struct {
	Person   domainuser.User
	Balances []money.Money
}

// GroupPosition is my balance in one group, per currency.
type GroupPosition struct {
	GroupID  uuid.UUID
	Balances []money.Money
}

// BalancesOutput is the dashboard: per-currency totals, the converted total and
// the friend and group breakdowns.
type BalancesOutput struct {
	Totals    []CurrencyTotal
	Converted *ConvertedTotal
	Friends   []PersonBalances
	Groups    []GroupPosition
}

// GroupBalancesInput asks for one group's member positions and debts.
type GroupBalancesInput struct {
	GroupID  uuid.UUID
	ViewerID uuid.UUID
}

// MemberBalances is one group member's net position, per currency.
type MemberBalances struct {
	Person   domainuser.User
	Balances []money.Money
}

// Debt is a directed amount one person owes another in one currency.
type Debt struct {
	From        domainuser.User
	To          domainuser.User
	Currency    money.Currency
	AmountMinor int64
}

// GroupBalancesOutput is one group's balances view.
type GroupBalancesOutput struct {
	Members    []MemberBalances
	Debts      []Debt
	Simplified bool
}

// FriendBalanceInput asks for the explanation of my balance with one friend.
type FriendBalanceInput struct {
	Me    uuid.UUID
	Other uuid.UUID
}

// GroupBalanceLine is the part of a friend balance one group produced.
type GroupBalanceLine struct {
	GroupID   uuid.UUID
	GroupName string
	Balances  []money.Money
}

// FriendBalanceOutput explains a friend balance by group and direct entries.
type FriendBalanceOutput struct {
	Person   domainuser.User
	Balances []money.Money
	Groups   []GroupBalanceLine
	Direct   []money.Money
}

// SettleUpInput asks for debts I can settle, optionally in one group and with
// one counterparty.
type SettleUpInput struct {
	Me       uuid.UUID
	GroupID  uuid.UUID
	PersonID uuid.UUID
}

// Suggestion is one debt I can record a payment for. GroupID is nil for a
// direct debt.
type Suggestion struct {
	From        domainuser.User
	To          domainuser.User
	Currency    money.Currency
	AmountMinor int64
	GroupID     *uuid.UUID
}

// SettleUpOutput lists the debts I can settle, largest first.
type SettleUpOutput struct {
	Suggestions []Suggestion
}
