package app

import (
	"net/http"

	"golang.org/x/time/rate"

	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/handler"
	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/store"
	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/middleware"
)

// New monta toda a aplicação em memória e devolve o handler HTTP.
// loginRate/loginBurst configuram o rate limit do /auth/login.
func New(secret string, loginRate rate.Limit, loginBurst int) http.Handler {
	users := store.NewUserStore()
	notes := store.NewNoteStore()
	refresh := store.NewRefreshStore()

	authH := &handler.AuthHandler{Users: users, RefreshTokens: refresh, Secret: secret}
	notesH := &handler.NotesHandler{Notes: notes}

	requireAuth := middleware.Auth(secret)
	loginLimiter := middleware.NewIPRateLimiter(loginRate, loginBurst)

	mux := http.NewServeMux()

	// Auth — login protegido por rate limiting (ex05).
	mux.HandleFunc("POST /auth/register", authH.Register)
	mux.Handle("POST /auth/login", loginLimiter.Middleware(http.HandlerFunc(authH.Login)))
	mux.HandleFunc("POST /auth/refresh", authH.Refresh)
	mux.HandleFunc("POST /auth/logout", authH.Logout)

	// Notes — todas protegidas por autenticação (ex02) + ownership (ex03).
	mux.Handle("GET /notes", requireAuth(http.HandlerFunc(notesH.List)))
	mux.Handle("POST /notes", requireAuth(http.HandlerFunc(notesH.Create)))
	mux.Handle("GET /notes/{id}", requireAuth(http.HandlerFunc(notesH.Get)))
	mux.Handle("PUT /notes/{id}", requireAuth(http.HandlerFunc(notesH.Update)))
	mux.Handle("DELETE /notes/{id}", requireAuth(http.HandlerFunc(notesH.Delete)))

	return mux
}
