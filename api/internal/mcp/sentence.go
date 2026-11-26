package mcp

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

const you = "you"

// personLabel names a person in a sentence: "you" for the caller.
func personLabel(user domainuser.User, actorID uuid.UUID) string {
	if user.ID == actorID {
		return you
	}
	if strings.TrimSpace(user.Name) == "" {
		return "unknown person"
	}

	return strings.TrimSpace(user.Name)
}

// personViewLabel names a person from a view.
func personViewLabel(person PersonView, actorID uuid.UUID) string {
	if person.ID == actorID.String() {
		return you
	}
	if strings.TrimSpace(person.Name) == "" {
		return "unknown person"
	}

	return strings.TrimSpace(person.Name)
}

// joinLabels renders a list as "a, b and c".
func joinLabels(labels []string) string {
	switch len(labels) {
	case 0:
		return "nobody"
	case 1:
		return labels[0]
	case 2:
		return labels[0] + " and " + labels[1]
	default:
		return strings.Join(labels[:len(labels)-1], ", ") + " and " + labels[len(labels)-1]
	}
}

// groupPhrase names the group of an expense in a sentence, or nothing for a
// direct expense.
func groupPhrase(groupName string) string {
	trimmed := strings.TrimSpace(groupName)
	if trimmed == "" {
		return ""
	}

	return " in " + trimmed
}

// payerPhrase describes who paid an expense: "you paid" or "Sam Chen paid".
func payerPhrase(payers []domainexpense.Payer, actorID uuid.UUID) string {
	if len(payers) == 0 {
		return "nobody paid"
	}
	if len(payers) == 1 {
		return personLabel(payers[0].Person, actorID) + " paid"
	}
	labels := make([]string, 0, len(payers))
	for _, payer := range payers {
		labels = append(labels, personLabel(payer.Person, actorID))
	}

	return joinLabels(labels) + " paid"
}

// sharePhrase lists what each person's share costs: "28.07 each" or "shares:
// you 28.06, Sam Chen 28.07". A share is not a debt, because the payers may be
// owed money themselves.
func sharePhrase(shares []domainexpense.Share, currency money.Currency, actorID uuid.UUID) string {
	labels := make([]string, 0, len(shares))
	common := ""
	equal := len(shares) > 1
	for i, share := range shares {
		amount := decimalAmount(share.OwedMinor, currency)
		if i == 0 {
			common = amount
		}
		if amount != common {
			equal = false
		}
		labels = append(labels, personLabel(share.Person, actorID)+" "+amount)
	}

	return composeShares(labels, common, equal)
}

// shareViewPhrase lists the computed shares of a dry run the way sharePhrase
// lists stored ones.
func shareViewPhrase(shares []ShareView, actorID uuid.UUID) string {
	labels := make([]string, 0, len(shares))
	common := ""
	equal := len(shares) > 1
	for i, share := range shares {
		if i == 0 {
			common = share.Owed
		}
		if share.Owed != common {
			equal = false
		}
		labels = append(labels, personViewLabel(share.Person, actorID)+" "+share.Owed)
	}

	return composeShares(labels, common, equal)
}

// composeShares says "15.00 each" for an even split and lists the shares
// otherwise.
func composeShares(labels []string, common string, equal bool) string {
	switch {
	case len(labels) == 0:
		return "nobody owes anything"
	case equal:
		return common + " each"
	default:
		return "shares: " + strings.Join(labels, ", ")
	}
}

// expensePhrase describes an expense in one clause: description, total, currency
// and group.
func expensePhrase(description string, totalMinor int64, currency money.Currency, groupName string) string {
	return `"` + description + `" ` + moneyAmount(totalMinor, currency) + groupPhrase(groupName)
}

// groupPhraseOf describes a group with its kind, currency and member count.
func groupPhraseOf(group domaingroup.Group) string {
	label := group.Name + " (" + string(group.Kind) + ", " + group.DefaultCurrency.String() + ", " + memberCount(len(group.Members)) + ")"
	if group.IsArchived() {
		label += ", archived"
	}

	return label
}

func memberCount(count int) string {
	if count == 1 {
		return "1 member"
	}

	return strconv.Itoa(count) + " members"
}

// plural picks the singular or plural word for a count.
func plural(count int, singular, pluralForm string) string {
	if count == 1 {
		return singular
	}

	return pluralForm
}
