// Package token generates and hashes opaque bearer tokens.
//
// Sessions, API keys, and agent-registration claim tokens all use the same
// scheme: a high-entropy random value, optionally carrying a recognisable
// prefix, stored as a base64url-encoded SHA-256 hash. Sharing the helpers here
// keeps the hash scheme identical everywhere a token is issued or looked up.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const entropyBytes = 32

type Secret struct {
	Raw  string
	Hash string
}

func New() (Secret, error) {
	return NewWithPrefix("")
}

func NewWithPrefix(prefix string) (Secret, error) {
	buf := make([]byte, entropyBytes)
	if _, err := rand.Read(buf); err != nil {
		return Secret{}, err
	}

	raw := prefix + base64.RawURLEncoding.EncodeToString(buf)
	return Secret{Raw: raw, Hash: Hash(raw)}, nil
}

func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
