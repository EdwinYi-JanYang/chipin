// Package token generates and hashes opaque bearer tokens.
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
