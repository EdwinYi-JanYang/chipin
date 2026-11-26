// Package ledger turns expense and payment entries into nets, debts and friend
// balances. Every function is pure and deterministic.
package ledger

import (
	"cmp"
	"math/big"
	"slices"
	"strings"

	"github.com/pl3lee/chipin/api/internal/domain/money"
	"github.com/pl3lee/chipin/api/internal/domain/split"
)

// PersonID identifies a person in ledger math.
type PersonID = split.PersonID

// Currency is the currency of an entry or a debt.
type Currency = money.Currency

// GroupID identifies a group. The empty value marks a direct expense.
type GroupID string

// Entry is one expense or payment as it affects balances. A payment has one
// payer and one share, both equal to the amount.
type Entry struct {
	ID       string
	GroupID  GroupID
	Currency Currency
	Payers   []split.Payer
	Shares   []split.Share
}

// Debt is a directed amount one person owes another in one currency.
type Debt struct {
	From        PersonID
	To          PersonID
	Currency    Currency
	AmountMinor int64
}

// GroupBalance is the part of a friend balance produced by one group. A
// positive amount means the friend owes me.
type GroupBalance struct {
	GroupID     GroupID
	AmountMinor int64
}

// FriendBalance is the total a counterparty owes me in one currency plus the
// group and direct entries that produced it. A positive total means the friend
// owes me; a negative total means I owe the friend.
type FriendBalance struct {
	PersonID    PersonID
	Currency    Currency
	TotalMinor  int64
	Groups      []GroupBalance
	DirectMinor int64
}

// Nets sums each person's paid minus owed amount per currency.
func Nets(entries []Entry) map[Currency]map[PersonID]int64 {
	nets := make(map[Currency]map[PersonID]int64)
	for _, entry := range entries {
		byPerson, ok := nets[entry.Currency]
		if !ok {
			byPerson = make(map[PersonID]int64)
			nets[entry.Currency] = byPerson
		}
		for _, payer := range entry.Payers {
			byPerson[payer.PersonID] += payer.PaidMinor
		}
		for _, share := range entry.Shares {
			byPerson[share.PersonID] -= share.OwedMinor
		}
	}
	return nets
}

// PairwiseEdges derives the debts of one entry: each participant's owed amount
// is allocated over the payers in proportion to what they paid, so every row
// sums to that participant's share and every payer column sums to what they
// paid. A person is never in debt to themselves. The result is sorted by from
// and to person id. An entry whose shares do not add up to what the payers paid
// falls back to a row-by-row largest-remainder allocation.
func PairwiseEdges(entry Entry) []Debt {
	payers := make([]split.Payer, 0, len(entry.Payers))
	var totalPaid int64
	for _, payer := range entry.Payers {
		if payer.PaidMinor > 0 {
			payers = append(payers, payer)
			totalPaid += payer.PaidMinor
		}
	}
	shares := make([]split.Share, 0, len(entry.Shares))
	var totalOwed int64
	for _, share := range entry.Shares {
		if share.OwedMinor > 0 {
			shares = append(shares, share)
			totalOwed += share.OwedMinor
		}
	}
	if len(payers) == 0 || len(shares) == 0 {
		return nil
	}
	slices.SortStableFunc(payers, func(a, b split.Payer) int {
		return cmp.Compare(string(a.PersonID), string(b.PersonID))
	})
	slices.SortStableFunc(shares, func(a, b split.Share) int {
		return cmp.Compare(string(a.PersonID), string(b.PersonID))
	})
	var matrix [][]int64
	if totalPaid == totalOwed {
		rowTotals := make([]int64, len(shares))
		for i, share := range shares {
			rowTotals[i] = share.OwedMinor
		}
		columnTotals := make([]int64, len(payers))
		for i, payer := range payers {
			columnTotals[i] = payer.PaidMinor
		}
		matrix = controlledMatrix(rowTotals, columnTotals)
	} else {
		matrix = rowWiseMatrix(shares, payers)
	}
	var debts []Debt
	for row, share := range shares {
		for col, payer := range payers {
			amount := matrix[row][col]
			if amount <= 0 || share.PersonID == payer.PersonID {
				continue
			}
			debts = append(debts, Debt{
				From:        share.PersonID,
				To:          payer.PersonID,
				Currency:    entry.Currency,
				AmountMinor: amount,
			})
		}
	}
	slices.SortFunc(debts, compareDebts)
	return debts
}

