package csvexchange

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidRow reports a file row that cannot be reconstructed as an expense.
	ErrInvalidRow = errors.New("invalid row")
	// ErrInvalidMapping reports a mapping that does not fit the file's person
	// columns, or one that names a person outside the group.
	ErrInvalidMapping = errors.New("invalid mapping")
	// ErrPersonNotMember reports a mapped person who is not a current member.
	ErrPersonNotMember = errors.New("person is not a current group member")
	// ErrNothingToExport reports an export with no expense and no person column.
	ErrNothingToExport = errors.New("there are no expenses to export")
)

// RowError names the line of the file that cannot be reconstructed and unwraps
// to ErrInvalidRow.
type RowError struct {
	Line   int
	Reason string
}

func (e *RowError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Reason)
}

func (e *RowError) Is(target error) bool {
	return target == ErrInvalidRow
}
