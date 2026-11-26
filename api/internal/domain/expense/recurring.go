package expense

import (
	"time"

	"github.com/google/uuid"
)

// Schedule is a recurring expense template and its next due date.
type Schedule struct {
	ID              uuid.UUID
	Template        Expense
	Frequency       Repeat
	NextDate        time.Time
	CreatedByUserID uuid.UUID
	CreatedAt       time.Time
	StoppedAt       time.Time
}

// ScheduleInput is a new recurring schedule for a template expense.
type ScheduleInput struct {
	ID                uuid.UUID
	TemplateExpenseID uuid.UUID
	Frequency         Repeat
	NextDate          time.Time
	CreatedByUserID   uuid.UUID
	CreatedAt         time.Time
}

// ScheduleUpdate changes the frequency of a schedule.
type ScheduleUpdate struct {
	ID        uuid.UUID
	Frequency Repeat
}

// ScheduleStop stops a schedule from creating further instances.
type ScheduleStop struct {
	ID        uuid.UUID
	StoppedAt time.Time
}

// Instance is one expense the recurring runner copies from a template for a due
// date.
type Instance struct {
	ID                  uuid.UUID
	TemplateExpenseID   uuid.UUID
	RecurringScheduleID uuid.UUID
	ActorUserID         uuid.UUID
	Date                time.Time
	CreatedAt           time.Time
}
