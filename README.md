# Lista 5+6 — Segurança da API (in-memory)

**DIM0547 · Sprint 3** — autenticação, autorização e proteção contra abuso.
**Sem banco de dados**: tudo roda em memória, o foco é segurança. Casa com `10b-slides.md` e `roteiro-gravacao.md`.

## Como rodar

```bash
# uma vez, para resolver as dependências (precisa de acesso à internet)
go mod tidy

# testes — NÃO precisa de Postgres, NÃO precisa de DATABASE_URL
go test ./...

# subir a API (opcional)
JWT_SECRET=dev-only-secret go run ./cmd/api    # ouve em :8080
```

> A única dependência externa de runtime são os pacotes `golang-jwt`, `google/uuid`, `golang.org/x/crypto` (bcrypt) e `golang.org/x/time` (rate limiter). Roteamento é só `net/http` (padrões de método do Go 1.22+).

## Os cinco exercícios, em ordem didática

Cada exercício acrescenta **uma** ideia de segurança; cada um se apoia no anterior.

| # | Tema | Pergunta | Arquivos principais |
|---|------|----------|---------------------|
| `ex01` | Senhas (bcrypt) | Guardar senha sem guardar a senha | `internal/auth/password.go` |
| `ex02` | Access token (JWT) | Quem é o usuário em cada request | `internal/auth/jwt.go`, `middleware/auth.go` |
| `ex03` | Autorização (ownership / BOLA) | Este usuário **pode** acessar **este** objeto | `internal/store/notes.go`, `handler/notes.go` |
| `ex04` | Refresh tokens | Manter a sessão viva com segurança | `internal/auth/token.go`, `internal/store/refresh.go`, `handler/auth.go` |
| `ex05` | Limitação de taxa | Impedir abuso de um endpoint | `middleware/rate_limit.go` |

### Conceitos-chave por exercício

- **ex01** — `bcrypt.GenerateFromPassword` / `CompareHashAndPassword`. Senha nunca em texto puro.
- **ex02** — JWT HS256, `exp` curto (15 min), `alg` validado no parse (defesa contra `alg:none`), erro de login genérico (`invalid credentials`) para evitar enumeração de usuário.
- **ex03** — OWASP **API1:2023 (BOLA)**. O *store* confere `ok && ownerID == userID`; "não existe" e "é de outro" devolvem o mesmo `ErrNoteNotFound`; o handler traduz para **404**, nunca 403.
- **ex04** — refresh token guardado como **hash** (SHA-256), com **rotação** a cada `/refresh` e **detecção de reuso** (token revogado que reaparece → `RevokeAll` na família). Ordem dos checks: reuso → expiração → rotação. Logout idempotente (204).
- **ex05** — OWASP **API4:2023**. Token bucket por IP (`golang.org/x/time/rate`), **429** com `Retry-After`, plugado **só** no `/auth/login`.

## Endpoints

| Método | Rota | Auth | Observação |
|--------|------|------|-----------|
| POST | `/auth/register` | — | cria usuário (senha ≥ 8 chars) |
| POST | `/auth/login` | rate-limited | devolve access + refresh |
| POST | `/auth/refresh` | — | rotação + detecção de reuso |
| POST | `/auth/logout` | — | revoga o refresh (204) |
| GET/POST | `/notes` | Bearer | lista/cria notas do dono |
| GET/PUT/DELETE | `/notes/{id}` | Bearer | respeita ownership (404 p/ alheias) |

## Estrutura

```
cmd/api/main.go            entrypoint
internal/app/router.go     monta tudo (stores + handlers + middleware)
internal/auth/             password (ex01), jwt (ex02), token (ex04)
internal/store/            users, notes (ex03), refresh (ex04) — em memória
middleware/                auth (ex02), rate_limit (ex05)
handler/                   auth (register/login/refresh/logout), notes (CRUD+ownership)
```

## Testes (17, sem infraestrutura)

```bash
go test ./... -v
```

- `internal/auth` — unidade do JWT/refresh (3 segmentos, round-trip, segredo errado, expirado, `alg:none`, unicidade/hash).
- `internal/app` — integração HTTP de ponta a ponta: login feliz/senha errada/e-mail desconhecido, rota protegida, **ownership 404**, lista só do dono, delete→404, **rotação + reuso de refresh**, logout idempotente, **429** no rate limit.
