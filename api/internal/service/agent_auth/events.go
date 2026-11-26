package agent_auth

import (
	"context"
	"log/slog"
)

// Audit events for the agent registration lifecycle. They are emitted as
// structured logs so an operator can route them to whatever store they use.
const (
	EventRegistrationCreated = "agent_auth.registration.created"
	EventClaimRequested      = "agent_auth.claim.requested"
	EventUserCodeGenerated   = "agent_auth.user_code.generated"
	EventClaimConfirmed      = "agent_auth.claim.confirmed"
	EventCredentialIssued    = "agent_auth.credential.issued"
	EventCredentialRevoked   = "agent_auth.credential.revoked"
	EventRateLimited         = "agent_auth.rate_limited"
)

func logEvent(ctx context.Context, event string, args ...any) {
	slog.InfoContext(ctx, "agent auth event", append([]any{"event", event}, args...)...)
}

// logRateLimiterFailure records a rate limiter outage. Registration fails open
// in that case: a broken counter must not take agent registration down.
func logRateLimiterFailure(ctx context.Context, err error) {
	slog.WarnContext(ctx, "agent auth rate limiter unavailable; allowing registration", "error", err.Error())
}
