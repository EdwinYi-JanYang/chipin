package splitwisecsv

import "errors"

var (
	// ErrInvalidHeader reports a file whose header is not a Splitwise export header.
	ErrInvalidHeader = errors.New("splitwisecsv: invalid header")
	// ErrInvalidRow reports a line that does not match the Splitwise export format.
	ErrInvalidRow = errors.New("splitwisecsv: invalid row")
)
