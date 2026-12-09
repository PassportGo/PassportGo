package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/PassportGo/PassportGo/auth"
)

type LoginHandler struct {
	Sessions *auth.SessionStore // ← NOVO
}

func (h LoginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "sem usuario no contexto", http.StatusInternalServerError)
		return
	}

	// Session fixation: se veio cookie velho, invalida antes de criar novo
	if old, err := r.Cookie(auth.SessionCookieName); err == nil {
		h.Sessions.Delete(old.Value)
	}

	id, err := h.Sessions.Create(user.Email)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	auth.SetSessionCookie(w, id)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"name":  user.Name,
		"email": user.Email,
	}); err != nil {
		log.Printf("encode response: %v", err)
	}
}
