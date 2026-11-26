package expense

import (
	"time"

	"github.com/google/uuid"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

const MaxCommentLength = 2000

type Comment struct {
	ID        uuid.UUID
	ExpenseID uuid.UUID
	Author    domainuser.User
	Body      string
	CreatedAt time.Time
	DeletedAt time.Time
}

type NewComment struct {
	ID        uuid.UUID
	ExpenseID uuid.UUID
	AuthorID  uuid.UUID
	Body      string
	CreatedAt time.Time
}

type CommentDeletion struct {
	ActorUserID uuid.UUID
	ExpenseID   uuid.UUID
	CommentID   uuid.UUID
	DeletedAt   time.Time
}
