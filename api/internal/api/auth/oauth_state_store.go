package auth

import (
	"sync"
	"time"
)

type oauthStateStore struct {
	ttl    time.Duration
	mu     sync.Mutex
	now    func() time.Time
	values map[string]oauthStateValue
}

type oauthStateValue struct {
	expiresAt time.Time
	webState  string
}

func newOAuthStateStore(ttl time.Duration) *oauthStateStore {
	return &oauthStateStore{
		ttl:    ttl,
		now:    time.Now,
		values: make(map[string]oauthStateValue),
	}
}

func (s *oauthStateStore) Store(state, webState string) {
	if state == "" {
		return
	}

	now := s.now()
	expiresAt := now.Add(s.ttl)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)
	s.values[state] = oauthStateValue{
		expiresAt: expiresAt,
		webState:  webState,
	}
}

func (s *oauthStateStore) Consume(state string) (string, bool) {
	if state == "" {
		return "", false
	}

	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)

	value, ok := s.values[state]
	if !ok || !value.expiresAt.After(now) {
		delete(s.values, state)
		return "", false
	}

	delete(s.values, state)
	return value.webState, true
}

func (s *oauthStateStore) pruneLocked(now time.Time) {
	for state, value := range s.values {
		if !value.expiresAt.After(now) {
			delete(s.values, state)
		}
	}
}