func rowWiseMatrix(shares []split.Share, payers []split.Payer) [][]int64 {
	weights := make([]split.Weight, len(payers))
	for i, payer := range payers {
		weights[i] = split.Weight{PersonID: payer.PersonID, Value: new(big.Rat).SetInt64(payer.PaidMinor)}
	}
	matrix := make([][]int64, len(shares))
	for row, share := range shares {
		matrix[row] = make([]int64, len(payers))
		amounts, err := split.Allocate(share.OwedMinor, weights)
		if err != nil {
			continue
		}
		copy(matrix[row], amounts)
	}
	return matrix
}

// NetDebts nets opposite debts between the same pair in the same currency and
// keeps one direction per pair. Zero debts are dropped and the result is sorted
// by currency, from and to person id.
func NetDebts(debts []Debt) []Debt {
	type pair struct {
		currency Currency
		low      PersonID
		high     PersonID
	}
	netted := make(map[pair]int64, len(debts))
	for _, debt := range debts {
		if debt.AmountMinor <= 0 || debt.From == debt.To {
			continue
		}
		key := pair{currency: debt.Currency, low: debt.From, high: debt.To}
		if debt.From > debt.To {
			key.low, key.high = debt.To, debt.From
			netted[key] -= debt.AmountMinor
			continue
		}
		netted[key] += debt.AmountMinor
	}
	var result []Debt
	for key, amount := range netted {
		switch {
		case amount > 0:
			result = append(result, Debt{From: key.low, To: key.high, Currency: key.currency, AmountMinor: amount})
		case amount < 0:
			result = append(result, Debt{From: key.high, To: key.low, Currency: key.currency, AmountMinor: -amount})
		}
	}
	slices.SortFunc(result, compareDebts)
	return result
}

// SimplifyDebts applies greedy minimum cash flow to one currency's nets:
// repeatedly pair the largest debtor with the largest creditor, breaking ties
// by the lower person id. Each step settles one person completely, so a set of
// balanced nets produces at most n-1 debts.
func SimplifyDebts(nets map[PersonID]int64, currency Currency) []Debt {
	type balance struct {
		person PersonID
		amount int64
	}
	debtors := make([]balance, 0, len(nets))
	creditors := make([]balance, 0, len(nets))
	for person, amount := range nets {
		switch {
		case amount < 0:
			debtors = append(debtors, balance{person: person, amount: amount})
		case amount > 0:
			creditors = append(creditors, balance{person: person, amount: amount})
		}
	}
	var debts []Debt
	for len(debtors) > 0 && len(creditors) > 0 {
		debtor := 0
		for i := 1; i < len(debtors); i++ {
			if debtors[i].amount < debtors[debtor].amount ||
				(debtors[i].amount == debtors[debtor].amount && debtors[i].person < debtors[debtor].person) {
				debtor = i
			}
		}
		creditor := 0
		for i := 1; i < len(creditors); i++ {
			if creditors[i].amount > creditors[creditor].amount ||
				(creditors[i].amount == creditors[creditor].amount && creditors[i].person < creditors[creditor].person) {
				creditor = i
			}
		}
		amount := min(-debtors[debtor].amount, creditors[creditor].amount)
		debts = append(debts, Debt{
			From:        debtors[debtor].person,
			To:          creditors[creditor].person,
			Currency:    currency,
			AmountMinor: amount,
		})
		debtors[debtor].amount += amount
		creditors[creditor].amount -= amount
		if debtors[debtor].amount == 0 {
			debtors = slices.Delete(debtors, debtor, debtor+1)
		}
		if creditors[creditor].amount == 0 {
			creditors = slices.Delete(creditors, creditor, creditor+1)
		}
	}
	return debts
}

// GroupDebts returns the debts of one group's entries. Simplified groups use
// greedy minimum cash flow on the members' nets per currency; other groups use
// the netted pairwise edges of the entries.
func GroupDebts(entries []Entry, simplify bool) []Debt {
	if !simplify {
		var edges []Debt
		for _, entry := range entries {
			edges = append(edges, PairwiseEdges(entry)...)
		}
		return NetDebts(edges)
	}
	nets := Nets(entries)
	currencies := make([]Currency, 0, len(nets))
	for currency := range nets {
		currencies = append(currencies, currency)
	}
	slices.Sort(currencies)
	var debts []Debt
	for _, currency := range currencies {
		debts = append(debts, SimplifyDebts(nets[currency], currency)...)
	}
	return debts
}

