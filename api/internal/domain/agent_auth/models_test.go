package agent_auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRegistrationStateHelpers(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)
	userID := uuid.MustParse("0195df03-b401-7000-8000-000000009001")

	tests := []struct {
		name            string
		registration    Registration
		wantExpired     bool
		wantPending     bool
		wantCredential  bool
		wantClaimedBy   bool
		wantHintMatches bool
	}{
		{
			name: "pending registration inside its window",
			registration: Registration{
				Status:              RegistrationStatusPending,
				LoginHint:           "billy@example.com",
				ClaimTokenExpiresAt: now.Add(time.Hour),
			},
			wantPending:     true,
			wantHintMatches: true,
		},
		{
			name: "claimed registration is no longer pending",
			registration: Registration{
				Status:              RegistrationStatusClaimed,
				ClaimedByUserID:     userID,
				ClaimTokenExpiresAt: now.Add(time.Hour),
			},
			wantClaimedBy: true,
		},
		{
			name: "issued registration holds its credential",
			registration: Registration{
				Status:              RegistrationStatusIssued,
				ClaimedByUserID:     userID,
				ClaimTokenExpiresAt: now.Add(time.Hour),
			},
			wantCredential: true,
			wantClaimedBy:  true,
		},
		{
			name: "expired registration",
			registration: Registration{
				Status:              RegistrationStatusPending,
				ClaimTokenExpiresAt: now.Add(-time.Minute),
			},
			wantExpired: true,
			wantPending: true,
		},
		{
			name: "hint match ignores case and surrounding space",
			registration: Registration{
				LoginHint:           " Billy@Example.com ",
				ClaimTokenExpiresAt: now.Add(time.Hour),
			},
			wantHintMatches: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.wantExpired, tt.registration.IsExpired(now))
			require.Equal(t, tt.wantPending, tt.registration.IsPending())
			require.Equal(t, tt.wantCredential, tt.registration.IsCredentialIssued())
			require.Equal(t, tt.wantClaimedBy, tt.registration.IsClaimedBy(userID))
			require.Equal(t, tt.wantHintMatches, tt.registration.LoginHintMatches("billy@example.com"))
		})
	}
}

func TestClaimAttemptStateHelpers(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)
	completedAt := now.Add(-time.Minute)

	tests := []struct {
		name          string
		attempt       ClaimAttempt
		wantExpired   bool
		wantCompleted bool
		wantAttempts  bool
	}{
		{
			name:         "fresh attempt has attempts left",
			attempt:      ClaimAttempt{ExpiresAt: now.Add(time.Minute)},
			wantAttempts: true,
		},
		{
			name:         "expired attempt",
			attempt:      ClaimAttempt{ExpiresAt: now.Add(-time.Second)},
			wantExpired:  true,
			wantAttempts: true,
		},
		{
			name:          "completed attempt",
			attempt:       ClaimAttempt{ExpiresAt: now.Add(time.Minute), CompletedAt: &completedAt},
			wantCompleted: true,
			wantAttempts:  true,
		},
		{
			name:    "locked attempt",
			attempt: ClaimAttempt{ExpiresAt: now.Add(time.Minute), FailedAttemptCount: MaxUserCodeAttempts},
		},
		{
			name:    "attempts exhausted just past the cap",
			attempt: ClaimAttempt{ExpiresAt: now.Add(time.Minute), FailedAttemptCount: MaxUserCodeAttempts + 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.wantExpired, tt.attempt.IsExpired(now))
			require.Equal(t, tt.wantCompleted, tt.attempt.IsCompleted())
			require.Equal(t, tt.wantAttempts, tt.attempt.HasAttemptsLeft())
		})
	}
}
