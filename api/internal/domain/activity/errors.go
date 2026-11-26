package activity

import "errors"

var (
	ErrInvalidKind       = errors.New("invalid activity kind")
	ErrNoRecipients      = errors.New("activity has no recipients")
	ErrInvalidRecipients = errors.New("invalid activity recipients")
)
