// Package mcp implements the ChipIn MCP server: the tool catalogue agents use
// to operate ChipIn, the reference resolution behind the names and ids the
// tools accept, and the decimal amount conversion at the MCP edge.
package mcp

import (
	"context"

	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	activityservice "github.com/pl3lee/chipin/api/internal/service/activity"
	balanceservice "github.com/pl3lee/chipin/api/internal/service/balance"
	expenseservice "github.com/pl3lee/chipin/api/internal/service/expense"
	groupservice "github.com/pl3lee/chipin/api/internal/service/group"
	peopleservice "github.com/pl3lee/chipin/api/internal/service/people"
)

// PeopleService is the people and friends read and write the tools need.
type PeopleService interface {
	ListFriends(ctx context.Context, input peopleservice.ListFriendsInput) (peopleservice.ListFriendsOutput, error)
	AddFriend(ctx context.Context, input peopleservice.AddFriendInput) (peopleservice.AddFriendOutput, error)
}

// GroupService is the group read and write the tools need.
type GroupService interface {
	ListGroups(ctx context.Context, input groupservice.ListGroupsInput) (groupservice.ListGroupsOutput, error)
	GetGroup(ctx context.Context, input groupservice.GetGroupInput) (groupservice.GetGroupOutput, error)
	CreateGroup(ctx context.Context, input groupservice.CreateGroupInput) (groupservice.CreateGroupOutput, error)
	AddMember(ctx context.Context, input groupservice.AddMemberInput) (groupservice.AddMemberOutput, error)
}

// BalanceService answers who owes whom.
type BalanceService interface {
	GetBalances(ctx context.Context, input balanceservice.BalancesInput) (balanceservice.BalancesOutput, error)
	GetGroupBalances(ctx context.Context, input balanceservice.GroupBalancesInput) (balanceservice.GroupBalancesOutput, error)
	GetFriendBalance(ctx context.Context, input balanceservice.FriendBalanceInput) (balanceservice.FriendBalanceOutput, error)
	GetSettleUp(ctx context.Context, input balanceservice.SettleUpInput) (balanceservice.SettleUpOutput, error)
}

// ExpenseService is the expense read and write the tools need.
type ExpenseService interface {
	CreateExpense(ctx context.Context, input expenseservice.CreateExpenseInput) (domainexpense.Expense, error)
	UpdateExpense(ctx context.Context, input expenseservice.UpdateExpenseInput) (domainexpense.Expense, error)
	GetExpense(ctx context.Context, input expenseservice.GetExpenseInput) (domainexpense.Expense, error)
	ListExpenses(ctx context.Context, input expenseservice.ListExpensesInput) (domainexpense.Page, error)
	DeleteExpense(ctx context.Context, input expenseservice.DeleteExpenseInput) (domainexpense.Expense, error)
	RestoreExpense(ctx context.Context, input expenseservice.RestoreExpenseInput) (domainexpense.Expense, error)
	PreviewExpense(ctx context.Context, input expenseservice.PreviewExpenseInput) (expenseservice.PreviewExpenseOutput, error)
	ListComments(ctx context.Context, input expenseservice.ListCommentsInput) ([]domainexpense.Comment, error)
	AddComment(ctx context.Context, input expenseservice.AddCommentInput) (domainexpense.Comment, error)
}

// PaymentService records money one person sent another.
type PaymentService interface {
	CreatePayment(ctx context.Context, input expenseservice.CreatePaymentInput) (domainexpense.Expense, error)
}

// ActivityService is the activity feed the tools read.
type ActivityService interface {
	List(ctx context.Context, input activityservice.ListInput) (activityservice.ListOutput, error)
}

// Services are the services every tool calls. Tools never go through HTTP.
type Services struct {
	People   PeopleService
	Groups   GroupService
	Balances BalanceService
	Expenses ExpenseService
	Payments PaymentService
	Activity ActivityService
}
