package agent_auth

import "errors"

var (
	ErrInvalidLoginHint            = errors.New("invalid login hint")
	ErrUnsupportedRegistrationType = errors.New("unsupported registration type")
	ErrRegistrationNotFound        = errors.New("agent registration not found")
	ErrRegistrationExpired         = errors.New("agent registration expired")
	ErrClaimTokenInvalid           = errors.New("invalid claim token")
	ErrClaimAlreadyInFlight        = errors.New("claim already in flight or completed")
	ErrClaimAttemptNotFound        = errors.New("agent claim attempt not found")
	ErrClaimAttemptExpired         = errors.New("agent claim attempt expired")
	ErrAccountMismatch             = errors.New("signed-in account does not match the requested account")
	ErrUserCodeInvalid             = errors.New("invalid user code")
	ErrUserCodeLocked              = errors.New("user code locked")
	ErrAlreadyClaimed              = errors.New("registration already claimed")
	ErrCredentialIssued            = errors.New("registration credential already issued")
	ErrRateLimited                 = errors.New("rate limited")
)
