package mcp

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	domaincategory "github.com/pl3lee/chipin/api/internal/domain/category"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	expenseservice "github.com/pl3lee/chipin/api/internal/service/expense"
)

// ExpenseWriteResult is the structured result of add_expense and update_expense:
// the saved expense, or the computed shares of a dry run.
type ExpenseWriteResult struct {
	DryRun   bool         `json:"dry_run"`
	Expense  *ExpenseView `json:"expense"`
	Shares   []ShareView  `json:"shares"`
	Total    string       `json:"total"`
	Currency string       `json:"currency"`
}

// ListExpensesResult is one page of expenses.
type ListExpensesResult struct {
	Expenses   []ExpenseView `json:"expenses"`
	NextCursor *string       `json:"next_cursor"`
}

// ExpenseResult is one expense a write returned.
type ExpenseResult struct {
	Expense ExpenseView `json:"expense"`
}

// AddCommentResult is the comment that was added.
type AddCommentResult struct {
	ExpenseID string      `json:"expense_id"`
	Comment   CommentView `json:"comment"`
}

type getExpenseArgs struct {
	ExpenseID string `json:"expense_id" jsonschema:"The expense id, as returned by list_expenses or add_expense."`
}

type deleteExpenseArgs struct {
	ExpenseID string `json:"expense_id" jsonschema:"The expense id, as returned by list_expenses or add_expense."`
}

type addCommentArgs struct {
	ExpenseID string `json:"expense_id" jsonschema:"The expense id, as returned by list_expenses or add_expense."`
	Body      string `json:"body" jsonschema:"The comment, 1 to 2000 characters."`
}

type listExpensesArgs struct {
	Group          string `json:"group,omitempty" jsonschema:"Only expenses of this group, by id or exact name."`
	Person         string `json:"person,omitempty" jsonschema:"Only expenses that involve both you and this person, by id, exact name, email, or me."`
	Query          string `json:"query,omitempty" jsonschema:"Match the description or notes, case-insensitive."`
	Category       string `json:"category,omitempty" jsonschema:"Only this category, by id or label."`
	Kind           string `json:"kind,omitempty" jsonschema:"expense or payment. Omit for both."`
	DateFrom       string `json:"date_from,omitempty" jsonschema:"The earliest date, YYYY-MM-DD."`
	DateTo         string `json:"date_to,omitempty" jsonschema:"The latest date, YYYY-MM-DD."`
	IncludeDeleted bool   `json:"include_deleted,omitempty" jsonschema:"Include deleted expenses. Defaults to false."`
	Limit          int    `json:"limit,omitempty" jsonschema:"How many expenses to return, 1 to 100. Defaults to 25."`
	Cursor         string `json:"cursor,omitempty" jsonschema:"The next_cursor of a previous list_expenses result, to read the following page."`
}

func (t *toolset) addExpense(ctx context.Context, c *call, in addExpenseArgs) (*sdk.CallToolResult, ExpenseWriteResult, error) {
	input, err := t.buildNewExpense(ctx, c, in)
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}
	if in.DryRun {
		return t.previewExpense(ctx, c, input, false)
	}
	created, err := t.services.Expenses.CreateExpense(ctx, expenseservice.CreateExpenseInput{
		Actor:    c.actor,
		ViaAgent: true,
		Expense:  input,
	})
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}

	return expenseWriteResult(created, c, "Added")
}

func (t *toolset) updateExpense(ctx context.Context, c *call, in updateExpenseArgs) (*sdk.CallToolResult, ExpenseWriteResult, error) {
	input, err := t.buildUpdatedExpense(ctx, c, in)
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}
	expenseID, err := parseExpenseID(in.ExpenseID)
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}
	if in.DryRun {
		return t.previewExpense(ctx, c, input, true)
	}
	updated, err := t.services.Expenses.UpdateExpense(ctx, expenseservice.UpdateExpenseInput{
		Actor:     c.actor,
		ViaAgent:  true,
		ExpenseID: expenseID,
		Expense:   input,
	})
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}

	return expenseWriteResult(updated, c, "Updated")
}

// previewExpense computes the shares of a dry run and reports them without
// saving anything.
func (t *toolset) previewExpense(ctx context.Context, c *call, input domainexpense.Input, update bool) (*sdk.CallToolResult, ExpenseWriteResult, error) {
	validated, err := input.Validated()
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}
	preview, err := t.services.Expenses.PreviewExpense(ctx, expenseservice.PreviewExpenseInput{Expense: validated})
	if err != nil {
		return nil, ExpenseWriteResult{}, err
	}
	shares := make([]ShareView, 0, len(preview.Shares))
	for _, share := range preview.Shares {
		person, ok := c.resolver.knownPerson(share.Person.ID)
		if !ok {
			person = share.Person
		}
		shares = append(shares, ShareView{
			Person: newPersonView(person),
			Owed:   decimalAmount(share.OwedMinor, validated.Currency),
			Value:  share.Value,
		})
	}
	result := ExpenseWriteResult{
		DryRun:   true,
		Shares:   shares,
		Total:    decimalAmount(validated.TotalMinor, validated.Currency),
		Currency: validated.Currency.String(),
	}
	groupName := ""
	if validated.GroupID != uuid.Nil {
		if group, groupErr := c.resolver.group(ctx, validated.GroupID.String()); groupErr == nil {
			groupName = group.Name
		}
	}
	verb := "Would add"
	if update {
		verb = "Would update to"
	}
	text := fmt.Sprintf("%s %s: %s; %s. Nothing was saved.", verb, expensePhrase(validated.Description, validated.TotalMinor, validated.Currency, groupName), payerPhrase(validated.Payers, c.actor.ID), shareViewPhrase(shares, c.actor.ID))

	return sentence(text), result, nil
}

