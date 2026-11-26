package agent_auth

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// MaxUserCodeAttempts caps how many times a user may submit a wrong
	// user_code for one claim attempt before that attempt is locked. A
	// 6-digit code is guess-bounded by lockout, not by entropy.
	MaxUserCodeAttempts = 5

	// UserCodeDigits is the length of the code the user types on the claim page.
	UserCodeDigits = 6

	// ClaimedPollGrace is the minimum time an agent has to pick up its
	// credential after the user confirms, even when that confirmation lands
	// close to the registration window closing.
	ClaimedPollGrace = 15 * time.Minute
)

type RegistrationType string

const (
	RegistrationTypeServiceAuth RegistrationType = "service_auth"
)

type RegistrationStatus string

const (
	RegistrationStatusPending RegistrationStatus = "pending"
	RegistrationStatusClaimed RegistrationStatus = "claimed"
	RegistrationStatusIssued  RegistrationStatus = "issued"
)

type Registration struct {
	ID                  uuid.UUID
	RegistrationType    RegistrationType
	Status              RegistrationStatus
	LoginHint           string
	ClaimTokenHash      string
	ClaimTokenExpiresAt time.Time
	ClientIP            string
	ClientUserAgent     string
	ClaimedByUserID     uuid.UUID
	ClaimedAt           *time.Time
	CredentialIssuedAt  *time.Time
	LastPolledAt        *time.Time
	APIKeyID            uuid.UUID
	CreatedAt           time.Time
}

func (r Registration) IsExpired(now time.Time) bool {
	return now.After(r.ClaimTokenExpiresAt)
}

// PollWindowClosesAt is the deadline for the agent to pick up its credential:
// the registration window, extended by ClaimedPollGrace once the user has
// confirmed, so a late confirmation cannot strand an issued credential.
func (r Registration) PollWindowClosesAt() time.Time {
	if r.ClaimedAt == nil {
		return r.ClaimTokenExpiresAt
	}

	if claimedDeadline := r.ClaimedAt.Add(ClaimedPollGrace); claimedDeadline.After(r.ClaimTokenExpiresAt) {
		return claimedDeadline
	}

	return r.ClaimTokenExpiresAt
}

func (r Registration) IsPollWindowOpen(now time.Time) bool {
	return !now.After(r.PollWindowClosesAt())
}

func (r Registration) IsPending() bool {
	return r.Status == RegistrationStatusPending
}

func (r Registration) IsCredentialIssued() bool {
	return r.Status == RegistrationStatusIssued
}

func (r Registration) IsClaimedBy(userID uuid.UUID) bool {
	return r.ClaimedByUserID != uuid.Nil && r.ClaimedByUserID == userID
}

func (r Registration) LoginHintMatches(email string) bool {
	return NormalizeLoginHint(email) == NormalizeLoginHint(r.LoginHint)
}

type ClaimAttempt struct {
	ID                    uuid.UUID
	RegistrationID        uuid.UUID
	ClaimAttemptTokenHash string
	UserCodeHash          string
	FailedAttemptCount    int
	ExpiresAt             time.Time
	CreatedAt             time.Time
	CompletedAt           *time.Time
}

func (a ClaimAttempt) IsExpired(now time.Time) bool {
	return now.After(a.ExpiresAt)
}

func (a ClaimAttempt) IsCompleted() bool {
	return a.CompletedAt != nil
}

func (a ClaimAttempt) HasAttemptsLeft() bool {
	return a.FailedAttemptCount < MaxUserCodeAttempts
}

func NormalizeLoginHint(value string) string {
	return strings.TrimSpace(strings.ToLower(value))
}

// IsValidLoginHint reports whether the value has the shape of an email address.
// The service does not verify ownership of the address; it only needs a
// recognisable identifier that the claim ceremony can be bound to.
func IsValidLoginHint(value string) bool {
	normalized := NormalizeLoginHint(value)
	if normalized == "" || len(normalized) > 254 || strings.ContainsAny(normalized, " \t\n\r") {
		return false
	}

	local, domain, found := strings.Cut(normalized, "@")
	if !found || local == "" || domain == "" {
		return false
	}
	if strings.Contains(domain, "@") || !strings.Contains(domain, ".") {
		return false
	}

	return !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

// NormalizeUserCode strips the separators users tend to include when copying a
// code and returns the bare digits.
func NormalizeUserCode(value string) string {
	return strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(value)
}

func IsValidUserCode(value string) bool {
	normalized := NormalizeUserCode(value)
	if len(normalized) != UserCodeDigits {
		return false
	}

	for _, r := range normalized {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
