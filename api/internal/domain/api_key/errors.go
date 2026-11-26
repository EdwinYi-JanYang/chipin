package api_key

import "errors"

var (
	ErrInvalidAPIKeyName = errors.New("invalid api key name")
	ErrAPIKeyNotFound    = errors.New("api key not found")
	ErrInvalidAPIKey     = errors.New("invalid api key")
)