func expenseWriteResult(expense domainexpense.Expense, c *call, verb string) (*sdk.CallToolResult, ExpenseWriteResult, error) {
	view := newExpenseView(expense)
	result := ExpenseWriteResult{
		Expense:  &view,
		Shares:   view.Shares,
		Total:    view.Total,
		Currency: view.Currency,
	}
	text := fmt.Sprintf("%s %s: %s; %s.", verb, expensePhrase(expense.Description, expense.TotalMinor, expense.Currency, expense.GroupName), payerPhrase(expense.Payers, c.actor.ID), sharePhrase(expense.Shares, expense.Currency, c.actor.ID))

	return sentence(text), result, nil
}

func (t *toolset) getExpense(ctx context.Context, c *call, in getExpenseArgs) (*sdk.CallToolResult, ExpenseDetailView, error) {
	expenseID, err := parseExpenseID(in.ExpenseID)
	if err != nil {
		return nil, ExpenseDetailView{}, err
	}
	expense, err := t.services.Expenses.GetExpense(ctx, expenseservice.GetExpenseInput{Actor: c.actor, ExpenseID: expenseID})
	if err != nil {
		return nil, ExpenseDetailView{}, err
	}
	comments, err := t.services.Expenses.ListComments(ctx, expenseservice.ListCommentsInput{Actor: c.actor, ExpenseID: expenseID})
	if err != nil {
		return nil, ExpenseDetailView{}, err
	}
	result := ExpenseDetailView{Expense: newExpenseView(expense), Comments: newCommentsView(comments)}
	text := fmt.Sprintf("%s on %s (%s): %s; %s.", expensePhrase(expense.Description, expense.TotalMinor, expense.Currency, expense.GroupName), expense.Date.Format(time.DateOnly), expense.Category, payerPhrase(expense.Payers, c.actor.ID), sharePhrase(expense.Shares, expense.Currency, c.actor.ID))
	if len(result.Comments) > 0 {
		text += fmt.Sprintf(" %d %s.", len(result.Comments), plural(len(result.Comments), "comment", "comments"))
	}

	return sentence(text), result, nil
}

func (t *toolset) listExpenses(ctx context.Context, c *call, in listExpensesArgs) (*sdk.CallToolResult, ListExpensesResult, error) {
	query, err := t.listQuery(ctx, c, in)
	if err != nil {
		return nil, ListExpensesResult{}, err
	}
	page, err := t.services.Expenses.ListExpenses(ctx, expenseservice.ListExpensesInput{Actor: c.actor, Query: query})
	if err != nil {
		return nil, ListExpensesResult{}, err
	}
	result := ListExpensesResult{Expenses: newExpensesView(page.Expenses)}
	if page.NextCursor != nil {
		encoded, encodeErr := encodeExpenseCursor(*page.NextCursor)
		if encodeErr != nil {
			return nil, ListExpensesResult{}, encodeErr
		}
		result.NextCursor = &encoded
	}
	if len(result.Expenses) == 0 {
		return sentence("No expenses match."), result, nil
	}
	shown := min(3, len(result.Expenses))
	phrases := make([]string, 0, shown)
	for _, expense := range result.Expenses[:shown] {
		phrases = append(phrases, fmt.Sprintf("%q %s %s (%s)", expense.Description, expense.Total, expense.Currency, expense.Date))
	}
	total := strconv.Itoa(len(result.Expenses))
	if result.NextCursor != nil {
		total += "+"
	}

	return sentence(fmt.Sprintf("%s %s: %s.", total, plural(len(result.Expenses), "expense", "expenses"), strings.Join(phrases, ", "))), result, nil
}

