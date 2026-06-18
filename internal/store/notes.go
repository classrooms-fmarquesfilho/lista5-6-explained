package store

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

var ErrNoteNotFound = errors.New("note not found")

type Note struct {
	ID      uuid.UUID `json:"id"`
	OwnerID uuid.UUID `json:"-"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
}

// NoteStore em memória.
type NoteStore struct {
	mu    sync.RWMutex
	notes map[uuid.UUID]*Note
}

func NewNoteStore() *NoteStore {
	return &NoteStore{notes: map[uuid.UUID]*Note{}}
}

func (s *NoteStore) Create(ownerID uuid.UUID, title, body string) *Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := &Note{ID: uuid.New(), OwnerID: ownerID, Title: title, Body: body}
	s.notes[n.ID] = n
	return n
}

func (s *NoteStore) ListForUser(userID uuid.UUID) []*Note {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*Note{}
	for _, n := range s.notes {
		if n.OwnerID == userID {
			out = append(out, n)
		}
	}
	return out
}

// GetForUser (ex03 / BOLA): "não existe" e "é de outro" → o MESMO erro.
func (s *NoteStore) GetForUser(id, userID uuid.UUID) (*Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.notes[id]
	if !ok || n.OwnerID != userID {
		return nil, ErrNoteNotFound
	}
	return n, nil
}

func (s *NoteStore) UpdateForUser(id, userID uuid.UUID, title, body string) (*Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	if !ok || n.OwnerID != userID {
		return nil, ErrNoteNotFound
	}
	n.Title, n.Body = title, body
	return n, nil
}

func (s *NoteStore) DeleteForUser(id, userID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	if !ok || n.OwnerID != userID {
		return ErrNoteNotFound
	}
	delete(s.notes, id)
	return nil
}
