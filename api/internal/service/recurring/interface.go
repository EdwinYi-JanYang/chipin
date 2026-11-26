package recurring

import (
	"context"
	"time"

	"github.com/google/uuid"
	domainexpense "github.com/pl3lee/chipin/api/internal/domain/expense"
)

// ScheduleRepository is the storage the recurring service needs: the
// transactional runner step, schedule listing and stopping.
type ScheduleRepository interface {
	ProcessNextDue(ctx context.Context, now time.Time) (bool, error)
	ListSchedules(ctx context.Context, actorID uuid.UUID) ([]domainexpense.Schedule, error)
	GetScheduleForActor(ctx context.Context, actorID uuid.UUID, scheduleID uuid.UUID) (domainexpense.Schedule, error)
	StopSchedule(ctx context.Context, input domainexpense.ScheduleStop) (domainexpense.Schedule, error)
}
