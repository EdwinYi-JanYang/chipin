package agent_auth

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/pl3lee/chipin/api/internal/token"
)

const (
	claimTokenPrefix        = "clm_"
	claimAttemptTokenPrefix = "cla_"
)

// NewClaimToken mints the secret the agent polls /oauth2/token with. Only the
// hash is stored; the plaintext leaves the server once, in the registration
// response.
func NewClaimToken() (token.Secret, error) {
	return token.NewWithPrefix(claimTokenPrefix)
}

// NewClaimAttemptToken mints the secret that binds the verification URI the
// user opens to a specific claim attempt, without leaking the typed user_code.
func NewClaimAttemptToken() (token.Secret, error) {
	return token.NewWithPrefix(claimAttemptTokenPrefix)
}

// NewUserCode mints the code the agent hands to the user. It is drawn from a
// CSPRNG; the 6-digit space is only safe because wrong guesses are capped by
// MaxUserCodeAttempts.
func NewUserCode() (string, error) {
	space := new(big.Int).Exp(big.NewInt(10), big.NewInt(UserCodeDigits), nil)
	value, err := rand.Int(rand.Reader, space)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%0*d", UserCodeDigits, value), nil
}

// HashUserCode hashes a user-supplied code for comparison against the stored
// hash, after normalising away separators.
func HashUserCode(value string) string {
	return token.Hash(strings.TrimSpace(NormalizeUserCode(value)))
}
