package user

import "errors"

var (
	ErrInvalidGoogleSubject = errors.New("invalid google subject")
	ErrInvalidEmail         = errors.New("invalid email")
	ErrInvalidName          = errors.New("invalid name")
	ErrInvalidCurrency      = errors.New("invalid currency")
	ErrUserNotFound         = errors.New("user not found")
	ErrUserAlreadyExists    = errors.New("user already exists")
)
