package mcp

import (
	"strings"
	"time"

	"github.com/google/uuid"
	domainactivity "github.com/pl3lee/chipin/api/internal/domain/activity"
	domaincategory "github.com/pl3lee/chipin/api/internal/domain/category"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	balanceservice "github.com/pl3lee/chipin/api/internal/service/balance"
)

// PersonView is a person as MCP names them.
type PersonView struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Email         *string `json:"email"`
	IsPlaceholder bool    `json:"is_placeholder"`
}

// MoneyView is one signed amount in one currency, as a decimal string.
type MoneyView struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

// GroupMemberView is one current group member and their default split weight.
type GroupMemberView struct {
	PersonView
	DefaultWeight *int32 `json:"default_weight"`
}

// GroupView is a group with its current members.
type GroupView struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Kind            string            `json:"kind"`
	DefaultCurrency string            `json:"default_currency"`
	SimplifyDebts   bool              `json:"simplify_debts"`
	Archived        bool              `json:"archived"`
	CreatedAt       string            `json:"created_at"`
	Members         []GroupMemberView `json:"members"`
}

// GroupRefView identifies a group without its members.
type GroupRefView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PayerView is one person who paid part of an expense.
type PayerView struct {
	Person PersonView `json:"person"`
	Amount string     `json:"amount"`
}

// ShareView is one person's computed part of an expense.
type ShareView struct {
	Person PersonView `json:"person"`
	Owed   string     `json:"owed"`
	Value  string     `json:"value,omitempty"`
}

// ItemView is one itemized line and the people it is assigned to.
type ItemView struct {
	ID     string       `json:"id,omitempty"`
	Name   string       `json:"name"`
	Amount string       `json:"amount"`
	People []PersonView `json:"people"`
}

// ExpenseView is an expense or payment as MCP returns it. Amounts are decimal
// strings in the expense currency.
type ExpenseView struct {
	ID           string      `json:"id"`
	Kind         string      `json:"kind"`
	GroupID      *string     `json:"group_id"`
	GroupName    string      `json:"group_name"`
	Description  string      `json:"description"`
	Category     string      `json:"category"`
	Currency     string      `json:"currency"`
	Total        string      `json:"total"`
	Date         string      `json:"date"`
	Notes        string      `json:"notes"`
	SplitMethod  string      `json:"split_method"`
	Extras       string      `json:"extras"`
	Payers       []PayerView `json:"payers"`
	Shares       []ShareView `json:"shares"`
	Items        []ItemView  `json:"items"`
	Repeat       string      `json:"repeat"`
	CommentCount int         `json:"comment_count"`
	MyEffect     string      `json:"my_effect"`
	CreatedBy    PersonView  `json:"created_by"`
	UpdatedBy    PersonView  `json:"updated_by"`
	CreatedAt    string      `json:"created_at"`
	UpdatedAt    string      `json:"updated_at"`
	DeletedAt    *string     `json:"deleted_at"`
}

// CommentView is one comment on an expense.
type CommentView struct {
	ID        string     `json:"id"`
	Author    PersonView `json:"author"`
	Body      string     `json:"body"`
	CreatedAt string     `json:"created_at"`
}

// ExpenseDetailView is one expense with its comment thread.
type ExpenseDetailView struct {
	Expense  ExpenseView   `json:"expense"`
	Comments []CommentView `json:"comments"`
}

// ActivityView is one activity feed entry.
type ActivityView struct {
	ID        string              `json:"id"`
	Kind      string              `json:"kind"`
	Actor     *PersonView         `json:"actor"`
	ViaAgent  bool                `json:"via_agent"`
	GroupID   *string             `json:"group_id"`
	GroupName string              `json:"group_name"`
	ExpenseID *string             `json:"expense_id"`
	Payload   ActivityPayloadView `json:"payload"`
	MyEffect  string              `json:"my_effect"`
	CreatedAt string              `json:"created_at"`
	Read      bool                `json:"read"`
}

// ActivityPayloadView is the typed body of an activity.
type ActivityPayloadView struct {
	ExpenseDescription string      `json:"expense_description,omitempty"`
	Total              string      `json:"total,omitempty"`
	Currency           string      `json:"currency,omitempty"`
	ChangedFields      []string    `json:"changed_fields,omitempty"`
	CommentBody        string      `json:"comment_body,omitempty"`
	SubjectPerson      *PersonView `json:"subject_person,omitempty"`
}

// CategoryView is one entry of the fixed category list.
type CategoryView struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Section      string `json:"section"`
	SectionLabel string `json:"section_label"`
	Icon         string `json:"icon"`
}

