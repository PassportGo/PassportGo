# PassportGo

Biblioteca de autenticação para Go com suporte a login local, OAuth2 multi-provider e AT Protocol (Bluesky).

[![Go Reference](https://pkg.go.dev/badge/github.com/PassportGo/PassportGo.svg)](https://pkg.go.dev/github.com/PassportGo/PassportGo)
[![Go Version](https://img.shields.io/badge/go-1.22+-blue)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Sumário

- [Destaques](#destaques)
- [Instalação](#instalação)
- [Quick Start](#quick-start)
- [API Reference](#api-reference)
- [Providers OAuth2](#providers-oauth2)
- [Bluesky (AT Protocol)](#bluesky-at-protocol)
- [Bancos de Dados](#bancos-de-dados)
- [Frameworks](#frameworks)
- [Exemplos](#exemplos)
- [Testes](#testes)
- [Notas de Design](#notas-de-design)

---

## Destaques

- **Login local** com Argon2id (OWASP 2026)
- **OAuth2** com GitHub, Google, Discord, Twitch
- **Bluesky / AT Protocol** — único no ecossistema Go com suporte a DPoP + PKCE + handle resolution
- **Sem mágica**: você injeta o `UserStore`, registra cada provider explicitamente, monta suas próprias rotas
- **Multi-framework**: Gin (adapter oficial), Chi e `net/http` puro
- **Multi-database**: SQLite, PostgreSQL ou sua própria implementação (via interface)
- **Sessões** com limpeza automática em background

---

## Instalação

```bash
go get github.com/PassportGo/PassportGo@v0.1.0
```

> **Nota:** se você for consumir uma versão em desenvolvimento (sem tag):
>
> ```bash
> go get github.com/PassportGo/PassportGo@main
> ```

Requisitos:

- **Go 1.22+** (para `r.PathValue`)
- **Go 1.27.5+** na prática — as dependências (`indigo`, `quic-go`) exigem essa versão no `go.mod`

### Consumo local (dev)

Se você está editando a lib e quer testar num projeto separado, use `replace` no `go.mod` do seu projeto:

```
replace github.com/PassportGo/PassportGo => /caminho/local/PassportGo-V2
```

---

## Quick Start

Um app mínimo com login local + rota protegida usando Gin:

```go
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/PassportGo/PassportGo/passport"
	pgin "github.com/PassportGo/PassportGo/passport/gin"
	"github.com/PassportGo/PassportGo/store"
)

func main() {
	// 1. Store explícito — você escolhe onde os usuários moram
	st, err := store.NewSQLiteStore("./meu.db")
	if err != nil {
		log.Fatal(err)
	}

	// 2. Cria a App — Config.Store é obrigatório, sem defaults silenciosos
	app, err := passport.New(passport.Config{Store: st})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown()

	// 3. Monta as rotas — todos os paths são seus
	r := gin.New()

	r.POST("/register", pgin.Register(app))
	r.POST("/login", pgin.Login(app))
	r.POST("/logout", pgin.Logout(app))

	// Rota protegida
	r.GET("/me", pgin.RequireAuth(app), func(c *gin.Context) {
		user, err := pgin.CurrentUser(c, app)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"name": user.Name, "email": user.Email})
	})

	log.Fatal(r.Run(":8080"))
}
```

Teste:

```bash
# Registrar
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Teste","email":"t@t.com","password":"senha12345"}'

# Login (guarda o cookie de sessão)
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"t@t.com","password":"senha12345"}' \
  -c cookies.txt

# Rota protegida
curl http://localhost:8080/me -b cookies.txt
```

---

## API Reference

### `passport.Config`

```go
type Config struct {
	// Store é obrigatório. A lib nunca cria banco silenciosamente.
	Store passport.UserStore

	// SessionTTL controla a limpeza de sessões em background.
	// Default: 10 * time.Minute
	SessionTTL time.Duration
}
```

### `passport.New(cfg Config) (*App, error)`

Retorna erro se `cfg.Store == nil`. **Nenhum arquivo é criado em disco** — o SQLite só é aberto se você explicitamente chamar `store.NewSQLiteStore(path)`.

### `*App` — Handlers HTTP (retornam `http.Handler`)

Todos podem ser usados com Chi, `net/http` direto, ou encapsulados via `pgin.*`:

| Método | Path esperado | Descrição |
|---|---|---|
| `app.Register()` | `POST /register` | Cria usuário (JSON: `{"name","email","password"}`) |
| `app.Login()` | `POST /login` | Autentica (JSON: `{"email","password"}`) e seta cookie |
| `app.Logout()` | `POST /logout` | Destrói sessão |
| `app.OAuthBegin()` | `GET /oauth/{provider}` | Inicia fluxo OAuth2 (via `r.PathValue("provider")`) |
| `app.OAuthCallback(redirectTo)` | `GET /oauth/{provider}/callback` | Processa callback, redireciona para `redirectTo` |
| `app.BlueskyBegin()` | `GET /oauth/bluesky` | Inicia fluxo (via `?handle=user.bsky.social`) |
| `app.BlueskyCallback(redirectTo)` | `GET /oauth/bluesky/callback` | Processa callback AT Protocol |
| `app.ClientMetadata(baseURL)` | `GET /client-metadata.json` | Serve metadata AT Protocol |

### `*App` — Middleware e sessão

```go
// Middleware padrão http.Handler
app.RequireAuth() func(http.Handler) http.Handler

// Resolve o usuário autenticado. Retorna passport.ErrNotAuthenticated se não houver sessão.
app.CurrentUser(r *http.Request) (*passport.User, error)
```

### `*App` — Providers

```go
app.UseGitHub(cfg   auth.ProviderConfig) error
app.UseGoogle(cfg   auth.ProviderConfig) error
app.UseDiscord(cfg  auth.ProviderConfig) error
app.UseTwitch(cfg   auth.ProviderConfig) error
app.UseBluesky(clientID, callbackURL string) error

// HasBluesky retorna true se UseBluesky foi chamado com sucesso.
// Útil para montar as rotas específicas de Bluesky condicionalmente.
app.HasBluesky() bool
```

### `auth.ProviderConfig`

```go
type ProviderConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string   // ex: http://localhost:8080/oauth/github/callback
	Scopes       []string // opcional; cada provider tem um default
}
```

### `passport.User`

```go
type User = models.User

// Alias para models.User:
type User struct {
	Name         string
	Email        string
	PasswordHash string // json:"-" — nunca serializado
	Provider     string // "local", "github", "google", "discord", "twitch", "bluesky"
	ProviderID   string
}
```

### `passport.UserStore` — interface

```go
type UserStore interface {
	Save(ctx context.Context, u User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	Ping(ctx context.Context) error
	Close() error
}
```

### Constantes e erros

```go
passport.SessionCookieName  // "session"
passport.ErrNotAuthenticated
```

---

## Providers OAuth2

Cada provider tem 2 requisitos: registrar via `app.Use*()` e montar as rotas. **Nenhuma env var é lida pela lib** — você passa as credenciais explicitamente.

### GitHub

1. https://github.com/settings/developers → **New OAuth App**
2. **Authorization callback URL**: `http://localhost:8080/oauth/github/callback`
3. Copie **Client ID** e **Client Secret**

```go
app.UseGitHub(auth.ProviderConfig{
	ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
	ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/oauth/github/callback",
})

r.GET("/oauth/:provider", pgin.OAuthBegin(app))
r.GET("/oauth/:provider/callback", pgin.OAuthCallback(app, "/api/me"))
```

### Google

1. https://console.cloud.google.com/apis/credentials → **Create Credentials** → **OAuth client ID** → **Web application**
2. **Authorized redirect URIs**: `http://localhost:8080/oauth/google/callback`

```go
app.UseGoogle(auth.ProviderConfig{
	ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
	ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/oauth/google/callback",
})
```

### Discord

1. https://discord.com/developers/applications → **New Application**
2. **OAuth2** → **Redirects**: `http://localhost:8080/oauth/discord/callback`

```go
app.UseDiscord(auth.ProviderConfig{
	ClientID:     os.Getenv("DISCORD_CLIENT_ID"),
	ClientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/oauth/discord/callback",
})
```

### Twitch

1. https://dev.twitch.tv/console/apps → **Register Your Application**
2. **OAuth Redirect URLs**: `http://localhost:8080/oauth/twitch/callback`
3. **Category**: Application Integration | **Client Type**: Confidential

```go
app.UseTwitch(auth.ProviderConfig{
	ClientID:     os.Getenv("TWITCH_CLIENT_ID"),
	ClientSecret: os.Getenv("TWITCH_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/oauth/twitch/callback",
})
```

**Nota:** a Twitch **não** aceita `127.0.0.1` nos redirect URLs de teste — use literalmente `localhost`.

---

## Bluesky (AT Protocol)

Bluesky usa AT Protocol OAuth (não OAuth2 padrão): DPoP, PKCE, resolução de handle via DNS/HTTPS, sessão federada. **Isso não é OAuth2 tradicional.**

### Modo loopback (dev local)

```go
if os.Getenv("BLUESKY_ENABLED") == "true" {
	if err := app.UseBluesky(
		"http://localhost",                              // client_id fixo
		"http://127.0.0.1:"+port+"/oauth/bluesky/callback", // 127.0.0.1, não localhost
	); err != nil {
		log.Fatal(err)
	}
	log.Println("Bluesky habilitado")
}

if app.HasBluesky() {
	r.GET("/oauth/bluesky", pgin.BlueskyBegin(app))
	r.GET("/oauth/bluesky/callback", pgin.BlueskyCallback(app, "/api/me"))
	r.GET("/client-metadata.json", pgin.ClientMetadata(app, baseURL))
}
```

**⚠️ Requisitos do loopback (impostos pelo AT Protocol):**
- `client_id` deve ser **exatamente** `http://localhost` (sem porta, sem path)
- `redirect_uri` deve usar `127.0.0.1` (não `localhost`)
- O `client-metadata.json` é derivado internamente — a rota é só para inspeção

### Modo produção (HTTPS público)

```go
const publicURL = "https://meuapp.com"

app.UseBluesky(
	publicURL+"/client-metadata.json",
	publicURL+"/oauth/bluesky/callback",
)

r.GET("/oauth/bluesky", pgin.BlueskyBegin(app))
r.GET("/oauth/bluesky/callback", pgin.BlueskyCallback(app, "/api/me"))
r.GET("/client-metadata.json", pgin.ClientMetadata(app, publicURL))
```

**Requisitos para produção:**
- HTTPS obrigatório (o PDS do Bluesky só aceita `https://`)
- `/client-metadata.json` deve ser **publicamente acessível** (é o `client_id` OAuth)
- `redirect_uris` dentro do `client-metadata.json` deve bater com o `callbackURL`
- Cada usuário precisa ter um PDS que suporte OAuth (bsky.social suporta; PDS auto-hospedado pode não suportar)

### Fluxo

1. Usuário acessa `/oauth/bluesky?handle=alice.bsky.social`
2. Lib resolve o handle → descobre o DID + PDS
3. Redireciona para o PDS → usuário autoriza
4. Volta em `/oauth/bluesky/callback?code=...&state=...`
5. Lib cria sessão, seta cookie, redireciona para `redirectTo`

---

## Bancos de Dados

### SQLite (default para dev)

```go
st, err := store.NewSQLiteStore("./passport.db")
```

- Driver: `modernc.org/sqlite` (puro Go, sem CGO)
- WAL habilitado, `busy_timeout=5000`, `foreign_keys=ON`
- Conexão única (SQLite é single-writer)
- Migração automática no primeiro `NewSQLiteStore`

### PostgreSQL (recomendado para produção)

```go
st, err := store.NewPostgresStore("postgres://user:pass@localhost:5432/db?sslmode=disable")
```

- Driver: `jackc/pgx/v5` (pgxpool)
- Migração automática no primeiro `NewPostgresStore`
- Compatível com **qualquer** Postgres (Fly Postgres, Supabase, Neon, RDS, etc.)

### Memory (testes)

```go
st := store.NewMemoryStore()
```

- Implementação em memória do `UserStore`
- Ideal para testes unitários (zero setup)
- Não persiste entre execuções

### Custom

Implemente `passport.UserStore`:

```go
type MyStore struct{ /* ... */ }

func (s *MyStore) Save(ctx context.Context, u passport.User) error { /* ... */ }
func (s *MyStore) FindByEmail(ctx context.Context, email string) (passport.User, error) { /* ... */ }
func (s *MyStore) Ping(ctx context.Context) error { /* ... */ }
func (s *MyStore) Close() error { /* ... */ }

app, _ := passport.New(passport.Config{Store: &MyStore{}})
```

---

## Frameworks

### Gin (adapter oficial)

```go
import pgin "github.com/PassportGo/PassportGo/passport/gin"

r.POST("/login", pgin.Login(app))
r.GET("/oauth/:provider", pgin.OAuthBegin(app))
r.GET("/oauth/:provider/callback", pgin.OAuthCallback(app, "/dashboard"))

r.GET("/me", pgin.RequireAuth(app), func(c *gin.Context) {
	user, err := pgin.CurrentUser(c, app)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": user.Name, "email": user.Email})
})
```

O adapter `pgin` copia automaticamente os `PathValue`s do Gin para o `*http.Request`, então handlers que usam `r.PathValue("provider")` funcionam normalmente.

### Chi (nativo, sem adapter)

Chi aceita `http.Handler` diretamente:

```go
r := chi.NewRouter()

r.Post("/login", app.Login().ServeHTTP)
r.Post("/register", app.Register().ServeHTTP)
r.Post("/logout", app.Logout().ServeHTTP)

r.Get("/oauth/{provider}", app.OAuthBegin().ServeHTTP)
r.Get("/oauth/{provider}/callback", app.OAuthCallback("/dashboard").ServeHTTP)

r.Group(func(r chi.Router) {
	r.Use(app.RequireAuth())
	r.Get("/me", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := app.CurrentUser(r)
		if err != nil {
			http.Error(w, "não autenticado", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(user)
	}))
})
```

### `net/http` puro (Go 1.22+)

```go
mux := http.NewServeMux()

mux.Handle("POST /login", app.Login())
mux.Handle("GET /oauth/{provider}", app.OAuthBegin())
mux.Handle("GET /oauth/{provider}/callback", app.OAuthCallback("/dashboard"))

protected := app.RequireAuth()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	user, err := app.CurrentUser(r)
	if err != nil {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}
	json.NewEncoder(w).Encode(user)
}))
mux.Handle("GET /me", protected)
```

---

## Exemplos

O diretório [`examples/`](./examples/) contém apps de referência:

- **[`examples/gin-app`](./examples/gin-app)** — App completo com Gin, auth local + 5 providers OAuth, `.env`, rotas protegidas

Para rodar:

```bash
cd examples/gin-app
go run .
```

Crie `examples/gin-app/.env`:

```env
PORT=8080

GITHUB_CLIENT_ID=...
GITHUB_CLIENT_SECRET=...

GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...

DISCORD_CLIENT_ID=...
DISCORD_CLIENT_SECRET=...

TWITCH_CLIENT_ID=...
TWITCH_CLIENT_SECRET=...

BLUESKY_ENABLED=true
```

> **Nota:** o `.env` é carregado pelo `examples/gin-app/main.go`. Se você usa outro diretório como working directory, ajuste o path no `loadDotEnv`.

---

## Testes

```bash
# Todos os testes
go test ./...

# Com race detector
go test -race ./...

# Gosec (verificação de segurança)
go install github.com/securego/gosec/v2/cmd/gosec@latest
gosec ./...
```

---

## Notas de Design

Esta biblioteca foi projetada em torno de três princípios, aprendidos na prática após uma v1 que fazia tudo ao contrário:

**1. Nenhum default silencioso.**
A v1 criava `./passport.db` automaticamente se você não configurasse um banco. A v2 **exige** `Config.Store`. Se você esquecer, recebe um erro claro: `passport: Config.Store é obrigatório`. Nenhum arquivo aparece no disco sem você pedir.

**2. Nenhuma rota mágica.**
A v1 montava internamente `POST /login`, `GET /v1/protectroute`, `GET /auth/{provider}/callback`. Algumas dessas rotas eram **obrigatórias** — o redirect pós-OAuth ia sempre para `/v1/protectroute`, e você não podia mudar. A v2 não monta rota nenhuma. Você recebe `http.Handler`s prontos (`app.Login()`, `app.OAuthBegin()`) e escolhe os paths.

**3. Nenhuma env var implícita.**
A v1 lia `GITHUB_CLIENT_ID`, `GOOGLE_CLIENT_ID`, etc., direto do processo. A v2 recebe tudo via `auth.ProviderConfig`. Você decide de onde vêm as credenciais (env var, secret manager, config file). O exemplo `examples/gin-app` lê de `.env` — mas isso é responsabilidade do consumidor, não da lib.

O resultado é uma API que **resiste ao teste de "segundo usuário"**: alguém clonando o projeto consegue montar a app do jeito que quiser, sem brigar com a lib.

---

## Licença

MIT — veja [LICENSE](./LICENSE).