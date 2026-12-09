package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/PassportGo/PassportGo/auth"
)

type MeHandler struct{}

func (MeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "sem usuario", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"name":  user.Name,
		"email": user.Email,
	}); err != nil {
		log.Printf("encode response: %v", err)
	}
}