// CurrencyTotalView is one currency's owed and owing totals.
type CurrencyTotalView struct {
	Currency string `json:"currency"`
	OwedToMe string `json:"owed_to_me"`
	IOwe     string `json:"i_owe"`
	Net      string `json:"net"`
}

// ConvertedTotalView is the overall position converted into one currency.
type ConvertedTotalView struct {
	Currency  string `json:"currency"`
	OwedToMe  string `json:"owed_to_me"`
	IOwe      string `json:"i_owe"`
	Net       string `json:"net"`
	RatesDate string `json:"rates_date"`
}

// FriendBalanceView is one friend's balance with me, per currency.
type FriendBalanceView struct {
	Person   PersonView  `json:"person"`
	Balances []MoneyView `json:"balances"`
}

// GroupBalanceView is my balance in one group, per currency.
type GroupBalanceView struct {
	GroupID  string      `json:"group_id"`
	Balances []MoneyView `json:"balances"`
}

// BalancesView is the balance dashboard.
type BalancesView struct {
	Totals    []CurrencyTotalView `json:"totals"`
	Converted *ConvertedTotalView `json:"converted"`
	Friends   []FriendBalanceView `json:"friends"`
	Groups    []GroupBalanceView  `json:"groups"`
}

// MemberBalanceView is one group member's net position.
type MemberBalanceView struct {
	Person   PersonView  `json:"person"`
	Balances []MoneyView `json:"balances"`
}

// DebtView is a directed amount one person owes another.
type DebtView struct {
	From     PersonView `json:"from"`
	To       PersonView `json:"to"`
	Currency string     `json:"currency"`
	Amount   string     `json:"amount"`
}

// GroupBalancesView is one group's member positions and debts.
type GroupBalancesView struct {
	GroupID    string              `json:"group_id"`
	GroupName  string              `json:"group_name"`
	Currency   string              `json:"currency"`
	Simplified bool                `json:"simplified"`
	Members    []MemberBalanceView `json:"members"`
	Debts      []DebtView          `json:"debts"`
}

// GroupBalanceLineView is the part of a friend balance one group produced.
type GroupBalanceLineView struct {
	GroupID   string      `json:"group_id"`
	GroupName string      `json:"group_name"`
	Balances  []MoneyView `json:"balances"`
}

// FriendBalanceDetailView explains my balance with one friend.
type FriendBalanceDetailView struct {
	Person   PersonView             `json:"person"`
	Balances []MoneyView            `json:"balances"`
	Groups   []GroupBalanceLineView `json:"groups"`
	Direct   []MoneyView            `json:"direct"`
}

// SuggestionView is one debt I can record a payment for.
type SuggestionView struct {
	From     PersonView `json:"from"`
	To       PersonView `json:"to"`
	Currency string     `json:"currency"`
	Amount   string     `json:"amount"`
	GroupID  *string    `json:"group_id"`
}

// SettleUpView lists the debts I can settle.
type SettleUpView struct {
	Suggestions []SuggestionView `json:"suggestions"`
}

func newPersonView(user domainuser.User) PersonView {
	view := PersonView{
		ID:            user.ID.String(),
		Name:          user.Name,
		IsPlaceholder: user.IsPlaceholder(),
	}
	if trimmed := strings.TrimSpace(user.Email); trimmed != "" {
		view.Email = &trimmed
	}

	return view
}

func newOptionalPersonView(user domainuser.User) *PersonView {
	if user.ID == uuid.Nil {
		return nil
	}
	view := newPersonView(user)

	return &view
}

func newGroupView(group domaingroup.Group) GroupView {
	members := make([]GroupMemberView, 0, len(group.Members))
	for _, member := range group.Members {
		members = append(members, GroupMemberView{
			PersonView:    newPersonView(member.User),
			DefaultWeight: member.DefaultWeight,
		})
	}

	return GroupView{
		ID:              group.ID.String(),
		Name:            group.Name,
		Kind:            string(group.Kind),
		DefaultCurrency: group.DefaultCurrency.String(),
		SimplifyDebts:   group.SimplifyDebts,
		Archived:        group.IsArchived(),
		CreatedAt:       formatTimestamp(group.CreatedAt),
		Members:         members,
	}
}

func newGroupMemberView(member domaingroup.Member) GroupMemberView {
	return GroupMemberView{
		PersonView:    newPersonView(member.User),
		DefaultWeight: member.DefaultWeight,
	}
}

func newGroupRefView(group domaingroup.Group) GroupRefView {
	return GroupRefView{ID: group.ID.String(), Name: group.Name}
}

