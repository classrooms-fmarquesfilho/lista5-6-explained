package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/auth"
	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/store"
)

type AuthHandler struct {
	Users         *store.UserStore
	RefreshTokens *store.RefreshStore
	Secret        string
}

// Register (ex01): cria usuário guardando o hash bcrypt da senha.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Email == "" || len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "email required and password must be >= 8 chars")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	u, err := h.Users.Create(req.Email, hash)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": u.ID.String(), "email": u.Email})
}

// Login (ex02 + ex04): confere a senha e emite access + refresh.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	u, err := h.Users.FindByEmail(req.Email)
	if err != nil {
		// e-mail inexistente e senha errada devolvem a MESMA mensagem.
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := auth.ComparePassword(u.PasswordHash, req.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	access, err := auth.GenerateAccessToken(u.ID, h.Secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	rt, err := auth.GenerateRefreshToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.RefreshTokens.Insert(u.ID, auth.HashRefreshToken(rt), time.Now().Add(auth.RefreshTokenTTL))

	writeJSON(w, http.StatusOK, loginResponse{
		AccessToken:  access,
		RefreshToken: rt,
		TokenType:    "Bearer",
		ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
	})
}

// Refresh (ex04): reuso → expiração → rotação, nessa ordem.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	rec, err := h.RefreshTokens.FindByHash(auth.HashRefreshToken(req.RefreshToken))
	if errors.Is(err, store.ErrRefreshTokenNotFound) {
		writeError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	// 1) detecção de reuso — ANTES da expiração
	if rec.RevokedAt != nil {
		h.RefreshTokens.RevokeAll(rec.UserID)
		writeError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	// 2) expiração
	if time.Now().After(rec.ExpiresAt) {
		writeError(w, http.StatusUnauthorized, "refresh token expired")
		return
	}
	// 3) rotação: revoga o atual, emite par novo
	h.RefreshTokens.Revoke(rec.Hash)
	access, err := auth.GenerateAccessToken(rec.UserID, h.Secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	newRT, err := auth.GenerateRefreshToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.RefreshTokens.Insert(rec.UserID, auth.HashRefreshToken(newRT), time.Now().Add(auth.RefreshTokenTTL))

	writeJSON(w, http.StatusOK, loginResponse{
		AccessToken:  access,
		RefreshToken: newRT,
		TokenType:    "Bearer",
		ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
	})
}

// Logout (ex04): revoga o refresh; 204 sempre (idempotente).
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	h.RefreshTokens.Revoke(auth.HashRefreshToken(req.RefreshToken))
	w.WriteHeader(http.StatusNoContent)
}
