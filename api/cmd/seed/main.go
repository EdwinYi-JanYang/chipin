// Command seed fills the local auth bypass user's account with three groups and
// four months of expenses so a fresh development database has something to show.
//
// It writes only through the services, so every row it creates has the same
// activities, members and ledger entries a person clicking through the app
// would produce. It refuses to run a second time: once the dev user has a
// group it exits without writing.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pl3lee/chipin/api/internal/config"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
	domainmoney "github.com/pl3lee/chipin/api/internal/domain/money"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
	receiptstore "github.com/pl3lee/chipin/api/internal/gateway/receiptstore"
	activityrepo "github.com/pl3lee/chipin/api/internal/repository/activity"
	repositorydb "github.com/pl3lee/chipin/api/internal/repository/db"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
	expenserepo "github.com/pl3lee/chipin/api/internal/repository/expense"
	grouprepo "github.com/pl3lee/chipin/api/internal/repository/group"
	ledgerentriesrepo "github.com/pl3lee/chipin/api/internal/repository/ledgerentries"
	peoplerepo "github.com/pl3lee/chipin/api/internal/repository/people"
	recurringrepo "github.com/pl3lee/chipin/api/internal/repository/recurring"
	userrepo "github.com/pl3lee/chipin/api/internal/repository/user"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
	balanceservice "github.com/pl3lee/chipin/api/internal/service/balance"
	expenseservice "github.com/pl3lee/chipin/api/internal/service/expense"
	groupservice "github.com/pl3lee/chipin/api/internal/service/group"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if !cfg.LocalAuthBypass {
		log.Fatal("seed only writes local development data; run it with LOCAL_AUTH_BYPASS=1")
	}

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer pool.Close()

	if err := run(ctx, pool, cfg); err != nil {
		log.Fatalf("seed local development data: %v", err)
	}
}

func run(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	queries := sqlc.New(pool)
	transactor := repositorydb.NewPgxTransactor(pool)
	activities := activityrepo.NewActivityRepository(queries, transactor)
	userRepository := userrepo.NewUserRepository(queries, transactor)

	dev, err := authservice.EnsureLocalBypassUser(ctx, userRepository)
	if err != nil {
		return fmt.Errorf("resolve local bypass user: %w", err)
	}

	peopleRepository := peoplerepo.NewPeopleRepository(queries)
	groupRepository := grouprepo.NewGroupRepository(queries, transactor, activities)
	ledgerEntries := ledgerentriesrepo.NewLedgerEntryRepository(queries)
	groupService := groupservice.NewGroupService(groupRepository, peopleRepository, balanceservice.NewBalanceService(ledgerEntries, nil))
	expenseRepository := expenserepo.NewExpenseRepository(queries, transactor, activities)
	recurringRepository := recurringrepo.NewRecurringRepository(queries, transactor, expenseRepository)
	expenseService := expenseservice.NewExpenseService(expenseRepository, recurringRepository, receiptstore.NewReceiptStore(cfg.UploadDir))

	seeder := &seeder{
		ctx:            ctx,
		dev:            dev,
		anchor:         dayStart(time.Now().UTC()),
		groupService:   groupService,
		expenseService: expenseService,
		groups:         map[string]domaingroup.Group{},
		people:         map[string]uuid.UUID{},
	}

	return seeder.seed()
}

type seeder struct {
	ctx            context.Context
	dev            domainuser.User
	anchor         time.Time
	groupService   *groupservice.GroupServiceImpl
	expenseService *expenseservice.ExpenseServiceImpl
	groups         map[string]domaingroup.Group
	people         map[string]uuid.UUID

	createdExpenses int
	createdPayments int
	createdComments int
}

func (s *seeder) seed() error {
	existing, err := s.groupService.ListGroups(s.ctx, groupservice.ListGroupsInput{UserID: s.dev.ID})
	if err != nil {
		return fmt.Errorf("list groups: %w", err)
	}
	if len(existing.Groups) > 0 {
		log.Printf("local development data already seeded for %s", s.dev.Email)
		return nil
	}

	if err := s.createGroups(); err != nil {
		return err
	}
	if err := s.createExpenses(); err != nil {
		return err
	}
	if err := s.createPayments(); err != nil {
		return err
	}

	log.Printf(
		"seeded %d groups, %d expenses, %d payments and %d comments for %s",
		len(s.groups), s.createdExpenses, s.createdPayments, s.createdComments, s.dev.Email,
	)

	return nil
}

func (s *seeder) createGroups() error {
	planned := []struct {
		name     string
		kind     domaingroup.Kind
		currency domainmoney.Currency
		members  []string
	}{
		{
			name: lisbonGroupName, kind: domaingroup.KindTrip, currency: "EUR",
			members: []string{samName, alexName, priyaName, jordanName},
		},
		{
			name: mapleGroupName, kind: domaingroup.KindHome, currency: "USD",
			members: []string{alexName, grandmaName},
		},
		{
			name: suppersGroupName, kind: domaingroup.KindOther, currency: "USD",
			members: []string{samName, priyaName, jordanName},
		},
	}

	for _, plan := range planned {
		members := make([]groupservice.MemberSpec, 0, len(plan.members))
		for _, name := range plan.members {
			members = append(members, s.memberSpec(name))
		}
		created, err := s.groupService.CreateGroup(s.ctx, groupservice.CreateGroupInput{
			User:            s.dev,
			Name:            plan.name,
			Kind:            string(plan.kind),
			DefaultCurrency: string(plan.currency),
			Members:         members,
		})
		if err != nil {
			return fmt.Errorf("create group %q: %w", plan.name, err)
		}
		s.groups[plan.name] = created.Group
		for _, member := range created.Group.Members {
			if _, ok := s.people[member.User.Name]; !ok {
				s.people[member.User.Name] = member.User.ID
			}
		}
	}

	if err := s.applyMapleStreetSettings(); err != nil {
		return err
	}

	return nil
}

