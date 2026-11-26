package receiptstore

import "errors"

var (
	ErrUnsupportedContentType = errors.New("receipt file type is not supported")
	ErrTooLarge               = errors.New("receipt file is too large")
	ErrEmpty                  = errors.New("receipt file is empty")
	ErrNotFound               = errors.New("receipt file not found")
)