func (t *toolset) listQuery(ctx context.Context, c *call, in listExpensesArgs) (domainexpense.ListQuery, error) {
	limit, err := listLimit(in.Limit)
	if err != nil {
		return domainexpense.ListQuery{}, err
	}
	query := domainexpense.ListQuery{ActorUserID: c.actor.ID, IncludeDeleted: in.IncludeDeleted, Limit: limit}
	if trimmed := strings.TrimSpace(in.Group); trimmed != "" {
		group, groupErr := c.resolver.group(ctx, trimmed)
		if groupErr != nil {
			return domainexpense.ListQuery{}, groupErr
		}
		query.GroupID = group.ID
	}
	if trimmed := strings.TrimSpace(in.Person); trimmed != "" {
		person, personErr := c.resolver.person(ctx, trimmed)
		if personErr != nil {
			return domainexpense.ListQuery{}, personErr
		}
		query.PersonID = person.ID
	}
	if trimmed := strings.TrimSpace(in.Category); trimmed != "" {
		entry, categoryErr := category(trimmed)
		if categoryErr != nil {
			return domainexpense.ListQuery{}, categoryErr
		}
		query.Category = domaincategory.ID(entry.ID)
	}
	if trimmed := strings.TrimSpace(in.Kind); trimmed != "" {
		kind, kindErr := domainexpense.ParseKind(trimmed)
		if kindErr != nil {
			return domainexpense.ListQuery{}, fmt.Errorf("kind must be expense or payment")
		}
		query.Kind = kind
	}
	if trimmed := strings.TrimSpace(in.DateFrom); trimmed != "" {
		date, dateErr := time.Parse(time.DateOnly, trimmed)
		if dateErr != nil {
			return domainexpense.ListQuery{}, fmt.Errorf("date_from %q must be a date in YYYY-MM-DD", trimmed)
		}
		query.FromDate = date
	}
	if trimmed := strings.TrimSpace(in.DateTo); trimmed != "" {
		date, dateErr := time.Parse(time.DateOnly, trimmed)
		if dateErr != nil {
			return domainexpense.ListQuery{}, fmt.Errorf("date_to %q must be a date in YYYY-MM-DD", trimmed)
		}
		query.ToDate = date
	}
	if !query.FromDate.IsZero() && !query.ToDate.IsZero() && query.FromDate.After(query.ToDate) {
		return domainexpense.ListQuery{}, fmt.Errorf("date_from must be on or before date_to")
	}
	if trimmed := strings.TrimSpace(in.Cursor); trimmed != "" {
		cursor, cursorErr := decodeExpenseCursor(trimmed)
		if cursorErr != nil {
			return domainexpense.ListQuery{}, cursorErr
		}
		query.Cursor = cursor
	}
	query.Search = strings.TrimSpace(in.Query)

	return query, nil
}

func (t *toolset) deleteExpense(ctx context.Context, c *call, in deleteExpenseArgs) (*sdk.CallToolResult, ExpenseResult, error) {
	expenseID, err := parseExpenseID(in.ExpenseID)
	if err != nil {
		return nil, ExpenseResult{}, err
	}
	deleted, err := t.services.Expenses.DeleteExpense(ctx, expenseservice.DeleteExpenseInput{
		Actor:     c.actor,
		ViaAgent:  true,
		ExpenseID: expenseID,
	})
	if err != nil {
		return nil, ExpenseResult{}, err
	}
	result := ExpenseResult{Expense: newExpenseView(deleted)}

	return sentence(fmt.Sprintf("Deleted %s. Balances no longer count it; restore_expense brings it back.", expensePhrase(deleted.Description, deleted.TotalMinor, deleted.Currency, deleted.GroupName))), result, nil
}

func (t *toolset) restoreExpense(ctx context.Context, c *call, in deleteExpenseArgs) (*sdk.CallToolResult, ExpenseResult, error) {
	expenseID, err := parseExpenseID(in.ExpenseID)
	if err != nil {
		return nil, ExpenseResult{}, err
	}
	restored, err := t.services.Expenses.RestoreExpense(ctx, expenseservice.RestoreExpenseInput{
		Actor:     c.actor,
		ViaAgent:  true,
		ExpenseID: expenseID,
	})
	if err != nil {
		return nil, ExpenseResult{}, err
	}
	result := ExpenseResult{Expense: newExpenseView(restored)}

	return sentence(fmt.Sprintf("Restored %s.", expensePhrase(restored.Description, restored.TotalMinor, restored.Currency, restored.GroupName))), result, nil
}

func (t *toolset) addComment(ctx context.Context, c *call, in addCommentArgs) (*sdk.CallToolResult, AddCommentResult, error) {
	expenseID, err := parseExpenseID(in.ExpenseID)
	if err != nil {
		return nil, AddCommentResult{}, err
	}
	comment, err := t.services.Expenses.AddComment(ctx, expenseservice.AddCommentInput{
		Actor:     c.actor,
		ViaAgent:  true,
		ExpenseID: expenseID,
		Body:      in.Body,
	})
	if err != nil {
		return nil, AddCommentResult{}, err
	}
	expense, err := t.services.Expenses.GetExpense(ctx, expenseservice.GetExpenseInput{Actor: c.actor, ExpenseID: expenseID})
	if err != nil {
		return nil, AddCommentResult{}, err
	}
	result := AddCommentResult{ExpenseID: expenseID.String(), Comment: newCommentView(comment)}

	return sentence(fmt.Sprintf("Commented on \"%s\": \"%s\".", expense.Description, comment.Body)), result, nil
}
