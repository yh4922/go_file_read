package server

import (
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// sessionStore is a tiny in-memory session table. Sessions are needed only
// while the admin is logged in; a restart forces re-login, which is fine for a
// single-user admin panel.
type sessionStore struct {
	mu    sync.Mutex
	items map[string]time.Time // token -> expiry
}

func newSessionStore() *sessionStore {
	return &sessionStore{items: map[string]time.Time{}}
}

func (s *sessionStore) add(token string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[token] = time.Now().Add(ttl)
}

func (s *sessionStore) valid(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.items[token]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(s.items, token)
		return false
	}
	return true
}

func (s *sessionStore) drop(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, token)
}

// hashPassword bcrypts a plaintext password. Used for admin auth.
func hashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// checkPassword verifies a plaintext password against a stored bcrypt hash.
// Empty hash means "use the env default verbatim" (first-run convenience).
func checkPassword(plain, hash string) bool {
	if hash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