// FriendBalances returns, per counterparty and currency, the total a friend
// owes me with the group and direct breakdown that produced it. Groups missing
// from groupSimplify are treated as not simplified.
func FriendBalances(me PersonID, entries []Entry, groupSimplify map[GroupID]bool) []FriendBalance {
	groupEntries := make(map[GroupID][]Entry)
	var direct []Entry
	for _, entry := range entries {
		if entry.GroupID == "" {
			direct = append(direct, entry)
			continue
		}
		groupEntries[entry.GroupID] = append(groupEntries[entry.GroupID], entry)
	}
	type key struct {
		person   PersonID
		currency Currency
	}
	type balance struct {
		total  int64
		groups map[GroupID]int64
		direct int64
	}
	balances := make(map[key]*balance)
	get := func(person PersonID, currency Currency) *balance {
		k := key{person: person, currency: currency}
		if existing, ok := balances[k]; ok {
			return existing
		}
		created := &balance{groups: make(map[GroupID]int64)}
		balances[k] = created
		return created
	}
	addGroup := func(person PersonID, currency Currency, group GroupID, amount int64) {
		if amount == 0 {
			return
		}
		entry := get(person, currency)
		entry.total += amount
		entry.groups[group] += amount
	}
	addDirect := func(person PersonID, currency Currency, amount int64) {
		if amount == 0 {
			return
		}
		entry := get(person, currency)
		entry.total += amount
		entry.direct += amount
	}
	groupIDs := make([]GroupID, 0, len(groupEntries))
	for groupID := range groupEntries {
		groupIDs = append(groupIDs, groupID)
	}
	slices.Sort(groupIDs)
	for _, groupID := range groupIDs {
		for _, debt := range GroupDebts(groupEntries[groupID], groupSimplify[groupID]) {
			switch {
			case debt.From == me:
				addGroup(debt.To, debt.Currency, groupID, -debt.AmountMinor)
			case debt.To == me:
				addGroup(debt.From, debt.Currency, groupID, debt.AmountMinor)
			}
		}
	}
	var directEdges []Debt
	for _, entry := range direct {
		directEdges = append(directEdges, PairwiseEdges(entry)...)
	}
	for _, debt := range NetDebts(directEdges) {
		switch {
		case debt.From == me:
			addDirect(debt.To, debt.Currency, -debt.AmountMinor)
		case debt.To == me:
			addDirect(debt.From, debt.Currency, debt.AmountMinor)
		}
	}
	var result []FriendBalance
	for k, entry := range balances {
		if k.person == me {
			continue
		}
		var groups []GroupBalance
		for groupID, amount := range entry.groups {
			if amount == 0 {
				continue
			}
			groups = append(groups, GroupBalance{GroupID: groupID, AmountMinor: amount})
		}
		slices.SortFunc(groups, func(a, b GroupBalance) int {
			return strings.Compare(string(a.GroupID), string(b.GroupID))
		})
		if entry.total == 0 && entry.direct == 0 && len(groups) == 0 {
			continue
		}
		result = append(result, FriendBalance{
			PersonID:    k.person,
			Currency:    k.currency,
			TotalMinor:  entry.total,
			Groups:      groups,
			DirectMinor: entry.direct,
		})
	}
	slices.SortFunc(result, func(a, b FriendBalance) int {
		if c := cmp.Compare(string(a.PersonID), string(b.PersonID)); c != 0 {
			return c
		}
		return strings.Compare(string(a.Currency), string(b.Currency))
	})
	return result
}

func compareDebts(a, b Debt) int {
	if c := strings.Compare(string(a.Currency), string(b.Currency)); c != 0 {
		return c
	}
	if c := strings.Compare(string(a.From), string(b.From)); c != 0 {
		return c
	}
	if c := strings.Compare(string(a.To), string(b.To)); c != 0 {
		return c
	}
	return cmp.Compare(a.AmountMinor, b.AmountMinor)
}
