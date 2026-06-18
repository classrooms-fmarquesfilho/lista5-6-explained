package store

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailTaken   = errors.New("email already registered")
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
}

// UserStore em memória, protegido por mutex.
type UserStore struct {
	mu      sync.RWMutex
	byEmail map[string]*User
	byID    map[uuid.UUID]*User
}

func NewUserStore() *UserStore {
	return &UserStore{byEmail: map[string]*User{}, byID: map[uuid.UUID]*User{}}
}

func (s *UserStore) Create(email, passwordHash string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byEmail[email]; ok {
		return nil, ErrEmailTaken
	}
	u := &User{ID: uuid.New(), Email: email, PasswordHash: passwordHash}
	s.byEmail[email] = u
	s.byID[u.ID] = u
	return u, nil
}

func (s *UserStore) FindByEmail(email string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.byEmail[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}
