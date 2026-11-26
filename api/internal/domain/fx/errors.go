package fx

import "errors"

var (
	ErrInvalidBase      = errors.New("invalid fx base currency")
	ErrInvalidDate      = errors.New("invalid fx rate date")
	ErrInvalidRate      = errors.New("invalid fx rate")
	ErrRateNotFound     = errors.New("fx rate not found")
	ErrRatesUnavailable = errors.New("fx rates unavailable")
	ErrAmountOutOfRange = errors.New("converted amount out of range")
)
