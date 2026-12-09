package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/models"
	"github.com/PassportGo/PassportGo/store"
)

// ── Begin: INICIA o fluxo → redirect pro PDS ─────────────
type BlueskyBeginHandler struct {
	Auth *auth.BlueskyAuth
}

// #nosec G710 -- URL vem de config OAuth do provider (hardcoded) + state criptográfico; sem input do usuário
func (h BlueskyBeginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handle := r.URL.Query().Get("handle")
	if handle == "" {
		http.Error(w, "handle do bluesky e obrigatorio", http.StatusBadRequest)
		return
	}

	redirectURL, err := h.Auth.StartAuthFlow(r.Context(), handle)
	if err != nil {
		log.Printf("BLUESKY StartAuthFlow erro: %v", err)
		http.Error(w, "erro bluesky: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, redirectURL, http.StatusFound) // ← usa redirectURL
}

// ── Callback: RECEBE o retorno → cria sessão ─────────────
type BlueskyCallbackHandler struct {
	Auth       *auth.BlueskyAuth
	Store      store.UserStore
	Sessions   *auth.SessionStore
	RedirectTo string
}

func (h BlueskyCallbackHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	sessData, err := h.Auth.ProcessCallback(r.Context(), params)
	if err != nil {
		log.Printf("BLUESKY ProcessCallback erro: %v", err)
		http.Error(w, "erro no callback do bluesky: "+err.Error(), http.StatusInternalServerError)
		return
	}

	did := string(sessData.AccountDID)
	if did == "" {
		http.Error(w, "bluesky: sessao sem DID", http.StatusInternalServerError)
		return
	}

	syntheticEmail := fmt.Sprintf("%s@bluesky.placeholder.invalid", did)

	existing, err := h.Store.FindByEmail(r.Context(), syntheticEmail)
	if err != nil {
		newUser := models.User{
			Name:       did,
			Email:      syntheticEmail,
			Provider:   "bluesky",
			ProviderID: did,
		}
		if err := h.Store.Save(r.Context(), newUser); err != nil {
			http.Error(w, "erro salvando usuario", http.StatusInternalServerError)
			return
		}
		existing = newUser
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
