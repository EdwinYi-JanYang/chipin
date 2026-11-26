package activity

import "errors"

var (
	ErrExpenseNotFound     = errors.New("expense not found")
	ErrTooManyReadActivity = errors.New("too many activities to mark read")
)
