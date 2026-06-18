package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/time/rate"

	"github.com/orgs/classrooms-fmarquesfilho/lista5-6/internal/app"
)

const secret = "test-secret"

// env embrulha o router e oferece helpers de request.
type env struct {
	t   *testing.T
	srv http.Handler
}

func newEnv(t *testing.T) *env {
	// rate alto para os testes funcionais não esbarrarem no limite.
	return &env{t: t, srv: app.New(secret, rate.Limit(1000), 1000)}
}

func (e *env) do(method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

func (e *env) register(email, password string) {
	rec := e.do("POST", "/auth/register", "", map[string]string{"email": email, "password": password})
	if rec.Code != http.StatusCreated {
		e.t.Fatalf("register %s: esperado 201, veio %d (%s)", email, rec.Code, rec.Body)
	}
}

func (e *env) login(email, password string) (access, refresh string) {
	rec := e.do("POST", "/auth/login", "", map[string]string{"email": email, "password": password})
	if rec.Code != http.StatusOK {
		e.t.Fatalf("login %s: esperado 200, veio %d (%s)", email, rec.Code, rec.Body)
	}
	var r struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	return r.AccessToken, r.RefreshToken
}

func (e *env) createNote(token, title string) string {
	rec := e.do("POST", "/notes", token, map[string]string{"title": title, "body": "x"})
	if rec.Code != http.StatusCreated {
		e.t.Fatalf("create note: esperado 201, veio %d (%s)", rec.Code, rec.Body)
	}
	var n struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &n)
	return n.ID
}

// ---------- ex01/ex02: identidade ----------

func TestLogin_HappyPath(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	access, refresh := e.login("ana@x.com", "senha12345")
	if access == "" || refresh == "" {
		t.Fatal("login deve devolver access e refresh tokens")
	}
}

func TestLogin_BadPassword(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	rec := e.do("POST", "/auth/login", "", map[string]string{"email": "ana@x.com", "password": "errada"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401, veio %d", rec.Code)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	e := newEnv(t)
	rec := e.do("POST", "/auth/login", "", map[string]string{"email": "ninguem@x.com", "password": "senha12345"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401, veio %d", rec.Code)
	}
}

func TestNotes_RequireAuth(t *testing.T) {
	e := newEnv(t)
	rec := e.do("GET", "/notes", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token deve dar 401, veio %d", rec.Code)
	}
}

// ---------- ex03: ownership (BOLA) ----------

func TestNotes_OwnershipReturns404NotOthers(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	e.register("joao@x.com", "senha12345")
	anaTok, _ := e.login("ana@x.com", "senha12345")
	joaoTok, _ := e.login("joao@x.com", "senha12345")

	joaoNote := e.createNote(joaoTok, "nota do joao")

	// Ana tenta ler a nota do João → 404 (não 403, não 200)
	rec := e.do("GET", "/notes/"+joaoNote, anaTok, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("nota de outro deve dar 404, veio %d (%s)", rec.Code, rec.Body)
	}
	// Ana tenta editar a nota do João → 404
	rec = e.do("PUT", "/notes/"+joaoNote, anaTok, map[string]string{"title": "hack", "body": "y"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update de outro deve dar 404, veio %d", rec.Code)
	}
	// João lê a própria → 200
	rec = e.do("GET", "/notes/"+joaoNote, joaoTok, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("dono deve ler a própria nota (200), veio %d", rec.Code)
	}
}

func TestNotes_ListOnlyOwn(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	e.register("joao@x.com", "senha12345")
	anaTok, _ := e.login("ana@x.com", "senha12345")
	joaoTok, _ := e.login("joao@x.com", "senha12345")
	e.createNote(anaTok, "a1")
	e.createNote(anaTok, "a2")
	e.createNote(joaoTok, "j1")

	rec := e.do("GET", "/notes", anaTok, nil)
	var list []map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 2 {
		t.Fatalf("Ana deve ver só as 2 dela, viu %d", len(list))
	}
}

func TestNotes_DeleteThenGone(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	tok, _ := e.login("ana@x.com", "senha12345")
	id := e.createNote(tok, "temp")

	if rec := e.do("DELETE", "/notes/"+id, tok, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("delete deve dar 204, veio %d", rec.Code)
	}
	if rec := e.do("GET", "/notes/"+id, tok, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("após delete, get deve dar 404, veio %d", rec.Code)
	}
}

// ---------- ex04: refresh tokens ----------

func TestRefresh_RotatesAndDetectsReuse(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	_, rt1 := e.login("ana@x.com", "senha12345")

	// 1ª renovação: rotaciona, devolve rt2 != rt1
	rec := e.do("POST", "/auth/refresh", "", map[string]string{"refresh_token": rt1})
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh deve dar 200, veio %d (%s)", rec.Code, rec.Body)
	}
	var r struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	if r.RefreshToken == "" || r.RefreshToken == rt1 {
		t.Fatal("refresh deve rotacionar (token novo != antigo)")
	}

	// Reuso do rt1 (já revogado) → 401
	rec = e.do("POST", "/auth/refresh", "", map[string]string{"refresh_token": rt1})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("reuso do refresh antigo deve dar 401, veio %d", rec.Code)
	}
	// E o reuso derruba a família: rt2 também não vale mais
	rec = e.do("POST", "/auth/refresh", "", map[string]string{"refresh_token": r.RefreshToken})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("após reuso, rt2 também deve ser revogado (401), veio %d", rec.Code)
	}
}

func TestRefresh_InvalidToken(t *testing.T) {
	e := newEnv(t)
	rec := e.do("POST", "/auth/refresh", "", map[string]string{"refresh_token": "naoexiste"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh inválido deve dar 401, veio %d", rec.Code)
	}
}

func TestLogout_IdempotentAndRevokes(t *testing.T) {
	e := newEnv(t)
	e.register("ana@x.com", "senha12345")
	_, rt := e.login("ana@x.com", "senha12345")

	if rec := e.do("POST", "/auth/logout", "", map[string]string{"refresh_token": rt}); rec.Code != http.StatusNoContent {
		t.Fatalf("logout deve dar 204, veio %d", rec.Code)
	}
	// idempotente: logout de novo → 204
	if rec := e.do("POST", "/auth/logout", "", map[string]string{"refresh_token": rt}); rec.Code != http.StatusNoContent {
		t.Fatalf("logout repetido deve dar 204, veio %d", rec.Code)
	}
	// refresh após logout → 401
	if rec := e.do("POST", "/auth/refresh", "", map[string]string{"refresh_token": rt}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh após logout deve dar 401, veio %d", rec.Code)
	}
}

// ---------- ex05: rate limiting ----------

func TestRateLimit_LoginBurst(t *testing.T) {
	// burst pequeno para forçar o 429
	e := &env{t: t, srv: app.New(secret, rate.Limit(1), 3)}
	e.register("ana@x.com", "senha12345")

	got429 := false
	for i := 0; i < 10; i++ {
		rec := e.do("POST", "/auth/login", "", map[string]string{"email": "ana@x.com", "password": "errada"})
		if rec.Code == http.StatusTooManyRequests {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("esperava ao menos um 429 ao estourar a taxa do login")
	}
}
