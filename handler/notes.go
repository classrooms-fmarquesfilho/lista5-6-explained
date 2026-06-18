package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/store"
)

type NotesHandler struct {
	Notes *store.NoteStore
}

func (h *NotesHandler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUserID(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, h.Notes.ListForUser(uid))
}

func (h *NotesHandler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req noteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title required")
		return
	}
	n := h.Notes.Create(uid, req.Title, req.Body)
	writeJSON(w, http.StatusCreated, n)
}

// Get (ex03): nota de outro → 404, nunca 403.
func (h *NotesHandler) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, ok := parseNoteID(w, r)
	if !ok {
		return
	}
	n, err := h.Notes.GetForUser(id, uid)
	if errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (h *NotesHandler) Update(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, ok := parseNoteID(w, r)
	if !ok {
		return
	}
	var req noteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title required")
		return
	}
	n, err := h.Notes.UpdateForUser(id, uid, req.Title, req.Body)
	if errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (h *NotesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := requireUserID(w, r)
	if !ok {
		return
	}
	id, ok := parseNoteID(w, r)
	if !ok {
		return
	}
	if err := h.Notes.DeleteForUser(id, uid); errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