func newExpenseView(expense domainexpense.Expense) ExpenseView {
	view := ExpenseView{
		ID:           expense.ID.String(),
		Kind:         string(expense.Kind),
		GroupID:      optionalUUIDString(expense.GroupID),
		GroupName:    expense.GroupName,
		Description:  expense.Description,
		Category:     string(expense.Category),
		Currency:     expense.Currency.String(),
		Total:        decimalAmount(expense.TotalMinor, expense.Currency),
		Date:         expense.Date.Format(time.DateOnly),
		Notes:        expense.Notes,
		SplitMethod:  string(expense.SplitMethod),
		Extras:       decimalAmount(expense.ExtrasMinor, expense.Currency),
		Payers:       make([]PayerView, 0, len(expense.Payers)),
		Shares:       make([]ShareView, 0, len(expense.Shares)),
		Items:        make([]ItemView, 0, len(expense.Items)),
		Repeat:       string(expense.Repeat),
		CommentCount: expense.CommentCount,
		MyEffect:     decimalAmount(expense.MyEffectMinor, expense.Currency),
		CreatedBy:    newPersonView(expense.CreatedBy),
		UpdatedBy:    newPersonView(expense.UpdatedBy),
		CreatedAt:    formatTimestamp(expense.CreatedAt),
		UpdatedAt:    formatTimestamp(expense.UpdatedAt),
		DeletedAt:    optionalTimestamp(expense.DeletedAt),
	}
	for _, payer := range expense.Payers {
		view.Payers = append(view.Payers, PayerView{
			Person: newPersonView(payer.Person),
			Amount: decimalAmount(payer.PaidMinor, expense.Currency),
		})
	}
	for _, share := range expense.Shares {
		view.Shares = append(view.Shares, ShareView{
			Person: newPersonView(share.Person),
			Owed:   decimalAmount(share.OwedMinor, expense.Currency),
			Value:  share.Value,
		})
	}
	for _, item := range expense.Items {
		people := make([]PersonView, 0, len(item.People))
		for _, person := range item.People {
			people = append(people, newPersonView(person))
		}
		id := ""
		if item.ID != uuid.Nil {
			id = item.ID.String()
		}
		view.Items = append(view.Items, ItemView{
			ID:     id,
			Name:   item.Name,
			Amount: decimalAmount(item.AmountMinor, expense.Currency),
			People: people,
		})
	}

	return view
}

func newExpensesView(expenses []domainexpense.Expense) []ExpenseView {
	out := make([]ExpenseView, 0, len(expenses))
	for _, expense := range expenses {
		out = append(out, newExpenseView(expense))
	}

	return out
}

func newCommentView(comment domainexpense.Comment) CommentView {
	return CommentView{
		ID:        comment.ID.String(),
		Author:    newPersonView(comment.Author),
		Body:      comment.Body,
		CreatedAt: formatTimestamp(comment.CreatedAt),
	}
}

func newCommentsView(comments []domainexpense.Comment) []CommentView {
	out := make([]CommentView, 0, len(comments))
	for _, comment := range comments {
		out = append(out, newCommentView(comment))
	}

	return out
}

func newActivityView(item domainactivity.FeedItem) ActivityView {
	view := ActivityView{
		ID:        item.ID.String(),
		Kind:      string(item.Kind),
		Actor:     newOptionalPersonView(item.Actor),
		ViaAgent:  item.ViaAgent,
		GroupID:   optionalUUIDString(item.GroupID),
		GroupName: item.GroupName,
		ExpenseID: optionalUUIDString(item.ExpenseID),
		Payload:   newActivityPayloadView(item.Payload, item.SubjectPerson),
		MyEffect:  decimalAmount(item.MyEffectMinor, money.Currency(item.Payload.Currency)),
		CreatedAt: formatTimestamp(item.CreatedAt),
		Read:      item.Read,
	}

	return view
}

func newActivityPayloadView(payload domainactivity.Payload, subject *domainuser.User) ActivityPayloadView {
	view := ActivityPayloadView{
		ExpenseDescription: payload.ExpenseDescription,
		Currency:           payload.Currency,
		ChangedFields:      payload.ChangedFields,
		CommentBody:        payload.CommentBody,
		SubjectPerson:      newOptionalPersonView(derefUser(subject)),
	}
	if payload.TotalMinor != nil {
		view.Total = decimalAmount(*payload.TotalMinor, money.Currency(payload.Currency))
	}

	return view
}

func newCategoryView(entry domaincategory.Category) CategoryView {
	return CategoryView{
		ID:           string(entry.ID),
		Label:        entry.Label,
		Section:      string(entry.Section),
		SectionLabel: entry.SectionLabel,
		Icon:         entry.Icon,
	}
}

func newCategoriesView(entries []domaincategory.Category) []CategoryView {
	out := make([]CategoryView, 0, len(entries))
	for _, entry := range entries {
		out = append(out, newCategoryView(entry))
	}

	return out
}

