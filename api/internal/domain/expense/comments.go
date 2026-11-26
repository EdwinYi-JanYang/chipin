package expense

import (
	"time"

	"github.com/google/uuid"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

const MaxCommentLength = 2000

// Comment is one message on an expense thread with its author resolved.
type Comment struct {
	ID        uuid.UUID
	ExpenseID uuid.UUID
	Author    domainuser.User
	Body      string
	CreatedAt time.Time
	DeletedAt time.Time
}

// NewComment is a comment to store. The author's person is resolved on read.
type NewComment struct {
	ID        uuid.UUID
	ExpenseID uuid.UUID
	AuthorID  uuid.UUID
	Body      string
	CreatedAt time.Time
}

// CommentDeletion identifies a comment the actor wants to remove.
type CommentDeletion struct {
	ActorUserID uuid.UUID
	ExpenseID   uuid.UUID
	CommentID   uuid.UUID
	DeletedAt   time.Time
}
