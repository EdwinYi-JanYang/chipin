package balances

import (
	persontransport "github.com/pl3lee/chipin/api/internal/api/persontransport"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	balanceservice "github.com/pl3lee/chipin/api/internal/service/balance"
)

// MoneyBody is the Money shape { currency, amount_minor }.
type MoneyBody struct {
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
}

// CurrencyTotalBody is one currency's owed and owing totals.
type CurrencyTotalBody struct {
	Currency      string `json:"currency"`
	OwedToMeMinor int64  `json:"owed_to_me_minor"`
	IOweMinor     int64  `json:"i_owe_minor"`
	NetMinor      int64  `json:"net_minor"`
}

// ConvertedTotalBody is the overall position in the person's default currency.
type ConvertedTotalBody struct {
	Currency      string `json:"currency"`
	OwedToMeMinor int64  `json:"owed_to_me_minor"`
	IOweMinor     int64  `json:"i_owe_minor"`
	NetMinor      int64  `json:"net_minor"`
	RatesDate     string `json:"rates_date"`
}

// FriendBalanceBody is one person's balance with me, per currency.
type FriendBalanceBody struct {
	Person   persontransport.Person `json:"person"`
	Balances []MoneyBody            `json:"balances"`
}

// GroupBalanceBody is my balance in one group, per currency.
type GroupBalanceBody struct {
	GroupID  string      `json:"group_id"`
	Balances []MoneyBody `json:"balances"`
}

// BalancesResponseBody is the dashboard's balance summary.
type BalancesResponseBody struct {
	Totals    []CurrencyTotalBody `json:"totals"`
	Converted *ConvertedTotalBody `json:"converted"`
	Friends   []FriendBalanceBody `json:"friends"`
	Groups    []GroupBalanceBody  `json:"groups"`
}

// MemberBalancesBody is one group member's net position.
type MemberBalancesBody struct {
	Person   persontransport.Person `json:"person"`
	Balances []MoneyBody            `json:"balances"`
}

// DebtBody is a directed amount one person owes another.
type DebtBody struct {
	From        persontransport.Person `json:"from"`
	To          persontransport.Person `json:"to"`
	Currency    string                 `json:"currency"`
	AmountMinor int64                  `json:"amount_minor"`
}

// GroupBalancesResponseBody is one group's balances view.
type GroupBalancesResponseBody struct {
	Members    []MemberBalancesBody `json:"members"`
	Debts      []DebtBody           `json:"debts"`
	Simplified bool                 `json:"simplified"`
}

// GroupBalanceLineBody is the part of a friend balance one group produced.
type GroupBalanceLineBody struct {
	GroupID   string      `json:"group_id"`
	GroupName string      `json:"group_name"`
	Balances  []MoneyBody `json:"balances"`
}

// FriendBalanceResponseBody explains a friend balance by group and direct entries.
type FriendBalanceResponseBody struct {
	Person   persontransport.Person `json:"person"`
	Balances []MoneyBody            `json:"balances"`
	Groups   []GroupBalanceLineBody `json:"groups"`
	Direct   []MoneyBody            `json:"direct"`
}

// SuggestionBody is one debt I can record a payment for.
type SuggestionBody struct {
	From        persontransport.Person `json:"from"`
	To          persontransport.Person `json:"to"`
	Currency    string                 `json:"currency"`
	AmountMinor int64                  `json:"amount_minor"`
	GroupID     *string                `json:"group_id"`
}

// SettleUpResponseBody lists the debts I can settle.
type SettleUpResponseBody struct {
	Suggestions []SuggestionBody `json:"suggestions"`
}

func newMoneyBalances(balances []money.Money) []MoneyBody {
	bodies := make([]MoneyBody, 0, len(balances))
	for _, balance := range balances {
		bodies = append(bodies, MoneyBody{Currency: balance.Currency.String(), AmountMinor: balance.AmountMinor})
	}
	return bodies
}

func newBalancesResponseBody(output balanceservice.BalancesOutput) BalancesResponseBody {
	totals := make([]CurrencyTotalBody, 0, len(output.Totals))
	for _, total := range output.Totals {
		totals = append(totals, CurrencyTotalBody{
			Currency:      total.Currency.String(),
			OwedToMeMinor: total.OwedToMeMinor,
			IOweMinor:     total.IOweMinor,
			NetMinor:      total.NetMinor,
		})
	}

	var converted *ConvertedTotalBody
	if output.Converted != nil {
		converted = &ConvertedTotalBody{
			Currency:      output.Converted.Currency.String(),
			OwedToMeMinor: output.Converted.OwedToMeMinor,
			IOweMinor:     output.Converted.IOweMinor,
			NetMinor:      output.Converted.NetMinor,
			RatesDate:     output.Converted.RatesDate,
		}
	}

	friends := make([]FriendBalanceBody, 0, len(output.Friends))
	for _, friend := range output.Friends {
		friends = append(friends, FriendBalanceBody{
			Person:   persontransport.New(friend.Person),
			Balances: newMoneyBalances(friend.Balances),
		})
	}

	groups := make([]GroupBalanceBody, 0, len(output.Groups))
	for _, group := range output.Groups {
		groups = append(groups, GroupBalanceBody{
			GroupID:  group.GroupID.String(),
			Balances: newMoneyBalances(group.Balances),
		})
	}

	return BalancesResponseBody{
		Totals:    totals,
		Converted: converted,
		Friends:   friends,
		Groups:    groups,
	}
}

func newGroupBalancesResponseBody(output balanceservice.GroupBalancesOutput) GroupBalancesResponseBody {
	members := make([]MemberBalancesBody, 0, len(output.Members))
	for _, member := range output.Members {
		members = append(members, MemberBalancesBody{
			Person:   persontransport.New(member.Person),
			Balances: newMoneyBalances(member.Balances),
		})
	}
	debts := make([]DebtBody, 0, len(output.Debts))
	for _, debt := range output.Debts {
		debts = append(debts, DebtBody{
			From:        persontransport.New(debt.From),
			To:          persontransport.New(debt.To),
			Currency:    debt.Currency.String(),
			AmountMinor: debt.AmountMinor,
		})
	}

	return GroupBalancesResponseBody{Members: members, Debts: debts, Simplified: output.Simplified}
}

func newFriendBalanceResponseBody(output balanceservice.FriendBalanceOutput) FriendBalanceResponseBody {
	groups := make([]GroupBalanceLineBody, 0, len(output.Groups))
	for _, group := range output.Groups {
		groups = append(groups, GroupBalanceLineBody{
			GroupID:   group.GroupID.String(),
			GroupName: group.GroupName,
			Balances:  newMoneyBalances(group.Balances),
		})
	}

	return FriendBalanceResponseBody{
		Person:   persontransport.New(output.Person),
		Balances: newMoneyBalances(output.Balances),
		Groups:   groups,
		Direct:   newMoneyBalances(output.Direct),
	}
}

func newSettleUpResponseBody(output balanceservice.SettleUpOutput) SettleUpResponseBody {
	suggestions := make([]SuggestionBody, 0, len(output.Suggestions))
	for _, suggestion := range output.Suggestions {
		var groupID *string
		if suggestion.GroupID != nil {
			formatted := suggestion.GroupID.String()
			groupID = &formatted
		}
		suggestions = append(suggestions, SuggestionBody{
			From:        persontransport.New(suggestion.From),
			To:          persontransport.New(suggestion.To),
			Currency:    suggestion.Currency.String(),
			AmountMinor: suggestion.AmountMinor,
			GroupID:     groupID,
		})
	}

	return SettleUpResponseBody{Suggestions: suggestions}
}
