// Package money defines the ISO 4217 currencies and integer minor units that
// every ChipIn amount is stored in. It never uses floating point.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Currency is a validated ISO 4217 three-letter code such as "USD".
type Currency string

// ParseCurrency validates an ISO 4217 code, ignoring surrounding whitespace and
// letter case.
func ParseCurrency(raw string) (Currency, error) {
	code := Currency(strings.ToUpper(strings.TrimSpace(raw)))
	if !code.Valid() {
		return "", fmt.Errorf("%w: %q", ErrInvalidCurrency, raw)
	}
	return code, nil
}

// Valid reports whether the code is exactly three uppercase ASCII letters,
// which is also the currency check in the database schema.
func (c Currency) Valid() bool {
	if len(c) != 3 {
		return false
	}
	for i := 0; i < len(c); i++ {
		if c[i] < 'A' || c[i] > 'Z' {
			return false
		}
	}
	return true
}

// String returns the currency code.
func (c Currency) String() string {
	return string(c)
}

// Exponent is the number of decimal places the currency's minor unit implies:
// 0 for JPY, 3 for KWD, BHD, JOD, OMR and TND, and 2 for every other currency.
func Exponent(currency Currency) int {
	switch currency {
	case "JPY":
		return 0
	case "KWD", "BHD", "JOD", "OMR", "TND":
		return 3
	default:
		return 2
	}
}

// ParseDecimal converts a decimal string such as "12.30" into minor units for
// the currency, accepting an optional sign and at most Exponent(currency)
// fractional digits.
func ParseDecimal(s string, currency Currency) (int64, error) {
	text := strings.TrimSpace(s)
	if text == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	negative := false
	switch text[0] {
	case '-':
		negative = true
		text = text[1:]
	case '+':
		text = text[1:]
	}
	whole, fraction, hasFraction := strings.Cut(text, ".")
	if whole == "" && fraction == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	if !digitsOnly(whole) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	if hasFraction && (fraction == "" || !digitsOnly(fraction)) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	exponent := Exponent(currency)
	if len(fraction) > exponent {
		return 0, fmt.Errorf("%w: %q has more than %d decimal places for %s", ErrTooManyDecimals, s, exponent, currency)
	}
	fraction += strings.Repeat("0", exponent-len(fraction))
	digits := whole + fraction
	if negative {
		digits = "-" + digits
	}
	amount, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	return amount, nil
}

// FormatDecimal renders minor units for the currency as a decimal string such
// as "12.30", "-0.05" or "1200" for JPY.
func FormatDecimal(minor int64, currency Currency) string {
	exponent := Exponent(currency)
	negative := minor < 0
	var magnitude uint64
	if negative {
		magnitude = uint64(-(minor + 1)) + 1
	} else {
		magnitude = uint64(minor)
	}
	if exponent == 0 {
		if negative {
			return "-" + strconv.FormatUint(magnitude, 10)
		}
		return strconv.FormatUint(magnitude, 10)
	}
	scale := uint64(1)
	for range exponent {
		scale *= 10
	}
	whole := magnitude / scale
	fraction := magnitude % scale
	formatted := fmt.Sprintf("%d.%0*d", whole, exponent, fraction)
	if negative {
		return "-" + formatted
	}
	return formatted
}

// Money is an amount held in the minor units of one currency.
type Money struct {
	Currency    Currency
	AmountMinor int64
}

func digitsOnly(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}