func newMoneyViews(amounts []money.Money) []MoneyView {
	out := make([]MoneyView, 0, len(amounts))
	for _, amount := range amounts {
		out = append(out, MoneyView{
			Currency: amount.Currency.String(),
			Amount:   decimalAmount(amount.AmountMinor, amount.Currency),
		})
	}

	return out
}

func newBalancesView(result balanceservice.BalancesOutput) BalancesView {
	view := BalancesView{
		Totals:  make([]CurrencyTotalView, 0, len(result.Totals)),
		Friends: make([]FriendBalanceView, 0, len(result.Friends)),
		Groups:  make([]GroupBalanceView, 0, len(result.Groups)),
	}
	for _, total := range result.Totals {
		view.Totals = append(view.Totals, CurrencyTotalView{
			Currency: total.Currency.String(),
			OwedToMe: decimalAmount(total.OwedToMeMinor, total.Currency),
			IOwe:     decimalAmount(total.IOweMinor, total.Currency),
			Net:      decimalAmount(total.NetMinor, total.Currency),
		})
	}
	if result.Converted != nil {
		view.Converted = &ConvertedTotalView{
			Currency:  result.Converted.Currency.String(),
			OwedToMe:  decimalAmount(result.Converted.OwedToMeMinor, result.Converted.Currency),
			IOwe:      decimalAmount(result.Converted.IOweMinor, result.Converted.Currency),
			Net:       decimalAmount(result.Converted.NetMinor, result.Converted.Currency),
			RatesDate: result.Converted.RatesDate,
		}
	}
	for _, friend := range result.Friends {
		view.Friends = append(view.Friends, FriendBalanceView{
			Person:   newPersonView(friend.Person),
			Balances: newMoneyViews(friend.Balances),
		})
	}
	for _, group := range result.Groups {
		view.Groups = append(view.Groups, GroupBalanceView{
			GroupID:  group.GroupID.String(),
			Balances: newMoneyViews(group.Balances),
		})
	}

	return view
}

func newGroupBalancesView(result balanceservice.GroupBalancesOutput, groupID, groupName string) GroupBalancesView {
	view := GroupBalancesView{
		GroupID:    groupID,
		GroupName:  groupName,
		Simplified: result.Simplified,
		Members:    make([]MemberBalanceView, 0, len(result.Members)),
		Debts:      make([]DebtView, 0, len(result.Debts)),
	}
	for _, member := range result.Members {
		view.Members = append(view.Members, MemberBalanceView{
			Person:   newPersonView(member.Person),
			Balances: newMoneyViews(member.Balances),
		})
	}
	for _, debt := range result.Debts {
		view.Debts = append(view.Debts, DebtView{
			From:     newPersonView(debt.From),
			To:       newPersonView(debt.To),
			Currency: debt.Currency.String(),
			Amount:   decimalAmount(debt.AmountMinor, debt.Currency),
		})
	}

	return view
}

func newFriendBalanceDetailView(result balanceservice.FriendBalanceOutput) FriendBalanceDetailView {
	view := FriendBalanceDetailView{
		Person:   newPersonView(result.Person),
		Balances: newMoneyViews(result.Balances),
		Groups:   make([]GroupBalanceLineView, 0, len(result.Groups)),
		Direct:   newMoneyViews(result.Direct),
	}
	for _, group := range result.Groups {
		view.Groups = append(view.Groups, GroupBalanceLineView{
			GroupID:   group.GroupID.String(),
			GroupName: group.GroupName,
			Balances:  newMoneyViews(group.Balances),
		})
	}

	return view
}

func newSettleUpView(result balanceservice.SettleUpOutput) SettleUpView {
	view := SettleUpView{Suggestions: make([]SuggestionView, 0, len(result.Suggestions))}
	for _, suggestion := range result.Suggestions {
		item := SuggestionView{
			From:     newPersonView(suggestion.From),
			To:       newPersonView(suggestion.To),
			Currency: suggestion.Currency.String(),
			Amount:   decimalAmount(suggestion.AmountMinor, suggestion.Currency),
		}
		if suggestion.GroupID != nil {
			groupID := suggestion.GroupID.String()
			item.GroupID = &groupID
		}
		view.Suggestions = append(view.Suggestions, item)
	}

	return view
}

func optionalUUIDString(value uuid.UUID) *string {
	if value == uuid.Nil {
		return nil
	}
	rendered := value.String()

	return &rendered
}

func optionalTimestamp(value time.Time) *string {
	if value.IsZero() {
		return nil
	}
	rendered := formatTimestamp(value)

	return &rendered
}

func formatTimestamp(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.UTC().Format(time.RFC3339)
}

func derefUser(user *domainuser.User) domainuser.User {
	if user == nil {
		return domainuser.User{}
	}

	return *user
}
