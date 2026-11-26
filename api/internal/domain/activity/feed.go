package activity

import (
	"time"

	"github.com/google/uuid"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

// Cursor is a keyset position in the newest-first activity feed. Activities are
// ordered by created_at then id, both descending.
type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// Valid reports whether the cursor carries a position.
func (c Cursor) Valid() bool {
	return !c.CreatedAt.IsZero() && c.ID != uuid.Nil
}

// FeedQuery selects one person's activity feed. A non-nil GroupID additionally
// requires the person to be a current member of that group.
type FeedQuery struct {
	UserID  uuid.UUID
	GroupID uuid.UUID
	Limit   int
	Cursor  *Cursor
}

// FeedItem is one activity as its reader sees it: the actor, the resolved
// payload subject, their own effect and whether they have read it.
type FeedItem struct {
	ID            uuid.UUID
	Kind          Kind
	Actor         domainuser.User
	ViaAgent      bool
	GroupID       uuid.UUID
	GroupName     string
	ExpenseID     uuid.UUID
	Payload       Payload
	SubjectPerson *domainuser.User
	MyEffectMinor int64
	CreatedAt     time.Time
	Read          bool
}

// FeedPage is one page of activities plus the cursor of the next page.
type FeedPage struct {
	Items      []FeedItem
	NextCursor *Cursor
}

// HasMore reports whether another page exists.
func (p FeedPage) HasMore() bool {
	return p.NextCursor != nil
}
