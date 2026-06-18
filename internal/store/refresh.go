package store

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type RefreshToken struct {
	Hash      string
	UserID    uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time // nil = ativo
}

// RefreshStore em memória, indexado pelo hash do token.
// Um usuário pode ter muitos refresh tokens (1:N — um por dispositivo).
type RefreshStore struct {
	mu     sync.Mutex
	byHash map[string]*RefreshToken
}

func NewRefreshStore() *RefreshStore {
	return &RefreshStore{byHash: map[string]*RefreshToken{}}
}

func (s *RefreshStore) Insert(userID uuid.UUID, hash string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byHash[hash] = &RefreshToken{Hash: hash, UserID: userID, ExpiresAt: expiresAt}
}

func (s *RefreshStore) FindByHash(hash string) (*RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rt, ok := s.byHash[hash]
	if !ok {
		return nil, ErrRefreshTokenNotFound
	}
	return rt, nil
}

func (s *RefreshStore) Revoke(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rt, ok := s.byHash[hash]; ok && rt.RevokedAt == nil {
		now := time.Now()
		rt.RevokedAt = &now
	}
}

// RevokeAll (detecção de reuso): derruba todos os refresh do usuário.
func (s *RefreshStore) RevokeAll(userID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, rt := range s.byHash {
		if rt.UserID == userID && rt.RevokedAt == nil {
			rt.RevokedAt = &now
		}
	}
}