// memberSpec reuses a person an earlier group already created, so the five
// sample people exist once and belong to several groups.
func (s *seeder) memberSpec(name string) groupservice.MemberSpec {
	if id, ok := s.people[name]; ok {
		return groupservice.MemberSpec{PersonID: id}
	}

	return groupservice.MemberSpec{Name: name}
}

// applyMapleStreetSettings turns off debt simplification and sets the 60/40
// default split between the dev user and Alex.
func (s *seeder) applyMapleStreetSettings() error {
	group, ok := s.groups[mapleGroupName]
	if !ok {
		return fmt.Errorf("group %q missing after create", mapleGroupName)
	}
	simplifyDebts := false
	weights := []domaingroup.MemberWeight{
		{PersonID: s.people[devName], Weight: 60},
		{PersonID: s.people[alexName], Weight: 40},
	}
	if _, err := s.groupService.UpdateGroup(s.ctx, groupservice.UpdateGroupInput{
		UserID:         s.dev.ID,
		GroupID:        group.ID,
		SimplifyDebts:  &simplifyDebts,
		DefaultWeights: &weights,
	}); err != nil {
		return fmt.Errorf("update group %q: %w", mapleGroupName, err)
	}

	return nil
}

func (s *seeder) createExpenses() error {
	for _, fixture := range s.expenseFixtures() {
		created, err := s.expenseService.CreateExpense(s.ctx, expenseservice.CreateExpenseInput{
			Actor:   s.dev,
			Expense: s.expenseInput(fixture),
		})
		if err != nil {
			return fmt.Errorf("create expense %q: %w", fixture.description, err)
		}
		s.createdExpenses++

		if err := s.addComments(created.ID, fixture.comments); err != nil {
			return err
		}
		if fixture.deleted {
			if _, err := s.expenseService.DeleteExpense(s.ctx, expenseservice.DeleteExpenseInput{
				Actor:     s.dev,
				ExpenseID: created.ID,
			}); err != nil {
				return fmt.Errorf("delete expense %q: %w", fixture.description, err)
			}
		}
	}

	return nil
}

func (s *seeder) expenseInput(fixture expenseFixture) domainexpense.Input {
	group := s.groups[fixture.group]
	currency := fixture.currency
	if currency == "" {
		currency = group.DefaultCurrency
	}
	payers := make([]domainexpense.Payer, 0, len(fixture.payers))
	var paidSoFar int64
	for _, payer := range fixture.payers {
		amount := payer.minor
		if amount == 0 {
			amount = fixture.total - paidSoFar
		}
		paidSoFar += amount
		payers = append(payers, domainexpense.Payer{
			Person:    domainuser.User{ID: s.people[payer.name], Name: payer.name},
			PaidMinor: amount,
		})
	}
	participants := make([]domainexpense.Participant, 0, len(fixture.participants))
	for _, participant := range fixture.participants {
		participants = append(participants, domainexpense.Participant{
			PersonID: s.people[participant.name],
			Value:    participant.value,
		})
	}
	items := make([]domainexpense.ItemInput, 0, len(fixture.items))
	for _, item := range fixture.items {
		personIDs := make([]uuid.UUID, 0, len(item.people))
		for _, name := range item.people {
			personIDs = append(personIDs, s.people[name])
		}
		items = append(items, domainexpense.ItemInput{
			Name:        item.name,
			AmountMinor: item.minor,
			PersonIDs:   personIDs,
		})
	}

	return domainexpense.Input{
		Kind:        domainexpense.KindExpense,
		GroupID:     group.ID,
		Description: fixture.description,
		Category:    fixture.category,
		Currency:    currency,
		TotalMinor:  fixture.total,
		Date:        s.fixtureDate(fixture),
		Notes:       fixture.notes,
		Payers:      payers,
		Repeat:      fixture.repeat,
		Split: domainexpense.SplitInput{
			Method:       fixture.method,
			Participants: participants,
			Items:        items,
			ExtrasMinor:  fixture.extras,
		},
	}
}

func (s *seeder) createPayments() error {
	for _, fixture := range s.paymentFixtures() {
		group := s.groups[fixture.group]
		if _, err := s.expenseService.CreatePayment(s.ctx, expenseservice.CreatePaymentInput{
			Actor: s.dev,
			Payment: domainexpense.PaymentInput{
				GroupID:      group.ID,
				FromPersonID: s.people[fixture.from],
				ToPersonID:   s.people[fixture.to],
				Currency:     group.DefaultCurrency,
				AmountMinor:  fixture.amount,
				Date:         dayStart(s.anchor.AddDate(0, 0, -fixture.daysAgo)),
				Notes:        fixture.notes,
			},
		}); err != nil {
			return fmt.Errorf("create payment from %s to %s: %w", fixture.from, fixture.to, err)
		}
		s.createdPayments++
	}

	return nil
}

func (s *seeder) addComments(expenseID uuid.UUID, bodies []string) error {
	for _, body := range bodies {
		if _, err := s.expenseService.AddComment(s.ctx, expenseservice.AddCommentInput{
			Actor:     s.dev,
			ExpenseID: expenseID,
			Body:      body,
		}); err != nil {
			return fmt.Errorf("add comment: %w", err)
		}
		s.createdComments++
	}

	return nil
}
