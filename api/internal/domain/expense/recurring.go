package expense

import (
	"time"

	"github.com/google/uuid"
)

type Schedule struct {
	ID              uuid.UUID
	Template        Expense
	Frequency       Repeat
	NextDate        time.Time
	CreatedByUserID uuid.UUID
	CreatedAt       time.Time
	StoppedAt       time.Time
}

type ScheduleInput struct {
	ID                uuid.UUID
	TemplateExpenseID uuid.UUID
	Frequency         Repeat
	NextDate          time.Time
	CreatedByUserID   uuid.UUID
	CreatedAt         time.Time
}

type ScheduleUpdate struct {
	ID        uuid.UUID
	Frequency Repeat
}

type ScheduleStop struct {
	ID        uuid.UUID
	StoppedAt time.Time
}

type Instance struct {
	ID                  uuid.UUID
	TemplateExpenseID   uuid.UUID
	RecurringScheduleID uuid.UUID
	ActorUserID         uuid.UUID
	Date                time.Time
	CreatedAt           time.Time
}
