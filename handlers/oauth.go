package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/store"
)

// Cookie de state por provider — evita colisão se o usuário
// iniciar GitHub e Google ao mesmo tempo em abas diferentes.
func stateCookieName(provider string) string {
	return "oauth_state_" + provider
}

func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// #nosec G124 -- atributos presentes: HttpOnly=true, SameSite=Lax, MaxAge=600.
// Secure vem de auth.CookieSecure() (configuravel via env COOKIE_SECURE);
// gosec nao consegue avaliar chamadas de funcao estaticamente.
func setStateCookie(w http.ResponseWriter, provider, state string) {
	http.SetCookie(w, &http.Cookie{
		Name: stateCookieName(provider), Value: state, Path: "/",
		HttpOnly: true, Secure: auth.CookieSecure(), SameSite: http.SameSiteLaxMode, MaxAge: 600,
	})
}

// #nosec G124 -- idem acima; cookie de delecao (MaxAge=-1) com mesmos atributos
func clearStateCookie(w http.ResponseWriter, provider string) {
	http.SetCookie(w, &http.Cookie{
		Name: stateCookieName(provider), Value: "", Path: "/",
		HttpOnly: true, Secure: auth.CookieSecure(), SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

type OAuthBeginHandler struct {
	Providers *auth.OAuthRegistry
}

func (h OAuthBeginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("provider")
	p, ok := h.Providers.Get(name)
	if !ok {
		http.Error(w, "provider desconhecido", http.StatusNotFound)
		return
	}
	state, err := generateState()
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	setStateCookie(w, name, state)
	// #nosec G710 -- URL vem de config OAuth do provider (hardcoded) + state criptografico; sem input do usuario
	http.Redirect(w, r, p.Config.AuthCodeURL(state), http.StatusFound)
}

type OAuthCallbackHandler struct {
	Providers  *auth.OAuthRegistry
	Store      store.UserStore
	Sessions   *auth.SessionStore
	RedirectTo string
}

func (h OAuthCallbackHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("provider")
	p, ok := h.Providers.Get(name)
	if !ok {
		http.Error(w, "provider desconhecido", http.StatusNotFound)
		return
	}

	cookie, err := r.Cookie(stateCookieName(name))
	if err != nil {
		http.Error(w, "state ausente", http.StatusBadRequest)
		return
	}
	stateURL := r.URL.Query().Get("state")
	if stateURL == "" || stateURL != cookie.Value {
		http.Error(w, "state invalido", http.StatusBadRequest)
		return
	}
	clearStateCookie(w, name)

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "code ausente", http.StatusBadRequest)
		return
	}
	token, err := p.Config.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "erro trocando code", http.StatusInternalServerError)
		return
	}

	oauthUser, err := p.Fetch(r.Context(), token)
	if err != nil {
		http.Error(w, "erro buscando usuario", http.StatusInternalServerError)
		return
	}

	existing, err := h.Store.FindByEmail(r.Context(), oauthUser.Email)
	if err != nil {
		if err := h.Store.Save(r.Context(), *oauthUser); err != nil {
			http.Error(w, "erro salvando usuario", http.StatusInternalServerError)
			return
		}
		existing = *oauthUser
	}

	id, err := h.Sessions.Create(existing.Email)
	if err != nil {
		http.Error(w, "erro criando sessao", http.StatusInternalServerError)
		return
	}
	auth.SetSessionCookie(w, id)

	redirect := h.RedirectTo
	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
