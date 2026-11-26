// Package person holds the validation and errors shared by the people and
// friends endpoints. A person themselves is a domain/user.User.
package person

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const MaxNameLength = 80

// NormalizeName trims a person's name and enforces the same 1..80 character
// bound as the users.name CHECK.
func NormalizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return "", fmt.Errorf("%w: name must be between 1 and %d characters", ErrInvalidName, MaxNameLength)
	}

	return name, nil
}

// NormalizeEmail trims and lower-cases an email, allowing the empty string for
// a name-only placeholder. A non-empty email must contain an "@".
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", nil
	}
	if !strings.Contains(email, "@") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return "", fmt.Errorf("%w: email must be a valid email address", ErrInvalidEmail)
	}

	return email, nil
}
