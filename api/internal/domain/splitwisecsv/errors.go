package splitwisecsv

import "errors"

var (
	ErrInvalidHeader = errors.New("splitwisecsv: invalid header")
	ErrInvalidRow    = errors.New("splitwisecsv: invalid row")
)
