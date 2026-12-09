package passport

import (
	"errors"
	"net/http"
	"time"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/handlers"
)

// SessionCookieName é o nome do cookie de sessão setado pela lib.
// Alias para auth.SessionCookieName, para que o consumidor não precise
// importar auth só para ler o cookie.
const SessionCookieName = auth.SessionCookieName

var ErrNotAuthenticated = errors.New("passport: usuario nao autenticado")

type App struct {
	cfg            Config
	store          UserStore
	sessions       *auth.SessionStore
	registry       *auth.Registry
	oauthProviders *auth.OAuthRegistry
	bluesky        *auth.BlueskyAuth
	stopCh         chan struct{}
}

// ── Handlers net/http ───────────────────────────────────────────
// Cada um devolve um http.Handler pronto. Chi aceita direto.
// Gin usa pgin.Login(app) etc. (do subpacote passport/gin).

func (a *App) Register() http.Handler {
	return handlers.RegisterHandler{Store: a.store}
}

func (a *App) Login() http.Handler {
	return a.registry.Middleware("local")(handlers.LoginHandler{Sessions: a.sessions})
}

func (a *App) Logout() http.Handler {
	return handlers.LogoutHandler{Sessions: a.sessions}
}

func (a *App) OAuthBegin() http.Handler {
	return handlers.OAuthBeginHandler{Providers: a.oauthProviders}
}

func (a *App) OAuthCallback(redirectTo string) http.Handler {
	return handlers.OAuthCallbackHandler{
		Providers:  a.oauthProviders,
		Store:      a.store,
		Sessions:   a.sessions,
		RedirectTo: redirectTo,
	}
}

func (a *App) BlueskyBegin() http.Handler {
	return handlers.BlueskyBeginHandler{Auth: a.bluesky}
}

func (a *App) BlueskyCallback(redirectTo string) http.Handler {
	return handlers.BlueskyCallbackHandler{
		Auth:       a.bluesky,
		Store:      a.store,
		Sessions:   a.sessions,
		RedirectTo: redirectTo,
	}
}

func (a *App) ClientMetadata(baseURL string) http.Handler {
	return buildClientMetadataHandler(baseURL)
}

// ── Middleware e helper de sessão ───────────────────────────────

// RequireAuth rejeita requests sem sessão válida.
// Compatível com Chi (middleware nativo) e com pgin.RequireAuth.
func (a *App) RequireAuth() func(http.Handler) http.Handler {
	return auth.RequireAuth(a.sessions, a.store)
}

// CurrentUser resolve o usuário autenticado a partir do cookie de sessão.
// Retorna ErrNotAuthenticated se não houver sessão válida.
func (a *App) CurrentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie(auth.SessionCookieName)
	if err != nil {
		return nil, ErrNotAuthenticated
	}
	sess, ok := a.sessions.Get(c.Value)
	if !ok {
		return nil, ErrNotAuthenticated
	}
	u, err := a.store.FindByEmail(r.Context(), sess.Email)
	if err != nil {
		return nil, ErrNotAuthenticated
	}
	return &u, nil
}

// ── Acessores ──────────────────────────────────────────────────

func (a *App) Store() UserStore             { return a.store }
func (a *App) Sessions() *auth.SessionStore { return a.sessions }

// ── Lifecycle ──────────────────────────────────────────────────

func (a *App) Shutdown() error {
	close(a.stopCh)
	return a.store.Close()
}

func (a *App) sessionCleaner(interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			a.sessions.Cleanup()
		case <-a.stopCh:
			return
		}
	}
}
