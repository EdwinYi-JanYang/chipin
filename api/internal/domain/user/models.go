package user

import (
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

const DefaultCurrency = "USD"

type User struct {
	ID              uuid.UUID
	GoogleSubject   string
	Email           string
	Name            string
	AvatarURL       string
	DefaultCurrency string
	CreatedByUserID uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// IsPlaceholder reports whether the user was added by someone else and has not
// signed in with Google yet: a placeholder has no google subject.
func (u User) IsPlaceholder() bool {
	return u.NormalizedGoogleSubject() == ""
}

func (u User) NormalizedEmail() string {
	return strings.TrimSpace(strings.ToLower(u.Email))
}

func (u User) NormalizedGoogleSubject() string {
	return strings.TrimSpace(u.GoogleSubject)
}

func (u User) NormalizedName() string {
	return strings.TrimSpace(u.Name)
}

// NormalizedDefaultCurrency upper-cases the currency code and falls back to
// DefaultCurrency, which is the column default in the users table.
func (u User) NormalizedDefaultCurrency() string {
	normalized := strings.TrimSpace(strings.ToUpper(u.DefaultCurrency))
	if normalized == "" {
		return DefaultCurrency
	}

	return normalized
}

// IsValidCurrency reports whether the value is an ISO 4217-style code: exactly
// three uppercase ASCII letters, which is also the users.default_currency CHECK.
func IsValidCurrency(value string) bool {
	if len(value) != 3 {
		return false
	}

	for _, r := range value {
		if r > unicode.MaxASCII || !unicode.IsUpper(r) {
			return false
		}
	}

	return true
}
